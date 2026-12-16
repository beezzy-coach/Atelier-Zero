# 🏭 Atelier Zéro

> **Le pilotage d'atelier à la portée des petites entreprises industrielles.** Beaucoup de TPE et de PME (mécanique, menuiserie, agroalimentaire, plasturgie…) suivent encore leur production sur Excel ou sur papier : un MES ou une GMAO du marché coûte trop cher. Atelier Zéro réunit dans une application libre, utilisable sur tablette au pied de la machine, le **suivi de production et du TRS**, la **maintenance**, la **qualité** et la **sécurité**.

**Atelier Zéro est un projet open source** développé ticket après ticket, avec une revue de code systématique. Il réunit des **profils métier** (ingénieurs procédés et méthodes, automaticiens, maintenance, qualité et HSE) et des **développeurs** : les premiers décrivent l'atelier et ses règles, les seconds les transforment en logiciel.

Le squelette fonctionne déjà de bout en bout (fichiers de l'usine → API Go → base PostgreSQL → interface SvelteKit). Les fonctionnalités manquantes sont marquées dans le code par :

```go
// TODO: À implémenter par le développeur (ATZ-0XX)
```

… et chaque `ATZ-0XX` correspond à une User Story détaillée dans le [backlog du wiki](https://github.com/beezzy-coach/Atelier-Zero/wiki/Backlog) et à une **issue GitHub** suivie sur le **kanban du projet**.

> 🧑‍🏭 **Pas développeur ? Vous avez toute votre place ici.** L'usine de démonstration est décrite dans de simples fichiers texte, [`config/usine/`](config/usine), modifiables directement depuis GitHub (bouton ✏️), sans rien installer. Les tickets métier se font dans ces fichiers, dans le [wiki](https://github.com/beezzy-coach/Atelier-Zero/wiki) et dans les issues. Voir la page [Contribuer sans coder](https://github.com/beezzy-coach/Atelier-Zero/wiki/Contribuer-sans-coder).

---

## 🧱 Stack

| Couche | Techno |
|---|---|
| Configuration de l'usine | Fichiers YAML (`config/usine/`) : machines, produits et gammes, causes d'arrêt, vérifications réglementaires |
| Backend | Go 1.25, bibliothèque standard `net/http`, pgx |
| Base de données | PostgreSQL 16 |
| Frontend | SvelteKit 3 (Svelte 5), TypeScript, application monopage pensée pour la tablette |
| Simulateur d'usine | Python 3.12, SimPy |
| Connecteurs machines (à venir) | MQTT, OPC UA |
| Tests | `go test`, `svelte-check`, `ruff`, CI GitHub Actions |
| Infra locale | Docker Compose |

## 🚀 Démarrage rapide

**Prérequis :** [Docker Desktop](https://www.docker.com/products/docker-desktop/) et Git. C'est tout.

```bash
git clone https://github.com/beezzy-coach/Atelier-Zero.git
cd Atelier-Zero
cp .env.example .env
docker compose up --build
```

Puis ouvrir :

| Service | URL |
|---|---|
| 🖥️ Application | http://localhost:5173 |
| 🔌 API — santé | http://localhost:8000/health |
| 🏭 API — machines | http://localhost:8000/api/machines |
| 📈 API — TRS du jour | http://localhost:8000/api/oee |
| 🗄️ Adminer (UI SQL) | http://localhost:8080 — système *PostgreSQL*, serveur `db`, utilisateur/mot de passe/base `atelier` |

Au premier démarrage, l'API lit les fichiers de `config/usine/`, crée l'usine de démonstration (5 machines) et génère **7 jours d'historique** fictif : production heure par heure, rebuts, arrêts, pauses.

> 🔁 Vous avez modifié un fichier de `config/usine/` ? Repartez d'une base vide pour le voir pris en compte : `docker compose down -v && docker compose up --build`.

### Faire tourner l'usine en direct

```bash
docker compose --profile simulation up
```

Le simulateur fait tomber les machines en panne et les redémarre, comme le ferait un opérateur sur sa tablette. Par défaut, une minute réelle représente une heure d'atelier (`ACCELERATION` dans `.env`).

### Sans Docker (optionnel)

```bash
# Terminal 1 — base de données seule
docker compose up db

# Terminal 2 — API (Go 1.25 : https://go.dev/dl)
cd api && go run ./cmd/api

# Terminal 3 — frontend (Node 22)
cd frontend && npm install && npm run dev

# Terminal 4 — simulateur (facultatif, Python 3.12)
cd simulator && pip install -r requirements.txt && python simulateur.py
```

> 💡 Si l'API n'est pas joignable, le frontend affiche des **données factices** (avec un bandeau d'avertissement) : vous pouvez travailler sur l'interface seule.

### Commandes utiles

```bash
cd api && gofmt -l . && go vet ./... && go test ./...     # format, analyse, tests de l'API
cd frontend && npm run check && npm run build             # typage et build du front
cd simulator && ruff check .                              # lint du simulateur
docker compose down -v                                    # tout arrêter ET effacer la base
```

## 📂 Arborescence

```
config/usine/   Description de l'usine de démo (YAML, modifiable sans coder)
api/            API Go : cmd/api (démarrage), internal/ (config, db, seed, oee, httpapi), migrations/
frontend/       Interface SvelteKit : src/routes (écrans), src/lib (client API, types, données factices)
simulator/      Simulateur SimPy de l'usine
```

## 📚 Documentation

Toute la documentation du projet vit dans le **[wiki](https://github.com/beezzy-coach/Atelier-Zero/wiki)**. Chaque membre de l'équipe peut la compléter et la corriger directement, sans passer par une Pull Request (règles dans [CONTRIBUTING.md](CONTRIBUTING.md#documentation-wiki)).

| Page du wiki | Contenu |
|---|---|
| [Cahier des charges](https://github.com/beezzy-coach/Atelier-Zero/wiki/Cahier-des-charges) | À qui sert l'outil, personas, modules, règles métier |
| [Usine de démo](https://github.com/beezzy-coach/Atelier-Zero/wiki/Usine-de-demo) | Secteur, produits, flux, fiches machines |
| [Production et TRS](https://github.com/beezzy-coach/Atelier-Zero/wiki/Production-et-TRS) | Définition du TRS, causes d'arrêt |
| [Automatisme](https://github.com/beezzy-coach/Atelier-Zero/wiki/Automatisme) | Table d'échange, états machines, modèle OPC UA / MQTT |
| [Maintenance](https://github.com/beezzy-coach/Atelier-Zero/wiki/Maintenance) | AMDEC, plans préventifs |
| [Qualité](https://github.com/beezzy-coach/Atelier-Zero/wiki/Qualite) | Typologie des défauts, méthode 8D |
| [Sécurité](https://github.com/beezzy-coach/Atelier-Zero/wiki/Securite) | Vérifications réglementaires, registre des incidents |
| [Architecture technique](https://github.com/beezzy-coach/Atelier-Zero/wiki/Architecture) | Modèle de données, API, configuration |
| [Backlog](https://github.com/beezzy-coach/Atelier-Zero/wiki/Backlog) | User Stories par module |
| [Glossaire](https://github.com/beezzy-coach/Atelier-Zero/wiki/Glossaire) | TRS, GMAO, AMDEC, 8D, MTBF, MTTR… |
| [Contribuer sans coder](https://github.com/beezzy-coach/Atelier-Zero/wiki/Contribuer-sans-coder) | Modifier un fichier YAML depuis GitHub, rédiger une issue, faire une recette |

## ✅ Avancement

L'état des fonctionnalités (fait / à faire) est tenu à jour sur la [page d'accueil du wiki](https://github.com/beezzy-coach/Atelier-Zero/wiki), et le détail ticket par ticket dans les [issues](https://github.com/beezzy-coach/Atelier-Zero/issues).

## 💬 Communication

L'équipe échange dans **[Discussions](https://github.com/beezzy-coach/Atelier-Zero/discussions)** (annonces, questions techniques, entraide, idées, points hebdo, sondages). Commencez par le message de bienvenue épinglé et présentez-vous ! Les règles d'usage sont dans [CONTRIBUTING.md](CONTRIBUTING.md).

## 🤝 Contribuer

Lisez [CONTRIBUTING.md](CONTRIBUTING.md), choisissez un ticket 🟢 dans la colonne **À faire** du kanban et lancez-vous !

## 📄 Licence

Code sous licence MIT.
