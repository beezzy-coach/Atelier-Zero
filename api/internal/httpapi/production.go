package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/beezzy-coach/atelier-zero/api/internal/oee"
)

// Stop est un arrêt machine.
type Stop struct {
	ID         int64      `json:"id"`
	MachineID  int        `json:"machineId"`
	CauseCode  string     `json:"causeCode"`
	CauseLabel string     `json:"causeLabel"`
	Category   string     `json:"category"`
	StartedAt  time.Time  `json:"startedAt"`
	EndedAt    *time.Time `json:"endedAt"`
	Comment    *string    `json:"comment"`
}

// GET /api/stops?machine_id=1&days=7
func (s *Server) listStops(w http.ResponseWriter, r *http.Request) {
	days := queryInt(r, "days", 7, 90)
	machineID := queryInt(r, "machine_id", 0, 1<<30)

	rows, err := s.DB.Query(r.Context(), `
		SELECT s.id, s.machine_id, s.cause_code, c.label, c.category, s.started_at, s.ended_at, s.comment
		FROM stops s JOIN stop_causes c ON c.code = s.cause_code
		WHERE s.started_at >= now() - make_interval(days => $1)
		  AND ($2 = 0 OR s.machine_id = $2)
		ORDER BY s.started_at DESC
		LIMIT 500`, days, machineID)
	if err != nil {
		internalError(w, err)
		return
	}
	defer rows.Close()

	stops := []Stop{}
	for rows.Next() {
		var st Stop
		if err := rows.Scan(&st.ID, &st.MachineID, &st.CauseCode, &st.CauseLabel, &st.Category,
			&st.StartedAt, &st.EndedAt, &st.Comment); err != nil {
			internalError(w, err)
			return
		}
		stops = append(stops, st)
	}
	writeJSON(w, http.StatusOK, stops)
}

type createStopRequest struct {
	MachineID int     `json:"machineId"`
	CauseCode string  `json:"causeCode"`
	Comment   *string `json:"comment"`
}

// POST /api/stops — l'opérateur déclare le début d'un arrêt.
func (s *Server) createStop(w http.ResponseWriter, r *http.Request) {
	var req createStopRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MachineID <= 0 || req.CauseCode == "" {
		writeError(w, http.StatusBadRequest, "machineId et causeCode sont obligatoires")
		return
	}

	var open int
	if err := s.DB.QueryRow(r.Context(),
		"SELECT count(*) FROM stops WHERE machine_id = $1 AND ended_at IS NULL", req.MachineID).Scan(&open); err != nil {
		internalError(w, err)
		return
	}
	if open > 0 {
		writeError(w, http.StatusConflict, "un arrêt est déjà en cours sur cette machine")
		return
	}

	var id int64
	err := s.DB.QueryRow(r.Context(), `
		INSERT INTO stops (machine_id, cause_code, started_at, comment)
		SELECT $1, $2, now(), $3
		WHERE EXISTS (SELECT 1 FROM machines WHERE id = $1)
		  AND EXISTS (SELECT 1 FROM stop_causes WHERE code = $2)
		RETURNING id`, req.MachineID, req.CauseCode, req.Comment).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusBadRequest, "machine ou cause d'arrêt inconnue")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// POST /api/stops/{id}/end — la machine redémarre.
