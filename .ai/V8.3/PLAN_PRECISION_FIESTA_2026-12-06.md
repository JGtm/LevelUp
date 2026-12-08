# PLAN — Précision lue dans le film : la Fiesta (2026-12-06)

Statut : **écrit le 2026-12-06 à la demande du user (« oui prépare un plan pour fiesta, je pense que ce n'est qu'un
ajustement à faire [...] se focaliser sur la version actuelle du jeu [...] le rejeu 3D lui normalement sait bien gérer les
armes spéciales, faut regarder comment il les traite en finalité et remonter sur le calcul au besoin »). Relu contre la
grille `plan-review` et son complément `levelup-plan`. GO DONNÉ par le user le 2026-12-06 (« On s'en fout de retarder
la 8.3, on est en POC, on explore. Oui on reprend la lecture du rejeu 3D [...] On va viser en fiesta la même fiabilité
qu'on a en slayer classique, 80% c'est insuffisant à mes yeux. Et oui go »), coût annoncé compris (section 3).**

Contrat d'exécution : skill `plan-execution`, complément `levelup-plan`. Statuts : `[x]` fait, `[~]` couvert ailleurs
(référence), `[!]` non traité (motif écrit et prouvé). Aucune case vide à la clôture. Ordre strict dans une piste ; un
item est clos quand son gate est passé et son résultat écrit sous sa ligne. Zéro correctif hors périmètre : section 8.

Modèles, entre parenthèses après chaque item : **H** Haiku, **S** Sonnet, **O** Opus (motif écrit), **F** Fable (étape 0,
revue finale), **P** le pilote.

## 0. Objectif et critère de succès

Sur les matchs Fiesta de la version actuelle du jeu, la précision de chaque joueur lue dans le film rejoint celle de
l'API, et la précision par arme se publie avec la même justesse.

Critère, mesuré par l'outil de l'item 0.1 sur le parc du poste, version du jeu `HI_1_13_0` seulement :

| Mesure | Avant (2026-12-06) | Cible | Après (2026-12-07, parc régénéré) |
|---|---|---|---|
| Fiesta : joueurs (>= 20 tirs à l'API) à 3 points ou moins de la précision de l'API | 20,0 % (3 826 joueurs), écart médian 10 pts | au moins la valeur de Slayer classique du même parc (D-8) | 70,7 % (3 868), écart médian 1,78 pt : cible non atteinte, D-15 |
| Slayer classique (Slayer et Team Slayer) : même mesure, référence de la cible | 84,5 % (3 815 joueurs), écart médian 0,86 pt | non-régression | 92,2 % (3 815), écart médian 0,64 pt |
| Modes classiques : même mesure (témoin de non-régression) | 82,3 % (6 132 joueurs), écart médian 0,9 pt | >= 82,3 % | 90,6 % (6 132), écart médian 0,70 pt |
| Fiesta : touches publiées avec une arme | à mesurer en 0.1 (69,88 % par `w`) | >= 99 % | 98,97 % par `w`, 99,79 % par l effet |
| Par arme, joueurs à arme dominante (>= 80 % des tirs) : écart médian à l'API, chaque arme à >= 12 joueurs | MA40 1,5 pt, BR75 1,4, Sidekick 1,7 ; Needler 22 pts | <= 3 pts pour chaque arme | MA40 1,3 ; BR75 1,2 ; Sidekick 1,5 ; Bandit 1,4 ; S7 1,3 ; Needler 5,0 (16, Fiesta, approximatifs) ; variante 0x2fb21c87 du Bandit 12,7 (13 ; CTF en 1.11 surtout, approximatifs) |

## 1. Ce que l'on sait au départ (mesures du 2026-12-06, conversation du plan)

- Mode classique : tirs numérotés par le jeu à +1 % de l'API, en partie des tirs tirés après la fin de la manche ; touches
  du film un peu sous l'API (0 à 5 par joueur), cause inconnue.
- L'effet de dégât d'une touche désigne son arme dans 98,8 % des cas (1 449 505 touches). Le catalogue d'origine
  (libfilmshell, `src/game/damage_data.rs`) garde l'arme propriétaire de chaque effet ; `damageeffects/data/effects.tsv`
  du décodeur ne l'a pas reprise. Certains effets n'ont pas de propriétaire (17d6bd23 : 74 touches sans tir dans un seul
  match Fiesta).
- Fiesta : tirs numérotés très sous l'API pour certaines armes (Needler dominant : 0,56 fois l'API, 41 joueurs) ; moins de
  la moitié des tirs écrits pour plusieurs joueurs ; touches gonflées par des effets répétés (Disrupteur 136 % sur un
  joueur).
- Le rejeu 3D (dépôt `llampwall/hindsight`, module `infinite-theater-3d`) lit dans le tag de chaque arme son « canon » :
  tirs par pression, cadence, projectiles par tir (`internal/weaponicons/shot.go`, `ReadBarrelShot` ;
  `internal/weapons/shot_effects.go`). Il complète les coups non écrits du Shock Rifle (3 par pression, `shockBurst3d.ts`),
  place les coups du tir continu à la cadence du tag (`fireBursts.ts`, déjà dans notre décodeur) et estime les éclats du
  Heatwave (`spreadShots3d.ts`, « named estimate »). Il ne calcule aucune statistique.
- « Versions anciennes » : ce sont des matchs anciens, enregistrés quand le jeu était en 1.8 à 1.10 ; tous les joueurs d'un
  match ont la même version. Hors périmètre (D-1).

## 2. Décisions

- **D-1 — périmètre (user, 2026-12-06).** Version actuelle du jeu (`HI_1_13_0`), modes Fiesta (Super Fiesta, Fiesta
  Slayer). Les modes classiques ne bougent pas, sauf amélioration mesurée. Versions anciennes : plus tard.
