package oee

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestAvailability(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		want float64
	}{
		{"aucun arrêt", Input{PlannedMinutes: 420}, 1},
		{"une heure de panne sur 7 h", Input{PlannedMinutes: 420, UnplannedMinutes: 60}, 360.0 / 420.0},
		{"arrêts plus longs que le temps prévu", Input{PlannedMinutes: 60, UnplannedMinutes: 90}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Availability(c.in); !near(got, c.want) {
				t.Fatalf("disponibilité = %v, attendu %v", got, c.want)
			}
		})
	}
}

func TestComputeRejectsNoPlannedTime(t *testing.T) {
	if _, err := Compute(Input{}); err != ErrNoPlannedTime {
		t.Fatalf("erreur attendue ErrNoPlannedTime, obtenu %v", err)
	}
}

// Exemple de référence : 7 h prévues, 1 h de panne, cadence 60 p/h, 300 pièces dont 285 bonnes.
// Disponibilité 6/7, performance 300 / (6 × 60) = 0,8333…, qualité 285/300 = 0,95.
func TestComputeFullOEE(t *testing.T) {
	t.Skip("À activer avec ATZ-023")

	res, err := Compute(Input{
		PlannedMinutes: 420, UnplannedMinutes: 60,
		IdealRatePerHour: 60, TotalCount: 300, GoodCount: 285,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Performance == nil || !near(*res.Performance, 300.0/360.0) {
		t.Fatalf("performance = %v", res.Performance)
	}
	if res.Quality == nil || !near(*res.Quality, 0.95) {
		t.Fatalf("qualité = %v", res.Quality)
	}
	if res.OEE == nil || !near(*res.OEE, (6.0/7.0)*(300.0/360.0)*0.95) {
		t.Fatalf("TRS = %v", res.OEE)
	}
}
