// Package oee calcule le TRS (taux de rendement synthétique, OEE en anglais).
//
// TRS = Disponibilité × Performance × Qualité
//
// La définition de référence, avec des exemples chiffrés, est dans la page « Production » du wiki
// (rédigée par l'ingénieur procédés, ticket ATZ-005). Ce package ne connaît ni la base ni le web :
// il se teste seul avec `go test ./internal/oee`.
package oee

import "errors"

// Input rassemble les données d'une machine sur une période.
type Input struct {
	PlannedMinutes   float64 // temps d'ouverture moins les arrêts planifiés (pauses, préventif)
	UnplannedMinutes float64 // arrêts non planifiés : pannes, organisation, réglages
	IdealRatePerHour float64 // cadence nominale de la machine (pièces par heure)
	TotalCount       int     // pièces produites, bonnes et mauvaises
	GoodCount        int     // pièces bonnes du premier coup
}

// Result est le TRS et ses trois composantes, chacune entre 0 et 1.
// Un pointeur nil signifie « pas encore calculé ».
type Result struct {
	Availability *float64 `json:"availability"`
	Performance  *float64 `json:"performance"`
	Quality      *float64 `json:"quality"`
	OEE          *float64 `json:"oee"`
}

// ErrNoPlannedTime est renvoyée quand la machine n'avait aucun temps de production prévu.
var ErrNoPlannedTime = errors.New("aucun temps de production prévu sur la période")

// Compute calcule le TRS d'une machine.
func Compute(in Input) (Result, error) {
	if in.PlannedMinutes <= 0 {
		return Result{}, ErrNoPlannedTime
	}

	availability := Availability(in)
	res := Result{Availability: &availability}

	// TODO: À implémenter par le développeur (ATZ-023) — calculer la performance et la qualité,
	// puis le TRS, selon la définition validée dans ATZ-005. Retirer les t.Skip des tests de oee_test.go.
	return res, nil
}

// Availability = temps de fonctionnement / temps requis, bornée entre 0 et 1.
func Availability(in Input) float64 {
	running := in.PlannedMinutes - in.UnplannedMinutes
	return clamp(running / in.PlannedMinutes)
}

func clamp(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 1:
		return 1
	default:
		return v
	}
}
