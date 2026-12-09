# Plan : précision par arme, lot du décodeur v1.10.0 (2026-12-09)

Contrat d'exécution : skill `plan-execution` (+ `levelup-plan`). Statuts : `[x]` fait et vérifié, `[~]` couvert ailleurs
(référence), `[!]` non traité (justification). Aucune case vide à la clôture.

## 0. Objectif et critère de succès

Corriger dans le décodeur trois constats de la précision par arme laissés au backlog par le plan du décodeur v1.9.2
(`.ai/V8.3/PLAN_DECODEUR_V192_2026-12-08.md`, découvertes a à c), et les faire entrer dans la v1.10.0 que prépare le plan
`.ai/PLAN_REJEU_3D_HINDSIGHT_2026-12-09.md` (une seule régénération du parc pour la 8.3.0, règle 19 de `CLAUDE.md`).

Critère : chaque règle retenue a un test qui échoue avant et passe après ; gate du corpus sans PERTE ; branche fusionnée
dans `feat/reprises-hindsight` avant l'étape A.6 de ce plan. La mesure « après » sur le parc régénéré est faite par le
plan du rejeu 3D (sa décision D-11), contre la mesure v1.9.4 rangée hors du dépôt.

## 1. Décisions

- **D-1 (user, 2026-12-09, « ok option 1, préviens la session 3D »)** : ce lot entre dans la v1.10.0 ; la session du
  rejeu 3D est prévenue et fusionne la branche avant son A.6 (accord de cette session le même jour).
- **D-2** : aucun repli neuf (règle R-1 du banc) ; une règle s'appuie sur un événement écrit du film.
- **D-3** : chaque règle se mesure sur le parc avant d'être codée (étape 0) ; une règle sans gain mesuré ou qui fait
  sortir des joueurs justes n'est pas codée (`[!]` avec la mesure).
- **D-4** : le constat (b) n'est corrigé que si sa cause est celle de (a) ou une règle générale de la numérotation ;
  sinon il reste au backlog avec sa cause.
- **D-5** : le constat (c) n'est corrigé que si l'étape 0 le reproduit sur un film réel.
- **D-6** : hors périmètre, sauf D-7 et D-8 : Disrupteur de Fiesta, touches du Crémateur, cadence des tourelles (matchs d'essai),
  contenance des chargeurs lue dans le tag (autre brique), réserves des images-clés (aucun lecteur).
- **D-7 (user, 2026-12-09, « ok lance Fable sur les tourelles, et demain pour le reste »)** : un agent Fable cherche
  une règle pour les tourelles du Warthog, du Wasp, du Falcon, du Scorpion et du Wraith par deux pistes neuves : la part
  exacte lue sur le compteur écrit seule, et la cadence tirée du tag d'arme (montée en régime). Une règle prête entre
  dans ce lot (étape 1), sinon `[!]` avec la séquence de match d'essai à jouer.
- **D-8 (même message)** : le 2026-12-10, une fois la catégorie de dégât par touche arrivée dans `feat/reprises-hindsight`
  (lot A.3 du plan du rejeu 3D), un agent Fable cherche par elle les tirs du Disrupteur de Fiesta et les touches du
  Crémateur. Une règle prête avant l'étape A.6 du plan du rejeu 3D entre dans la v1.10.0 ; sinon elle attend une version suivante.
- **D-9 (user, 2026-12-09, « ok pour B », puis « ok je confirme pour le falcon et le scorpion »)** : tourelles du Warthog, du Wasp et du Wraith : part exacte lue sur le compteur
  écrit, puis cadence du tag d'arme (arrondie au tic) pour les trous et la queue, sous la garde de concordance du saut
  de numéro, cette part approximative ; Scorpion et Falcon : part exacte seule. Retour à la part exacte pour une tourelle
  si la mesure du décodeur sur son corpus fait sortir plus de joueurs justes qu'elle n'en fait entrer.
- **D-10 (user, même jour, « il faut les noter comme telles, si jamais on arrive mieux à lire les données, ces règles
  deviendront caduques »)** : chaque règle estimée du bilan de précision devient un repli nommé du registre du décodeur
  (`internal/facts/fallback`, ADR 0034 D-10) : nom, fait, mécanisme, condition, site, date de pose, critère de retrait
  (la lecture qui la rendrait caduque), compteur par film. Couvre la nouvelle règle des tourelles ET les règles
  estimées déjà publiées en v1.9.x (cadence du Ghost, du Banshee et du Chopper, trous du Rayon, touches à coefficient,
  touches du Crémateur, tirs tirés des munitions, et toute autre part `shotsApprox` / `hitsApprox` trouvée au code).
- **D-11 (pilote, 2026-12-09, rapport de l'étape 0)** : (a) en forme restreinte : les tirs d'avant le premier tir écrit ne
  se comptent que si une rafale de véhicule ou de tourelle est écrite avant lui, et vont à l'arme de cette rafale (391
  joueurs, 161 films ; sans rafale, le compteur du tableau des scores contredit le manque pour 4 joueurs sur 14). (b) deux
  règles générales de la numérotation : un message de tir sans unité n'est pas un tir (rejeté dans `replay/bilan_tirs.go`,
  pas dans `internal/grammar/fire_events.go`, que le plan du rejeu 3D modifie) ; un tour que la cadence maximale du moteur
  (60 coups par seconde) ne permet pas dans le temps écoulé n'est pas un tour (extension de la relecture dans `saut`).
  (c) pas de code. Gain simulé (a) et (b), 1.13 : classique +61 / −2 (92,7 -> 93,6 %), Fiesta +27 / −1 (73,4 -> 74,1 %).

