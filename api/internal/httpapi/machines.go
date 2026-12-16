package httpapi

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

// Machine est la représentation JSON d'une machine, avec son état actuel.
type Machine struct {
	ID          int     `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Station     string  `json:"station"`
	Kind        string  `json:"kind"`
	RatePerHour int     `json:"ratePerHour"`
	ScrapPct    float64 `json:"scrapPct"`
	State       string  `json:"state"` // "marche" ou "arret"
	StopCause   *string `json:"stopCause"`
}

const machineSelect = `
	SELECT m.id, m.code, m.name, m.station, m.kind, m.rate_per_hour, m.scrap_pct::float8,
	       CASE WHEN s.id IS NULL THEN 'marche' ELSE 'arret' END,
	       c.label
	FROM machines m
	LEFT JOIN stops s ON s.machine_id = m.id AND s.ended_at IS NULL
	LEFT JOIN stop_causes c ON c.code = s.cause_code`

func scanMachine(row pgx.Row) (Machine, error) {
	var m Machine
	err := row.Scan(&m.ID, &m.Code, &m.Name, &m.Station, &m.Kind, &m.RatePerHour, &m.ScrapPct, &m.State, &m.StopCause)
	return m, err
}

func (s *Server) listMachines(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), machineSelect+" ORDER BY m.station, m.code")
	if err != nil {
		internalError(w, err)
		return
	}
	defer rows.Close()

	machines := []Machine{}
	for rows.Next() {
		m, err := scanMachine(rows)
		if err != nil {
			internalError(w, err)
			return
		}
		machines = append(machines, m)
	}
	writeJSON(w, http.StatusOK, machines)
}

func (s *Server) getMachine(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	m, err := scanMachine(s.DB.QueryRow(r.Context(), machineSelect+" WHERE m.id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "machine introuvable")
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// TODO: À implémenter par le développeur (ATZ-021) — créer, modifier et archiver une machine
// (POST /api/machines, PUT /api/machines/{id}), avec validation des champs.

// StopCause est une cause d'arrêt proposée à l'opérateur.
type StopCause struct {
	Code     string `json:"code"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

func (s *Server) listStopCauses(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), "SELECT code, label, category FROM stop_causes ORDER BY category, label")
	if err != nil {
		internalError(w, err)
		return
	}
	defer rows.Close()

	causes := []StopCause{}
	for rows.Next() {
		var c StopCause
		if err := rows.Scan(&c.Code, &c.Label, &c.Category); err != nil {
			internalError(w, err)
			return
		}
		causes = append(causes, c)
	}
	writeJSON(w, http.StatusOK, causes)
}
