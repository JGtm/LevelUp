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
- **D-13 (pilote, 2026-12-09)** : la règle 2 s'étend : un message de tir dont l'arme n'est pas au catalogue des armes du jeu
  (`weaponcanon.Lookup`, moitié haute de l'identifiant) n'est pas un tir. C'est une lecture, pas un repli. Cas 9b3b9c1a : 621 -> 365
  tirs, API 365 ; aucun joueur juste ne perd de tirs sur les trois films concernés.
- **D-12 (user, 2026-12-09, « ok oui mais je ne pourrais pas le faire avant quelques semaines »)** : le Disrupteur de base
  rejoint les matchs d'essai (Disrupteur de Fiesta, Crémateur des deux variantes, Falcon, Scorpion), que le user jouera dans
  quelques semaines ; un même match donne tirs et touches de l'API, donc remplace aussi les coefficients de touche du
  Disrupteur. Séquences de l'état de la lecture par arme reportées au backlog à la clôture ; rien de ce lot n'en dépend.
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

- [x] **1.1** Règles retenues codées, test qui échoue avant ; révisions des couches touchées ; goldens régénérés une fois.
  Commits du décodeur `42c9ad1` (a, b règles 1 et 2, tourelles, replis) et `680f423` (D-13 : arme hors catalogue). Tests
  rouges avant, vérifiés par mutation selon l'agent ; tests de film témoin rejoués par le pilote sur l'archive (verts).
  Cinq films témoins, 104 joueurs : écart absolu des tirs à l'API 13 838 -> 6 483, joueurs à 3 % de l'API 39 -> 61.
  111fa685 : joueur de la tourelle du Warthog 251 -> 1 152 tirs (API 1 098), dont 901 estimés en queue (environ +6 %).
- [x] **1.4** (D-10) Chaque part estimée du bilan (`shotsApprox`, `hitsApprox`) a son repli nommé au registre, avec
  critère de retrait et compteur par film ; un test rougit si un site d'estimation n'a pas son repli.
  Fait : dix replis nommés (`internal/facts/fallback/registre_replay_precision.go`), garde
  `replay/bilan_parts_estimees_garde_test.go`.
- [x] **1.2** Gates : `go test ./...`, vet et lint du décodeur ; sous `GOWORK`, `go test ./internal/archlint/...` de
  LevelUp ; `replay-corpus-gate --base=origin/release/v8.3.0` sans PERTE.
  Rejoués le 2026-12-09 à la tête `8aa32c4` : vet, tests (38 paquets, aucun échec) et lint (0 constat) du décodeur verts ;
  `go test ./internal/archlint/...` de LevelUp sous `GOWORK` vert ; contrôle des 19 films de référence NUL (le gate compilait la tête sans GOWORK, donc avec le décodeur v1.9.5 : schéma 130 des deux côtés) ; vrai résultat au point A.7.3 du plan du rejeu 3D (130 -> 151, banc FAUX sur 17 témoins, replis de précision acceptés temporairement par le user le 09/12).
- [x] **1.3** Revue adversariale aveugle (Sonnet), une ronde ; P0 et P1 corrigés avec test.
  Ronde 1 (2026-12-09, deux relecteurs Sonnet, lentilles « exactitude du compte » et « tests et garde ») : aucun P0 ;
  deux constats retenus comme P1 parce qu'ils contredisent D-9 ou rangent des tirs sur une mauvaise arme (trou mixte de
  tourelles estimé sur l'arme dominante ; règle (a) sans garde d'arme unique ni de coup tiré), corrigés avec tests ; quatre P2
  (garde des parts estimées : nom du repli non vérifié, formes ++ / alias / pointeur non vues ; tests des rôles des
  tourelles), les tests de rôles pris avec le P1, le reste au backlog. Doute à lever par mesure au gate : messages de tir à
  moitié haute d'arme nulle avec unité présente (vrais tirs écartés ?). Levé le 2026-12-09 (outil hors dépôt, 19 films
  de référence à la tête `8aa32c4`) : 4 582 messages de ce type sur 4 films anciens (084a804d : 2, 50247b26 : 1 256,
  a349fea8 : 2 383, a521164d : 941), aucun ne continue la numérotation des tirs du tireur ; la règle tient. P2 au
  backlog (une ligne, garde des parts estimées).

### Étape 2 : remise et clôture

- [x] **2.1** Branche poussée, session du rejeu 3D prévenue ; fusion dans `feat/reprises-hindsight` constatée.
  Poussée le 2026-12-09 à 16 h 15 (tête `8aa32c4`), session du rejeu 3D prévenue le même jour (son A.5 bis). La fusion
  constatée : merge `641cc40` dans `feat/reprises-hindsight`, sans conflit (message de la session du rejeu 3D, 16 h 21).
- [x] **2.2** Journal, backlog (entrées traitées retirées), registre des reports si `[!]`, plan rangé sous `.ai/V8.3/`.
  Entrée du journal du 2026-12-09 ; section « précision » du backlog : trois entrées traitées retirées, l'entrée des
  matchs d'essai réécrite (séquences du Disrupteur de base, du Falcon, du Scorpion, du Wasp et du Wraith), cinq
  découvertes versées ; aucun `[!]`, rien au registre des reports.

## 4. Reprise de session

Lire ce fichier, puis `git log --oneline -10` sur les deux branches, puis `ListAgents`.

## 5. Découvertes

(Correctifs hors périmètre interdits : noter ici, ne pas traiter.)
- 2026-12-09 (0.3) : la porte des munitions refuse à tort 7 films sains : leurs lectures hors enveloppe sont de vraies
  descentes de Rayon, lues sur un emplacement dont l'arme écrite n'est pas encore le Rayon ; effet sur la justesse non
  visible sur 3 films comparables, non mesuré sur les 4 autres. Au backlog à la clôture.
- 2026-12-09 (0.1) : 268 joueurs ont des tirs avant leur premier tir écrit sans aucune rafale écrite avant ; laissés
  hors de la règle (a), faute d'événement écrit. Au backlog à la clôture.
- 2026-12-09 (1.1) : une touche prend encore l'arme du dernier message de tir, y compris un message sans unité ou d'une
  arme hors catalogue (`replay/document_hits.go`, `rangerLesTirs`). Hors périmètre, au backlog à la clôture.
- 2026-12-09 (1.1) : sur 084a804d, un joueur reste à −49 tirs de l'API après le lot (+207 avant) ; cause non instruite.
