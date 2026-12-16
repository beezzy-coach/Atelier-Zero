package httpapi

import (
	"net/http"
	"time"
)

// --- Maintenance -------------------------------------------------------------

// MaintenanceRequest est une demande d'intervention.
type MaintenanceRequest struct {
	ID          int64      `json:"id"`
	MachineID   int        `json:"machineId"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Priority    string     `json:"priority"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"createdAt"`
	ClosedAt    *time.Time `json:"closedAt"`
}

func (s *Server) listMaintenanceRequests(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), `
		SELECT id, machine_id, title, description, priority, status, created_at, closed_at
		FROM maintenance_requests ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		internalError(w, err)
		return
	}
	defer rows.Close()

	out := []MaintenanceRequest{}
	for rows.Next() {
		var m MaintenanceRequest
		if err := rows.Scan(&m.ID, &m.MachineID, &m.Title, &m.Description, &m.Priority, &m.Status, &m.CreatedAt, &m.ClosedAt); err != nil {
			internalError(w, err)
			return
		}
		out = append(out, m)
	}
	writeJSON(w, http.StatusOK, out)
}

// TODO: À implémenter par le développeur (ATZ-025) — créer une demande d'intervention,
// la passer « en cours » puis la clôturer avec un compte rendu (bon de travail).
func (s *Server) createMaintenanceRequest(w http.ResponseWriter, _ *http.Request) {
	notImplemented(w, "ATZ-025")
}

// --- Qualité -----------------------------------------------------------------

// TODO: À implémenter par le développeur (ATZ-028) — Pareto des défauts sur 30 jours :
// quantité par type de défaut, triée, avec le pourcentage cumulé.
func (s *Server) qualityPareto(w http.ResponseWriter, _ *http.Request) {
	notImplemented(w, "ATZ-028")
}

// --- Sécurité ----------------------------------------------------------------

// SafetyCheck est une vérification réglementaire et sa prochaine échéance.
type SafetyCheck struct {
	Code         string  `json:"code"`
	Label        string  `json:"label"`
	PeriodMonths int     `json:"periodMonths"`
	LastDoneOn   *string `json:"lastDoneOn"`
	NextDueOn    *string `json:"nextDueOn"`
}

func (s *Server) listSafetyChecks(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query(r.Context(), `
		SELECT code, label, period_months,
		       to_char(last_done_on, 'YYYY-MM-DD'),
		       to_char(last_done_on + make_interval(months => period_months), 'YYYY-MM-DD')
		FROM safety_checks ORDER BY last_done_on + make_interval(months => period_months) NULLS FIRST`)
	if err != nil {
		internalError(w, err)
		return
	}
	defer rows.Close()

	out := []SafetyCheck{}
	for rows.Next() {
		var c SafetyCheck
		if err := rows.Scan(&c.Code, &c.Label, &c.PeriodMonths, &c.LastDoneOn, &c.NextDueOn); err != nil {
			internalError(w, err)
			return
		}
		out = append(out, c)
	}
	// TODO: À implémenter par le développeur (ATZ-030) — signaler les vérifications en retard
	// ou à moins de 30 jours de l'échéance, et enregistrer une vérification réalisée.
	writeJSON(w, http.StatusOK, out)
}
