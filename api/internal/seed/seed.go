// Package seed remplit une base vide avec l'usine de démonstration :
// le référentiel lu dans config/usine/*.yaml, puis quelques jours d'historique fictif.
package seed

import (
	"context"
	"log/slog"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/beezzy-coach/atelier-zero/api/internal/config"
)

// Horaires de l'atelier de démonstration : deux équipes, du lundi au vendredi.
const (
	shiftStartHour = 6
	shiftEndHour   = 22
)

// Run importe l'usine et génère l'historique, seulement si la base ne contient encore aucune machine.
func Run(ctx context.Context, pool *pgxpool.Pool, f config.Factory, days int) error {
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM machines").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		slog.Info("base déjà remplie, données de démo non régénérées")
		return nil
	}

	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := importFactory(ctx, tx, f); err != nil {
			return err
		}
		if err := generateHistory(ctx, tx, f, days); err != nil {
			return err
		}
		slog.Info("données de démo créées", "machines", len(f.Machines), "jours", days)
		return nil
	})
}

func importFactory(ctx context.Context, tx pgx.Tx, f config.Factory) error {
	for _, m := range f.Machines {
		if _, err := tx.Exec(ctx, `
			INSERT INTO machines (code, name, station, kind, rate_per_hour, scrap_pct, breakdowns_per_day)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			m.Code, m.Name, m.Station, m.Kind, m.RatePerHour, m.ScrapPct, m.BreakdownsPerDay); err != nil {
			return err
		}
	}
	for _, c := range f.StopCauses {
		if _, err := tx.Exec(ctx,
			`INSERT INTO stop_causes (code, label, category) VALUES ($1, $2, $3)`,
			c.Code, c.Label, c.Category); err != nil {
			return err
		}
	}
	for i, s := range f.SafetyChecks {
		// Date de dernière vérification fictive, étalée dans le passé pour avoir des échéances proches et lointaines.
		lastDone := time.Now().AddDate(0, -(i*4 + 2), 0)
		if _, err := tx.Exec(ctx,
			`INSERT INTO safety_checks (code, label, period_months, last_done_on) VALUES ($1, $2, $3, $4)`,
			s.Code, s.Label, s.PeriodMonths, lastDone); err != nil {
			return err
		}
	}
	// TODO: À implémenter par le développeur (ATZ-020) — importer les produits et leurs gammes.
	return nil
}

// generateHistory crée, pour chaque machine, une ligne de production par heure ouvrée
// et des arrêts aléatoires selon pannes_par_jour. Le hasard est fixé : la démo est identique à chaque fois.
// Le simulateur (dossier simulator/, ticket ATZ-029) produira ensuite des données bien plus réalistes.
func generateHistory(ctx context.Context, tx pgx.Tx, f config.Factory, days int) error {
	rng := rand.New(rand.NewSource(42))
	today := time.Now().Truncate(24 * time.Hour)

	rows, err := tx.Query(ctx, "SELECT id, code FROM machines")
	if err != nil {
		return err
	}
	ids := map[string]int{}
	for rows.Next() {
		var id int
		var code string
		if err := rows.Scan(&id, &code); err != nil {
			return err
		}
		ids[code] = id
	}
	rows.Close()

	for d := days; d >= 0; d-- {
		day := today.AddDate(0, 0, -d)
		if day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			continue
		}
		for _, m := range f.Machines {
			id := ids[m.Code]
			for h := shiftStartHour; h < shiftEndHour; h++ {
				hour := day.Add(time.Duration(h) * time.Hour)
				if hour.After(time.Now()) {
					break
				}
				// Production de l'heure : autour de 85 % de la cadence nominale.
				made := int(float64(m.RatePerHour) * (0.75 + rng.Float64()*0.2))
				scrap := 0
				for i := 0; i < made; i++ {
					if rng.Float64()*100 < m.ScrapPct {
						scrap++
					}
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO production_records (machine_id, hour_start, good_count, scrap_count)
					VALUES ($1, $2, $3, $4)`, id, hour, made-scrap, scrap); err != nil {
					return err
				}
			}
			if err := generateStops(ctx, tx, rng, id, day, m.BreakdownsPerDay); err != nil {
				return err
			}
		}
	}
	return nil
}

func generateStops(ctx context.Context, tx pgx.Tx, rng *rand.Rand, machineID int, day time.Time, perDay float64) error {
	causes := []string{"PANNE-MECA", "PANNE-ELEC", "MATIERE", "REGLAGE"}
	n := int(perDay)
	if rng.Float64() < perDay-float64(n) {
		n++
	}
	for i := 0; i < n; i++ {
		start := day.Add(time.Duration(shiftStartHour*60+rng.Intn((shiftEndHour-shiftStartHour)*60)) * time.Minute)
		if start.After(time.Now()) {
			continue
		}
		end := start.Add(time.Duration(5+rng.Intn(55)) * time.Minute)
		if _, err := tx.Exec(ctx, `
			INSERT INTO stops (machine_id, cause_code, started_at, ended_at)
			SELECT $1, $2, $3, $4 WHERE EXISTS (SELECT 1 FROM stop_causes WHERE code = $2)`,
			machineID, causes[rng.Intn(len(causes))], start, end); err != nil {
			return err
		}
	}
	// Une pause planifiée par équipe.
	for _, h := range []int{10, 18} {
		start := day.Add(time.Duration(h) * time.Hour)
		if start.After(time.Now()) {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stops (machine_id, cause_code, started_at, ended_at)
			SELECT $1, 'PAUSE', $2, $3 WHERE EXISTS (SELECT 1 FROM stop_causes WHERE code = 'PAUSE')`,
			machineID, start, start.Add(20*time.Minute)); err != nil {
			return err
		}
	}
	return nil
}
