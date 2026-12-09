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
- **D-4 (pilote, 2026-12-08)** : `SchemaVersion` reste 130 et aucune révision de couche ne monte : seules les VALEURS de
  `shotStats[]` et `coverage.hits.sufficient` changent (comparaison champ par champ des 20 films), le contrat du document
  est le même. Conséquence : le dossier des rejeux garde son empreinte, la régénération se fait par
  `backfill-replay --force` ; la 8.3.0 n'est pas encore en production, son parc y sera cuit en v1.9.2.
- **D-5 (user, 2026-12-08, « Ok avec ta recommandation »)** : les paires du Rayon de Sentinelle (même effet, même victime,
  même instant) sont attendues, comme les plombs : ni doublon ni touche en moins. Instruction sur `e5adf7b2` : les touches
  qui comptent les deux messages collent à l'API ; un joueur à 0,1 point était écarté à tort. Les tirs manquants du Rayon
  (111 tirs film contre 553 API pour un joueur) sont un autre défaut : backlog.

## 2. Branches et pistes

- Décodeur : `fix/v1.9.2` depuis `origin/main` (v1.9.1), worktree `halo-infinite-film-decoder-wt-v192`.
- LevelUp : `feat/decodeur-v192` depuis `release/v8.3.0`, worktree `LevelUp-wt-v192`.
- Chemin critique : étape 1 -> 2 -> 3 -> 4. Une seule piste (les trois correctifs touchent les mêmes fichiers).
- Modèles : Sonnet pour l'étape 1 (un agent), Sonnet pour la revue (étape 2), pilote pour le reste.

## 3. Étapes

### Étape 1 — correctifs du décodeur (S, un agent, worktree du décodeur)

- [x] **1.1** Marteau : `replay/bilan_creations.go` (`leMarteau`) ; un secondaire sans créateur ne se rattache pas à la
  tête d'un joueur quand une tête d'un autre lanceur (bot compris) est en vol. Test qui échoue sur v1.9.1.
- [x] **1.2** Doublons : `replay/bilan_tirs.go` (rapport des doublons) ; numérateur et dénominateur sur la même population.
  Commentaire de `replay/document_hits.go` remis au compte réel. Test qui échoue sur v1.9.1. Mesure D-3 jointe.
- [x] **1.3** Plasma : un joueur dont les projectiles de Pistolet à plasma n'ont aucun tir écrit a sa ligne d'arme
  (`ajouterLesArmesSansTir` / `completerLePlasma`). Test qui échoue sur v1.9.1.
- [x] **1.4** Références : `replay-equiv` (20 films) attribué écart par écart puis refigé ; goldens joués avec les données de
  l'hôte (`DECODEUR_FILM_RACINE_DONNEES`) refigés si la sortie change ; version et notes de version du dépôt.
- Fait le 2026-12-08 par un agent (commits `ec3d220`, `799670e`, `4266cd8`, `725bd38`, `f6c6b35` du décodeur) : chaque test
  vu en échec avant le correctif. Cause du Marteau vérifiée : le créateur d'une création de bot est vide, sa tête n'entrait
  pas dans la liste ; toute tête est désormais rangée. `replay-equiv` : 16 films écartent, tous sur `shotStats[].duplicates`,
  `shotStats[].sufficient` et `coverage.hits.sufficient` (défaut 2) ; aucun film n'exerce les défauts 1 et 3 ; refigé, puis
  20 identiques. Mesure D-3 (20 films, 229 joueurs) : 88 joueurs suffisants deviennent 94 (7 vers « suffisant », 6 sur un
  film Fiesta et 1 en Bases ; 1 vers « non suffisant », Fiesta) ; le verdict ne dépend plus du mode (2 écarts avant, 0 après).
  Fixtures de contrat du web refigées dans LevelUp (6 rejeux et le manifeste), à commiter avec la montée.
