// Package config lit la configuration de l'API (variables d'environnement)
// et les fichiers qui décrivent l'usine (config/usine/*.yaml).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Settings regroupe la configuration de l'API.
type Settings struct {
	DatabaseURL string
	Port        string
	FactoryDir  string // dossier des fichiers YAML de l'usine
	SeedDays    int    // jours d'historique générés au premier démarrage
}

// Load lit les variables d'environnement, avec des valeurs par défaut pour le développement local.
func Load() Settings {
	return Settings{
		DatabaseURL: env("DATABASE_URL", "postgres://atelier:atelier@localhost:5432/atelier?sslmode=disable"),
		Port:        env("PORT", "8000"),
		FactoryDir:  env("FACTORY_DIR", "../config/usine"),
		SeedDays:    envInt("SEED_DAYS", 7),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return fallback
}

// Machine décrit une machine telle qu'écrite dans machines.yaml.
type Machine struct {
	Code             string  `yaml:"code"`
	Name             string  `yaml:"nom"`
	Station          string  `yaml:"poste"`
	Kind             string  `yaml:"type"`
	RatePerHour      int     `yaml:"cadence_h"`
	ScrapPct         float64 `yaml:"rebut_pct"`
	BreakdownsPerDay float64 `yaml:"pannes_par_jour"`
}

// StopCause décrit une cause d'arrêt telle qu'écrite dans causes_arret.yaml.
type StopCause struct {
	Code     string `yaml:"code"`
	Label    string `yaml:"libelle"`
	Category string `yaml:"categorie"`
}

// SafetyCheck décrit une vérification réglementaire telle qu'écrite dans verifications.yaml.
type SafetyCheck struct {
	Code         string `yaml:"code"`
	Label        string `yaml:"libelle"`
	PeriodMonths int    `yaml:"periodicite_mois"`
}

// Factory regroupe tout ce que les fichiers YAML décrivent.
type Factory struct {
	Machines     []Machine
	StopCauses   []StopCause
	SafetyChecks []SafetyCheck
	// TODO: À implémenter par le développeur (ATZ-020) — lire aussi produits.yaml (produits et gammes).
}

// LoadFactory lit et vérifie les fichiers YAML de l'usine.
func LoadFactory(dir string) (Factory, error) {
	var f Factory

	var machines struct {
		Machines []Machine `yaml:"machines"`
	}
	if err := readYAML(dir, "machines.yaml", &machines); err != nil {
		return f, err
	}
	var causes struct {
		Causes []StopCause `yaml:"causes"`
	}
	if err := readYAML(dir, "causes_arret.yaml", &causes); err != nil {
		return f, err
	}
	var checks struct {
		Checks []SafetyCheck `yaml:"verifications"`
	}
	if err := readYAML(dir, "verifications.yaml", &checks); err != nil {
		return f, err
	}

	f.Machines, f.StopCauses, f.SafetyChecks = machines.Machines, causes.Causes, checks.Checks
	return f, f.validate()
}

func readYAML(dir, name string, out any) error {
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return fmt.Errorf("lecture de %s : %w", name, err)
	}
	if err := yaml.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%s n'est pas un YAML valide : %w", name, err)
	}
	return nil
}

// validate renvoie une erreur lisible par un non-développeur quand un fichier est mal rempli.
func (f Factory) validate() error {
	seen := map[string]bool{}
	for _, m := range f.Machines {
		if m.Code == "" || m.Name == "" {
			return fmt.Errorf("machines.yaml : chaque machine doit avoir un code et un nom")
		}
		if seen[m.Code] {
			return fmt.Errorf("machines.yaml : le code %s est utilisé deux fois", m.Code)
		}
		seen[m.Code] = true
		if m.RatePerHour <= 0 {
			return fmt.Errorf("machines.yaml : %s doit avoir une cadence_h positive", m.Code)
		}
	}
	categories := map[string]bool{"planifie": true, "panne": true, "organisation": true, "reglage": true}
	for _, c := range f.StopCauses {
		if !categories[c.Category] {
			return fmt.Errorf("causes_arret.yaml : catégorie inconnue %q pour %s", c.Category, c.Code)
		}
	}
	// TODO: À implémenter par le développeur (ATZ-020) — vérifier que chaque machine citée dans une gamme existe.
	return nil
}
