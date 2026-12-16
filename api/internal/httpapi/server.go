// Package httpapi expose l'API REST d'Atelier Zéro.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Server porte les dépendances partagées par les routes.
type Server struct {
	DB *pgxpool.Pool
}

// Routes déclare toutes les routes de l'API (routage de la bibliothèque standard, Go 1.22+).
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.health)

	// Référentiel
	mux.HandleFunc("GET /api/machines", s.listMachines)
	mux.HandleFunc("GET /api/machines/{id}", s.getMachine)
	mux.HandleFunc("GET /api/stop-causes", s.listStopCauses)

	// Production
	mux.HandleFunc("GET /api/stops", s.listStops)
	mux.HandleFunc("POST /api/stops", s.createStop)
	mux.HandleFunc("POST /api/stops/{id}/end", s.endStop)
	mux.HandleFunc("GET /api/production/daily", s.dailyProduction)
	mux.HandleFunc("GET /api/oee", s.oeeOfDay)

	// Maintenance
	mux.HandleFunc("GET /api/maintenance/requests", s.listMaintenanceRequests)
	mux.HandleFunc("POST /api/maintenance/requests", s.createMaintenanceRequest)

	// Qualité
	mux.HandleFunc("GET /api/quality/pareto", s.qualityPareto)

	// Sécurité
	mux.HandleFunc("GET /api/safety/checks", s.listSafetyChecks)

	return withCORS(withLogging(mux))
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	status := "ok"
	if err := s.DB.Ping(r.Context()); err != nil {
		status = "base de données injoignable"
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": status})
}

// --- Aides communes ---------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// apiError est le format unique des erreurs renvoyées par l'API.
type apiError struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apiError{Error: message})
}

func internalError(w http.ResponseWriter, err error) {
	slog.Error("erreur interne", "err", err)
	writeError(w, http.StatusInternalServerError, "erreur interne")
}

// notImplemented répond 501 pour les routes dont le ticket n'est pas encore fait.
func notImplemented(w http.ResponseWriter, ticket string) {
	writeError(w, http.StatusNotImplemented, "pas encore disponible ("+ticket+")")
}

var errBadID = errors.New("identifiant invalide")

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errBadID
	}
	return id, nil
}

func queryInt(r *http.Request, key string, fallback, max int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || v <= 0 {
		return fallback
	}
	if v > max {
		return max
	}
	return v
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("requête", "méthode", r.Method, "chemin", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// withCORS autorise le frontend de développement (autre port) à appeler l'API.
// TODO: À implémenter par le développeur (ATZ-034) — limiter les origines autorisées via une variable d'environnement.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