- Gate : `go test ./...` du décodeur (avec les données de l'hôte) ; `replay-equiv` 20 identiques après refigeage ;
  `replay-corpus-gate` depuis LevelUp sous `GOWORK`, sans PERTE ; trois gardes `archlint` de LevelUp sous `GOWORK`
  (`TestUneSeuleConversionBooleenneParPaquet`, `TestLaBriqueNeConnaitPasSonHote`, `TestFilmdecPackageVarsNeCroitPas`).
- Retouches du 2026-12-08 après le gate (Découvertes, D-5) : `a13ceab` (répétition attendue par une règle de groupe hors du
  rapport), `28d1821` (paire du Rayon de Sentinelle déclarée dans `precisionrules`, section `paire`), références refigées à
  chaque fois. Mesure finale sur les 20 films : 88 joueurs suffisants deviennent 101, 13 vers « suffisant », 0 dans l'autre
  sens ; verdict indépendant du mode. Gates finaux (vérifiés par le pilote) : `go test ./...` et `golangci-lint` du décodeur
  verts, CI de la PR verte ; gate du corpus 19 témoins, 0 perte, 6 gains ; trois gardes `archlint` sous `GOWORK` vertes.
  Les trois décisions `coverage.hits.sufficient` du 2026-12-07 (devenues sans effet) sont retirées du manifeste.

### Étape 2 — revue (S, un relecteur aveugle, lentille formules et déterminisme)

- [x] **2.1** Revue adversariale du diff du décodeur, une ronde ; P0/P1 corrigés avec test.
  Faite le 2026-12-08 : relecteur aveugle (Sonnet) sur les trois correctifs, aucun constat recevable (12 conditions
  vérifiées) ; second relecteur aveugle sur les retouches postérieures, aucun constat recevable (9 conditions).

### Étape 3 — publication et montée (pilote)

- [x] **3.1** PR du décodeur, CI verte, squash, tag `v1.9.2`, release GitHub qui dit chaque changement de sortie.
  Fait le 2026-12-08 : PR #43 squash (`14b6496`, arbre identique à `1622080`), tag `v1.9.2`, release GitHub.
- [x] **3.2** LevelUp exige `v1.9.2` (`go get`, `make tidy`) ; `go vet`, `go test ./...`, contrat du document web si le
  schéma change ; CI de la branche ; avance rapide de la release.
  Le 2026-12-08 : `go vet` et `go test ./...` verts, fixtures de contrat et en colonnes régénérées, tests web du rejeu
  verts (8 203) ; restent la CI et l'avance rapide.

### Étape 4 — régénération et rattrapage (pilote, go D-1)

- [x] **4.1** Base partagée sauvegardée ; serveur arrêté ; régénération du parc par le binaire de la release ; passes
  dérivées dans l'ordre du 2026-12-07 (usage, socles, `backfill-killsource --force`, véhicules, drapeaux, cartes tactiques,
  coup d'envoi) ; `backfill-weapon-accuracy`.
  Le 2026-12-09 en v1.9.4 : régénération et précision par arme dans la nuit ; un redémarrage du poste a coupé la passe
  d'usage (journal d'écriture laissé sur la base, rejoué sans erreur sur une copie par la CLI DuckDB 1.5.6, puis rejoué à
  l'ouverture) ; les huit passes relancées de 09:15 à 11:56, toutes en code 0 (socles 1 458 écrits, source des
  éliminations 1 462 matchs en 2 h 08, coup d'envoi inchangé : 0 match changé). Le rattrapage des rôles
  (`backfill-role-timeline`) est laissé à la session du plan du 8 décembre, prévenue de la fin.
- [x] **4.2** Mesure `diag-precision-film` sur une copie de la base, comparée à celle du 2026-12-07.
- [x] **4.3** Anciens rejeux retirés (`levelup replay prune --apply`, demandé par le user le 2026-12-08).
- Étape 4 faite deux fois : en v1.9.2 le 2026-12-08 (régénération `--force` et précision par arme, sans les passes
  dérivées) puis en v1.9.4 (section 6) le 2026-12-09, avec les passes dérivées. Mesure du 2026-12-09 (décodeur v1.9.4,
  1 463 rejeux, copie de la base) comparée au 2026-12-07 (v1.9.1) et au 2026-12-08 (v1.9.2) :
  - tous les joueurs de la 1.13 (20 tirs API ou plus) : Fiesta 70,7 / 70,7 -> 73,4 % à 3 points ou moins de l'API ;
    classiques 90,6 / 90,6 -> 92,7 % ; Slayer classique 92,2 / 92,2 -> 94,8 % ;
  - joueurs à lecture suffisante (30 tirs API ou plus, toutes versions) : Fiesta 2 826 à 72,8 % / 3 323 à 69,0 % ->
    2 824 à 76,0 % ; classiques 6 175 à 93,3 % / 7 143 à 90,8 % -> 6 166 à 95,1 % ;
  - lignes joueur-arme approximatives : 27,1 % -> 23,7 % ; régénération : 1 463 construits, 2 erreurs de décodage
    (les mêmes qu'au 2026-12-08), 3 cartes hors catalogue ; précision par arme : 1 457 matchs écrits.
  - Rejeux v1.9.2 (2,8 Gio) retirés par `replay prune --apply`.

### Étape 5 — clôture

- [x] **5.1** Journal, backlog (les trois entrées du décodeur v1.9.1 retirées), registre des reports si `[!]`, plan rangé
  sous `.ai/V8.3/`.
  Le 2026-12-09 : entrée du journal, backlog (trois entrées v1.9.1 retirées, sept entrées neuves en section « précision »,
  ligne « En cours » retirée), aucun `[!]` donc rien au registre, plan rangé. Mesure v1.9.4 copiée hors du dépôt pour servir
  de point « avant » à la prochaine version du décodeur, préparée par la session du rejeu 3D, qui fera la mesure « après ».

## 4. Reprise de session

Lire ce fichier, puis `git log --oneline -10` sur les deux branches, puis `ListAgents`.

## 5. Découvertes

(Correctifs hors périmètre interdits : noter ici, ne pas traiter.)

- 2026-12-08 (1.2) : avec le nouveau rapport, `duplicates` vaut 1,00 pour la plupart des joueurs ; le seuil 1,2 n'écarte
  plus que les messages de groupe répétés (plombs, explosions). Les seuils 0,90 et 1,20 avaient été calibrés sur l'ancienne
  formule. Recalibrage : hors périmètre, au backlog à la clôture.
- 2026-12-08 (1.4, gate du corpus) : PERTE sur `0797ce72` (Super Fiesta, `coverage.hits.sufficient` 8 -> 6). Instruction
  (vérifié) : les deux joueurs écartés montent à 1,24 par les plombs du fusil à pompe, que les règles de groupe dédoublonnent
  à juste titre ; l'un est à 0,8 point de l'API (faux écartement), l'autre à 6 points (touches approximatives des armes à
  coefficient, déjà marquées). Retouche de 1.2 décidée par le pilote : une répétition attendue par une règle de groupe
  n'entre plus dans le rapport ; seule la même touche hors groupe écrite deux fois y entre. Trois décisions du manifeste
  (`4f77afc1`, `e5adf7b2`, `bfecd02b`) deviennent sans effet : gains, à retirer du manifeste.
- 2026-12-08 (4.2, mesure du parc régénéré, vérifié par `diag-precision-film` sur une copie de la base) : la précision de
  chaque joueur est inchangée (sections a et E « tous les joueurs » identiques au 2026-12-07) ; seul change qui est
  « suffisant ». Joueurs suffisants (30 tirs API ou plus) : Fiesta 2 826 -> 3 323, classiques 6 175 -> 7 143. Part à 3 points
  ou moins de l'API parmi eux : Fiesta 72,8 -> 69,0 %, classiques 93,3 -> 90,8 % (exacts 97,1 -> 96,3 %, approximatifs
  78,1 -> 71,9 %). Calculé depuis ces totaux : les joueurs ajoutés sont à 3 points pour 47 % (Fiesta) et 75 % (classiques).
  L'ancien rapport, faux dans sa forme, écartait en pratique des joueurs mal lus. Décision du user attendue.