- **D-2 — version (user, 2026-12-06).** « On s'en fout de retarder la 8.3, on est en POC, on explore. » Le travail vise la
  8.3.0. Branche du décodeur : `feat/v1.9.0` depuis le tag v1.8.0 du plan du backlog du 6 décembre (qui l'exclut, sa D-2) ;
  si la v1.8.0 n'est pas encore taguée à l'étape 1, partir de `feat/v1.8.0` et rebaser au tag. Une seule régénération du
  parc à la publication de la 8.3.0 (règle 19) : la régénération de l'étape 6 remplace celle de la v1.8.0 si elle n'a pas
  encore eu lieu.
  Amendement du pilote (2026-12-06) : la v1.8.0 n'est pas taguée et une autre session travaille sur `feat/v1.8.0` ;
  la branche du décodeur se nomme `feat/precision-fiesta` (pas `feat/v1.9.0`, nom que la session de la v1.8.0 pourrait
  prendre), dans le worktree `halo-infinite-film-decoder-wt-prec`, depuis `feat/v1.8.0` ; rebasée au tag v1.8.0.
- **D-3 — données des tags d'arme (user, 2026-12-06).** « Oui on reprend la lecture du rejeu 3D mais lui-même se base sur
  mon travail donc t'inquiète. » Reprise de la lecture du canon de l'arme, avec crédit au contributeur, dans la brique de
  lecture des fichiers du jeu ; le décodeur embarque une table de nombres générée (tirs par pression, projectiles par
  tir, cadence), pas un fichier du jeu (ADR 0041).
- **D-4 — bots (user, 2026-12-06).** « je préfère avoir quelques datas approximatives pour les bots plutôt que rien du
  tout » : touches sur un bot et touches d'un bot publiées, marquées approximatives.
- **D-5 — fin de manche.** Les tirs et touches après la fin de la manche ne comptent pas, si 0.2 confirme que l'API les
  exclut ; sinon `[!]` avec la mesure.
- **D-6 — arme d'une touche (amendée par le pilote le 2026-12-06 sur la mesure de 0.4).** Ordre : le nom de l'effet dans
  la table `damagetag` du décodeur ; à défaut, l'arme propriétaire de libfilmshell ; à défaut, le dernier tir de l'auteur
  dans les 2 secondes. Effet partagé (Bandit) : `w` départage quand il existe. Chaque source comptée dans la couverture.
- **D-7 — affichage hors plan.** Le plan livre les données du document de rejeu (champ public du décodeur) et l'outil de
  mesure ; l'affichage de la précision par arme dans LevelUp fera son propre plan. Amendée par D-13 (étape 7).
- **D-8 — cible (user, 2026-12-06).** « On va viser en fiesta la même fiabilité qu'on a en slayer classique, 80%
  c'est insuffisant à mes yeux. » Cible : part des joueurs Fiesta à 3 points ou moins de l'API au moins égale à celle
  de Slayer classique mesurée sur le même parc (84,5 % le 2026-12-06, mesure corrigée en 0.1), écart médian au plus celui de Slayer classique.
  Non atteinte : `[!]` avec la mesure et la cause, jamais une cible abaissée en cours de route.
- **D-9 — Marteau et indicateur d'approximation (user, 2026-12-06).** Le user valide la règle du Marteau : coups lus sur
  la batterie (10 % par coup) × 21 tirs API par coup (`05b_marteau_jauge.txt`), et la lecture des réglages du Marteau dans
  les fichiers du jeu pour en trouver l'origine. « En fonction des résultats on mettra un indicateur pour dire que c'est
  approximatif ou non. » Une règle sans origine trouvée dans le jeu est marquée approximative dans le document (comme les
  bots, D-4) ; l'affichage reste hors périmètre (D-7).
- **D-13 — branchement dans LevelUp (user, 2026-12-06).** « OK avec ta reco » : les vues de précision par arme existantes
  (Synthèse, détail de session, Escouade) sont rallumées pour Infinite dans ce plan, à l'étape 7, après la mesure finale
  6.3 et seulement si elle tient. Amende D-7.
- **D-14 — décodage d'échantillon (user, 2026-12-06).** « go pour le décodage d'échantillon » : les 462 matchs Fiesta
  HI_1_13_0 et environ 300 matchs classiques passent par le décodeur de la branche, un film à la fois, sortie dans un dossier
  temporaire ; les films et les rejeux du parc ne sont ni modifiés ni déplacés. Les gates de 0.1 des étapes 3 à 5 se mesurent
  dessus (item 5.0).
- **D-15 — cible de la Fiesta non atteinte (user, 2026-12-07).** Mesure du banc : 70,5 % de bout en bout, 73,1 % après
  réajustement (moitié test), plafond de 76,6 % avec des tirs exacts ; l'erreur restante est une dispersion par joueur
  (armes variées), pas un biais. Question posée, réponse : « on garde tel quel je vais voir si Jordan et son travail nous
  permettre d'aller plus loin. Donc on marque approximatif pour le moment mais on pourra potentiellement faire des
  ajustements futurs ». La Fiesta s'affiche marquée approximative ; aucun coefficient de tirs ajusté n'est ajouté
  (Disrupteur et Fusil électrique à 1,25, +1 point, gardés comme piste) ; la cible D-8 reste ouverte pour plus tard.
- **D-16 — une seule régénération du parc (user, 2026-12-07).** Question : attendre la v1.9.0 avant la régénération G.3 du
  plan du backlog ? Réponse : « Ok on attend ». La régénération de 6.2 remplace celle de la v1.8.0 (règle 19).
- **D-10 — règles physiques des touches (user, 2026-12-06).** « oui » : adoptées pour tous les modes (étape 4.1).
- **D-11 — coefficients ajustés de Fiesta (user, 2026-12-06).** « oui » : adoptés, chacun marqué approximatif (4.2, 5.2).
- **D-12 — décodeur (user, 2026-12-06).** « go pour le décodeur » : publier les touches sur objets et véhicules avec le
  type de cible (2.3) et lire les projectiles secondaires du Crémateur (2.4).
- **D-17 — indicateur « approximatif » (user, 2026-12-07, maquette 7.3).** Variante A : un « ≈ » gris discret devant la
  valeur, barres inchangées, infobulle au survol et au clavier, légende « ≈ : valeur approximative » sous la carte dès qu'une
  valeur marquée est affichée ; une valeur exacte ne porte aucune marque. Escouade : la marque porte sur le rôle d'un joueur,
  dès qu'une de ses armes de ce rôle est approximative. Synthèse : une arme est marquée dès qu'un match approximatif entre dans
  son compte.

## 3. Branches, pistes, chemin critique

- Dépendance : la branche `feat/v1.8.0` du décodeur (plan du backlog du 6 décembre) ; non taguée à l'étape 1, on part de
  sa tête et on rebase au tag (D-2). L'étape 0
  ne touche à aucune branche de code et peut commencer tout de suite.
- Décodeur : branche d'intégration `feat/precision-fiesta` (worktree `halo-infinite-film-decoder-wt-prec`), une branche
  par piste dans `halo-infinite-film-decoder-wt-prec-<piste>` à côté du
  dépôt (jamais sous `C:\t`). Brique des fichiers du jeu (si D-3 retenue) : `feat/canon-arme`. LevelUp : `feat/precision-fiesta`
  depuis `release/v8.3.0`, worktree `LevelUp-wt-prec` (créé le 2026-12-06).
- Chemin critique : 0 → 1 → (piste A : 2, 4 | piste B : 3) → 5 → 6 → 7. Amendement du pilote (2026-12-06) : l'étape 2
  n'utilise pas la table des canons ; elle tourne en parallèle de l'étape 1 (2.1 à 2.3 en code, 2.4 d'abord en mesure). Les pistes A et B touchent des fichiers distincts
  (`replay/document_hits.go` pour A, `replay/shots.go` et le bilan de tirs pour B) ; la fusion se fait avant 5.
- Caches : `GOCACHE=%LOCALAPPDATA%\go-build-prec-<piste>`, retirés à la clôture (`scripts/disk-hygiene.ps1 -Lot prec-<piste> -Apply`).
- Coût annoncé : 1 agent Fable (étape 0), 4 à 5 agents Sonnet, 1 Fable (revue finale), plus une régénération du parc.

## 4. Étapes

### Étape 0 — mesure et inventaire, lecture seule (F)

Pistes de l'étape 0 (ajout du pilote, 2026-12-06) : 0.1, 0.3 et 0.4 tournent en parallèle (0.3 et 0.4 ne lisent que du code
et des rejeux, sans écrire dans un dépôt) ; 0.2 et 0.5 attendent 0.1 ; 0.6 attend tout. Seul l'agent de 0.1 écrit, dans
`LevelUp-wt-prec`. Copie de travail de la base partagée : scratchpad de session (`shared_copy.duckdb`), jamais la base réelle.

- [x] **0.1 (S)** Outil de mesure durable `apps/go-api/cmd/diag-precision-film` : lit les rejeux du cache par
  `PathResolver` et `match_participants` en lecture (`OpenReadForQuery`), sort un TSV par joueur et par arme (tirs
  numérotés, tirs écrits, touches, arme, source de l'arme, version du jeu, mode, chiffres de l'API) et les mesures de la
  section 0. Gate : il redonne les chiffres de la section 0 (« Avant ») à l'unité sur le parc actuel ; `go test ./cmd/diag-precision-film/`.
  Résultat (2026-12-06) : outil écrit (Sonnet), relu et corrigé par le pilote : la Fiesta prime sur le jeu (« Fiesta:Slayer on
  … - Forge » se lisait Slayer, 2 matchs, 18 joueurs). Chiffres « Avant » reproduits, Slayer classique corrigé à 84,5 %
  (3 815). Mesures neuves : 99,79 % des touches Fiesta 1.13 ont une arme par l'effet (69,88 % par `w`) ; 87 106 tirs écrits
  après la fin de manche sur 2 949 739. Gates rejoués par le pilote : `go vet` et `go test ./cmd/diag-precision-film/` ok,
  `go test ./internal/archlint/` ok (310 s). Lignes d'usage dans `docs/COMMANDS.md` et `docs/FR/COMMANDS.md`.
- [x] **0.2 (F)** Fiesta, par arme : moindres carrés non négatifs `tirs API ≈ Σ k_arme × tirs film` et
  `touches API ≈ Σ h_arme × touches film` sur les joueurs Fiesta, avec intervalle par rééchantillonnage ; tirs et touches
  après la fin de la manche (D-5). Livrable : table par arme (k, h, effectif) dans `.ai/V8.3/annexes_precision/`.
  Résultat (2026-12-06) : `.ai/V8.3/annexes_precision/02_comptage_api_par_arme.md` et ses tables. L'API compte les tirs par
  projectile, le Rayon de Sentinelle à 60/s, des tirs de Marteau que le film n'écrit pas, rien après la fin de manche (D-5
  confirmée en Slayer) ; les touches par message de dégât (Bulldog par tir, dégât continu du Disrupteur exclu). Contrôle sur
  matchs de test : Fiesta 27,4 % aujourd'hui, 47,2 % avec k et h ajustés, 64,1 % avec les tirs de l'API (les touches plafonnent) ; classique 75,4 %
  -> 85,4 % avec les tirs de l'API. Fin de manche et
  Marteau relus par le pilote.
