# Consignes communes des sous-pistes du décodeur v1.7.0 (plan du backlog du 29 novembre)

Lues par chaque agent d'une sous-piste du décodeur avant d'agir. Le plan `.ai/PLAN_BACKLOG_2026-11-29.md` (décisions
D-12, D-13, D-18, D-19, D-20, sections 5 et 6) et l'annexe `.ai/annexes_backlog_1129/etape0_decodeur.md` font foi sur ce
fichier. Les règles R-1 à R-17 du plan du décodeur v1.6.0 (`.ai/V8.3/PLAN_DECODEUR_V160_2026-11-23.md`, lignes 300 à 400)
s'appliquent, avec les chemins et les précisions ci-dessous.

## Dossiers

| Quoi | Où |
|---|---|
| Hôte (dépôt LevelUp principal, LECTURE SEULE) | `<Scripts>/LevelUp` |
| Clone du décodeur (pilote seul) | `<Scripts>/dec-v170`, `main` = `v1.6.1`, intégration `feat/v1.7.0` |
| Worktree de la sous-piste | `<Scripts>/dec-v170-<piste>`, branche `feat/v1.7.0-<piste>` |
| Worktree LevelUp de la sous-piste (décodage, détaché sur la release) | `<Scripts>/LevelUp-wt-bl29-dec-<piste>`, avec son `levelup-briques.work` engendré par le pilote |
| Sorties hors dépôt (fragments, registre, mesures) | `<Scripts>/dec-v170-recup/<piste>/` |
| Cache de compilation | `GOCACHE=%LOCALAPPDATA%\go-build-bl29-<piste>` |

`<Scripts>` = le dossier parent du dépôt LevelUp sur le poste (le chemin exact est donné dans la consigne de l'agent). Jamais de jonction ni de lien symbolique. Rien n'est écrit dans
l'hôte (ni code, ni `data/`, ni `.ai/`).

## Décoder un film (D-20 : un film à la fois sur toute la machine)

- **Avant** : les rejeux déjà publiés du parc (schéma 127, décodeur v1.6.1) se LISENT sans décoder :
  `<Scripts>/LevelUp/data/cache/replays/halo_infinite/<matchId>.json.gz`. C'est le témoin « avant ».
- **Après** : un seul outil, `cmd/replay-build` de LevelUp, lancé depuis `apps/go-api` du worktree LevelUp de la
  sous-piste, TOUJOURS par le lanceur exclusif :

  ```bash
  cd <Scripts>/LevelUp-wt-bl29-dec-<piste>/apps/go-api
  MSYS_NO_PATHCONV=1 CGO_ENABLED=0 GOWORK="<Scripts>/LevelUp-wt-bl29-dec-<piste>/levelup-briques.work" \
    LEVELUP_REPO_ROOT="<Scripts>/LevelUp-wt-bl29-dec-<piste>" GOCACHE="$LOCALAPPDATA/go-build-bl29-<piste>" \
    powershell -NoProfile -File "<Scripts>/dec-v170-recup/decode-solo.ps1" \
      go run ./cmd/replay-build --map <carte> <matchId> "<Scripts>/LevelUp/data/cache/film_chunks/<short8>"
  ```

  L'artefact sort sous `data/cache/replays/` du worktree LevelUp de la sous-piste, jamais dans l'hôte. Le film est lu
  en place dans l'archive de l'hôte, sans y écrire.
- Jamais deux décodages en même temps, jamais en arrière-plan, jamais une boucle de shell lancée en arrière-plan. Une
  boucle SÉQUENTIELLE en avant-plan dont chaque tour passe par le lanceur est permise. Un autre outil qui décode (bancs
  et instruments `research` de la brique, `replay-equiv`, `replay-corpus-gate`) : interdit sans accord du pilote.
- Signal d'alerte (`fork: Resource temporarily unavailable`, machine qui étouffe) : tuer ses processus, prévenir.
- La vérité de l'API (temps de porteur, scores) se lit sur une COPIE de la base partagée de l'hôte
  (`data/titles/halo_infinite/warehouse/shared_matches_v2.duckdb`, et son `.wal`), copiée dans
  `<Scripts>/dec-v170-recup/<piste>/`, interrogée par la CLI `duckdb` en lecture seule, supprimée à la fin.

## Règles de code

- R-1 mesure avant / après, vérité indépendante, compte des cas qui changent ; une correction qui améliore un compte et
  en dégrade un autre s'arrête. R-2 la grammaire prime : aucune heuristique, aucun repli neuf non nommé, aucune table
  par film ou par carte. R-3 une recherche se découpe : d'abord une MESURE sans code de production ; une correction
  seulement sur cause prouvée ; sinon un abandon écrit et motivé (`[!]`), avec ce qui a été écarté.
- D-18 : un champ ou une constante publiés ne se retirent ni ne se renomment à sec (le nouveau nom s'ajoute, l'ancien
  reste déprécié) ; AJOUTS seulement dans le document ; ni révisions de couche, ni chronique, ni références figées
  touchées : la liste des tests de révision qui rougissent se rend au pilote, qui refige une fois en F6.
- R-15 : `FORMAT.md`, `GLOSSARY.md`, `NOTICE.md`, `README.md` et le schéma du document ne sont écrits par aucun agent ;
  un fragment par fichier dans `<Scripts>/dec-v170-recup/<piste>/fragments/`.
- R-6 : chaque changement de sortie s'écrit dans `<Scripts>/dec-v170-recup/<piste>/changements_de_sortie.md` (ce qui
  change, sur quels films, avant / après) ; il deviendra le corps des notes de version.
- Plafond de 500 lignes par fichier, 80 par fonction. Commentaires : le contrat, pas l'histoire.

## Dépôt public (R-5)

- Aucun identifiant de joueur réel ni pseudo dans une fixture, un golden, un test, un relevé, un fragment ou un message
  de commit. Avant CHAQUE commit : `git diff --cached | grep -E '25(33|35)[0-9]{12}'` vide, binaires décompressés
  compris ; tout nouveau type de fixture entre dans le garde-rail d'identités (`testdata/IDENTITES.tsv`).
- Commits locaux sur `feat/v1.7.0-<piste>` seulement, fichiers ajoutés par chemin. JAMAIS de push, `--no-verify`,
  `git stash` ni `git add -A`. Le pilote relit et pousse.

## Gates de la sous-piste

- G-clone : `cd <worktree> && GOWORK=off DECODEUR_FILM_RACINE_DONNEES="<Scripts>/LevelUp" go test -count=1 <paquets>
  [-run <motif>] -p 1` ; zéro `FAIL` ; un `-run` sans correspondance répond `ok` et ne compte pas.
- G-rev (rouge attendu sur une couche touchée, liste rendue au pilote) : voir le plan v1.6.0, ligne 397.
- `go vet ./...` et `gofmt -l .` vides sur le worktree.

## Compte rendu final

Par item : statut (`[x]`, `[~]`, `[!]`), preuve (films tronqués à 8 caractères, comptes avant / après), commits, tests
lancés et résultat, tests de révision rouges, fragments et changements de sortie écrits. Puis ce qui contredit le plan.