## 2. Branches et worktrees

| Quoi | Worktree | Branche |
|---|---|---|
| Décodeur | `Downloads/Scripts/halo-infinite-film-decoder-wt-prec110` | `fix/precision-v110` depuis `main` = ed2b8b0 (v1.9.4) |
| LevelUp (plan, gardes) | `Downloads/Scripts/LevelUp-wt-prec110` | `feat/precision-v110` depuis `release/v8.3.0` |

Caches dédiés : `go-build-prec110`, `golangci-prec110`. Aucune jonction. Le décodeur n'est pas étiqueté par ce plan :
le tag v1.10.0 est posé par le plan du rejeu 3D.

## 3. Étapes

### Étape 0 : mesure et instruction (Fable, lecture seule)

- [x] **0.1** (a) Tirs d'avant le premier tir écrit : sur tout le parc, écart entre le numéro du premier tir écrit et les
  tirs déjà comptés, par arme ; effet simulé sur les joueurs à 3 points de l'API (entrées et sorties).
- [x] **0.2** (b) Saut de numérotation de 222 sur `084a804d` : cause trouvée et rattachée ou non à (a).
- [x] **0.3** (c) Porte des munitions et Rayon écrit sur un film dérivé : un film réel le reproduit-il ? Non : 1 465 films lus avec leur carte, aucun ne le reproduit ; pas de code (D-5).
- [x] **0.5** (D-7) Tourelles : règle par tourelle ou séquence de match d'essai. Rapport de l'agent Fable le 2026-12-09 : cadence lue dans le tag (min, max, accélération, décélération) arrondie au tic de 1/60 s, juste sur 12 intervalles sur 12 du Warthog en 1.13 ; numérotation du Warthog plus lente que le compteur (15 contre 18 coups par seconde) ; rafales publiées sans coup tiré (10 trous sur 65 au Warthog). Gain simulé, toutes versions : part exacte classique +25/−7, Fiesta +9/−2 ; avec trous et queue sous garde +57/−15 et +26/−12. Décision D-9. Matchs d'essai du Falcon et du Scorpion au backlog à la clôture.
- [x] **0.6** (D-8, avancé au 2026-12-09, catégorie publiée par c023896) Disrupteur de Fiesta et touches du Crémateur par la catégorie de dégât. Rapport Fable (838 films) : aucune règle ; la catégorie ne donne ni les tirs du Disrupteur de Fiesta (l'hypothèse « 2 tirs par coup direct mortel » ne tient pas : 23 % exacte sur 35 intervalles propres) ni les touches du Crémateur (six candidats, tous négatifs). Disrupteur de base : salve et arc écrits au démarrage du dégât continu, règle candidate trop imprécise (net +3 et +8). Séquences de matchs d'essai au backlog à la clôture.
- [x] **0.4** Rapport ajouté à `.ai/ETAT_LECTURE_PAR_ARME_2026-12-08.md` ; règles prêtes à coder, fichiers touchés.

### Étape 1 : code (agent, modèle selon l'étape 0)

- [ ] **1.1** Règles retenues codées, test qui échoue avant ; révisions des couches touchées ; goldens régénérés une fois.
- [ ] **1.4** (D-10) Chaque part estimée du bilan (`shotsApprox`, `hitsApprox`) a son repli nommé au registre, avec
  critère de retrait et compteur par film ; un test rougit si un site d'estimation n'a pas son repli.
- [ ] **1.2** Gates : `go test ./...`, vet et lint du décodeur ; sous `GOWORK`, `go test ./internal/archlint/...` de
  LevelUp ; `replay-corpus-gate --base=origin/release/v8.3.0` sans PERTE.
- [ ] **1.3** Revue adversariale aveugle (Sonnet), une ronde ; P0 et P1 corrigés avec test.

### Étape 2 : remise et clôture

- [ ] **2.1** Branche poussée, session du rejeu 3D prévenue ; fusion dans `feat/reprises-hindsight` constatée.
- [ ] **2.2** Journal, backlog (entrées traitées retirées), registre des reports si `[!]`, plan rangé sous `.ai/V8.3/`.

## 4. Reprise de session

Lire ce fichier, puis `git log --oneline -10` sur les deux branches, puis `ListAgents`.

## 5. Découvertes

(Correctifs hors périmètre interdits : noter ici, ne pas traiter.)
n- 2026-12-09 (0.3) : la porte des munitions refuse à tort 7 films sains : leurs lectures hors enveloppe sont de vraies
  descentes de Rayon, lues sur un emplacement dont l'arme écrite n'est pas encore le Rayon ; effet sur la justesse non
  visible sur 3 films comparables, non mesuré sur les 4 autres. Au backlog à la clôture.
- 2026-12-09 (0.1) : 268 joueurs ont des tirs avant leur premier tir écrit sans aucune rafale écrite avant ; laissés
  hors de la règle (a), faute d'événement écrit. Au backlog à la clôture.
