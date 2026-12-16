"""Simulateur de l'usine de démonstration d'Atelier Zéro.

Chaque machine décrite dans config/usine/machines.yaml devient un processus SimPy qui tourne,
tombe en panne de temps en temps et redémarre. Les arrêts sont déclarés à l'API comme le ferait
un opérateur sur sa tablette.

Le temps simulé avance plus vite que le temps réel : ACCELERATION = 60 signifie qu'une minute réelle
représente une heure d'atelier.

Lancement :  python simulateur.py   (ou via Docker : docker compose --profile simulation up)
"""

from __future__ import annotations

import logging
import os
import random
from dataclasses import dataclass
from pathlib import Path

import httpx
import simpy
import simpy.rt
import yaml

API_URL = os.environ.get("API_URL", "http://localhost:8000")
FACTORY_DIR = Path(os.environ.get("FACTORY_DIR", "../config/usine"))
ACCELERATION = float(os.environ.get("ACCELERATION", "60"))

# Une journée de production simulée dure 16 heures (2 équipes).
MINUTES_PAR_JOUR = 16 * 60

log = logging.getLogger("simulateur")


@dataclass
class Machine:
    id: int
    code: str
    nom: str
    pannes_par_jour: float


def charger_machines(client: httpx.Client) -> list[Machine]:
    """Associe les machines du YAML à leur identifiant dans l'API (recherche par code)."""
    config = yaml.safe_load((FACTORY_DIR / "machines.yaml").read_text(encoding="utf-8"))
    par_code = {m["code"]: m for m in client.get(f"{API_URL}/api/machines").raise_for_status().json()}
    machines = []
    for m in config["machines"]:
        if m["code"] in par_code:
            machines.append(Machine(par_code[m["code"]]["id"], m["code"], m["nom"], m["pannes_par_jour"]))
        else:
            log.warning("%s est dans machines.yaml mais pas encore dans la base", m["code"])
    return machines


def cycle_machine(env: simpy.Environment, client: httpx.Client, machine: Machine, rng: random.Random):
    """Fait tourner une machine : marche, panne, réparation, marche…"""
    if machine.pannes_par_jour <= 0:
        return
    temps_moyen_entre_pannes = MINUTES_PAR_JOUR / machine.pannes_par_jour

    while True:
        yield env.timeout(rng.expovariate(1 / temps_moyen_entre_pannes))

        reponse = client.post(
            f"{API_URL}/api/stops", json={"machineId": machine.id, "causeCode": "PANNE-MECA"}
        )
        if reponse.status_code != 201:
            log.info("%s : arrêt non déclaré (%s)", machine.code, reponse.text.strip())
            continue
        arret_id = reponse.json()["id"]
        log.info("%s : panne déclarée à t=%.0f min", machine.code, env.now)

        # Durée de réparation : entre 5 et 60 minutes simulées.
        yield env.timeout(rng.uniform(5, 60))
        client.post(f"{API_URL}/api/stops/{arret_id}/end")
        log.info("%s : redémarrage à t=%.0f min", machine.code, env.now)

        # TODO: À implémenter par le développeur (ATZ-029) — rendre la simulation réaliste à partir des
        # paramètres de machines.yaml et des scénarios rédigés par l'ingénieur procédés :
        #   - choisir la cause d'arrêt selon les pannes types de la machine (pas toujours PANNE-MECA),
        #   - envoyer chaque heure les pièces bonnes et rebutées (route à créer : ATZ-035),
        #   - suivre les gammes de produits.yaml (une pièce passe de machine en machine),
        #   - rejouer des scénarios : goulot, micro-arrêts, dérive qualité.


def main() -> None:
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(name)s %(message)s")
    rng = random.Random(int(os.environ.get("SEED", "7")))

    with httpx.Client(timeout=10) as client:
        machines = charger_machines(client)
        log.info("%d machines simulées, accélération x%g", len(machines), ACCELERATION)

        # 1 unité de temps SimPy = 1 minute d'atelier.
        env = simpy.rt.RealtimeEnvironment(factor=60 / ACCELERATION, strict=False)
        for machine in machines:
            env.process(cycle_machine(env, client, machine, rng))
        env.run()


if __name__ == "__main__":
    main()