- [x] **0.3 (F)** Comment le rejeu 3D traite chaque arme spéciale (Shock Rifle, Heatwave, Needler, Empaleur, Disrupteur,
  Hydra, Calcineur, Bulldog, Ravageur, Mangler, rayon Sentinelle, Fusil traqueur, Crémateur) : ce que le film écrit, ce
  que la scène complète, depuis quelle donnée de tag. Source : `main` de `llampwall/hindsight` et la PR 10. Livrable : une
  ligne par arme dans la même annexe.
  Résultat (2026-12-06) : `.ai/V8.3/annexes_precision/03_armes_speciales_rejeu_3d.md`. Le canon n'est lu que pour le Fusil
  électrique (3 balles par pression, balles manquantes au film) ; Calcineur et Rayon de Sentinelle ont un traitement propre
  sans canon lu ; aucune autre arme spéciale n'est traitée. Constat central revérifié par le pilote (filtre `shotProjectiles`).
- [x] **0.4 (F)** Effet → arme : colonne propriétaire de `damage_data.rs` ; table de passage du tag propriétaire vers
  l'identifiant d'arme du document (vérifier d'abord la résolution `jpt!` → arme de `killsource`) ; volume Fiesta des
  effets sans propriétaire.
  Résultat (2026-12-06) : `.ai/V8.3/annexes_precision/04_effet_vers_arme.md` et `04_effets_table.tsv`. L'arme se lit dans
  l'effet pour 99,0 % du parc et 99,2 % de la Fiesta 1.13 (table `damagetag` du décodeur, puis propriétaire libfilmshell) ;
  le propriétaire seul ne couvre que 17 % de la Fiesta 1.13. Effets à répétition : Sentinel Beam (une touche par trame,
  69 521 touches en Fiesta 1.13), dégât continu du Disrupteur (12,6 par tir). Revérifié sur pièces par le pilote.
- [x] **0.5 (F)** Tirs non écrits en Fiesta : par arme, la part écrite (joueurs à arme dominante) et la cause (coups
  intermédiaires d'une pression, tir continu, autre).
  Résultat (2026-12-06) : `.ai/V8.3/annexes_precision/05_tirs_non_ecrits_fiesta.md` et `05_*.txt`, relu sur pièces par le
  pilote. Le numéro de tir est un compteur par joueur ; il manque le Marteau (≈ 20 % des tirs API, déduit, ≈ 13 par coup
  sans raison physique) et une part du Rayon (≈ 5 %). Les armes à chargeur écrivent tous leurs tirs (1,00 à 1,11 des
  cartouches) ; le Needler est exact ; la couverture basse vient du Rayon.
- [x] **0.8 (F ; ajout du pilote, 2026-12-06)** Erreur des touches en Fiesta : même avec les tirs de l'API, la règle des
  touches de 0.2 plafonne à 64,1 % (classique 85,4 %). Décomposer l'erreur par effet et type de victime, proposer une règle
  mesurée sur la moitié test sans dégrader le classique. Motif : la cible D-8 ne s'atteint pas par les tirs seuls.
  Résultat (2026-12-06) : `.ai/V8.3/annexes_precision/08_touches_fiesta.md` et `08_*.tsv`, contrôle relu par le pilote.
  Avec les tirs de l'API : règle physique seule Fiesta 63,9 %, classique 88,9 %, Slayer 91,9 % ; avec coefficients ajustés
  Fiesta 75,2 à 75,7 %, classique 92 %. Plafond Fiesta avec les données actuelles du rejeu : 70 à 76 % ; il faut les
  touches hors joueur avec le type de cible et les projectiles secondaires du Crémateur pour viser plus haut.
- [x] **0.9 (S ; accord du user, D-9)** Réglages du Marteau (et de l'Épée) lus dans les fichiers du jeu, pour expliquer les
  21 tirs API par coup. Livrable : annexe 09.
  Résultat (2026-12-06) : `.ai/V8.3/annexes_precision/09_marteau_tag.md`. Aucun champ du jeu ne donne 21 ; le Marteau reste
  approximatif. Piste : chaque coup crée 3 projectiles porteurs de projectiles secondaires (l'Épée aucun), à tester en 2.4.
- [x] **0.7 (S ; ajout du pilote, 2026-12-06)** Canon de TOUTES les armes lu dans l'installation locale du jeu avec
  `ReadBarrelShot` du rejeu 3D (clone de travail du scratchpad, sans rien publier) : tirs par pression, cadence, projectiles
  par tir, par identifiant d'arme. Motif : 0.3 montre que seul le Fusil électrique est lu ; 0.6 en a besoin pour dire si
  l'écart vient de l'unité de compte. N'anticipe pas 1.1 (lecture durable dans la brique).
  Résultat (2026-12-06) : `.ai/V8.3/annexes_precision/07_canons_armes.tsv` (194 tags `weap`, 195 canons, 0 erreur ; les 27
  identifiants d'arme des documents se relient à leur tag par les 8 premiers chiffres hex). À retenir : Calcineur 6 projectiles
  par tir ; Fusil électrique 3 tirs par pression ; BR75 3 ; Carabine à impulsion 5 ; Ravageur 3 (canon 0) ; Needler identique
  au MA40 (12/s, 1 projectile) : le canon n'explique pas le rapport de 0,56 du Needler. Bulldog et Ravageur annoncent
  1 projectile par tir (plombs probablement dans la sous-munition, déduit). Valeurs revérifiées par le pilote sur le TSV.
- [x] **0.6 (P)** Table des règles par arme tirée de 0.2 à 0.5 (comptage des tirs, comptage des touches, complément des
  coups non écrits), soumise au user. Les items des étapes 2 à 4 sont alors réécrits en liste fermée, une ligne par arme.
  Projet : `.ai/V8.3/annexes_precision/06_table_des_regles.md`, soumis le 2026-12-06 (question du Marteau au user) ;
  les lignes de touches ouvertes attendent 0.8.
  Accord du user le 2026-12-06 (D-9 à D-12) ; étapes 1 à 5 réécrites en listes fermées.
  **Gate : accord écrit du user sur la table** (seul arrêt prévu en cours de plan).

### Étape 1 — données du tag d'arme (S ; D-3)

- [x] **1.1 (S)** Lecture du canon de l'arme dans la brique des fichiers du jeu, avec crédit au contributeur ; test sur
  l'installation locale sous le tag `gamefiles`, fichier `*_gamefiles_test.go`.
- [x] **1.2 (S)** Table générée embarquée dans le décodeur (paquet dédié) : tirs par pression, projectiles par tir,
  cadence, par identifiant d'arme ; test de fraîcheur.
- [~] **1.3 (S)** Si 0.9 trouve dans le tag du Marteau l'origine des 21 tirs par coup : la valeur lue entre dans la table de
  1.2 et le Marteau n'est plus marqué approximatif (D-9) ; sinon `[~]` 3.5.
  Statut (2026-12-06) : `[~]` 3.5, 0.9 ne trouve pas l'origine dans le jeu ; l'origine est trouvée dans le film par la
  mesure de 2.4 (secondaires du Marteau), règle reprise en 3.5.
- Gate : `go test ./...` dans les deux dépôts ; `make go-api-test-gamefiles` pour 1.1.
  Résultat (2026-12-06, rejoué par le pilote) : brique `feat/canon-arme` (8a7d2bc, 20959a7), paquet `hiweapon`, 194 tags lus,
  0 écart avec `07_canons_armes.tsv`, contrôles intégrés sans fichier externe ; `go vet` et `go test ./...` verts. Décodeur
  `prec/canon` (2378bfe, 54bc8d9), paquet `weaponcanon`, table de 194 armes, fraîcheur verte avec un `go.work` local ;
  le `require` de la brique reste à v1.0.1 jusqu'au tag de la brique (6.1). `make go-api-test-gamefiles` remplacé par le
  test ciblé du paquet (le paquet est neuf, le corpus des cartes n'est pas touché). Échecs du décodeur : ceux de la base
  seulement (Découvertes).

### Étape 2 — piste A : la touche, son arme et sa cible (S ; O pour 2.4 si la lecture du film l'exige, motif écrit)

- [x] **2.1 (S)** Colonne propriétaire reprise dans `damageeffects/data/effects.tsv` (régénérée depuis libfilmshell,
  crédit inchangé) et exposée par `damageeffects`.
- [x] **2.2 (S)** `Hit.Weapon` suit D-6 ; compteurs de couverture par source d'arme.
- [x] **2.3 (S ; D-12)** Les messages de dégât sur une cible qui n'est ni un joueur ni un bot sont publiés, avec le type de
  la cible (véhicule ; objet, avec sa nature quand le film la donne : mur de protection, arme au sol, décor).
- [x] **2.4 (S ; D-12)** Mesure faite (`24_projectiles_crees.md`) : l'API compte un tir par projectile créé (Marteau :
  secondaires ; Crémateur : primaires et secondaires ; Déchiqueteur : 3 par tir). Code : publier toutes les créations de
  projectile (instant, type, créateur, vie) dans les faits (montée de révision de la couche) et dans le rejeu ; secondaire
  sans créateur rattaché au primaire précédent de la même unité (cadence de 0,25 s du Crémateur). La variante du Crémateur se
  lit au type du primaire. Décision du pilote (2026-12-06), dans D-12 : la mesure remplace la lecture prévue des seuls
  secondaires du Crémateur.
  Résultat (2026-12-06, fusionné dans `feat/precision-fiesta`, b6b4e72, rejoué par le pilote) : couche
  `projectileCreations[]` (instant, type, créateur, fin, `via` lu ou cadence) et couverture `coverage.projectiles.creations` ;
  créations identiques à l'instrument sur 6 films Fiesta ; `grammar.Rev` -> `grammar-2026-12-06`, `SchemaDesFaits` 32 -> 33
  (commit 088f64c, à refaire au rebasage sur le tag v1.8.0) ; `go test ./...` : échecs de la base moins un (grammaire verte),
  aucun nouveau. `SchemaVersion` du document montée une seule fois à l'étape 6.
- [x] **2.5 (S ; D-12, ajout du pilote)** Nature de l'objet touché : 2.3 publie `offUnitDamage[]` sans elle, aucune couche
  ne portant le type d'un objet du monde. Après 2.4 (même montée des faits) : lire le type de l'objet à sa création dans le
  film s'il y est, le publier, et mesurer s'il explique l'hétérogénéité des touches sur objet (0,73, `08_touches_fiesta.md`) ;
  sinon `[!]` avec la mesure.
  Résultat (2026-12-06, fusionné e2c0c7f, rejoué par le pilote : échecs identiques à la référence) : le film écrit le tag de
  l'objet à sa création et en image-clé ; `offUnitDamage[]` porte `objectKind`, `objectTag`, `objectName` (arme au sol) pour
  92 % des touches sur objet (5 films) ; `grammar.Rev` -> `grammar-2026-12-06.2`, `SchemaDesFaits` 33 -> 34. Indice sur
  5 films : caisses de la table de libfilmshell comptées ≈ 0,2 par l'API, autres objets ≈ 1 ; la règle 4.3 se règle par
  type sur le banc (5.0). Pas de table tag -> nom des caisses : le compte n'en a pas besoin, et un nom sans lecteur
  contredirait la règle 18 côté LevelUp (décision du pilote).
- Gate : `go test ./...` du décodeur ; `replay-equiv` (outil de LevelUp, `apps/go-api/cmd/replay-equiv`, lancé par le pilote sur la branche intégrée avant l'étape 5), divergences limitées au champ `w` des touches, aux
  compteurs neufs et aux couches neuves ; 0.1 : touches Fiesta avec une arme >= 99 %.
  Résultat 2.1 à 2.3 (2026-12-06, rejoué par le pilote après fusion dans `feat/precision-fiesta`, fb5206b) : `go vet` vert ;
  `go test ./...` : mêmes échecs que la base, rien de nouveau ; `damageeffects` : 126 effets avec propriétaire ; `w` d'une
  touche par effet, propriétaire puis dernier tir, compteurs par source ; couche `offUnitDamage[]` (cible véhicule ou objet).
  Le golden de forme du document attend la montée de `SchemaVersion` (étape 6).

### Étape 3 — piste B : comptage des tirs par arme (S ; table 0.6, section A)

Règle commune à tous les modes : total = numérotation − sauts attribués au Rayon + baisses du chargeur du Rayon + tirs
supplémentaires des armes à plusieurs projectiles (canon, ou projectiles créés lus en 2.4) + secondaires du Marteau. En mode classique les termes ajoutés valent presque
zéro : le total reste la numérotation (84,5 % aujourd'hui).

- [x] **3.1 (S)** Bilan par arme dans `shotStats[]` (tirs, touches, par arme) ; tirs écrits après la fin du film moins 229 images
  exclus, tous modes (D-5 ; mesure `37_plasma_et_fin_de_match.md` : la dernière sortie de l'état « en jeu » est fausse en
  CTF et KOTH, absente en Bases ; décision du pilote du 2026-12-06).
- [x] **3.2 (S)** Armes à chargeur et à jauge : un tir écrit = un tir sous son arme ; un trou de numérotation de la même
  unité va à l'arme tenue.
- [x] **3.3 (S)** Armes à plusieurs projectiles par tir (Calcineur : 6) : tirs écrits × projectiles par tir de la table 1.2.
- [x] **3.4 (S)** Rayon de Sentinelle : baisses du chargeur lues dans le canal des munitions ; repli sur les sauts du
  numéro et les rafales quand le canal est refusé, marqué approximatif.
- [x] **3.5 (S ; D-9)** Marteau : un tir par projectile secondaire créé (4 types, couche de 2.4), non approximatif ; la règle
  de la batterie (× 21) ne sert que de repli si la couche manque, marquée approximative. Un secondaire du Marteau sans
  créateur (2 %) est rattaché à la tête précédente de la même unité, comme la cadence du Crémateur. Crémateur de Fiesta : un tir par
  projectile créé ; Déchiqueteur : un tir par projectile créé (à la place des tirs écrits).
- [x] **3.6 (S)** Épée à énergie : aucun tir.
- [x] **3.7 (S)** Pistolet à plasma : un tir par projectile créé quand le tir en crée, sinon un (mesure faite,
  `37_plasma_et_fin_de_match.md` : 8,09 par tir isolé en Fiesta, tient sur la moitié test ; règle lue sur les projectiles
  de 2.4, jamais sur le temps entre tirs, qui échoue hors Fiesta). Décision du pilote du 2026-12-06. Règle générale qui en
  découle pour 3.3 et 3.5 : une arme dont le film écrit les projectiles créés compte un tir par projectile créé.
- Gate : `go test ./...` ; 0.1 : tirs film / API médians entre 0,97 et 1,03 en Fiesta ; témoin classique inchangé à
  0,5 point près.
- Gate passé (2026-12-06, vérifié) : tirs Fiesta médians 0,99 ; classique non dégradé (89,3 % de bout en bout) ; tests
  du décodeur identiques aux échecs de référence. Étape 3 close.
- État (2026-12-06, vérifié par le pilote) : code des items 3.1 à 3.7 fusionné dans la branche d'intégration du décodeur
  (bilan par arme `shotStats[].weapons[]`, table `precisionrules`) ; suite complète du décodeur identique aux échecs de
  référence. Les cases restent ouvertes jusqu'à la mesure du banc (5.0).

### Étape 4 — piste A suite : comptage des touches (S ; table 0.6, section B ; `08_touches_fiesta.md`)

- [x] **4.1 (S ; D-10)** Règles physiques, tous modes : une touche par message de dégât ; explosions et plombs une par
  victime et par instant ; impact direct de roquette ou d'Hydra non compté (la zone le compte) ; non comptés : dégâts sur
  soi, mêlée, épée, grenades, collisions, après la fin, dégât continu du Disrupteur, explosions sur objet ou véhicule ;
  comptés : victime déjà morte, bot, doublons de coups directs du même instant.
- [x] **4.2 (S ; D-11)** Coefficients ajustés de Fiesta, chacun marqué approximatif : Rayon 1,08 ; Fusil électrique 1,25 ;
  Needler 0,9 ; Disrupteur direct 1,4 et zone 0,7 ; Crémateur de Fiesta 1 par message + 0,55 par secondaire créé (2.4) ; flaque du Ravageur 0,4 ; Marteau sur joueur 0,8. Réajustés sur la moitié ajustement après 2.3 et 2.4, la
  moitié test restant à part.
  Réajustement fait le 2026-12-07 (vérifié par le pilote, `refit/coefficients_proposes.tsv` du banc, résumé en annexe 50) :
  tous les coefficients de Fiesta restent dans leur intervalle, aucun ne change.
- [x] **4.3 (S ; D-12)** Touches sur objet ou véhicule (couche de 2.3) : règle par type de cible, mesurée sur la moitié
  ajustement ; une part ajustée reste marquée approximative.
  Fait le 2026-12-07 (vérifié par le pilote, annexe 50) : objets de famille « other » à 0, les autres cibles gardent leur
  règle ; publié dans le décodeur v1.9.0.
- [x] **4.4 (S ; D-4)** Bots : touche sur un bot publiée (victime = piste du bot), touches et tirs d'un bot au bilan,
  marqués approximatifs.
- Gate : `go test ./...` ; 0.1 sur la moitié test, tirs de l'API au dénominateur : classique >= 88,9 %, Fiesta >= 75 % ;
  touches sur bot du match Houseki du 10 novembre ventilées (7 pour le joueur suivi).
- État (2026-12-06, vérifié par le pilote) : code des items 4.1 à 4.4 fusionné (`replay/touches_regles.go`) ; suite complète
  identique aux échecs de référence. Restent : (a) l'appelant LevelUp pose `Options.RandomStarts` (`replaybuild`, règle
  `HasRandomStarts` sur le `pair_name`), sans quoi 4.2 ne s'applique jamais ; (b) 4.3 : coefficients des objets (1 et
  0,7) provisoires, caisses posées non distinguées (≈ 0,2 mesuré sur 5 films), à fixer sur la moitié ajustement du banc.
  (a) fait et fusionné le 2026-12-06. (b) mesuré le 2026-12-07 : les objets de famille « other » valent 0 [0 ; 0,03]
  (validation croisée +1,5 point en classique), les autres cibles restent ; caisses non distinguables par le document.
  Gate de 4 mesuré sur la moitié test (tirs API au dénominateur) : Fiesta 75,8 %, classique 90,9 % ; 93,1 % après le
  passage des objets « other » à 0 (en cours dans le décodeur, avec 5.1).

### Étape 5 — suffisance et indicateur d'approximation (S)

- [x] **5.0 (S ; D-14)** Banc d'échantillon : outil (dossier temporaire du pilote, non versionné) qui décode un à un les films
  de l'échantillon avec le décodeur de la branche, sans écrire dans `data/` ni dans l'archive des films, validé sur 5 films ;
  puis passe complète après la fusion des étapes 3 et 4, mesurée par `diag-precision-film`.
  Banc prêt (2026-12-06, vérifié par le pilote) : `banc/` du scratchpad du pilote, échantillon de 762 matchs (Fiesta 462,
  Slayer 104, CTF 90, Bases 60, KOTH 29, autres 17 ; graine 20261206), validé sur 5 films (3 à 7 s, 0,66 Gio au plus),
  aucune écriture hors du banc (62 523 entrées de `data/` et de l'archive identiques avant et après). Passe complète
  estimée à 1 h, après la fusion des étapes 3 et 4.
  Passe complète faite le 2026-12-06 (vérifié par le pilote) : 762 films décodés, 0 échec ; mesure par
  `diag-precision-film` (HI_1_13_0, joueurs à 30 tirs API ou plus) : Fiesta 70,5 % à 3 pts de bout en bout (3 804 joueurs ;
  20,0 % avant le plan), 75,9 % en isolant les touches, 88,6 % en isolant les tirs ; classique 89,3 % (Slayer 90,7 %),
  touches seules 91,7 %. Tirs film / API médians : Fiesta 0,99 [q10 0,93 ; q90 1,03], classique 1,01.
- [x] **5.1 (S)** Couverture calculée hors Rayon et hors coutures entre armes ; seuils de `sufficient` recalibrés sur le
  témoin classique, publiés dans le document comme aujourd'hui.
  Fait le 2026-12-07 (fusion 629a9cc du décodeur, tests identiques à la référence, vérifié par le pilote) : couverture =
  tirs écrits / tirs comptés des seules armes sans rôle dans `regles.tsv` ; seuils 0,90 et 1,20 (décision du pilote : même
  part de joueurs suffisants en classique qu'avant) ; joueur sans arme ordinaire = non suffisant.
- [x] **5.2 bis** Indicateur par joueur : non publié à part, la somme des parts par arme le donne (règle 18 : pas de
  champ sans lecteur ; LevelUp range par arme, 7.1).
- [x] **5.2 (S ; D-9, D-11)** Indicateur d'approximation dans `shotStats[]`, par joueur et par arme : vrai dès qu'une
  règle ajustée ou un repli entre dans le compte ; la part approximative est publiée.
- [x] **5.3 (S)** L'outil `diag-precision-film` lit les nouveaux champs et sépare les joueurs selon l'indicateur.
- Gate mesuré le 2026-12-07 sur le banc (seconde passe, 762 films, 0 échec, vérifié par le pilote ; joueurs à 30 tirs API ou
  plus) : Fiesta 71,1 % de bout en bout, 76,6 % touches seules, suffisants 74,1 % (2 686 sur 3 804) ; classique 90,5 %
  (exacts 95,2 %, approximatifs 70,0 %), suffisants 94,8 % (1 982 sur 2 441) ; Slayer classique 92,3 %. Cible D-8 de la
  Fiesta `[!]` non atteinte : décision du user D-15 (affichée marquée approximative, cible ouverte). Étape 5 close.
  Le gate `replay-equiv` de l'étape 2 se passe en 6.1 après rebasage : ses références ont été refigées au tag v1.8.0,
  la base actuelle les précède (comparaison sans objet avant).
- Gate prévu : 0.1 donne la cible de la section 0 pour la Fiesta (D-8 : sinon `[!]` avec la mesure) et le témoin classique ;
  tests du décodeur et de l'outil.

### Étape 6 — publication (P)

- [x] **6.1 (P)** Tag v1.9.0 du décodeur et release GitHub qui dit chaque changement de sortie ; montée du `require` dans
  LevelUp, `make tidy`, schéma du document côté web (`replayDocumentSchema.ts`) si un champ change.
  Fait le 2026-12-07 (vérifié par le pilote) : v1.9.0 publiée (schéma 130), puis v1.9.1 (trois règles de code de LevelUp
  sur les sources du décodeur, sortie identique : `replay-equiv` 20 identiques) ; LevelUp exige la v1.9.1. Compteurs à
  l'instant du rejeu web bornés par les totaux du bilan. Gates : `go vet` et `go test ./...` verts, `-tags=integration`
  sur les paquets touchés vert, vitest complet vert (18 017 tests), `tsc -b` vert ; gate du corpus 19 sur 19 au troisième
  passage, après le classement neutre des compteurs neufs (règle du 2026-11-29) et trois écarts de `hits.sufficient`
  acceptés par le user (message du 2026-12-07, bornés à leur valeur ; évaluation d'un correctif au backlog).
- [x] **6.2 (P)** Régénération du parc : **une seule fois, sur go du user** (cuisson en lot = mémoire vive).
  Faite le 2026-12-07 sur go du user (vérifié par le pilote) : binaire de la branche (décodeur v1.9.1), base partagée
  sauvegardée avant ; 1 463 rejeux au schéma 130 dans le dossier partagé, nouvelle empreinte de couches (l'ancienne reste,
  retrait par `levelup replay prune`, geste du user) ; 1 h 10, pic 2,58 Gio, 0 mort mémoire ; écartés : 3 cartes Forge hors
  catalogue, 2 films sans données. Passes dérivées vertes : usage, socles, `backfill-killsource --force` (1 h 15, 1 462 matchs,
  73 968 lignes de tirs par arme, 0 erreur), véhicules, drapeaux, cartes tactiques, coup d'envoi (0 changement).
- [x] **6.3 (P)** Mesure finale par 0.1 sur le parc régénéré : section 0 remplie colonne « Après ».
  Faite le 2026-12-07 (`diag-precision-film` sur une copie de la base). Tient pour l'étape 7 : modes classiques 90,6 %,
  Slayer 92,2 %, armes classiques à 1,5 pt ou moins. `[!]` : Fiesta 70,7 % sous la cible D-8 (décision D-15 : affichée
  approximative) ; touches Fiesta avec `w` 98,97 % pour 99 % (99,79 % par l'effet) ; Needler
  5,0 pts et variante du Bandit 12,7 pts, joueurs tous marqués approximatifs (Fiesta ; CTF des versions 1.11 et 1.12).
- Gate : `go test ./...` et `-tags=integration` sur les paquets touchés de LevelUp ; `npx vitest run src/features/match-replay src/lib/replay --maxWorkers=2` ; CI de la branche verte.

### Étape 7 — branchement dans LevelUp (S ; D-13)

Commence seulement si la mesure 6.3 tient : la précision par arme d'Infinite rallumée sur des chiffres faux répéterait le
retrait de septembre (`registry.go`, capability `weapon_accuracy` remisée le 2026-09-01). Sinon `[!]` avec la mesure.

- [x] **7.1 (S)** Touches par arme et indicateur d'approximation rangés à côté des tirs par arme du film (table de
  `film.weapon_shots`), par la voie `persist` (ADR 0019 ; table append-only et vue `_latest` selon ADR 0026 ; skill
  `db-schema`).
- [x] **7.2 (S)** Les lectures qui servent la précision par arme (Synthèse, détail de session, Escouade) lisent Infinite
  derrière un port, sans comparaison de slug ; Halo 5 inchangé (témoins avant/après sur ses réponses).
- [x] **7.3 (S)** Maquette de l'indicateur « approximatif » sur les trois vues (page HTML simple qui défile), soumise au
  user avant le code ; puis le code web (textes fr et en, jetons de couleur).
  Fait le 2026-12-07 : maquette soumise, variante A retenue (D-17) ; code web (« ≈ » devant la valeur, légende sous la
  carte si une valeur marquée est visible, marque par rôle et par joueur dans l'Escouade). Écart à la maquette :
  l'explication est portée par l'infobulle du graphe, pas par un survol de la valeur ; à vérifier à l'écran par le user.
- [x] **7.4 (S)** Capabilities d'Infinite : `match.weapon.accuracy` et `weapon_accuracy` déclarées, commentaires de
  `capabilities.toml` et `registry.go` réécrits (motif du retrait remplacé par la mesure 6.3).
- [x] **7.5 (S)** Matchs déjà synchronisés : touches par arme remplies depuis les rejeux régénérés en 6.2 (rattrapage
  existant de la passe des tirs par arme, ou rattrapage dédié), sans nouvelle cuisson.
  Rattrapage lancé le 2026-12-08 sur le poste (serveur arrêté, base partagée sauvegardée avant, binaire de la release) :
  1 457 matchs écrits, 587 sans rejeu, 6 sans bilan par arme, 0 échec, 4 min 33 ; 83 484 lignes joueur-arme dont 27,1 %
  approximatives, 9 158 joueurs sur 14 016 à lecture suffisante. Simulation rejouée après : 1 457 déjà en base, 0 à écrire.
- Gate : `go test ./...` et `-tags=integration` sur les paquets touchés ; gardes `archlint` ; `npx vitest run` ciblé sur
  les vues touchées ; vérifications à l'écran groupées pour le user (artefact des vérifications).

### Étape 8 — revue et clôture (F)

- [x] **8.1 (F)** Revue adversariale du diff cumulé (décodeur + LevelUp), une ronde, skill `adversarial-review` + `levelup-revue`.
  Faite le 2026-12-07, trois relecteurs aveugles (serveur : Fable, lentilles écritures et justesse ; décodeur v1.8.0 à
  v1.9.1 : Fable, formules et déterminisme ; web : Sonnet). Aucun P0 ni P1. Six constats recevables, tous P2 :
  - serveur, corrigés dans LevelUp car visibles à l'écran (décision du pilote, sans nouvelle cuisson) : une arme du
    registre à deux identifiants (Bandit) servie en double ; plafond des touches posé sur l'agrégat et 100 % plafonné
    sans marque (désormais plafond par ligne, ligne plafonnée = approximative) ; date fausse d'une entrée de liste datée.
    Un test par correctif, vu en échec puis vert ; témoins Halo 5 inchangés ;
  - décodeur, au backlog (correctif = nouvelle version et seconde régénération, décision du user) : éclats de Marteau
    d'un bot comptés à un joueur ; rapport des doublons sur deux populations ; plasma sans tir écrit non compté.
  Écarté : ordre à égalité de temps par arme dans les compteurs à l'instant du rejeu (sans effet sur le total).
- [x] **8.2 (H)** Entrée `.ai/thought_log.md`, backlog (entrée « précision » mise à jour), `.ai/REGISTRE_REPORTS.md`
  pour tout `[!]`, plan déplacé sous `.ai/archive/` à la clôture.
  Fait le 2026-12-08 : entrée du journal, section « précision » du backlog (état du chantier, entrée des armes à énergie
  traitée), trois lignes au registre des reports (cible Fiesta, constats du décodeur, vérifications à l'écran) ; plan rangé
  sous `.ai/V8.3/` comme les autres plans clos de la 8.3.0. CI de la branche refusée au démarrage par GitHub (erreur interne,
  aucun incident annoncé) : release avancée sur décision du user du 2026-12-08, la CI de la release fait foi.

## 5. Ce qui revient au user seul

L'accord sur la table 0.6 ; le go de la régénération (6.2) ; la maquette de l'indicateur (7.3) ; la fusion vers `main`.

## 6. Reprise de session

Lire ce fichier (cases cochées et résultats sous chaque ligne ; huit étapes depuis D-13), puis `git log --oneline -10` sur `feat/precision-fiesta`
(décodeur et LevelUp), puis `ListAgents`.

## 7. Définition de « clos »

Chaque case statuée ; la section 0 a sa colonne « Après » remplie par 0.1 ; décodeur v1.9.0 publié et monté ; parc
régénéré ; entrée du journal écrite.

## 8. Découvertes

(Correctifs hors périmètre interdits : noter ici, ne pas traiter.)

- 2026-12-06 (0.4) : l'identifiant du MA5K diffère entre le catalogue du décodeur (`filmshell/catalogue.go`, `…e7232c0f`)
  et les films et `weaponLabels` (`…e7232c0b`) ; une jointure sur l'identifiant complet le perd.
- 2026-12-06 (1.2) : la base `feat/v1.8.0` (1b68096) du décodeur est rouge sur 7 paquets, tous des empreintes ou formats
  gelés (`internal/facts/killsource`, `internal/facts/objectives`, `internal/grammar`, `internal/profile`, `internal/source`,
  `replay`, `revision`), vérifié par le pilote sans aucun changement du plan. C'est le travail en cours de la session de la
  v1.8.0 ; non traité ici. Gate des étapes du décodeur jusqu'au rebasage sur le tag v1.8.0 : aucun échec nouveau par
  rapport à cette liste (liste des tests en échec gardée dans le scratchpad du pilote, `base_v180_fails.txt`).