- 2026-12-08, v1.9.3 (constats des agents et de la revue, hors périmètre, versés au backlog à la clôture) :
  (a) tirs d'avant le premier tir écrit absents du bilan général, alors que le numéro de ce tir les donne (environ 216 coups
  de Ghost pour un joueur de 0862dce4) : règle générale de la numérotation, change tous les films ;
  (b) saut de numérotation de 222 sur une autre unité, arme non nommée (084a804d) ;
  (c) revue P2, déduit : un film au canal des munitions dérivé qui porte un Rayon écrit sur un emplacement pourrait ne plus
  être refusé (`internal/grammar/inventory_delta_ammo.go`, chargeurs 121 à 250 publiés comme portés) ;
  (d) contenance du chargeur du Rayon tirée des films (`internal/grammar/data/contenances.tsv`) faute de lecture du tag
  par la brique des fichiers du jeu ;
  (e) réserves publiées par les images-clés sans limite (jusqu'à 2 018), la limite de 400 ne couvrant que le canal delta ;
  aucun bilan ne les lit.

## 6. Suite : décodeur v1.9.3 (décision du user, 2026-12-08)

- **D-6 (user, 2026-12-08, « ok pour la v1.9.3 avec le Rayon et l'ancien filtre »)** : la v1.9.3 remet le rapport des
  doublons de la v1.9.1 (filtre plus fiable, mesure de 4.2), garde les correctifs du Marteau et du plasma, et corrige la
  lecture des tirs du Rayon de Sentinelle (`.ai/ETAT_LECTURE_PAR_ARME_2026-12-08.md`, section du Rayon). Une seule
  régénération pour l'ensemble. `precisionrules.PaireAttendue` et la section `paire`, publiées en v1.9.2, restent
  exportées (promesse semver du module).
- [x] **6.1 (O, motif : lecture de la grammaire des munitions, porte de chargeur)** Rayon : la porte « canal des munitions
  contaminé » ne refuse plus un chargeur plus grand que 120 quand l'arme le porte réellement ; munitions de la première vie
  rattachées à leur arme par un lien écrit dans le film (aucun repli neuf). Test qui échoue avant, sur le film témoin.
- [x] **6.2 (même agent)** Rapport des doublons remis à sa forme v1.9.1 ; tests de la v1.9.2 sur ce rapport adaptés.
- [x] **6.3** Gates de l'étape 1, revue (étape 2), publication v1.9.3 et montée (étape 3), régénération et rattrapage
  (étape 4), mesure comparée au 2026-12-07 et au 2026-12-08.
- [x] **6.4 (F, en parallèle, lecture seule)** Lecture par arme, étape 1 : règle de compte de l'API par arme (Disrupteur,
  Crémateur et sa variante Fiesta, Needler, armes de véhicule) estimée sur tout le parc, sans match d'essai (le user ne
  peut pas jouer pour l'instant). Livrable : rapport ajouté à `.ai/ETAT_LECTURE_PAR_ARME_2026-12-08.md` (commit 8b641ac014).
- **D-7 (user, 2026-12-08, « ok ajoute le Needler, on attend pour les véhicule, je peux pas faire de match d'essai »)** :
  la règle du Needler (une touche par aiguille sur un joueur, explosion à zéro, tirs inchangés) entre dans la v1.9.3. Les
  armes de véhicule, le Disrupteur et le Crémateur attendent des matchs d'essai, que le user ne peut pas jouer pour
  l'instant : aucune estimation publiée à la place d'une lecture.
- **D-8 (user, 2026-12-08, « ok ajoute les véhicules avec ta recommandation »)** : la lecture par arme, étape 2
  (Fable, sans match d'essai), trouve que le film écrit le compteur de tirs de l'API sur la ligne du tableau des scores,
  à chaque élimination du joueur ; il prouve la cadence du Ghost (0,251 tir par image mesuré, 0,250 en table) et du
  Banshee, et donne les tours de 256 perdus par la numérotation. La v1.9.3 compte les tirs du Ghost, du Banshee et du
  Chopper : tours lus sur le compteur écrit ; après sa dernière écriture, tours choisis par cadence × durée de rafale et
  queue par cadence × durée, cette part marquée approximative. Tourelles du Warthog, Wasp, Falcon, Scorpion et Wraith
  inchangés (cadence non prouvée). Gain simulé : +39 joueurs justes en classique, +9 en Fiesta (toutes armes de véhicule).
- [x] **6.6 (O, même agent que 6.1, motif : lecture du tableau des scores et bilan des rafales)** Tirs des véhicules
  selon D-8. Test qui échoue avant. Goldens régénérés une seule fois. Gates, revue des seuls commits neufs, gate du corpus.
- [x] **6.5 (même agent que 6.1)** Needler : touches comptées une par message d'aiguille sur un joueur ; explosion et
  aiguilles sur un objet à zéro ; tirs inchangés. Test qui échoue avant. Goldens régénérés une seule fois avec 6.1 et 6.2.
- Fait le 2026-12-08 et le 2026-12-09 par un agent Opus (commits du décodeur `fcd8b47` à `b1c5cd1`), plus le correctif
  « rien après la fin du match » (Rayon et Marteau par la batterie). Revues aveugles (Sonnet) : ronde 1 sur 6.1 à 6.5,
  aucun P0/P1 (un P2 au backlog) ; ronde 1 sur 6.6, un P1 (double compte d'une écriture prise dans un trou à rafale) et
  deux P2 corrigés avec tests ; ronde 2 sur ces corrections, aucun constat. Garde `TestFilmdecPackageVarsNeCroitPas`
  rouge (table de contenance en variables) : corrigé en fonction. Gates : `go test`, lint et vet du décodeur verts, gate du
  corpus 19 témoins sans perte. Publié : PR #44, tag `v1.9.3`. Puis `TestAucuneVarExporteeModifiableDansLeDecodeur` rouge
  dans LevelUp (`objectives.ShotsFired` exportée) : v1.9.4 de rattrapage (PR #45, sortie identique, empreinte de la couche
  `objectives` refigée à révision constante). LevelUp en v1.9.4, CI de la branche verte, release avancée, CI de la
  release verte. Les cinq gardes `archlint` qui lisent le décodeur sont à lancer avant chaque tag (mémoire mise à jour).
