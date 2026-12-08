# Plan : décodeur v1.9.2, trois défauts de la précision par arme (2026-12-08)

Contrat d'exécution : skill `plan-execution` (+ `levelup-plan`). Statuts : `[x]` fait et vérifié, `[~]` couvert ailleurs
(référence), `[!]` non traité (justification). Aucune case vide à la clôture.

## 0. Objectif et critère de succès

Corriger dans le décodeur les trois défauts trouvés par la revue finale du plan précision
(`.ai/V8.3/PLAN_PRECISION_FIESTA_2026-12-06.md`, 8.1), publier la v1.9.2, la monter dans LevelUp, régénérer le parc une fois
et ranger la nouvelle précision par arme.

Critère : chaque défaut a un test qui échoue sur v1.9.1 et passe sur v1.9.2 ; gate du corpus sans PERTE ; mesure
`diag-precision-film` du parc régénéré au moins égale à celle du 2026-12-07 (modes classiques 90,6 %, Slayer 92,2 %,
Fiesta 70,7 %), tout écart attribué.

## 1. Décisions

- **D-1 (user, 2026-12-08)** : « ok pour les corriger avec une nouvelle version du décodeur ». La réponse portait sur la
  proposition « nouvelle version et seconde régénération » : elle vaut go pour la régénération du parc (étape 4).
- **D-2** : aucun repli neuf (règle R-1 du banc). Le défaut du Marteau se corrige en resserrant la règle de rattachement
  existante, pas en ajoutant une heuristique.
- **D-3** : défaut des doublons : le rapport compare deux grandeurs de même population. Le changement de verdict se mesure
  sur les films de `replay-equiv` et du gate du corpus avant d'être accepté (combien de joueurs changent de « suffisant »,
  dans quel sens), puis sur le parc par la mesure de 4.2. Pas de cuisson du parc pour cette mesure (mémoire vive).

## 2. Branches et pistes

- Décodeur : `fix/v1.9.2` depuis `origin/main` (v1.9.1), worktree `halo-infinite-film-decoder-wt-v192`.
- LevelUp : `feat/decodeur-v192` depuis `release/v8.3.0`, worktree `LevelUp-wt-v192`.
- Chemin critique : étape 1 -> 2 -> 3 -> 4. Une seule piste (les trois correctifs touchent les mêmes fichiers).
- Modèles : Sonnet pour l'étape 1 (un agent), Sonnet pour la revue (étape 2), pilote pour le reste.

## 3. Étapes

### Étape 1 — correctifs du décodeur (S, un agent, worktree du décodeur)

- [ ] **1.1** Marteau : `replay/bilan_creations.go` (`leMarteau`) ; un secondaire sans créateur ne se rattache pas à la
  tête d'un joueur quand une tête d'un autre lanceur (bot compris) est en vol. Test qui échoue sur v1.9.1.
- [ ] **1.2** Doublons : `replay/bilan_tirs.go` (rapport des doublons) ; numérateur et dénominateur sur la même population.
  Commentaire de `replay/document_hits.go` remis au compte réel. Test qui échoue sur v1.9.1. Mesure D-3 jointe.
- [ ] **1.3** Plasma : un joueur dont les projectiles de Pistolet à plasma n'ont aucun tir écrit a sa ligne d'arme
  (`ajouterLesArmesSansTir` / `completerLePlasma`). Test qui échoue sur v1.9.1.
- [ ] **1.4** Références : `replay-equiv` (20 films) attribué écart par écart puis refigé ; goldens joués avec les données de
  l'hôte (`DECODEUR_FILM_RACINE_DONNEES`) refigés si la sortie change ; version et notes de version du dépôt.
- Gate : `go test ./...` du décodeur (avec les données de l'hôte) ; `replay-equiv` 20 identiques après refigeage ;
  `replay-corpus-gate` depuis LevelUp sous `GOWORK`, sans PERTE ; trois gardes `archlint` de LevelUp sous `GOWORK`
  (`TestUneSeuleConversionBooleenneParPaquet`, `TestLaBriqueNeConnaitPasSonHote`, `TestFilmdecPackageVarsNeCroitPas`).

### Étape 2 — revue (S, un relecteur aveugle, lentille formules et déterminisme)

- [ ] **2.1** Revue adversariale du diff du décodeur, une ronde ; P0/P1 corrigés avec test.

### Étape 3 — publication et montée (pilote)

- [ ] **3.1** PR du décodeur, CI verte, squash, tag `v1.9.2`, release GitHub qui dit chaque changement de sortie.
- [ ] **3.2** LevelUp exige `v1.9.2` (`go get`, `make tidy`) ; `go vet`, `go test ./...`, contrat du document web si le
  schéma change ; CI de la branche ; avance rapide de la release.

### Étape 4 — régénération et rattrapage (pilote, go D-1)

- [ ] **4.1** Base partagée sauvegardée ; serveur arrêté ; régénération du parc par le binaire de la release ; passes
  dérivées dans l'ordre du 2026-12-07 (usage, socles, `backfill-killsource --force`, véhicules, drapeaux, cartes tactiques,
  coup d'envoi) ; `backfill-weapon-accuracy`.
- [ ] **4.2** Mesure `diag-precision-film` sur une copie de la base, comparée à celle du 2026-12-07.
- [ ] **4.3** Anciens rejeux retirés (`levelup replay prune --apply`, demandé par le user le 2026-12-08).

### Étape 5 — clôture

- [ ] **5.1** Journal, backlog (les trois entrées du décodeur v1.9.1 retirées), registre des reports si `[!]`, plan rangé
  sous `.ai/V8.3/`.

## 4. Reprise de session

Lire ce fichier, puis `git log --oneline -10` sur les deux branches, puis `ListAgents`.

## 5. Découvertes

(Correctifs hors périmètre interdits : noter ici, ne pas traiter.)
