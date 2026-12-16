# Contribuer à Atelier Zéro

Bienvenue ! **Aucune question n'est bête**, et une PR imparfaite vaut mieux qu'une PR jamais ouverte.

## 1. Le kanban

Tout le suivi se fait dans l'onglet **Projects → Atelier Zéro — Kanban** du dépôt :

| Colonne | Signification |
|---|---|
| **Backlog** | Ticket rédigé, mais bloqué par une dépendance (voir « Dépend de » dans l'issue) |
| **À faire** | Prêt à être pris |
| **En cours** | Assigné, branche créée, quelqu'un travaille dessus |
| **En revue** | Pull Request ouverte, en attente de relecture |
| **Terminé** | PR fusionnée dans `main` |

Le ticket avance tout seul vers **Terminé** quand la PR qui contient `Closes #<n°>` est fusionnée. Pensez à le déplacer vous-même vers **En cours** et **En revue**.

## 2. Choisir un ticket

1. Dans la colonne **À faire**, prenez un ticket de votre niveau, indiqué par la pastille au début du titre : 🟢 débutant, puis 🟡 intermédiaire, puis 🔴 avancé.
2. Commentez l'issue (« Je prends ! ») pour qu'on vous l'assigne, et déplacez la carte dans **En cours**.
3. Un ticket **En cours** sans activité depuis 5 jours ouvrés peut être réattribué (on prévient d'abord en commentaire).
4. Cherchez le code concerné : `grep -rn "ATZ-0XX" .` vous montre où intervenir.
5. Ticket métier (étiquettes `process`, `automatisme`, `maintenance`, `qhse`) ? Pas besoin de Git ni de ligne de commande : suivez la page [Contribuer sans coder (wiki)](https://github.com/beezzy-coach/Atelier-Zero/wiki/Contribuer-sans-coder).

## 3. Workflow Git

```bash
git checkout main && git pull
git checkout -b feat/ATZ-023-trs-complet
# ... codez, testez ...
git add -p                       # relisez ce que vous ajoutez
git commit -m "feat(api): calcule performance, qualité et TRS (ATZ-023)"
git push -u origin feat/ATZ-023-trs-complet
```

Puis ouvrez une **Pull Request** vers `main` avec `Closes #<numéro de l'issue>` dans la description. Vous pouvez l'ouvrir en **brouillon** (*draft*) tôt pour demander de l'aide.

### Nommage des branches

`<type>/ATZ-<id>-<description-courte>` — ex. `fix/ATZ-022-double-arret`.

### Messages de commit ([Conventional Commits](https://www.conventionalcommits.org/fr/))

| Type | Usage |
|---|---|
| `feat` | nouvelle fonctionnalité |
| `fix` | correction de bug |
| `docs` | README ou CONTRIBUTING uniquement (le reste de la doc est dans le wiki) |
| `test` | ajout / modification de tests |
| `refactor` | réécriture sans changement de comportement |
| `chore` | outillage, dépendances, config |

## 4. Avant d'ouvrir la PR — checklist

- [ ] `cd api && gofmt -l . && go vet ./... && go test ./...` passe
- [ ] `cd frontend && npm run check && npm run build` passe
- [ ] `cd simulator && ruff check .` passe (si le simulateur est modifié)
- [ ] J'ai retiré le commentaire `TODO ... (ATZ-0XX)` correspondant au ticket
- [ ] J'ai retiré le `t.Skip` du test du ticket s'il en existe un
- [ ] J'ai ajouté au moins un test quand c'est pertinent (les calculs vont dans des packages testables sans base, comme `internal/oee`)
- [ ] Les règles métier viennent du wiki (définition du TRS, causes d'arrêt, typologie des défauts) : je ne les invente pas, je pose la question dans Discussions
- [ ] Pas de `fmt.Println` / `console.log` oublié, pas de secret commité (`.env`)
- [ ] J'ai mis à jour la page du [wiki](https://github.com/beezzy-coach/Atelier-Zero/wiki) concernée si mon ticket change une règle, une route ou un écran

### Tickets métier (sans code)

Les tickets `process`, `automatisme`, `maintenance` et `qhse` produisent des fichiers de `config/usine/`, des pages du wiki ou des spécifications dans l'issue elle-même.

- **Fichier `config/usine/*.yaml`** : modifiez-le depuis GitHub (bouton ✏️), puis choisissez *Create a new branch and start a pull request*. La CI vérifie que le fichier reste valide.
- **Page du wiki** : modifiez-la directement (voir plus bas).
- **Spécification** : rédigez-la en commentaire de l'issue ou dans le wiki, avec des exemples chiffrés : ils serviront de tests aux développeurs.
- **Recette** : quand un développeur livre une fonctionnalité qui découle de votre travail, testez-la et dites dans la PR si elle est conforme.

## 5. Revue de code

- Chaque PR doit être relue par **au moins une personne** avant d'être fusionnée.
- Les commentaires portent sur le code, jamais sur la personne. Préférez les questions (« Que se passe-t-il si la liste est vide ? ») aux injonctions.
- Relire le code des autres est aussi formateur qu'écrire le sien : n'hésitez pas à relire même si vous débutez.

## Documentation (wiki)

La documentation du projet (cahier des charges, architecture, maquettes, backlog, guides…) vit dans le **[wiki](https://github.com/beezzy-coach/Atelier-Zero/wiki)**, pas dans des fichiers `.md` du dépôt. Elle se met à jour **indépendamment du code** : pas besoin de branche ni de Pull Request.

- **Modifiez directement** : bouton **Edit** en haut de la page, ou **New Page** pour en créer une.
- **Message de modification obligatoire** (champ *Edit message* en bas de l'éditeur) : dites ce qui change et citez le ticket s'il y en a un. Ex. : `Architecture : ajoute la route GET /api/... (ATZ-0XX)`.
- **Une page = un sujet.** Avant de créer une page, vérifiez qu'elle n'existe pas déjà ; ajoutez toute nouvelle page dans le menu latéral (page `_Sidebar`).
- **Ne supprimez pas** une page ou une section entière sans l'avoir proposé dans **Discussions**.
- **Erreur ?** Chaque page garde son historique (lien *… revisions* sous le titre) : on peut comparer les versions et revenir en arrière.
- Seuls `README.md` et `CONTRIBUTING.md` restent dans le dépôt ; ils se modifient par Pull Request comme le code.

## Communication

L'équipe échange dans l'onglet **[Discussions](https://github.com/beezzy-coach/Atelier-Zero/discussions)** du dépôt, en complément de vos autres outils. Commencez par lire le message de bienvenue épinglé et présentez-vous en y répondant.

| Catégorie | Pour quoi faire |
|---|---|
| 📣 Announcements | Informations importantes de l'équipe (mainteneurs uniquement) |
| 🙏 Q&A | Bloqué sur un ticket ? Posez la question ; la meilleure réponse est marquée comme solution |
| 💬 General | Entraide, points hebdo (ce qui est fait, ce qui bloque, ce qui arrive) |
| 💡 Ideas | Proposer une fonctionnalité avant d'en faire un ticket |
| 🗳️ Polls | Votes : choix techniques, priorités, créneaux |
| 🙌 Show and tell | Montrer une maquette, un schéma, une fonctionnalité terminée |

Règles : un sujet = une discussion ; citez le ticket concerné (`ATZ-0XX`) ; un bug ou une tâche va dans les **Issues**, pas dans Discussions ; jamais de secret (`.env`, mots de passe, clés) dans un message.

## 6. Conventions de code

- **Go** : formaté par `gofmt`, zéro remarque de `go vet`. Les routes HTTP restent courtes : tout calcul (TRS, échéances, Pareto) va dans un package de `internal/` qui ne connaît ni la base ni le web, et qui se teste seul.
- **TypeScript strict** côté front (Svelte 5, `<script lang="ts">`, runes `$state`, `$effect`). Évitez `any` ; si vous ne pouvez pas faire autrement, expliquez pourquoi en commentaire.
- **Python** : vérifié par `ruff`.
- Noms de variables et de fonctions **en anglais** (sauf le simulateur, écrit en français pour être lu par les profils métier), commentaires, docs et interface **en français**.
- Tout ce qui décrit l'usine (machines, causes, gammes, périodicités) vit dans `config/usine/`, jamais en dur dans le code.

## Étiquettes

Les étiquettes indiquent uniquement les **compétences** mobilisées par un ticket (un ticket peut en avoir plusieurs) :

Métier : `process` · `automatisme` · `maintenance` · `qhse`

Technique : `frontend` · `backend` · `base de données` · `api & intégration` · `data` · `devops` · `tests & qualité` · `ux/ui` · `architecture` · `analyse fonctionnelle` · `documentation`

Le **niveau** est donné par la pastille au début du titre : 🟢 débutant · 🟡 intermédiaire · 🔴 avancé.