func (s *Server) endStop(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tag, err := s.DB.Exec(r.Context(), "UPDATE stops SET ended_at = now() WHERE id = $1 AND ended_at IS NULL", id)
	if err != nil {
		internalError(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "arrêt introuvable ou déjà terminé")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DailyProduction est la production d'une journée (toutes machines ou une seule).
type DailyProduction struct {
	Day   string `json:"day"`
	Good  int    `json:"good"`
	Scrap int    `json:"scrap"`
}

// GET /api/production/daily?machine_id=1&days=14
func (s *Server) dailyProduction(w http.ResponseWriter, r *http.Request) {
	days := queryInt(r, "days", 14, 365)
	machineID := queryInt(r, "machine_id", 0, 1<<30)

	rows, err := s.DB.Query(r.Context(), `
		SELECT to_char(date_trunc('day', hour_start), 'YYYY-MM-DD'), sum(good_count)::int, sum(scrap_count)::int
		FROM production_records
		WHERE hour_start >= date_trunc('day', now()) - make_interval(days => $1)
		  AND ($2 = 0 OR machine_id = $2)
		GROUP BY 1 ORDER BY 1`, days, machineID)
	if err != nil {
		internalError(w, err)
		return
	}
	defer rows.Close()

	out := []DailyProduction{}
	for rows.Next() {
		var d DailyProduction
		if err := rows.Scan(&d.Day, &d.Good, &d.Scrap); err != nil {
			internalError(w, err)
			return
		}
		out = append(out, d)
	}
	writeJSON(w, http.StatusOK, out)
}

// MachineOEE est le TRS d'une machine sur une journée.
type MachineOEE struct {
	MachineID int    `json:"machineId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	oee.Result
	Good  int `json:"good"`
	Scrap int `json:"scrap"`
}

// GET /api/oee?date=2026-12-16 (par défaut : aujourd'hui)
//
// Temps requis = horaires d'ouverture (6 h – 22 h) moins les arrêts planifiés.
// TODO: À implémenter par le développeur (ATZ-023) — lire les horaires d'ouverture depuis la configuration
// et calculer le TRS par équipe (matin, après-midi), pas seulement par journée.
func (s *Server) oeeOfDay(w http.ResponseWriter, r *http.Request) {
	day := time.Now().Truncate(24 * time.Hour)
	if v := r.URL.Query().Get("date"); v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "date attendue au format AAAA-MM-JJ")
			return
		}
		day = d
	}
	openFrom := day.Add(6 * time.Hour)
	openTo := day.Add(22 * time.Hour)
	if now := time.Now(); openTo.After(now) {
		openTo = now
	}

	rows, err := s.DB.Query(r.Context(), `
		WITH bounds AS (SELECT $1::timestamptz AS t0, $2::timestamptz AS t1),
		stop_minutes AS (
			SELECT s.machine_id,
			       sum(CASE WHEN c.category = 'planifie' THEN m END) AS planned,
			       sum(CASE WHEN c.category <> 'planifie' THEN m END) AS unplanned
			FROM stops s
			JOIN stop_causes c ON c.code = s.cause_code, bounds b,
			LATERAL (SELECT GREATEST(0, EXTRACT(EPOCH FROM
			    LEAST(COALESCE(s.ended_at, now()), b.t1) - GREATEST(s.started_at, b.t0)) / 60) AS m) x
			WHERE s.started_at < b.t1 AND COALESCE(s.ended_at, now()) > b.t0
			GROUP BY s.machine_id
		),
		counts AS (
			SELECT machine_id, sum(good_count)::int AS good, sum(scrap_count)::int AS scrap
			FROM production_records, bounds b
			WHERE hour_start >= b.t0 AND hour_start < b.t1
			GROUP BY machine_id
		)
		SELECT m.id, m.code, m.name, m.rate_per_hour,
		       COALESCE(sm.planned, 0)::float8, COALESCE(sm.unplanned, 0)::float8,
		       COALESCE(c.good, 0), COALESCE(c.scrap, 0)
		FROM machines m
		LEFT JOIN stop_minutes sm ON sm.machine_id = m.id
		LEFT JOIN counts c ON c.machine_id = m.id
		ORDER BY m.station, m.code`, openFrom, openTo)
	if err != nil {
		internalError(w, err)
		return
	}
	defer rows.Close()

	openMinutes := openTo.Sub(openFrom).Minutes()
	out := []MachineOEE{}
	for rows.Next() {
		var mo MachineOEE
		var rate int
		var plannedStops, unplanned float64
		if err := rows.Scan(&mo.MachineID, &mo.Code, &mo.Name, &rate, &plannedStops, &unplanned, &mo.Good, &mo.Scrap); err != nil {
			internalError(w, err)
			return
		}
		res, err := oee.Compute(oee.Input{
			PlannedMinutes:   openMinutes - plannedStops,
			UnplannedMinutes: unplanned,
			IdealRatePerHour: float64(rate),
			TotalCount:       mo.Good + mo.Scrap,
			GoodCount:        mo.Good,
		})
		if err == nil {
			mo.Result = res
		}
		out = append(out, mo)
	}
	writeJSON(w, http.StatusOK, out)
}
