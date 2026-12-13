# Plan : rejeu 3D sur Hindsight 0.2.x (2026-12-09)

Contrat d'exécution : skill `plan-execution` (+ `levelup-plan`). Plan parent : `.ai/PLAN_REJEU_3D_2026-11-15.md`
(décisions D-14 à D-28 toujours valables, sauf ce que ce plan remplace explicitement).

## Objectif

LevelUp affiche la scène 3D de la version 0.2.x de Hindsight (l'application 3D du contributeur), compilée avec
notre décodeur publié, sans perte de fonction par rapport à la 3D actuelle de la 8.3.0.

Critère de succès observable : sur le bureau, un match ouvert en 3D montre le rendu de Hindsight 0.2.x (étalonnage,
brouillard, ciel, effets d'armes, sons du jeu), avec Seul / Masquer / Mettre en évidence, l'export vidéo avec HUD et
la vue de dessus « Satellite » ; un seul décodeur dans le binaire ; aucune perte au contrôle du parc des rejeux.

## Contexte vérifié (2026-12-09)

- Dépôt du contributeur renommé `llampwall/hindsight` ; versions 0.2.0 et 0.2.1 publiées le 2026-12-08 ; module Go
  toujours `github.com/llampwall/infinite-theater-3d`. Aucune de nos PR fusionnée ni commentée.
- PR fermées le 2026-12-09 : #3, #6, #9 (sujet traité dans sa 0.2.0), #5, #7 (abandonnées : sa 0.2.x prépare tout
  avant l'ouverture). Restent ouvertes : #2, #4, #8, #10, remplacées par ce plan.
- Il garde des COPIES de nos trois briques sous `third_party/` : décodeur (base v1.3.6, schéma du rejeu 150 chez lui,
  130 chez nous en v1.9.4), images de carte et lecteur de fichiers (base v1.0.1).
- Inventaires (annexes `annexes_rejeu_3d_hindsight/`) :
  - `inventaire_decodeur.md` : 38 changements, 11 déjà chez nous, 6 en partie, 19 absents ; rien sur la précision
    par arme.
  - `symboles_decodeur_manquants.txt` : sa scène appelle 28 symboles absents de notre v1.9.4 (`replay` 10,
    `decfilm` 18 ; mode déclaré, `KillCause`, objets de grappin et de grenade, `ScoreTarget`...).
  - `inventaire_images_carte_lecteur.md` : 943 symboles de ses copies images de carte / lecteur absents de nos tags.
  - `mesure_genre30.md` : le message d'équipement (genre 30) n'arrête que 195 trames dans 35 films des versions du
    jeu 1.9 et 1.10, zéro en 1.11 à 1.13.
- Mesure de précision « avant » (parc v1.9.4, 1 463 rejeux) : `Downloads/Scripts/mesures-precision/v1.9.4-2026-12-09/`
  (`resume.txt`, `armes.tsv`, `joueurs.tsv`), outil `diag-precision-film`.
- LevelUp aujourd'hui : `apps/go-api/go.mod` exige `infinite-theater-3d` par `replace` vers le fork
  `JGtm/installation-08 v0.1.2-levelup.2` (commit 14426be3) ; le web prend le paquet de la scène
  `infinite-theater-3d-scene-0.0.0-integration.14426be3.tgz` publié sur une release du fork ; adaptateur Go
  `internal/scene3d` (étiquette `scene3d`).

## Décisions

- **D-1** (user, 2026-12-09) : la 8.3.0 attend la 3D refaite sur Hindsight 0.2.x.
- **D-2** (user, 2026-12-09) : le fork repart de son travail (0.2.x), on n'y remet pas nos anciennes PR à jour.
- **D-3** (user, 2026-12-09, option B) : UN SEUL décodeur, le nôtre publié, qui reprend ses changements. Ses copies
  des images de carte et du lecteur de fichiers restent dans son module : elles deviennent des paquets de son module
  (chemins d'import internes), sans publication dans nos briques et sans toucher à nos fonds 2D.
- **D-4** : le décodeur reprend TOUS ses changements absents ou partiels de l'inventaire (19 + 6) et les 28 symboles
  que sa scène appelle, y compris ce qui ne sert qu'à la 3D et le genre 30 : l'unification exige que sa scène lise
  le même document qu'avec sa copie. Exclus : les traductions anglaises de messages d'erreur et de journaux, et ce
  que l'inventaire classe « sans objet ».
- **D-5** : le schéma du document de rejeu saute à **151** dans la nouvelle version (au-dessus de son 150), pour que les
  documents rangés par son application se régénèrent quand elle passe sur notre décodeur (son serveur ne recalcule
  que si la version rangée est inférieure). La chronique du décodeur l'explique.
- **D-6** : nouvelle version du décodeur = **v1.10.0** (champs neufs, rien de cassé). Une seule montée dans LevelUp
  et une seule régénération du parc pour la 8.3.0 (règle 19).
- **D-7** : base du fork = `hs/main` au commit `eef64907` (après v0.2.1 : il contient le partage d'un dossier de
  données entre deux applications sous verrous de construction, que nous utilisons). Nouvelle branche du fork :
  `integration/hindsight`.
- **D-8** : notre verrou de construction prêté par l'hôte (ancien `2e580f93`) n'est PAS refait : LevelUp utilise ses
  verrous (`internal/buildlock`, un fichier verrou par construction dans `<data>\locks`). L'export de carte n'a plus à
  sortir de sa copie (D-3).
- **D-9** (user, 2026-12-09) : #4 (préparer carte et calque pendant le téléchargement du film) et #8 (un calque Forge
  par carte, quel que soit le mode) sont refaites sur 0.2.x. Les 7 commits de vitesse de la vue (ancienne branche
  d'intégration) ne sont refaits que si une mesure sur 0.2.x montre un gain.
- **D-10** (user, 2026-12-09) : la catégorie de dégât par touche (`damages[].category`) est portée par ce plan, pour
  un **taux de touches à la tête par arme et par joueur**. Publication de la statistique seulement si la concordance
  avec la catégorie de la mort, sur les touches fatales de notre parc, est d'au moins 95 % ; sinon, rapport au user.
- **D-11** (user, 2026-12-09) : la mesure de fiabilité « après » (touché ou pas, par arme et par joueur) est faite par
  ce plan avec `diag-precision-film`, comparée à la mesure « avant » v1.9.4.
- **D-12** : les PR vers le contributeur sont ouvertes chez lui dès qu'elles sont vérifiées (feu vert permanent D-25
  du plan parent) : PR « décodeur publié et copies rangées », PR « entrée pour un hôte », PR #4, PR #8. Les anciennes
  #2, #4, #8, #10 sont fermées à l'ouverture de leur remplaçante. Anglais, en-tête SPDX, ses règles de dépôt.
- **D-13** : tag du décodeur posé par ce plan (délégation des tags de briques), APRÈS avoir prévenu la session qui a
  publié v1.9.4 si elle est encore ouverte. Fusion dans `main` de LevelUp = geste du user seul.

- **D-15** (pilote, 2026-12-09, questions Q1 à Q3 et Q11 de `reprises_decodeur.md`) : aucun canal en double ni
  changement cassant dans le décodeur (promesse v1). Là où son hôte lit un canal que nous publions sous un autre nom
  ou une autre forme (`damages`/`damage`, `actions`/`gestures` et `reloads`, `entityDamages`/`offUnitDamage`,
  `killCauses`/`eliminations`, axes des socles, `EntreeDuDrapeau`), c'est SON hôte qui est adapté dans le fork (B.2),
  à sa frontière de lecture seulement ; ce que son canal porte en plus entre chez nous par AJOUT de champs.
  `ScanFilmPlayerTable` est exposé tel quel ; les plafonds de surface de la façade se relèvent en C.1.
- **D-16** (pilote, Q4) : la reconnaissance d'un film de drapeau reste la nôtre (scripts du film). Son mode déclaré
  est publié mais ne décide pas. Gate de A.4 : sur le parc, compter les films CTF déclarés que nos scripts ne
  reconnaissent pas ; s'il y en a, rapport au user (décision de jeu), sans changer la règle.
- **D-17** (pilote, Q5) : le genre 30 s'ouvre build par build derrière le profil, comme nos genres 13, 27, 93 et 117
  (au moins cinq occurrences, toutes dans une trame fermée au bit) ; un build sans preuve reste fermé et se statue
  `[!]`. Lecture sans champ publié, comme chez lui.
- **D-18** (pilote, Q6, Q7, Q8, Q21) : la catégorie se publie sur `damage[]` et sur `hits[]` (même message source) ;
  une seule montée du schéma des faits pour la piste ; une révision par couche dont la sortie change, posée en A.6 ;
  une seule entrée de chronique 151 qui cite ses numéros 131 à 150.
- **D-19** (pilote, Q9, Q10, Q16) : exclus du décodeur, car son hôte ne les appelle pas : le cache de chunks (variables
  de paquet refusées par nos gardes) et la table `ScoreTarget` (copie d'une table de configuration de l'hôte ; son
  test est adapté dans le fork). Les pings bruts sont publiés tels quels, auteur non tranché.
- **D-20** (pilote, Q12 à Q15, Q17 à Q20) : chaque règle de kills se prouve sur notre parc, oracle = kills par joueur
  de l'API (`match_participants`) ; aucune ligne de kill publiée ne baisse. Un tir sans position ne se dessine pas en
  2D et reste compté. `UsageSummaryRev` monte (us9) et les rattrapages des résumés d'usage et des prises de socle
  entrent dans la séquence de production de C.5. La clé `hinf_spike_grenade` entre au registre d'armes de LevelUp en
  C.1. Commentaires des fichiers repris en français, comme le reste du dépôt. Le témoin A.7.5 se restreint aux
  sections reprises.
- **D-14** (user, 2026-12-09) : l'affichage du taux de touches à la tête (où, sous quelle forme, maquettes) est HORS
  de ce plan : une autre session le prendra. Ce plan livre la donnée (`damages[].category` dans le décodeur, A.3) et
  la mesure de concordance (C.3), rien dans l'interface.
- **D-22** (user, 2026-12-10) : le fork devient PERMANENT. Mesure qui l'a décidé : depuis notre base `eef64907`, le
  contributeur a publié v0.2.2 à v0.2.8 (182 commits, 281 fichiers) sans répondre à nos PR ; fusionnées chez nous, elles
  ne heurtent que sa copie du décodeur (6 fichiers, un seul correctif). Conséquences : on fusionne SES versions dans
  `integration/hindsight` (jamais l'inverse), une fois par version de LevelUp ; ses changements de décodeur sont listés
  par un outil de veille et reportés dans notre décodeur avec crédit ; un test de contrat du fork échoue quand sa scène
  lit un canal absent de notre document ; les PR restent ouvertes chez lui (D-12) sans rien attendre ; l'ADR 0051 est
  amendée en C.1 (le `replace` vers le fork n'est plus provisoire).
- **D-23** (user, 2026-12-10) : ses versions v0.2.2 à v0.2.8 entrent dans ce plan, donc dans la 8.3.0 (étape B.2 ter),
  avec son correctif de décodeur (grenades de distributeur liées à leur détonation dans un film de matchmaking :
  fenêtre de suppression 66 ms -> 250 ms, son commit `aad49ba3`) reporté dans notre décodeur.
- **D-24** (user, 2026-12-10) : la scène reste APPELÉE DE L INTÉRIEUR du serveur de bureau de LevelUp, comme avant (option
  « programme à côté » refusée). Fait qui l a posé : depuis sa 0.2, sa couche serveur (134 fichiers, 24 000 lignes, les 94
  adresses `/api` que sa page 3D interroge) vit dans `cmd/infinite-theater-3d`, en `package main` ; ses bibliothèques
  (60 000 lignes) sont sous `internal/`. Le plan supposait un paquet `internal/server` : il n existait déjà plus à
  `eef64907`. Conséquence : B.3 sort sa couche serveur dans un paquet importable de notre fork, en limitant le coût des
  fusions de ses versions (D-22) ; la méthode est fixée par une sonde (B.3, item 0).
- **D-25** (user, 2026-12-10) : #8 (un calque Forge par carte, quel que soit le mode) est ABANDONNÉE, sur la mesure de B.4 :
  premier match d une carte ouvert environ 4 s plus tard, calque un tiers plus lourd à chaque ouverture, gain net
  d environ 1,4 s sur trois modes. Amende D-9 ; aucune PR #8 chez le contributeur.

## Pistes et chemin critique

Chemin critique : **A (décodeur v1.10.0)** → B.3 → C. La piste B.1 tourne en parallèle de A.

| Piste | Worktree | Branche |
|---|---|---|
| A. Décodeur | `Downloads/Scripts/halo-infinite-film-decoder-wt-hindsight` | `feat/reprises-hindsight` depuis `main` = ed2b8b0 (v1.9.4) |
| B. Fork | `Downloads/Scripts/installation-08-wt-hindsight` | `integration/hindsight` depuis `eef64907` |
| C. LevelUp | `Downloads/Scripts/LevelUp-wt-3d-hindsight` | `feat/rejeu-3d-hindsight` depuis `release/v8.3.0` |

Caches dédiés : `GOCACHE=%LOCALAPPDATA%\go-build-hindsight-<piste>`, nettoyés à la clôture de chaque piste
(`scripts/disk-hygiene.ps1 -Lot hindsight-<piste> -Apply`). Aucune jonction dans aucun worktree.

## Piste A : décodeur v1.10.0 (lourd)

Modèle : Sonnet par lot ; revue adversariale (Sonnet) par lot sur A.2 et A.3 (algorithme de kills).

- [x] **A.0** (Fable) Liste fermée des reprises : `annexes_rejeu_3d_hindsight/reprises_decodeur.md` (34 lignes en
  lots A.1 à A.5). Gate tenu : lignes 25 / 25, symboles 28 / 28. Constats intégrés au plan (D-15 à D-20) : son hôte
  compile contre notre v1.9.4 avec environ 200 erreurs, au-delà des 28 symboles (champs, signatures) ; quatre canaux
  existent chez nous sous un autre nom ; les étiquettes de la mêlée d'abordage ne changent ni les touches ni la
  précision (ces effets sont déjà « mêlée » dans `damageeffects/data/effects.tsv`, vérifié), seulement la cause et
  l'icône d'un kill ; le genre 30 n'apporte rien hors des 35 vieux films, l'usage d'équipement des versions 1.11 à
  1.13 se lit sur l'objet porté.
- [x] **A.1** Lot « fil des morts » : `killicon/data/rules.tsv` (grenade à pointes avec clé d'arme, Scrap Cannon,
  mêlée d'abordage, lance-grenades du Falcon) et les étiquettes de dégâts. Fait (commits 59458f2, 4a0d5ee de
  `feat/reprises-hindsight`) ; `killsource.Rev` monte à `killsource-2026-12-09` (les tables sont dans son périmètre) ;
  `go test ./...` vert selon l'agent, tests ciblés killicon, damagetag, killsource, types rejoués verts par le pilote.
  La clé `hinf_spike_grenade` est absente du registre d'armes de LevelUp (vérifié) : C.1 l'ajoute (D-20).
- [x] **A.2** Lot « kills » : index de joueur déplacé, joueur à deux index, source coéquipier de la victime
  (`facts/killsource`), `replay.KillCause`, carte gamertag du fil vers xuid. Fait (commit b08f4c0) : nouvelle origine
  `source-autre-joueur`, `Result.FeedXUIDs`. Preuve sur le parc (annexe `mesure_a2_kills.md`) : 1 462 films décodés,
  +123 lignes de kills dans 94 films, aucune ligne perdue, aucun joueur plus loin de l'API (écart total 3 802 -> 3 679
  sur 14 289 joueurs appariés). Règle du second indice gardée bien qu'aucun film du parc ne la déclenche (portage
  fidèle, test synthétique). `replay.KillCause` et son option passent en A.6 (champ du document). Les trois fixtures
  rouges avec données (révision killsource montée en A.1) se refigent en A.6. Revue adversariale lancée sur A.1 et A.2.
  - [x] **A.2 revue** Revue adversariale de A.1 et A.2 (Sonnet) : fusionnable, aucun P0 ni P1, portage identique au
    code du contributeur. À traiter avant le tag (branche `fix/revue-a2`, reprise dans `feat/reprises-hindsight` après
    A.3) : P2-1 la source de la victime au paquet admet tout tag catalogué (40 sous 0x10000) alors que deux seulement la
    justifient : ventiler les lignes gagnées par tag sur le parc, puis restreindre si un tag non justifié apparaît ;
    P2-2 et P3-1 règles du joueur déplacé et gardes de la source d'un autre joueur sans test de comportement (tests
    prouvés par mutation) ; P2-3 texte « coéquipier » inexact (la règle ne lit aucune équipe). P3-2 `OriginOtherSource`
    absent de la façade : à exporter en A.6. P3-3 `hinf_spike_grenade` : déjà en C.1.
    Fait sur `fix/revue-a2` (6eeb325, 1a0c101, d6e4b5e ; tests killsource rejoués verts par le pilote, empreinte
    inchangée) : P2-2, P3-1, P2-3, commentaires de P2-1. La garde « tueur de l'état de mort = tueur du fil » est
    redondante avec l'appariement exact : gardée comme défense (portage fidèle, coût nul ; décision du pilote). Reste
    la mesure P2-1 (test `research` `TestVentilationSourceVictimeParTag`), à lancer quand A.3 a fini de lire le parc ;
    cet outil se retire à la clôture du plan s'il n'a plus d'usage.
    Mesure P2-1 faite (annexe `ventilation_p21_tags.md`, 1 462 films) : tags faibles retenus `0000005f` (84 lignes),
    `0000d627` (13), `0000d57e` (ARME, 10), `00000027` (DEGAT_GLOBAL, 2), `0000b2a5` (INCONNU, 1). Décision du
    pilote : sous 0x10000, seuls `0000005f`, `0000d627` et les classes ARME ou GRENADE sont admis (au plus 3 lignes
    perdent ce repli) ; correctif confié à l'agent de la cause des kills, commit à part.
- [x] **A.3** Lot « grammaire » : genre 30 lu en entier (les deux largeurs « INFERRED » vérifiées par libfilmshell
  quand il la porte, sinon marquées dans la chronique), catégorie de dégât gardée (`damages[].category`), dégâts
  d'entité sans piste de vie. Le genre 30 se juge sur TOUT le rejeu, pas seulement sur les touches (user,
  2026-12-09) : avant d'écrire le lot, lire `.ai/archive/V7.5/REFERENCE_CANAUX_EQUIPEMENT_2026-09-09.md` et dire
  comment l'activation d'équipement est lue aujourd'hui sur 1.11 à 1.13 (genre 93 ou autre). Gate du lot : sur les 35
  films touchés (annexe `mesure_genre30.md`), comptes de CHAQUE section du document (tirs, touches, morts, gestes,
  usages d'équipement, objectifs, actions de score) avant et après ; trames arrêtées sur le genre 30 = 0 ; aucune
  section ne baisse. Dès que le commit qui publie la catégorie est sur la branche : prévenir le chantier précision
  (il lit la catégorie pour le Disrupteur et le Crémateur), sans attendre la fin du lot. Lectures du parc : une à la
  fois, un film à la fois (deux lectures du chantier précision tournent en parallèle).
  Rendu de l'agent (mesure en annexe `mesure_a3_grammaire.md`, 35 films de 1.9 et 1.10 et 20 récents) :
  - [x] 5, catégorie : c023896, `category` sur `damage[]` et `hits[]`, `grammar.Rev` grammar-2026-12-09, faits en
    schéma 36. Concordance avec la catégorie de la mort sur les touches fatales : 92,3 % (35 films anciens), 99,0 % (20
    récents). Chantier précision prévenu le 09/12.
  - [x] 8, tir tronqué : edb1b3b ; 0 tir tronqué sur 190 698 tirs des 55 films, aucun effet sur le parc.
  - [!] 4, genre 30 : sa lecture ne se ferme au bit que sur 3 trames sur 543 (1.10 : 3 sur 500 ; 1.9 : 0 sur 43) ; la
    règle D-17 n'est tenue sur aucun build, aucun build n'est ouvert. Le mécanisme porté en edb1b3b, sans effet sur
    aucun build, est retiré (règle du code mort ; décision du pilote) ; la mesure reste dans `FORMAT.md` et la chronique.
    Les 1.9 et 1.10 continuent de s'arrêter sur ce message comme en v1.9.4 (aucune section ne baisse : vérifié sur les
    55 films). L'écart avec la mesure de l'étape 0 (195 trames) vient de la méthode de la première mesure (déduit).
  - [~] 34a, `entityDamages[]` : tranché par D-15 (l'agent l'a cru ouvert) ; son hôte est adapté à `offUnitDamage[]`
    en B.2 (`Ent` <- `slot`, `By` <- `by`, `Src` <- `effect`). À vérifier en B.2 : sa scène lit-elle les messages
    sans unité blessée, que `offUnitDamage[]` ne publie pas.
  - Gate : `go test ./...` sans données vert sauf `TestDocumentShapeMatchesGolden` (golden refigé en A.6) ; sections
    des 55 films identiques avant/après. Reste : `go test ./...` AVEC données (attend la fin de la lecture du chantier
    précision), revue adversariale de A.3.
  - [x] **A.3 revue** (Sonnet, une ronde) : fusionnable, aucun P0 ni P1 ; lecture des 4 bits vérifiée à la même place et
    largeur que l'ancien saut, faits en 35 refusés et refaits. Décisions du pilote, correctifs confiés à l'agent du lot
    A.4 (même worktree, commit à part) : P2-1 une touche faite de plusieurs messages au même instant prend la PREMIÈRE
    catégorie non nulle du groupe (aujourd'hui celle du premier message, selon l'ordre du film) ; P2-2 tests de l'unité
    du tir tronqué prouvés par mutation ; P2-3 un tir tronqué avec unité entre dans `shots[]` sans arme : accepté (le
    tir a eu lieu, 0 cas sur le parc) et dit dans la chronique et la dérogation des feuilles. P3-1 `category` dans
    `FORMAT.md` : en A.6. P3-2 concordance de la catégorie ventilée par build (1.9 et 1.10 contre récents) : mesurée
    le 09/12 sur tout le parc (1 552 films lus, 71 sans faits cuits, 8 refusés). Morts dont la touche fatale est
    appariée, catégorie de la touche égale à celle de la mort : 1.13 97,4 % (96 119 / 98 635), 1.12 96,5 %, 1.11
    91,2 %, 1.10 90,9 %, 1.9 88,7 % (221 morts) ; 1.8 et avant : aucune touche appariée, donc aucune catégorie posée
    (rien de faux). Tir à la tête vu par la mort et retrouvé par la touche : 98,6 % en 1.13, 81,5 % en 1.11, 62 % en
    1.10 ; l'écart vient surtout de touches sans catégorie (`None`), jamais d'une autre catégorie posée à tort. Premier
    écart en 1.13 : 1 136 morts « mêlée silencieuse » dont la touche ne porte rien (la mort par derrière n'est pas
    marquée sur la touche). Conséquence pour C.3 : un taux de tirs à la tête par arme n'est juste que sur les builds
    récents ; C.3 décide sur le parc régénéré.
- [x] **A.4** Lot « mode et score » : mode déclaré (`decfilm.DeclaredMode`, `DeclaredModeOf`, constantes de mode,
  `DeclaredMatchInfo`, `DotationDeDepart`), `replay.ScoreTarget`, `AttachScoreTimeline`, `GardesDuMode`.
  Fait (9c1b000, 1c741c6 ; genre 30 retiré en edadbbd ; correctifs de revue de A.3 en a381221 ; instrument de
  concordance par build en b69b7c0). `go test ./...` sans données rejoué par le pilote : seul rouge
  `TestDocumentShapeMatchesGolden` (A.6).
  - [x] 9 et 10 : mode déclaré (options de la variante du film ; la catégorie de variante n'est pas dans le film) ;
    20 symboles ajoutés à la façade `decfilm` (plafond relevé en C.1).
  - [~] 37a verdict : nos scripts couvrent déjà le drapeau sans rafale (`verdict_de_mode_scripts_test.go`) ; [x]
    `GardesDuMode` ajouté seul, sans changer de verdict (test).
  - [!] 38a : table `ScoreTarget` exclue (D-19).
  - [x] 27 : `AttachScoreTimeline` public, `ScoreInput.NoTeams` et `Slots` par ajout ; la table d'index des joueurs
    se lit aussi sans fil des morts quand le roster de l'appelant nomme des joueurs (changement de sortie possible par
    défaut : à vérifier par le gate avec données et les goldens en A.6).
  - `decfilm.ObjectiveTypeVip` (exporté chez lui, hors liste) : décidé en B.2 selon la compilation de son hôte, ajouté
    avant le tag s'il le faut.
  - [x] Gate D-16 sur le parc : `TestModeDeclareContreScriptsDuFilm` (`decfilm`, étiquette research), passé le 09/12 :
    1 629 films lus (2 au premier morceau illisible), mode déclaré slayer 812, drapeau 270, bases 95, roi de la colline
    76, oddball 30, aucun 346. Drapeau déclaré sans être reconnu par nos scripts : 0 ; reconnu par nos scripts sans être
    déclaré : 0. Rien à rapporter au user.

  Mesures sur le parc en attente (une à la fois, après la ventilation P2-1 lancée à 14:23 et le créneau du chantier
  précision) : gate D-16 ; concordance par build (`TestConcordanceCategorieDegatCategorieMort`, 35 films anciens et 20
  récents) ; `go test ./...` avec données (`-p 1`) sur la tête de la branche après A.5.
- [x] **A.5** Lot « 3D » : pings, grenades de distributeur, poussées d'objet (`ObjectKnockback`), grappin
  (`GrappleItem`), `GrenadeItem`, `EquipmentPadDTO`, `PlayerAction` publics, identifiant de type et hauteur des zones,
  `ScanFilmPlayerTable`, et le reste de la liste A.0.
  Rendu (17 commits de 72a8a7d à 07195d9 et deux commits d'empreintes, sur `feat/reprises-hindsight`) :
  - [x] 6, 7, 11, 12, 13, 15, 16, 17, 18, 19, 20, 36a. Ligne 7 : tout enregistrement de tir est un tir de `shots[]`,
    avec sa source de position `ps` ; un tir `ps=none` est posé en (0,0) et ne se dessine pas (C.1 : le rejeu 2D de
    LevelUp l'écarte du dessin, D-20). Un tir « ambigu » est celui d'un joueur à deux slots : il va au slot du même joueur
    le plus proche dans le temps, aucun changement de tireur. Le bilan des tirs par arme compte depuis les événements de
    tir et la numérotation, pas depuis `shots[]` : la précision par arme ne bouge pas par cette ligne (déduit, code lu ;
    la mesure après du chantier précision le confirmera).
  - [~] 14 : déjà couverte (une commande se rattache au siège du roster sans place lue dans les tirs ; test b126a73).
  - [x] 21 en partie : bouclier et santé d'un point de piste pris au dernier enregistrement de la trame. [!] le reste
    (vitalités sans position, colonnes de vitalité du plein débit) : demande un nouveau scan et un nouveau canal de
    faits, hors d'une reprise ; son hôte lira `vitals[]` (B.2) ; décision du pilote. Deux sources du bouclier
    (`vitals[]` et points de piste) gardées.
  - [!] 25 : exclue (D-19).
  - [~] 31b : D-15, son hôte adapté à `gestures[]` et `reloads[]` en B.2 ; un champ qui manquerait se voit au contrôle
    de compilation de son hôte, avancé avant A.6.
  - Façade `decfilm` inchangée ; symboles ajoutés à `replay` et `types` listés dans le rendu de l'agent (plafonds en C.1).
  - Faits : un fichier de faits en schéma 36 écrit plus tôt sur cette branche n'est plus lisible (complément étendu) ;
    36 n'a jamais été publié, une seule montée pour la piste (D-18) tient.
  - Mesure : `TestBilanDesCalquesParFilm` (research, deux lancements branche et ed2b8b0, diff des lignes `film`).
    Faite le 09/12 sur tout le parc (1 560 films, 71 sans faits cuits, 0 refusé ; v1.9.4 à ed2b8b0, branche à 4aa09e7
    avec l'auteur du geste par l'unité ; sorties dans le scratchpad `bilan/`). Totaux qui changent, tous les autres
    calques identiques en nombre : `shots` +66 444 (+2,0 %, tous à position estimée : tenue 31 504, interpolée 28 597,
    plus proche 5 502, dernière 51, aucune 791, ligne 7) ; `grenades` +2 501 (+1,4 %) ; `grappleLines` +172 ;
    `padCandidates` +31, `padPickups` +151, `weaponPads` +8 ; calques neufs `pings` 25 111, `objectKnockbacks` 3 448,
    `padCandidatePicks` 1 721. `gestures` inchangé (245 717) : le correctif de l'auteur change des attributions, pas
    des nombres. 1 557 lignes de film sur 1 560 diffèrent (les calques neufs).
  - Découvertes : glissade et accroupi déduits des pressions de commande avec cinématique dans sa copie, absents chez
    nous et hors de la liste ; ordre de `tracks[]` (début puis slot) chez lui ; les deux à voir au contrôle de
    compilation de son hôte.
  - Intégration (pilote, 09/12) : `fix/revue-a2` et `feat/backlog-decodeur` fusionnées dans `feat/reprises-hindsight`
    (9dde6b8, 0f544d4) ; `go test ./...` sans données et `go vet -tags research` rejoués : seul rouge
    `TestDocumentShapeMatchesGolden` (A.6). Contrôle avancé de compilation de son hôte contre la branche lancé (A.7
    point 4 avancé) pour voir avant A.6 un contenu qu'il lirait et que nous ne publions pas.
  - Contrôle de compilation de son hôte contre la branche (0f544d4) : 48 erreurs (30 de production, 18 de tests), aucune
    hors de la liste fermée. 24 de nom ou de forme (`damages`/`damage`, `Src`/`effect`, `By` en pointeur,
    `entityDamages`/`offUnitDamage`, `actions`/`gestures` et `reloads` par `place`, axes des socles en tranche) :
    adaptés dans son hôte en B.2. Contenu absent, décisions du pilote :
    - cause de chaque kill (`killCauses[]` : classe, catégorie, source) : son 3D en tire le fil des morts et l'icône
      d'arme ; `eliminations[]` ne la porte pas. AJOUTÉE avant le tag (ligne 31a, D-15 « ce qu'il porte en plus »),
      avec `decfilm.ScanFilmPlayerTable`, `FilmPlayerTable` (oubliés en A.5, la façade n'était pas « inchangée » par
      choix) et `decfilm.OriginOtherSource` (P3-2 de la revue de A.2). FAIT : 04a7b41 (`killCauses[]` omis quand
      l'hôte n'en fournit pas, sortie identique sinon ; façade +3 symboles), 0257fd2 (tags faibles restreints, P2-1) ;
      suite rejouée par le pilote, seul rouge le golden de forme (A.6). Décisions du pilote : `ScanFilmPlayerTable` de la
      façade lit la table aux listes de la session (le garde-rail de la grammaire interdit la lecture brute ; il ne compte
      plus la déclaration de la façade comme un appel) ; causes dont le tueur est un bot écartées comme chez lui ; pas de
      bloc de couverture pour `killCauses` (aucun lecteur).
    - ouverture du calque du drapeau par le mode déclaré (`EntreeDuDrapeau` à quatre arguments) : PAS d'ajout (D-15,
      D-16) ; son hôte appelle `EntreeDuDrapeauAvecScripts` en B.2. Il diverge de lui seulement quand mode déclaré et
      scripts divergent, ce que le gate D-16 compte et rapporte au user.
    - dégâts sans unité nommée : abandonnés en B.2 (son viewer ne les dessine pas, `docs/EVENT-DROPS.md` chez lui).
    - B.2 : son schéma web strict refuse nos 23 clés racine qu'il ne connaît pas (badge rouge, document servi) ; à
      ouvrir dans son schéma. `Label` : forme à vérifier en B.2.
- [x] **A.5 bis** Fusion de la branche `fix/precision-v110` du chantier précision (accord du user du 2026-12-09 :
  trois correctifs de précision par arme dans la même v1.10.0, une seule régénération) dans `feat/reprises-hindsight`,
  quand ce chantier la déclare prête (tests, archlint sous GOWORK, revue, gate du corpus sans PERTE). Si elle n'est pas
  prête à l'ouverture de A.6, décision avec ce chantier : attendre ou version suivante. Dépendance (message du
  chantier précision, 2026-12-09) : sa règle des tourelles lit le tireur de chaque rafale décidé par
  `replay/tirs_par_place.go`, que A.5 ligne 14 modifie ; il mesure donc APRÈS cette fusion, sur la branche qui porte
  A.5. Lecture du parc : deux lectures ont tourné en même temps le 09/12 vers midi (son étape 0 et le gate de A.3) ;
  désormais il annonce chaque lecture et attend que la nôtre soit finie.
  Fait le 09/12 : le chantier précision la déclare prête (8aa32c4 : replay-corpus-gate sur 19 témoins annoncé « 0 perte, 0
  changement », passage NUL, voir A.7.3 ; mesure du doute sur 4 films anciens) ; fusionnée sans conflit (641cc40) ; suite sans données rejouée par
  le pilote, seul rouge le golden de forme. Sa branche ne montait aucune révision de couche : A.6 les monte. Son rouge
  connu côté LevelUp (`TestContractFixturesMatchCommitted`) est couvert par C.2.
- Mesures du parc (chaîne lancée à 16:21 depuis le worktree détaché `-wt-mesures` à 2e6688d) : concordance de la
  catégorie par build (P3-2 de la revue de A.3), gate D-16 (mode déclaré contre scripts), sondes du backlog (A.5 ter
  points 3, 5, 6, 7, 8). Les instruments lisent la carte des faits cuits du parc sans exiger le schéma courant (2e6688d).
  A.6 lancé en parallèle, sans lecture de films.
- [x] **A.5 ter** Section 3 du backlog (« Décodeur de film », 5 entrées) versée dans cette version : décision du user du
  2026-12-09, rapportée par la session du plan du 8 décembre et confirmée par le user dans cette session le même jour,
  cohérente avec sa D-23 (une version pour ces entrées) et la règle 19 (une régénération).
  Verdicts de son étape 0 : `.ai/annexes_backlog_1208/etape0.md` (§ 0.3 à 0.5). Worktree et branche dédiés
  (`halo-infinite-film-decoder-wt-backlog`, `feat/backlog-decodeur`, depuis `feat/reprises-hindsight` après A.3), fusionnés
  avant A.6. Lectures du parc annoncées et une à la fois. Sonnet par item.
  1. N° 41 : chaîne dont le hachage vaut `0x8d9d0ac5` (même fonction que les 50 noms trouvés), cherchée dans les chaînes du
     jeu installé et les dépôts de Den, jamais devinée ; sans preuve `[!]` avec la liste des sources lues.
  2. N° 44 (1) : fenêtres de la cause de fin de vie en millisecondes, entrées tolérées de LevelUp retirées
     (`archlint/no_seuil_en_images_go_test.go`, en C.1 à la montée).
  3. N° 44 (2) : `deathsWithoutLife` instruit sur les deux témoins.
  4. N° 44 (3) : vitesse mesurée appariée au repos (v1.9.4 contre la branche).
  5. N° 44 (4) : le film sans victime retrouvée, instruit.
  6. N° 44 (5) : les deux cas `unknown` de fin de vie lus dans la grammaire.
  7. N° 40 : gestes sans joueur (1 848 sur 357 films selon l'étape 0) : cause instruite, attribution seulement sur preuve.
  8. N° 42 : règle « unité vers piste » (victime d'une touche) : trois lecteurs de production en dépendent ; cause des 13 %
     instruite, correctif sur preuve. À coordonner avec A.3 (touches) et le chantier précision.
  9. N° 43 : portages du drapeau, écart sync contre document sur au moins 10 films : cause cherchée dans la grammaire.
  Chaque point corrigé sur preuve ou `[!]` avec la mesure. Revue adversariale du diff, une ronde (Sonnet).
  Premier rendu (branche `feat/backlog-decodeur`, worktree `-wt-backlog`, base b69b7c0) :
  - [!] 1 : nom introuvable ; chaînes de tous les tags des modules `deploy/any`, `pc/globals`, `ds/globals` (environ
    520 000), dépôt libfilmshell complet, 1,1 million de combinaisons de préfixes et suffixes : aucune ne vaut la cible.
    L'exécutable du jeu est refusé en lecture par Windows (paquet du Store) : aucun droit modifié. Dernière source
    (user, 2026-12-09) : les chaînes du projet Ghidra du jeu (juin 2026) du poste, extraites en lecture seule après les
    lectures du parc. Rien trouvé = entrée CLOSE définitivement (retirée du backlog, notée « abandonnée, sources
    épuisées » au registre des reports, sans condition de reprise) : décision du user du 2026-12-09, pour ne plus y revenir.
    Fait le 09/12 : fonction vérifiée sur 148 noms connus (MurmurHash3 32 bits, graine 0, minuscules) ; export C du
    projet Ghidra (5,5 millions de chaînes) et base du projet (7,2 millions de plus), ASCII et UTF-16, découpes et
    préfixes de famille : aucune chaîne ne vaut la cible. Entrée retirée du backlog, registre marqué « abandonnée,
    sources épuisées », sans condition de reprise.
  - [x] 2 : 6193ee0, fenêtres en millisecondes, sortie identique au pas de 33 ms ; tombent à la montée (C.1) les deux
    dernières entrées de `allowlistSeuilEnImages` (`deathCounterWindowFrames`, `eliminationDeathWindowFrames`) et
    le commentaire qui les annonce.
  - Sonde `TestRestesDuBacklog` (0e980c2, étiquette research) passée le 09/12 sur 1 552 films. Défaut vérifié : elle
    décode sans le tableau des scores (entrée `Score` de l'hôte), donc sans calque des éliminations ni compteur de
    morts ; ses comptes des points 3, 5, 6 et son témoin du point 8 sont vides (`aucun calque d'eliminations` sur
    1 552 films sur 1 552). Points 3, 5 et 6 repris sur les rejeux déjà générés (qui ont reçu le tableau des scores),
    sans lire de film ; témoin du point 8 refait sur le fil des kills (branche `feat/sonde-temoin-gestes`), passe
    ciblée après le créneau du chantier précision.
  - Mesure sur les 1 463 rejeux générés (`couches-e74c24efa2a3`, cuits le 09/12 avec le tableau des scores ; programme et
    tableaux par film dans le scratchpad `rejeux_cuits/`), vérifiée :
    - 3 : `deathsWithoutLife` > 0 sur 125 films (1 sur 101 films, 2 sur 18, 3 sur 5, 9 sur `52fc79ef`), 161 morts au
      total, toutes builds de 1.8 à 1.13 ; les « deux témoins » du backlog ne sont pas un cas isolé.
    - 5 : 9 films à éliminations sans aucune victime, tous anciens (1.11 : 7, 1.12 : 1, 1.10 : 1), aucun en 1.13 ;
      141 023 éliminations sur 144 749 ont une victime.
    - 6 : 149 vies `unknown` avec ligne au tableau des scores sur 51 films (1.13 : 32 ; 1.10 : 71 ; 1.11 : 40), les
      4 070 autres sont sans ligne (bots, vies sans nom). Deux signatures lues dans les documents : vie finie avant le
      coup d'envoi, horloge arrêtée à 600 s (`3372e7eb`) ; vies finies ensemble horloge arrêtée à 0 en fin de manche
      (`443426df`, 33 vies). Le document ne marque aucune prolongation.
    - Gestes : les documents confirment 227 692 gestes lus et 1 848 sans joueur (v1.9.x) ; la sonde, au décodeur de la
      branche, en compte 268 844 et 4 181 : écart de sortie à expliquer par le rapport des couches (A.5) avant le tag.
      Expliqué le 09/12 : le rapport des couches donne 245 717 gestes publiés en v1.9.4 comme sur la branche ; l'écart
      vient des corpus et des comptes (rejeux générés plus anciens, sonde qui compte aussi copies et gestes sans
      joueur), pas d'un changement de sortie de cette version.
  - [!] 3, 5, 6 : instruction ciblée le 09/12 (sondes `corps` et `victimes-bis`, a37d0d5, sur 15 films) sans cause
    établie : l'instrument refait le tableau des scores depuis le rejeu généré, mais la lecture ne l'a pas apparié
    (« tableau des scores absent » ; diagnostic ajouté en 5eaf79e). Pistes lues dans le code ou les rejeux, non
    prouvées : 3, montée du compteur hors fenêtre de 165 ms ou entre deux vies ; 5, fil des kills non lu et table des
    actions de score absente sur ces builds anciens (vérifié sur `0d0bc019`) ; 6, une vie ne passe en `roundEnd` que
    si une raison de fin de corps est lue (`tracks_cause_de_fin.go`), absente sur `3372e7eb` (vérifié). Arrêt décidé
    par le pilote : volumes faibles et publiés tels quels par la couverture (3 : 161 morts sur environ 155 000 vies ;
    5 : 9 films anciens, aucun en 1.13 ; 6 : 149 vies, 32 en 1.13), aucune règle prouvée ; mesures ci-dessus.
  - [!] 7 : 4 181 gestes avec unité lisible mais sans joueur (1.13 : 3 338). Cause lue dans la grammaire
    (`gestes.go`, `lireJoueurDuMessage`) : l'index de joueur n'est écrit que pour un humain ; l'absence est la signature
    d'un auteur non humain. Parmi ceux dont la piste est retrouvée, 89 % retombent sur un bot (0,02 % pour les gestes
    avec joueur) ; 0 geste sans joueur sur 732 films sans bot (étape 0). Pas d'attribution : aucun témoin indépendant
    et aucun lecteur de production d'un geste de bot (règle 18). Reste non instruit, noté : 2 456 gestes sans joueur
    ni piste, surtout des mêlées en 1.13 (1 511), dont l'unité semble ne pas se lire comme celle du lancer (déduit).
  - [x] 8 : désaccord de la règle « unité vers piste » avec l'index du geste mesuré à 4,3 % (1.13 : 3,8 %), concentré
    (853 films sur 1 492 à 0 %, 54 au-dessus de 20 %) et stable par film (la paire la plus fréquente porte 71 % des
    désaccords) : erreur de correspondance par joueur et par film, côté non tranché. Les 13 % de l'étape 0 étaient un
    seul film. Passe ciblée avec le fil des kills pour témoin (228e492, 54 films à plus de 20 % et 20 films à 0 %, le
    09/12) : parmi les mêlées en désaccord suivies d'un kill dans la seconde, le tueur est le propriétaire de la piste
    (la règle) 277 fois, l'index du geste 1 fois, ni l'un ni l'autre 222 fois ; contrôle sur les accords : auteur 1 102,
    autre 857 (témoin faible, asymétrie nette). Lecture déduite : sur ces films, c'est l'index de joueur publié pour le
    geste qui est faux, pas la règle ; sortie publiée touchée (`gestures[]`). Matrice complète des paires sur 5 films
    (4dd0c0f, vérifiée) : l'index du geste est une numérotation propre au film, ni l'index de roster ni toujours la
    place. Place de l'arrivant lue dans le geste exacte en 1.13 (0762ae7c, 6d7c93b3, 58801bc5, 0ae53571), fausse en
    1.11 ; compactage par les vacants juste sur 1 film 1.11 sur 4 : les deux règles `[!]`. Décision du pilote : l'auteur
    d'un geste se lit par l'unité de l'en-tête (occupant de la piste), comme la victime d'une touche ; sans piste,
    l'index du message ; réassignés comptés dans la couverture ; schéma de faits 36 étendu sans nouvelle montée.
    Fait : f4a7bcf (lecture par l'unité, test `TestLAuteurDUnGesteEstLOccupantDeLaPisteDeSonUnite`, champ
    `coverage.gestures.reassigned`), fusionné dans `feat/reprises-hindsight` (4020158), empreintes et goldens refigés à
    révisions constantes, `FORMAT.md` et chronique v151 (4aa09e7) ; `go test ./...` sans données vert (38 paquets).
    Effet sur le parc mesuré par le rapport des couches.
  - [x] 4 : benchmark apparié (237c8b3), machine au repos le 09/12 à 23 h, 10 tours alternés v1.9.4 contre la branche
    (production à f4a7bcf) ; `comparer.sh` lisait l'horodatage d'un journal à la place de la mesure, corrigé en
    `comparer2.sh` (scratchpad `backlog/vitesse/`). Médianes : bobine longue `000d5950` 209,7 ms contre 216,5 ms
    (+3,2 %, plages 207-214 et 213-220), bobine courte `e5adf7b2` 33,3 ms contre 33,7 ms (+1,2 %, dans le bruit) ;
    branche plus lente sur 17 paires sur 20. Coût attribué aux calques ajoutés (pings, objets poussés, tirs à
    position estimée), déduit ; aucun correctif.
  - [!] 9 : le décodeur ne peut pas comparer seul (entrées de l'hôte). Commande `levelup diag-portages` écrite
    (commit 271be1af86 sur `feat/rejeu-3d-hindsight`, worktree `LevelUp-wt-3d-hindsight` ; appelle la même chaîne que
    la passe réelle, sur des copies des bases ; gates build, vet, tests et archlint verts selon l'agent). Lancée le 09/12
    sur les 10 films (copies des bases, rejeux `couches-e74c24efa2a3`, décodeur de la branche) : 8 films d'accord pour
    chaque joueur (un écart de 561 ms) ; `1af26997` : 20,8 s de portage dans le document hors de toute vie nommée,
    absentes du sync (hypothèse déduite confirmée) ; `3efe4592` (27 joueurs) : 6 joueurs à 0 au sync et de 3,9 à 100 s
    au document, dans leurs vies. Limite : le sync vient du décodeur de la branche, le document de v1.9.x ; l'écart de
    `3efe4592` est à refaire contre un document cuit par la même version avant d'en tirer une cause (instruction
    ciblée avec les points 3, 5, 6). Piste déduite du code : le temps « non situé » ne masque pas un portage ; l'écart
    serait le portage hors de toute vie nommée. La sonde `portages` (a37d0d5) n'a pas pu comparer `3efe4592` (même
    défaut de tableau des scores que les points 3, 5, 6). Classé `[!]` : cause confirmée pour `1af26997` (portage hors
    de toute vie nommée, non corrigé : aucune règle ne nomme un porteur sans vie) ; `3efe4592` se recompare à version
    égale par `diag-portages` après la régénération du parc (C.5), sur les mêmes 10 films.
- [x] **A.6** Schéma 151 (D-5), entrée de chronique, révisions de couches, goldens, `FORMAT.md`.
  Fait (8e662b9, 9b05d42) : `SchemaVersion` 151, entrée `v151` qui reprend chacun de ses numéros 131 à 150 (141 score
  cible et 148 colonnes de vitalité non repris), `publication-151` (couvre aussi les règles de précision fusionnées, qui
  ne montaient rien), `UsageSummaryRev` us9 (D-20), grammar et killsource gardées à leur valeur du 09/12, objectives,
  source et profile inchangées (empreintes refigées) ; `FORMAT.md`, `NOTICE.md`, `README.md` ; sans données tout vert.
  Brouillon de note de version relu par le pilote (dépôt du contributeur cité sous son nouveau nom `llampwall/hindsight`,
  pronoms neutres). Crédit de `NOTICE.md` et chronique corrigés (même nom de dépôt, pronoms neutres) : 3e2e5a8.
  Gate avec données vert (racine = worktree LevelUp `LevelUp-wt-3d-hindsight`, aucune lecture de l'archive des films) :
  goldens d'assemblage refigés (d751662, 512e7ea), fixtures de contrat 151 côté LevelUp (afb6d3b2f4 sur
  `feat/rejeu-3d-hindsight`). Les deux tests rouges instruits avant refige, sans changer le code :
  - couverture des tirs : 605 sur 605 au lieu de 589. Les 589 anciens tirs sont identiques ; les 16 nouveaux sont des
    tirs de remplissage de la ligne 7 (14 « held », 1 « interp », 1 « nearest », aucun sans position). Test renommé
    `TestShotsCoverageEveryRecordIsAShot`.
  - couverture des visées : la somme du test oubliait l'origine « dernière connue » ; test corrigé.
  Décision du pilote : plafond de taille des fixtures relevé à 12,5 Mio (13 087 780 octets, +9,8 %), effet des tirs et
  de la catégorie publiés.
  Contrôle avancé de compilation de son hôte contre la tête (3e2e5a8), le 09/12 : une erreur hors de la liste, `Source`
  absent de `replay.KillCause`. Son hôte lit les kills des compteurs d'un film sans fil et range leur origine
  (`statborg`, `statborg+damage`) dans ce champ, que son serveur sert (`kill_source`). Décision du pilote : champ
  `source` optionnel ajouté (posé par l'appelant seul, jamais par le décodeur ; `FORMAT.md` et chronique v151). La forme
  cuite change à schéma constant : golden de forme refigé à 151 après retrait de l'ancien (le garde-rail refuse sinon).
  Justification : 151 n'est pas publié, et un document cuit sans ce champ est identique octet pour octet à un document
  cuit avec, pour tout appelant qui ne le pose pas, dont LevelUp. Autres erreurs (27 avec ses tests, correctif jetable
  du paquet `build` pour voir l'aval) : toutes de la liste B.2 (`damages`, `entityDamages`, `actions`, `Src`, `By` en
  pointeur, axes des socles, `ScoreTarget` exclue D-19), plus une découverte pour B.2 : ses types `mapvar` viennent de
  sa copie du lecteur de fichiers, ceux du décodeur du module publié (`serve_objectives.go`, 4 erreurs) ; B.2 choisit
  le module publié pour ce qu'il passe au décodeur. Champ ajouté en 945057f (suites avec et sans données vertes).
  Archlint de LevelUp sous GOWORK contre la tête, avancé (A.7 point 2) : les cinq tests nommés au point 2 verts ; cinq
  rouges. Trois écarts du décodeur, corrigés avant le tag (agent Sonnet lancé) : deux fonctions dans la structure de
  lecture (`Modificateur`, `PoserModificateur`, A.3, ADR 0037 IR-9) ; repli `locateThrowFallback` absent du registre
  (reprise 11, A.5) ; littéral `HeadshotMultiplier` dans un test de `replay` (G.1). Deux attendus de C.1 : surface de
  la façade 182 pour 181 et famille `killsource` 37 pour 36 (hausse datée et justifiée à la montée) ; entrées
  `deathCounterWindowFrames` et `eliminationDeathWindowFrames` sans objet (A.5 ter point 2).
  Les trois écarts du décodeur sont corrigés : 397a9ea (noms tirés de l'énumération), cf6ca89 (repli
  `repli_lancer_place_au_plus_proche_du_lanceur` au registre, condition « non résolu », compté au déclenchement),
  765226d (fonctions déplacées dans `grammar`, sortie identique : `grammar.Rev` gardée, empreinte des sources refigée,
  décision du pilote). Les trois tests de LevelUp sont verts sous GOWORK ; `internal/...` et `replay` du décodeur verts.
  Demande de la session des images Satellite (09/12) : le décodeur recopie dans ses données de test le catalogue des
  bornes de LevelUp, que son test exige identique octet pour octet (101 cartes en v1.9.4 ; 102 avec Boulevard,
  déjà dans la release ; 115 sur sa branche des cartes Forge). La v1.10.0 recopie le catalogue FINAL avant le tag, sur
  le sha que cette session donnera. Si elle publie une v1.9.5 (seulement cette copie, depuis v1.9.4) pour rendre la CI
  de la release verte plus tôt, sa branche est fusionnée dans `feat/reprises-hindsight`.
  Fait le 09/12 (accord du user dans cette session) : v1.9.5 publiée par cette session (tag sur 19cbcac de `main` du
  décodeur), release à 9e10ee5880 avec le catalogue final à 115 cartes et le décodeur v1.9.5. Branche
  `fix/v1.9.5-catalogue` fusionnée (dbbfc4b) ; catalogue identique octet pour octet à celui de 9e10ee5880 ;
  `TestLesBornesDeTestSontLeCatalogueLivre` et `TestGrammarRevSuitLaGrammaire` verts (racine de test réduite au
  catalogue). Release fusionnée dans `feat/rejeu-3d-hindsight` le 09/12 (17cf1f5752, sans conflit ; catalogue identique
  à celui du décodeur ; `go build ./...` vert sous GOWORK) ; au tag, la ligne `go get` du README passe de v1.9.5 à v1.10.0.
- [x] **A.7** Gate de publication (dans cet ordre) :
  (Préalables notés le 09/12 : prévenir le chantier précision après A.6 pour sa mesure « après », et avant le tag ; à la
  poussée de `feat/reprises-hindsight`, supprimer la branche distante `fix/precision-v110` du dépôt du décodeur, gardée
  jusque-là par ce chantier. Fait le 09/12 : mesure « après » du chantier précision sur 40 films, feu vert pour le
  tag : 327 joueurs sur 329 identiques, 2 améliorés, aucun recul ; à 3 points ou moins, classique 95,7 % puis 96,9 %,
  Fiesta inchangée à 78,5 %. Note de ce chantier : une cuisson hors LevelUp doit passer `RandomStarts` selon le mode.)
  1. `go test ./...` du décodeur, vert. Fait le 09/12 sans données à 4aa09e7 (38 paquets, code 0) ; avec les données
     de l'hôte (`-p 1`) en cours.
     Refait le 10/12 sur a1fc91b, avec les données de l'hôte (`-p 1`) : seul rouge, les fixtures de contrat 151, que
     les correctifs de revue changent (tirs par corps, lancers par le handle) ; recuites dans le worktree 3D (4668f9c938,
     13 087 096 octets pour un plafond de 13 107 200), puis vertes. Cinq gardes du point 2 rejoués sous `GOWORK` : verts.
  2. Sous `GOWORK` pointé sur la branche : `go test ./internal/archlint/...` de LevelUp, en particulier
     `TestUneSeuleConversionBooleenneParPaquet`, `TestLaBriqueNeConnaitPasSonHote`, `TestFilmdecPackageVarsNeCroitPas`
     (plafond 23), `TestAucunVarDePaquetEcriteDansFilmdec`, `TestAucuneVarExporteeModifiableDansLeDecodeur`.
     Fait le 09/12 (4aa09e7, release fusionnée dans `feat/rejeu-3d-hindsight`) : les cinq verts ; deux rouges, tous
     deux attendus pour C.1 : `TestSurfaceDeLaFacadeDuDecodeur` (182 pour 181, killsource 37 pour 36) et
     `TestAucunSeuilEnImagesCoteGo` (`deathCounterWindowFrames`, `eliminationDeathWindowFrames` sans objet).
  3. `replay-equiv` et goldens de révision refigés ; `replay-corpus-gate --base=origin/release/v8.3.0` : aucune PERTE.
     Premier passage du 09/12 NUL : le gate compile ses deux binaires sans `GOWORK` (`compilerReplayBuild`), la tête
     a donc cuit avec le décodeur v1.9.5 du `go.mod` (schéma 130 des deux côtés, 19 témoins identiques). Relancé avec
     un `replace` local et non commité du décodeur vers la branche dans le `go.mod` du worktree 3D (scratchpad
     `gate2/`). Résultat (1b801ec, schéma 130 -> 151) : banc FAUX sur 17 témoins sur 19, aucune métrique O-* en
     recul. Causes : (a) R-1, 8 replis de précision neufs de 42c9ad1 (nommés à la demande du user du 09/12 ; le gate
     du chantier précision avait le même défaut de compilation, prévenu) ; (b) R-1, `repli_lancer_place_au_plus_proche
     _du_lanceur` (13 témoins, reprise 11) ; (c) R-1, `repli_visee_du_tir_lue_dans_le_record` (5) et
     `repli_sonde_non_lancee_porte_relachee` (5), replis anciens qui se déclenchent sur des témoins neufs ; (d) V-3,
     tirs publiés hors de toute vie (12 témoins, environ 470) par la reprise 7 : position `none` sur un slot sans
     piste (environ 360, surtout versions 31 et 33), `nearest` (environ 85), tenue ou interpolée (environ 47). La
     base n'en avait aucun. Décisions soumises au user.
     Décisions du user (message du 09/12) : (a) les 8 replis de précision sont acceptés TEMPORAIREMENT, le temps de
     finir le chantier, à revoir ensuite (« on pourra certainement faire mieux ou différemment plus tard ») : acceptation
     à inscrire au manifeste du gate avec cette raison ; (b) et (d) : instruire avant de décider (agent Sonnet sur les
     19 témoins copiés du gate, sans lecture du parc).
     Instruction faite (scratchpad `instr_tirs/`) : 502 tirs hors vie. 362 viennent d'unités sans corps publié
     (objets de classe véhicule, slots 768 à 1023) ou hors table (enregistrement mal lu) ; 138 sont de vrais tirs de
     joueur hors de la vie publiée (36 tourelle du Warthog, 34 corps pas encore répliqué, 67 vie coupée au trou de
     réplication sur les films anciens). Grenades : le lancer écrit le handle du projectile créé, qui retrouve la
     naissance de 166 lancers sur 166 ; le choix au plus proche se trompe 29 fois (jusqu'à 244 m ; vérifié par le
     pilote sur `gren_all.json`). Décisions du user (09/12) : grenades placées par cette lecture, le repli est retiré ;
     chercher la lecture des 138 avant le tag. Choix du pilote : les 362 sortent de `shots[]` et sont comptés (unité
     qui n'est pas un corps de joueur, lecture). Correctifs sur `fix/revue-a7` (worktree `-wt-revue-a7`) : grenades,
     tirs des unités sans corps, `AttachScoreTimeline` (P2 vérifié de la revue, contrat public), cas manquants du
     test de l'auteur du geste. Recherche des 138 : suite de l'instruction.
     Recherche des 138 faite (10/12) : 35 tirs de tourelle et 26 tirs de la mort trouvent leur corps par lecture
     (index du tireur contre vie publiée ; unité égale à la dernière création lue du slot) ; 9 viennent d'un corps sans
     aucune position (traités comme les 362) ; 69 sur les vieux films tombent dans des vies coupées par le repli du trou
     de réplication. Décision du user (10/12) : un tir de la même unité dans le trou recoud la vie, seulement sur un film
     qui écrit des générations de corps distinctes (règle générale) ; les tirs hors vie restants des vieux films sont
     acceptés au contrôle, avec une ligne de backlog pour un autre témoin. Les trois règles vont sur `fix/revue-a7`.
     Fait (10/12, 375881b à 08333dc, sept commits) : grenades par le handle (`grenades[].s = projectile_handle`,
     `coverage.grenades.byHandle`, repli au plus proche supprimé du code et du registre) ; tirs sans unité ou d'une unité
     qui n'est pas un corps hors de `shots[]` (`position.noUnit`, `notABody`) ; tir de tourelle par la vie publiée et
     tir de la mort par la création du corps ; coupure du trou contredite par un tir du même corps
     (`coverage.bridge.livesCutContradicted`) ; `AttachScoreTimeline` ; tests de l'auteur du geste. Gate rejoué par le
     pilote : build, vet, vet research, `go test ./...` sans données, code 0. Fusion en avance rapide dans
     `feat/reprises-hindsight`. Puis c7d1785 : six replis nommés (positions `held`, `interp`, `nearest`, `last`, tir
     ambigu, visée à la dernière lecture), comptés sur les tirs publiés, et double comptage de `position.ambiguous`
     corrigé ; gate sans données rejoué par le pilote, code 0 ; avance rapide. Décision du user (10/12) : ces six
     replis acceptés TEMPORAIREMENT au contrôle, comme ceux de la précision. Gate du corpus relancé sur c7d1785
     (scratchpad `gate3/`).
     Résultat sur c7d1785 (10/12) : schéma 151, toujours FAUX sur les 19 témoins, mais les FAUX qui restent sont des
     replis acceptés par le user (précision, positions estimées des tirs), plus trois points :
     `repli_sonde_non_lancee_porte_relachee` (5 témoins), `repli_visee_du_tir_lue_dans_le_record` (1), et V-3 sur le
     vieux film à générations toujours à 1 (3 -> 50, accepté par la décision du 10/12). Le repli du lancer au plus
     proche a disparu ; il ne reste plus de tirs hors vie ailleurs. 64 lignes de filet en perte, dont 35 déjà
     présentes au passage précédent et 29 neuves (dégâts hors unité -1 sur deux témoins, liens projectile vers tir,
     grappin sur un vieux film). Instruction ligne par ligne en cours (Sonnet, `instr_pertes/`).
     Instruction faite : écarts attendus, la base y était fausse (tirs sans unité ou d'arme inconnue du jeu, coup
     mortel compté hors corps alors qu'il est dans `damage[]`, arme au sol dessinée avant son premier mouvement,
     candidats de socle devenus de vrais socles ; sonde non lancée : couverture du fil devenue complète, déduit ;
     visée lue dans le record : 57 tirs de plus sur 396cfc92, repli déjà au registre). Deux défauts du code neuf,
     corrigés avant le tag (agent, items 8 et 9) : (D1) le lancer prend la PREMIÈRE piste d'une clé de projectile
     réutilisée, 55 lancers sur 170 mal posés et 14 liens projectile vers tir perdus ; (D2) une fin de vie allongée
     par un tir dépasse le début de la piste suivante du slot (64 cas, un vieux film, 13 grappins raccourcis). Point
     non établi, gardé tel quel (prudent) : une prise de socle devenue ambiguë sur a521164d.
     D1 et D2 corrigés (1e14ab2 à 209a742 ; `coverage.tracks.endsBounded`, `overlaps`), NOTICE.md mis à jour (7967d8f).
     Gate du corpus sur 209a742 (scratchpad `gate4/`) : les pertes de D1 et D2 ont disparu (liens projectile vers tir
     de a349fea8 et 4f77afc1, grappins de a349fea8) ; `overlaps` = 0 sur les 19 témoins, 64 fins bornées sur a349fea8.
     Restent : les FAUX R-1 acceptés (précision, positions estimées), V-3 sur 50247b26 (accepté), sonde non lancée (5)
     et visée lue dans le record (1), 52 lignes de filet toutes instruites (a), sauf la prise ambiguë (c). Acceptation
     du user demandée pour les deux replis anciens et les 52 filets, puis inscription au manifeste. replay-equiv lancé.
     Acceptation du user (10/12) : inscrite, 132 décisions bornées à leur valeur et à leur témoin (`config/
     replay_corpus.toml`, commit 849896cc8d de `feat/rejeu-3d-hindsight`).
     replay-equiv, passe de comparaison (20 films, `equiv1/`) : 20 différents, attribués par étape nommée (le
     harnais compare par position, et l'étape neuve `pings` décale tout). Écarts par étape : `pings` neuve (reprise
     15) ; `score` 20 (courbe de score, reprise 27) ; `killsource` 20 (règles de kills, A.1-A.2) ; `fire` 20 (tir
     tronqué, unité, précision) ; `damages` 16 (catégorie, A.3) ; `gestures` 16 (unité de l'en-tête) ;
     `grappleReads` 15 (grappin sur un objet, comptes en hausse seulement) ; `killRefs` 6, `eliminations` 2 (causes et
     icônes, comptes identiques) ; `zones` 3 (type et hauteur) ; `artifact` 20 (schéma 151). Aucun compte en baisse.
     `-update` puis passe de vérification : 20 identiques sur 20 ; références refigées (34d8c17). Goldens d'assemblage
     refigés (a1fc91b) : chaque ligne changée vient d'un compteur neuf, d'un repli de tir nommé, du repli du lancer
     retiré ou des tirs recomptés. Gate final du corpus avec les décisions inscrites (10/12, `gate5/`, code 0) : banc de vérité ok sur
     les 19 témoins, schéma 130 -> 151, toutes les pertes restantes passent par une décision inscrite. Le gate signale 21
     décisions du 29/11 (décodeur v1.7.0) sans effet : à retirer du manifeste avec la montée de C.1.
  6 (fait le 09/12, avancé). Revue du diff cumulé : deux relecteurs Sonnet (lot 3D ; causes, gestes, backlog). Aucun
     P0 ni P1. P2 corrigés : effacement de la courbe de score par `AttachScoreTimeline(doc, nil)`, tests de l'auteur du
     geste. P2 au backlog : voir Découvertes.
  4. Sa scène compile contre la branche : dans un worktree temporaire de `hs/main`, `replace` du décodeur vers la
     branche, `go vet ./...` sans symbole absent du décodeur.
     Fait le 09/12 (`hs/main` eef64907, décodeur 1b801ec) : 7 erreurs dans `internal/build` (Damages, Src, By,
     `EntreeDuDrapeau` à 4 arguments), toutes de la liste fermée de B.2 ; corrigées dans le worktree jetable, il reste
     23 erreurs, toutes déjà relevées ou de la même famille de renommage ; aucun symbole absent. Deux points de forme
     pour B.2 : `Damage.Effect` est un texte là où son hôte range un nombre (`lethal.src`), et son hôte passe les
     scripts du film à `EntreeDuDrapeauAvecScripts` à la place de sa porte booléenne (D-16). Sorties :
     scratchpad `ctrl_hote_a7/`.
  5. Témoin d'unification (D-20) : pour 20 films du parc (dont 5 Forge, 5 CTF, 5 Fiesta, 2 des versions 1.9 / 1.10),
     document de sa copie contre document de la branche, sur les sections reprises (après correspondance des noms de
     D-15) ; chaque écart est expliqué.
     Fait le 10/12 (scratchpad `temoin_unif/SYNTHESE.md`, 20 films, 1.9 à 1.13, Forge, CTF, Fiesta, grandes batailles) :
     27 groupes d'écarts. 12 où notre sortie est plus juste (objectifs : 339 kills d'objectif sur 340 contre 150 sur
     64e32547 ; prises et sécurisations conformes au tableau des scores ; causes de mort justes pour 26 joueurs sur 26 sur
     b1b62f38). 7 où la sienne porte plus, vérifiés par le pilote : AUCUN ne touche une section reprise (D-20) ;
     `src` des dégâts et causes `unknown` qui en découlent = forme différente, son hôte adapté en B.2 (D-15) ; colonnes
     de vitalité du plein débit = `[!]` de A.5 ligne 21 ; causes sans piste du tueur écartées = règle documentée
     (`document_kill_causes.go`) ; restent trois écarts de contenu antérieurs à la piste, que sa scène lit : postures
     accroupi et glissade (0 chez nous contre 422 et 426 sur 64e32547 ; notre lecture `i29` / `i62` ne donne rien sur ces
     builds, les siennes viennent de la cinématique), responsable d'un dégât perdu quand sa piste est finie
     (`document_damage.go:189`, depuis v1.6.0), pose des projectiles collés publiée brute (depuis v1.7.0). 8
     indéterminés, chacun avec la mesure qui trancherait (drapeau neutre de 7aa132d1, portage en plus, visée des tirs,
     `endFrame` à une trame près, dégâts sur une piste finie, saut sur les builds 1.11 et avant, refus de munitions).
     Décision du user (10/12) : après le tag. Les trois écarts entrent en B.2 (item B.2 bis) et sortent dans une v1.10.1
     du décodeur, que la montée de C.1 exige à la place de v1.10.0.
  5 bis. Témoin de non-régression du rejeu entier : les comptes par section de `replay-corpus-gate` (pas seulement
     tirs et touches) comparés à v1.9.4 ; toute baisse d'une section est expliquée ou bloquante.
     Fait le 10/12 sur `gate5/` (base : la release, décodeur v1.9.5, même sortie que v1.9.4 hors précision) : 47 comptes
     en baisse, sur 7 témoins. Tous sont soit des filets instruits et inscrits au point 3 (dégâts hors unité, socles
     candidats, durée des armes au sol, prise ambiguë de a521164d, lien projectile vers tir de 11de8353, armes des
     stats de tir de 084a804d), soit un transfert exact entre deux causes de fin de vie (`died` vers `killed` : 3 sur
     084a804d, 4 sur 60ae07c4, 1 sur 4f77afc1, par la règle du tir de la mort). Aucune baisse inexpliquée.
  6. Revue adversariale du diff cumulé de la piste (Sonnet).
     Relecture des correctifs du 10/12 (375881b à a1fc91b, relecteur Sonnet neuf) : aucun P0 ni P1, 16 conditions
     vérifiées ; trois P2 au backlog (lancer dont une naissance voisine l'emporte sur le handle ; piste de clé sans borne
     haute, mesurée : 1 lancer sur 168 placés par le handle partage sa piste sur les 19 témoins ; tir de tourelle entre
     deux vies publiées du même joueur, sans compteur).
  7. (10/12, fait) levelup-6b et levelup-39 prévenus, rien ne bloque ; v1.9.5 (`main` du décodeur) fusionnée dans la
     branche (5fd6e90, seul conflit : la ligne `go get` du README) ; README à v1.10.0 ; branche poussée, PR #47 ; CI :
     tout vert sauf golangci-lint (15 constats : constantes, complexité, De Morgan), corrigés sans changement de sortie
     (agent Sonnet, goldens et fixtures de contrat comme témoins) avant la fusion.
     Fait : a0705d0 (constantes, sous-fonctions ; trois `//nolint` justifiés là où une extraction changerait l'empreinte
     d'une couche, commentaires hors empreinte) ; lint local 0, goldens et fixtures de contrat verts sans `-update`,
     `revision` vert. CI de la PR #47 : 6 sur 6. PR squashée : `main` 798cd5f, identique à la branche ; tag `v1.10.0`
     posé et résolu par le proxy Go ; release GitHub publiée (note du scratchpad `release_v1.10.0.md`, chiffres des 19
     témoins et de la mesure de précision sur 40 films) ; branches distantes `fix/precision-v110` et
     `feat/reprises-hindsight` supprimées ; levelup-39 prévenu (rebase de sa branche sur le tag).
  Clos le 10/12 : A.2 revue, A.3 (suite avec données verte le 10/12) et A.5 ter (points `[!]` écrits) clos avec A.7.
  7. Prévenir la session v1.9.4 si elle est ouverte, puis tag `v1.10.0`, release GitHub disant chaque changement de
     sortie (dont : cause et icône des kills de mêlée d'abordage, du Scrap Cannon et de la grenade à pointes ; le
     schéma saute à 151).

## Piste B : fork (B.1 moyen, B.2 moyen, B.3 lourd, B.4 moyen)

Modèle : Sonnet ; B.3 revue adversariale en fin de lot.

- [x] **B.1** (parallèle à A) Copies images de carte et lecteur rangées dans son module (D-3) : suppression de leurs
  `go.mod`, chemins d'import réécrits en `github.com/llampwall/infinite-theater-3d/third_party/...`, `replace` retirés.
  Témoins avant/après : `go build ./...` et `go test` de ses paquets identiques ; la construction d'une carte native et
  d'un calque Forge donne des fichiers identiques octet pour octet. Fait (commit a2a5a7bf d'`integration/hindsight`,
  non poussé). Le décodeur copié importe aussi ces copies : ses imports suivent (31 fichiers) jusqu'à B.2. Témoins :
  build, vet et 51 résultats de tests identiques (20 échecs déjà présents au départ, mêmes noms) ; carte native en PNG
  identique octet pour octet ; `go build ./...` rejoué par le pilote (code 0). Décision du pilote (D-21) : la
  construction en KTX2 et celle d'un calque Forge varient d'une exécution à l'autre SUR LE CODE DE DÉPART ; leur témoin
  est la structure (4 852 blocs, 660 maillages, 757 matériaux identiques) et le même ensemble d'empreintes avant et
  après, pas l'octet.
- [x] **B.2** (après A.7) Décodeur publié : `third_party/film-decoder` supprimé, `require github.com/JGtm/halo-infinite-film-decoder v1.10.0`,
  et son hôte adapté à nos canaux (D-15) : Go (`internal/build`, `internal/mapmesh` et suivants) et web (frontière
  de lecture du document). Liste fermée des lectures à adapter : section 2.3 de `reprises_decodeur.md` et la
  compilation de son hôte. Témoins : `go vet ./...` sans erreur ; ses tests Go et vitest ciblés verts ; le témoin
  d'unification A.7.5 rejoué depuis son serveur sur 5 films ; à l'écran du pilote par capture : un match natif et un
  match CTF identiques avant/après sur les sections adaptées (tirs, morts, gestes).
  Rendu (10/12, agent Sonnet, `integration/hindsight` e3c2f861 à cf035008, non poussé) : copie du décodeur supprimée,
  `require` v1.10.0 ; adaptation à sa frontière de lecture (Go : `serve_*.go`, `internal/build` ; web :
  `lib/replay/publishedDocument.ts`, plus deux correctifs de lecture : auteur d'un geste à la dernière trame d'une vie,
  `vitals[]` découpé par vie). Rejoué par le pilote : build et vet `GOWORK=off` code 0, vitest ciblé 33 sur 33, tsc 0.
  Six tests de `cmd` rouges, les mêmes sur a2a5a7bf (chemin court Windows, jeu absent). Témoin sur 5 films : tirs,
  grenades, projectiles, ramassages, équipements et scores identiques ; écarts attendus (fins de vie, objectifs plus
  justes, gestes de bots sans joueur). Ce que sa scène perd : les trois points de B.2 bis, plus deux constats neufs :
  l'auteur d'un rechargement (201 sur 1 087 donnés à un autre joueur sur une grande bataille ; un tir du joueur
  précède le rechargement 171 fois avec l'ancien slot contre 14 avec le nouveau) et les sauts des builds 1.11 et
  avant (0 contre 2 747 et 1 364). Décisions du pilote : ces deux points entrent en B.2 bis (même principe que la
  décision du user : ce que sa scène lit) ; aucune neutralisation provisoire de la pose des projectiles collés, la
  v1.10.1 passe avant le tag du fork (B.6). Reste de B.2 : la capture à l'écran avant/après, faite APRÈS B.2 bis.
  Décision du user (10/12) : la capture est faite par le pilote ; si elle n'est pas concluante ou bute, elle passe à la
  collection `verifs` du user.
  Montée v1.10.1 (10/12, agent Sonnet, 34f865df et 0057ae83, non poussés) : accroupi lu de `crouchCommand` à la
  frontière (remplace l'ancienne composante quand le film le publie) ; projectile collé posé au nœud (pose brute
  retirée du type et de `flights3d.ts`) ; dégât posthume : `by` d'une vie finie accepté, pas d'arc. Rejoué par le
  pilote : build et vet `GOWORK=off` code 0, tsc 0, vitest des trois fichiers touchés 64 sur 64 ; aucun xuid ni chemin
  du poste dans le diff. Témoin sur 3 films (1.11, 1.9, Forge 1.13) : accroupis 0 -> 722, 821, 73 ; dégâts avec
  responsable +5,5 %, +5,5 %, +4,3 % ; projectiles collés : distance au nœud 0. Décision du pilote : la capture à
  l'écran se fait une seule fois, après B.2 ter, sur la scène fusionnée (elle couvre les deux étapes ; un écart se
  rattache à l'une ou l'autre par la même capture sur `0057ae83`).
  Capture (10/12, pilote, scène fusionnée `b1b9b804`, serveur du fork sur une COPIE de sa bibliothèque de matchs) :
  match natif Detachment (Assassin par équipe, 1.13) en 3D : morts, fil des morts, score, corps en 3e personne, armes et
  minicarte justes ; le document est reconstruit au schéma 152 par notre décodeur. Match CTF : `bcb6d393` (témoin CTF du
  corpus) importé depuis l'archive sans ses statistiques : aucun drapeau, AVANT (a2a5a7bf, sa copie du décodeur, schéma
  150) comme APRÈS (schéma 152) ; pas une régression de B.2 (Découvertes) ; contrôle CTF versé à la collection `verifs`
  (`h3d-b2-ctf`, décision du user du 10/12). Statut B.2 : `[x]` ; le point CTF `[!]` -> `verifs`.
- [x] **B.2 ter** (D-22, D-23) Ses versions jusqu'à v0.2.8 et le suivi durable :
  Rendu (10/12, agent Sonnet, `91780e2d` fusion de v0.2.8, `f6c2f924` outil `tools/upstream-watch.mjs`, `9c9b0d03`
  usage dans `docs/TODO.md`, `b1b9b804` test de contrat `internal/build/publishedcontract`, non poussés) : six conflits,
  tous dans sa copie du décodeur, gardée supprimée ; aucune lecture neuve à adapter (`grenadeLabels`, `abilityLabels`,
  `matchId`, `shots`, `stances` publiés) ; test de contrat prouvé par échec (trois renommages). Rejoué par le pilote :
  build et vet 0, `publishedcontract` vert, outil de veille 4 tests sur 4 et sortie lue (8 commits depuis v0.2.8, aucun
  dans le décodeur) ; témoin : 3 documents identiques octet pour octet à ceux de `0057ae83`. Items 1, 3, 4 `[x]`.
  5. (décision du user du 10/12, rapportée par la session précision) Audit ciblé du code de sa scène que compile
     `internal/scene3d` sous `-tags=scene3d`, à la version fusionnée : un relecteur Sonnet, une ronde, skill
     `adversarial-audit`, registre daté, ne corrige rien ; deux axes : lectures de fichiers (dossier du jeu, dossier 3D,
     `IT3D_EKUR_DIR`, sortie possible de ces dossiers) et plantages qui tueraient le serveur de bureau (panique sur
     entrée tronquée ou vide, ressource jamais libérée). P0 et P1 corrigés dans le fork avant B.6 ; P2 au backlog.
     Rendu (10/12) : registre `.ai/AUDIT_SCENE3D_HINDSIGHT_2026-12-10.md` ; 0 P0, 5 P1, 2 P2, 12 écartés. P1 : module du
     jeu tronqué qui panique dans la file de builds sans `recover` ; compte du trailer d'un `.film` partagé non borné ;
     `map.mvar` imbriqué (dépassement de pile) ; nom de fichier de variante de jeu qui sort du dossier sous Windows ;
     trois chemins qui ignorent le dossier du jeu de l'hôte (correctif des poses perdu à la fusion). Triage du pilote :
     les cinq P1 corrigés dans le fork par un agent Sonnet, un commit et un test chacun ; les deux P2 et le report des
     gardes dans notre brique `halo-infinite-files-reader` (même code) au backlog, section 4. Point « à remonter »
     (routes de l'application autonome qui prennent un chemin dans le corps : import et export de film, dossier des
     matchs) : décision du pilote pour B.3, l'entrée de l'hôte ne les monte pas, comme l'ancien mux de l'hôte (aucun
     changement de comportement).
     Correctifs (10/12, agent Sonnet, 141a004a, 12dc8d74, 45759d27, d2e7d387, 5359740f, non poussés) : gardes de taille
     de `himodule` et filet `internal/panicguard` (build de la file, pools `parallel` et `ekurport`) ; compte du
     trailer borné par les octets restants ; profondeur de `mapvar` bornée à 64 (15 mesurés sur les deux variantes
     disponibles) ; noms de fichiers de variante de jeu refusés hors nom local, côté écriture et côté `haloapi` ;
     dossier du jeu de l'hôte passé aux poses, aux armes Forge et aux cônes de lumière. Chaque test rouge avant, vert
     après. Rejoué par le pilote : build et vet 0, tests des sept paquets touchés verts, aucun xuid ni chemin du poste.
     Témoin : 3 documents identiques octet pour octet. Item 5 `[x]`. Découverte : le filet ne couvre pas la
     comptabilité de `pump` après le build (simple tenue de compte, laissée).
  1. Fusion de son tag `v0.2.8` dans `integration/hindsight` (conflits attendus : sa copie du décodeur seulement, gardée
     supprimée). Contrôle des lectures neuves de sa scène contre les canaux renommés de D-15.
  2. Son correctif de décodeur `aad49ba3` reporté dans notre décodeur, avec crédit, mesuré sur le parc ; publié dans la
     v1.11.0 de la session précision si elle l'accepte, sinon dans une v1.11.1. Réponse de la session précision
     (10/12) : v1.11.1, après sa v1.11.0 (que le user a autorisée telle que contrôlée) ; la branche
     `fix/grenades-distributeur` repart de `main` au tag v1.11.0. Ses 8 décisions du gate (acceptées par le user le
     10/12) entrent à la montée du require (C.1) ; copies : scratchpad `v1110/` et
     `Downloads/Scripts/mesures-precision/cles-instant-2026-12-10/`. Ses fixtures 153 n'ont pas les grenades : elles se
     régénèrent sur v1.11.1 en C.1.
     Rendu (10/12, agent Sonnet, `-wt-grenades`, abf2b50 et 74693b0 sur 471ae69, non poussés) : borne 250 ms, une
     grenade tirée finit à sa détonation, crédit Hindsight ; test adapté du sien, rouge avant et vert après (rejoué par
     le pilote) ; parc (927 films à grenades portées, lecture seule) : 67 grenades liées avant, 182 après, délai médian
     98 ms, maximum 249 ms ; aucune révision de couche ne bouge, seul `assembly_fb1a1a72` est refigé. Un lien douteux
     (sœur intacte supprimée 32 ms après la détonation, film `5d1df471`) existe AVANT comme après : décision du pilote,
     pas un effet du correctif, non bloquant (Découvertes). Préparation de la v1.11.1 (schéma 154, chronique, gate du
     corpus, équivalence, goldens, fixtures 154) confiée à un agent Sonnet ; PR, tag et release par le pilote.
     Préparation (10/12) : décodeur 709b1a4 (schéma 154, chronique v154), b38caf8 (équivalence 20/20), a8338a2
     (goldens) ; worktree 3D a3b4822104 (base : décodeur v1.11.0 et les 8 décisions de la v1.11.0), 1380c3c23f
     (fixtures 154, 8,0 Mo). Gate du corpus : 153 -> 154 sur les 19 témoins, 18 ok, `fb1a1a72` en PERTE sur
     `grenadeItems/duree-totale` (181 839 -> 181 836 trames : deux grenades finies à leur détonation, une liée de
     plus). Accepté par le user (10/12 ; question posée en « 3 ms », corrigée auprès de lui : 3 trames, environ 0,1 s)
     et inscrit (bc6da85f66, 391e29f4f7) ; gate rejoué : code 0, `fb1a1a72` ok. Gardes archlint sous GOWORK, suite
     avec données `-p 1` et lint : verts. PR #50 du décodeur ouverte.
     Publication (10/12, pilote) : PR #50 fusionnée (`c6cc4e8` sur `main`, CI 6 sur 6), tag `v1.11.1`, release GitHub,
     version servie par le proxy Go ; branche supprimée. Fork monté sur v1.11.1 (`15cad875`, build et vet 0,
     `publishedcontract` vert). Item 2 `[x]`.
  3. Outil de veille dans le fork : liste ses commits depuis la dernière fusion, en deux groupes (sa copie du décodeur ;
     le reste), avec les canaux du document qu'ils lisent.
  4. Test de contrat dans le fork : sur les fixtures de contrat de notre décodeur, chaque canal que sa scène lit existe
     après la frontière de lecture ; un canal absent fait échouer le test.
  Gate : build et vet `GOWORK=off`, tsc, vitest ciblé, ses tests Go hors les six rouges connus ; témoin sur 3 films ;
  puis la capture à l'écran de B.2 (match natif et CTF : tirs, morts, gestes).
- [x] **B.2 bis** (décision du user du 10/12, après le tag v1.10.0) Les trois écarts de contenu du témoin A.7.5, dans
  une v1.10.1 du décodeur, chacun statué `[x]` ou `[!]` selon ce que sa scène lit vraiment au contrôle à l'écran de B.2 :
  (1) postures accroupi et glissade : chercher d'abord pourquoi notre lecture `i29` / `i62` ne donne rien sur les builds
  récents ; une estimation par la cinématique, s'il le faut, est un repli nommé soumis au user ; (2) responsable d'un
  dégât gardé quand sa piste est finie (`replay/document_damage.go:189`) ; (3) pose des projectiles collés en unités
  du jeu, si sa conversion se prouve (sa copie divise par une demi-plage de 2 unités, sans preuve écrite) ; (4) auteur
  d'un rechargement par l'unité de l'en-tête, comme les gestes (entrée du backlog reprise ici) ; (5) sauts des builds
  1.11 et avant. Deux worktrees depuis `main` 798cd5f : `-wt-v1101a` (`fix/v1.10.1-attribution` : 2 et 4) et
  `-wt-v1101b` (`fix/v1.10.1-lectures` : 1, 3 et 5), un agent Sonnet chacun.
  Points 2 et 4 faits (7cbb28b, `-wt-v1101a`) : `By` = slot de l'unité nommée dès qu'une vie publiée du slot a commencé
  au plus tard à la frame, vie finie comprise, aussi sur `offUnitDamage[].by` (compteurs `damagesByEnded`, `NoLife`,
  `offUnitByEnded`, `NoLife`) ; rechargements par l'unité de l'en-tête, fonction partagée avec les gestes
  (`coverage.reloads.reassigned`) ; schéma 152, faits 37, `grammar-2026-12-10`. Sur 5 films : `damage[].by` +2 à
  +6 %, rechargements réattribués 199 sur 1 087 et 56 sur 815 ; aucun autre champ de `damage[]` ne change. Suite sans
  données rejouée par le pilote : code 0. Décision du pilote : règle de `By` validée (le message nomme le responsable,
  sa mort ne l'efface pas). Fixtures de contrat à régénérer à l'intégration des deux branches.
  Points 1, 3 et 5 (51cb185, `-wt-v1101b`, 17 films) : `i29` et `i62` ne sont plus annoncés par le film (1 annonce sur
  276 107 records de bipède en 1.9, 0 sur 133 277 en 1.13), aucun autre composant ne porte la posture. (1) accroupi
  `[x]` : le bouton d'accroupi déjà publié à 60 Hz s'ouvre aux films à 30 Hz (builds 1.9 à 1.11 ; 93 à 100 % des tenues
  publiées ; vitesse au sol 1,1 à 1,5 dans une tenue contre 2,4 à 2,6 hors tenue ; environ une tenue sur cinquante
  perdue) ; glissade `[!]` : même bouton que l'accroupi, aucune lecture ; la règle cinématique de sa copie donne 70 à
  75 % de précision sur le seul film qui lit les deux états, sous le seuil de 90 % du user pour une règle estimée :
  non publiée. (3) `[!]` plage de la pose non prouvée (355 cas : distance presque fixe au nœud, 0,06 unité avec une
  demi-plage de 2, mais 1 ou 4 non exclues) : décision du pilote, son hôte pose le projectile au nœud (écart de
  l'ordre de 20 cm, déduit) ; preuve de la plage au backlog. (5) `[!]` sauts à 30 Hz : l'appui dure un tick dans 74 à
  87 % des cas, 47 à 57 % des sauts seulement ont un appui lu ; `jumpDerived` reste le canal, son hôte le lit déjà.
  Fusion des deux branches (9cbb315, `fix/v1.10.1-attribution`) : une entrée de chronique v152 unique, schéma 152,
  faits 37, `grammar-2026-12-10` ; goldens refigés (les seules lignes neuves après fusion : intervalles d'accroupi des
  trois films à 30 Hz) ; suite complète avec données `-p 1`, lint et vet research : verts. Fixtures de contrat 152
  (e010e929d0 du worktree 3D) : 13 103 108 octets pour un plafond de 13 107 200, marge de 4 Ko. Restent : gate du corpus
  et équivalence (parc tenu par levelup-39), revue, tag v1.10.1.
  Décisions du user (10/12) : glissade absente de la scène, manque accepté. Plafond des fixtures de contrat : couper la
  pleine cadence (`fullRate`) des sept fixtures par build au même pas de 500 ms que les points de piste (la référence
  `000d5950` reste intacte), puis redescendre le plafond à la mesure plus 0,5 Mio ; si un test web dépend de la pleine
  cadence, relever à 13 Mio à la place. Fait dans la v1.10.1 (agent Sonnet).
  Fait (096b148 du décodeur, 9b9a3fe4cb du worktree 3D) : pleine cadence des pistes, projectiles et vols d'armes coupée
  à 500 ms (premier, dernier échantillon et lacunes gardés), `fullRateStrideMS` au manifeste et au type web ; jeu de
  13 103 108 à 8 352 860 octets (-36 %), plafond 8,5 Mio ; goldens inchangés. 16 tests web du rejeu rouges à
  l'identique avant et après la coupe (clés `grenadeItems`, `padCandidatePicks` inconnues du schéma web, etc.) : C.2.
  Gate du corpus (scratchpad `gate6/`) : banc ok sur 19 témoins, schéma 130 -> 152 ; seul filet neuf
  `crouchCommand.noPlayer` (4, 6 et 1 sur trois témoins à 30 Hz, tenues autrefois toutes retenues par la porte),
  accepté par le user (10/12) et inscrit (e8063e7c36). Équivalence : écarts sur `reloads` (16 films, comptes égaux) et
  l'artefact seulement, refigée, 20 sur 20 ; l'outil réécrit ses faits dans le cache de données du dépôt principal
  (cache, le serveur de développement les redécode). Relecture Sonnet du diff 798cd5f..096b148 : aucun constat
  recevable, 11 conditions vérifiées. CI de la PR #48 : 6 sur 6. Tag `v1.10.1` sur `main` 9cb57af, release publiée,
  proxy Go OK ; levelup-39 prévenu (sa v1.11.0, règle des touches, schéma 153, se rebase dessus).
  Statut B.2 bis : 1 accroupi `[x]`, glissade `[!]` (manque accepté par le user), 2 `[x]`, 3 `[!]`, 4 `[x]`, 5 `[!]`. Gate : celui de A.7 (corpus, équivalence, goldens, contrat), puis tag v1.10.1.
- [x] **B.3** Entrée pour un hôte, refaite sur 0.2.x à partir de l'ancienne #10 (liste fermée) :
  0. (D-24) Sonde, avant tout code de `theater` : comment rendre sa couche serveur de `cmd/infinite-theater-3d`
     importable au moindre coût de fusion. Piste à éprouver d abord : un paquet ENGENDRÉ (copie mécanique des fichiers de
     `cmd/`, clause `package` réécrite, fichiers propres à l exécutable exclus) plus un fichier écrit à la main qui
     exporte les entrées ; régénéré après chaque fusion, ses fichiers d origine restent intacts. À mesurer : compilation,
     effets de bord des `init`, entrées à exporter pour l ancienne API de `theater`, coût d une fusion simulée.
     Repli : déplacement des fichiers avec détection des renommages par git. Le gate de B.3 remplace
     `./internal/server/...` par le paquet retenu.
     Rendu (10/12, agent Sonnet, `installation-08-wt-spike`, `fcb6ce8a` et `452addfa` sur `spike/hostserver`, non
     poussés) : piste A tenue. `tools/genhostserver/genhostserver.mjs` engendre `internal/hostserver` (118 fichiers, ses
     fichiers d origine intacts) ; exclus : `main.go`, `window_*` (webview, cgo), `console_*`, `buildguard_*` ; deux
     bouchons (`shims.go`). `routes.txt` classe chaque route de l application (39 montées sur 98) ; une route non classée
     arrête la génération. Effets des `init` : `docrev.go` fixe `store.DocumentRevision` (sans effet sur l hôte), rien sur
     `flag` ni `DefaultServeMux`. Fusion simulée de son `main` (11 commits) : 0 conflit, 0 fichier réécrit ; rejeu du
     script sur un état plus ancien (22 fichiers de `cmd/` différents) : 4 routes à classer et 7 erreurs de `host.go`,
     soit 5 à 15 lignes par fusion, jamais de conflit. Rejoué par le pilote : `--check` 0 (118 engendrés, 0 périmé), build
     `GOWORK=off` 0, vet du paquet 0, ses 3 tests verts. Item 0 `[x]`.
     Triage du pilote (10/12) : (a) piste A retenue ; (b) ses tests restent dans `cmd/` (même texte, pas de double
     exécution) ; (c) la mesure du dossier et la suppression d un match ou d une carte sont refaites, leurs changements
     internes reportés (`meshjobs` : retrait d un module de la file, `safefs`, réalignement de `texcompress`), parce que
     LevelUp les appelle aujourd hui (`internal/scene3d/host_on.go` : `Usage`, `RemoveMatch`, `RemoveMap`) : les perdre
     serait une régression ; (d) les 12 routes « à confirmer » se classent sur ce que lit la scène montée par `mountScene`,
     montées seulement si elle les demande ; (e) l accès réseau de l hôte reste celui qu il passe (interface ou transport
     HTTP), jamais un client qui ouvre son propre transport (ADR 0042 côté LevelUp) ; (f) révision de cache décidée par
     l hôte : statuée sur pièces (la sonde la déduit inutile) ; (g) verrou prêté : non refait (D-8). Deux agents Sonnet en
     parallèle : serveur (`installation-08-wt-b3go`) et web (`installation-08-wt-b3web`).
  paquet Go `theater` (ouvrir un dossier de données, enregistrer un match, lancer / annuler / prioriser une
  construction, priorité « High », état, mesure du dossier, suppression d'un match ou d'une carte, état des
  bibliothèques, `ErrMapUnknown`, résumé d'un match enregistré) ; serveur (règle d'origine et révision de cache
  décidées par l'hôte, lecture des matchs par interface) ; identité d'un match depuis `chunk_00` ; causes de mort
  depuis un décodage ; entrée web `mountScene` + `build:embed` / `pack:embed` + types livrés + adresse du serveur en un
  réglage + français ; `SceneHost` : Seul, Masquer, Mettre en évidence (bots compris), mini-carte, porteurs, fil des
  morts masquable ; HUD et mini-carte dans les images exportées ; vue de dessus imposée par l'hôte ; libération de la
  scène et cache de carte par carte et qualité. Gate : `go build ./...`, `go test ./theater/... ./internal/server/...`,
  `npx vitest run src/embed src/lib --maxWorkers=2`, `tsc -p tsconfig.embed.json`.
  Rendu serveur (10/12, agent Sonnet, `feat/host-entry`) : paquet `theater` sur `internal/hostserver` (ouverture unique,
  enregistrement avec joueurs et durée, file avec priorité High, annulation, état, bibliothèques, mesure, suppression
  d un match ou d une carte, `ErrMapUnknown`, identité depuis `chunk_00`, causes de mort) ; réseau par
  `Options.HTTPClient` et `Options.Credentials` (sans eux : `ErrNoNetwork`) ; règle d origine de l hôte ; révision de
  cache inutile, prouvée par `TestNoCacheKeyReadsTheExecutable` ; 12 routes classées sur la lecture de la page (8
  servies, 4 refusées) ; `Usage.Textures` retiré (valait toujours 0). Rendu web (agent Sonnet, `feat/host-embed`) : les 15
  commits de l ancienne entrée refaits (`mountScene`, `build:embed`, `pack:embed`, types livrés, Seul / Masquer /
  Mettre en évidence avec bots, mini-carte, porteurs, fil des morts masquable, HUD et mini-carte dans les images, vue de
  dessus imposée, `releaseSceneSession`, français) ; 16 ressources GPU du module de la base (et 4 retenues de plus
  trouvées au tas) déplacées dans `sharedResource` : plus aucun moteur retenu après libération, test réactivé, garde à
  zéro exception.
  Revue adversariale (2 relecteurs Sonnet, une ronde) : côté page 1 P0 (la libération déclenchait la reprise après
  panne GPU : calque plein écran jamais retiré), corrigé `c1655889` avec test rouge puis vert ; côté serveur 1 P1 (trois
  rattrapages lisaient `auth/tokens.dat` du dossier et appelaient l API Halo hors du client de l hôte) corrigé
  `5284854b` avec garde `TestNoApiClientOnTheHostsPath`, 2 P2 sur des contrats faux de notre code corrigés (`05f0c103` :
  un `Register` raté retire ce qu il a écrit ; `f2f5286b` : jeu introuvable = `StateFailed` + `ErrGameNotFound`), 1 P2 au
  backlog (préparation des revêtements qui survit à `Close`), 1 P2 reporté à C.1 (garde réseau). Fusion dans
  `integration/hindsight` (`4bc67f1e`, `1c94e5e4`, non poussé). Gate rejoué par le pilote sur la fusion : build `GOWORK=off`
  0, tests `theater`, `hostserver` et `publishedcontract` verts, `--check` 0 périmé, deux tsc 0, vitest `src/embed`, `src/lib`
  et `scene3d` 3 411 verts et seul `particleSimExact` rouge (déjà rouge à v0.2.8), `build:embed` vert ; `cmd/` : les 6
  rouges connus, `TestJobModuleFormatMapMesh` instable aussi sur la base. Témoin : 3 documents identiques octet pour
  octet à la base (même décodeur v1.11.1). Worktrees et branches d agents retirés.
  Pour C.1 (adaptation de LevelUp) : `Config.Source` devient `HTTPClient` + `Credentials` ; `BuildGate` et
  `BuildRevision` disparaissent ; lecture de `Usage.Textures` retirée ; `ErrGameNotFound` affiché ; côté web `doc`
  devient `document`, options neuves, `releaseSceneSession` au départ de la page. Garde réseau : le client de la scène
  remplace `CheckRedirect` et appelle `client.Do`, donc la vérification `netguard.Doer.Verifie` de LevelUp doit vivre
  dans le `Transport` du client passé, pas dans le `Doer`.
- [x] **B.4** #4 et #8 refaites sur 0.2.x (D-9). Gate : leurs tests ; mesure du temps d'ouverture d'un match Forge
  avant/après, journal de l'application (ses règles : pas de mesure A/B chronométrée, gain rapporté par le journal).
  Rendu (10/12, agent Sonnet, `feat/b4-forge`) : #4 refaite (`55a4dbdb` entrée d identité partagée, `fdca6899` construction
  mise en file sans que son échec soit rangé, `9396ca40` carte et calque lancés avant le film ; `IdentityOfChunk0` de B.3
  réutilisé) ; #8 refaite (`d31f0ec9`). Mesure de #8 (journal du serveur, Bazaar, trois films Slayer, CTF, KOTH, stats
  synthétiques, une exécution par version) : avant, trois calques de 13,2 s, 2,9 s et 2,6 s (59 Mo, 1,78 M triangles) ;
  après, un calque de 17,3 s (78 Mo, 2,89 M triangles), prêt tout de suite pour les autres modes. Le premier match s ouvre
  environ 4 s plus tard et chaque ouverture charge un calque plus lourd ; gain net environ 1,4 s sur trois modes.
  #4 `[x]` : fusionnée seule (`a5fbda44`). Gate rejoué par le pilote sur la fusion : build `GOWORK=off` 0, vet 0, tests
  `theater`, `hostserver`, `meshjobs`, `build` verts, `--check` 0 périmé, `cmd/` : les 6 rouges connus plus
  `TestJobModuleFormatMapMesh` (instable sur la base). Mesure réelle de #4 `[!]` : elle exige un téléchargement depuis l API
  Halo, interdit aux agents ; reportée au contrôle à l écran de C.6 (un match jamais ouvert en 3D : carte préparée pendant
  le téléchargement).
  #8 `[!]` : ABANDONNÉE, décision du user du 10/12 (« L abandonner », sur la mesure ci-dessus) ; pas de PR chez le
  contributeur, l ancienne #8 se ferme en B.6 avec la mesure. Branche et worktree retirés.
  Incident (10/12) : l agent a lancé l exécutable sans argument, qui a démarré l application sur le dossier réel de
  l utilisateur (`%LOCALAPPDATA%infinite-theater-3d`) pendant moins de 2 minutes : journaux, profil de la fenêtre,
  `index.json` réécrit à l identique (2 matchs), verrou et adresse laissés ; le pilote a retiré le verrou et l adresse
  (processus mort), aucun film ni jeton touché. La sous-commande `decode` écrit aussi son journal dans ce dossier sans
  `--data` : toute consigne d agent passe désormais `--data` à chaque commande de l exécutable.
- [x] **B.5** Les 7 commits de vitesse de la vue : mesure sur 0.2.x (images par seconde sur Live Fire et une carte
  Forge) ; refaits seulement ceux dont le gain se mesure. Statuer chacun `[x]` ou `[!]` avec la mesure.
  Mesure (10/12, pilote) : chaque commit porté seul sur `integration/hindsight` (`a5fbda44`), paquet web construit par
  variante, servi par l exécutable de la base (`serve --data --matches` dans le scratchpad, jamais le dossier réel),
  match Slayer de Live Fire déjà importé, page rechargée sans cache puis nom du paquet vérifié ; temps = chargement
  jusqu à la disparition de la barre et du crédit de chargement, puis 15 s de cadence d images. Résultats (secondes de
  chargement, premier passage = chauffe) : base 30,5 / 30,3 / 31,0 / 33,5 (chauffe) / 32,5 ; ede4d364 61,5 (chauffe) /
  33,5 / 33,2 ; a31fc00a 31,0 / 31,4 ; c23ee9f1 30,2 (chauffe) / 29,9 ; c23ee9f1 + f384c7ab 30,8 (chauffe) / 31,2 ;
  e22f9053 33,8 (chauffe) / 36,7 ; d7fc1421 33,8 (chauffe) / 32,0. Cadence : 84 à 86 images par seconde pour toutes
  les variantes, base comprise : plafonnée par l écran, elle ne départage rien.
  Verdict : aucun gain au-delà du bruit de la base (30,3 à 33,5 s) ; ede4d364 et e22f9053 plutôt plus lents.
  - 168005c6 `[~]` déjà dans 0.2.x (la vérification des shaders est sautée hors build de dev chez le contributeur).
  - ede4d364, c23ee9f1, a31fc00a, f384c7ab, d7fc1421, e22f9053 `[!]` non refaits : gain non mesurable (chiffres
    ci-dessus) ; les originaux restent sur `integration/levelup` du fork. f384c7ab mesuré avec c23ee9f1 seulement.
  - Carte Forge non mesurée `[!]` : sur Live Fire le bruit d une ouverture à l autre (3 s) dépasse de loin ce que ces
    commits promettent (lecture de tableaux de positions, quelques centaines de ms au plus, déduit de leurs messages) ;
    une mesure sur The Pit ne départagerait pas davantage. À revoir avec l utilisateur s il tient à la mesure Forge.
  Worktree `installation-08-wt-b5` et ses branches retirés (aucune jonction). Mesure Forge : le user n y tient pas (10/12).
  Question du user (10/12) : plafonner la cadence à 30 ou 60 images par seconde accélère-t-il le chargement ? Mesure
  sur la base, plafond posé par un script injecté dans la page (aucun code changé) : 30 i/s 27,1 et 26,3 s ; 60 i/s
  26,6 s ; sans plafond, juste après, 26,5 s. Aucun effet sur le chargement : l écart avec les 30 à 33 s de B.5 vient de
  la charge de la machine, qui a baissé. Le serveur de la scène est prêt en 4 s environ (journal) ; le reste se passe
  dans le navigateur.
- [x] **B.6** PR ouvertes chez lui (D-12), anciennes #2, #4, #8, #10 fermées ; tag du fork `v0.2.1-levelup.1` et
  release avec le paquet de la scène. Avec D-23, le tag suit sa dernière version fusionnée : `v0.2.8-levelup.1`.
  Fait (10/12, pilote) : diff du fork depuis v0.2.8 relu avant publication (aucun identifiant Xbox, aucun chemin du
  poste, 206 fichiers ajoutés dont 5 hors code, sans données) ; `integration/hindsight` poussée (a5fbda44) ; tag
  `v0.2.8-levelup.1` ; paquet de la scène construit sur l arbre propre (`infinite-theater-3d-scene-0.0.0-integration.a5fbda44.tgz`,
  sha256 6fc15978…f0c3, intégrité sha512-RbkMsc…DZEOA==, aucun chemin du poste dedans) ; release en préversion avec le
  paquet. Le contributeur a 17 commits après v0.2.8, sans version : hors de ce plan (D-23).
  En cours : branches des PR (agent Sonnet, `installation-08-wt-pr`, sur son `main` actuel) : décodeur publié, durcissement
  des lectures de fichiers (audit de B.2 ter, PR en plus de D-12 : correctifs de son code), entrée pour un hôte, carte
  avant le film. C.1 lancée en parallèle (elle n attend que le tag, pas les PR).
  Rendu (10/12, agent Sonnet) : quatre branches sur son `main` actuel (6cb7a01b), empilées 1 -> 2 -> 3 -> 4 (la 2 importe
  `himap` comme paquet du module racine, apporté par la 1 ; la 3 lit le champ `game` du serveur, apporté par la 2) ;
  conflits : sa copie du décodeur modifiée chez lui (`aad49ba3`, déjà dans v1.11.1), gardée supprimée ; un conflit de
  `Replay3DView.tsx` (les deux côtés gardés) ; copie engendrée du serveur inchangée sur son `main` (0 écrit, 0 périmé,
  aucune route neuve). Gates : build et vet 0 sur les quatre ; aucun test Go rouge sur une branche et vert sur son `main`.
  Rejoué par le pilote : têtes et empilement, et `shieldBarPixels` (que l agent disait hors de nos commits, alors que
  `84f8c3e8` touche les fichiers de la barre) : même échec au chargement sur son `main`, environnement. `particleSimExact` :
  fins de ligne, déjà rouge à v0.2.8.
  PR ouvertes chez lui : #11 décodeur publié, #12 durcissement, #13 entrée pour un hôte (brouillon, empilée), #14 carte
  avant le film (brouillon, empilée). Fermées avec renvoi : #2, #4, #10 ; #8 fermée avec la mesure de B.4 (D-25).
  Worktree `installation-08-wt-pr` retiré (aucune jonction), branches `pr/*` gardées sur le fork pour les PR.

## Piste C : LevelUp (moyen)

Modèle : Sonnet ; skills `arch-rules`, `frontend-patterns`, `color-tokens` selon les fichiers.

- [x] **C.1** Montées : décodeur v1.10.0 (`make tidy`), `replace` vers le fork au tag B.6, paquet web de la scène.
  `internal/scene3d` adapté à `theater` 0.2.x et à ses verrous (D-8). Amendement de l'ADR 0051 (verrous de
  Hindsight, décodeur unifié, copies rangées dans son module, nom Hindsight dans le crédit ; fork permanent de D-22 :
  fusion de ses versions une fois par version de LevelUp, outil de veille, test de contrat).
  Rendu 1 (10/12, agent Sonnet, 4 commits 1b89f5f2ac..856d97f1f3 sur `feat/rejeu-3d-hindsight`, après fusion de la release
  ca0ca7c325 ; un `replace` temporaire vers un dossier local, laissé non commité par une étape antérieure, retiré par le
  pilote) : décodeur v1.11.1, `replace` au tag du fork, paquet web de la release (intégrité vérifiée par le pilote) ;
  réseau prêté avec la garde netguard dans le `Transport` (test rouge sans elle), jetons par `tokencache` ; `BuildGate`,
  `BuildRevision`, `Usage.Textures` retirés ; `ErrGameNotFound` typé (fr, en) ; ADR 0051 amendée, ligne 0051 de
  `CLAUDE.md`, remerciements ; décisions de parité du décodeur v1.11.1 (plafonds de façade, polarités, clé
  `hinf_spike_grenade`, 21 décisions du 29/11 sans effet retirées). BLOQUANT trouvé : lien `-tags=scene3d` en échec,
  symboles `ooz` en double (copie de la scène rangée dans son module par B.1, plus la brique du lecteur de LevelUp ;
  sources C++ identiques au code près, vérifié par le pilote). Le témoin de B.1 ne couvrait pas le lien de LevelUp.
  Correctif du fork (agent Sonnet, décision du pilote dans le cadre de D-3 : copies gardées) : espace de noms
  `it3d_ooz` et pont `it3d_ooz_decompress` (e9b2559e ; intersection des symboles vide, lien `-tags=scene3d` et tests de
  `scene3d` verts sans option d édition de liens) ; refus de jetons Halo typé `theater.ErrAuthRejected` (387a9bdd ; la
  reconnaissance par le texte était fragile, constat de l agent). Tag `v0.2.8-levelup.2` et préversion (sans paquet web
  neuf). Les PR #13 et #14 n en ont pas besoin pour l application du contributeur seule.
  Rendu 2 en cours : montée au tag .2 et `errors.Is`, hauteur des zones d objectif transmise comme chez lui, deux
  rouges du témoin 2D « véhicules » à dater, nom FR de la grenade à pointes en EN (règle de `weapon_names.toml`).
  Rendu 2 (10/12, `00cb96d12c`, `ed43e99984`) : tag .2, `errors.Is(err, theater.ErrAuthRejected)` (test rouge sans la
  reconnaissance), `fr = "Spike Grenade"` ; zones d objectif : chez lui la scène lit `mapObjectives.zones[]` du document de
  rejeu, que le décodeur v1.11.1 publie déjà (`upZ`, `downZ`, `typeId`) et que LevelUp perdait à la conversion : servis
  (contrat étendu de trois champs, lus par la page 3D, règle 18), tests Go et web. Témoin 2D « véhicules » : mêmes deux
  rouges sur `ca0ca7c325` (avant C.1, worktree temporaire retiré) : traité en C.2. Rejoué par le pilote : `go build` avec et
  sans `-tags=scene3d` 0 (sans option d édition de liens), tests `scene3d` étiquetés et non étiquetés verts, `archlint` vert.
  Restent pour C.2 : fixtures en colonnes (2 Go, 3 web). Vérif écran ajoutée à C.6 : mur de la zone de colline en 3D,
  couleurs d équipe du HUD de la scène.
- [x] **C.2** Fixtures en colonnes régénérées (`LEVELUP_REGEN_COLUMNS_FIXTURES=1`) ; tests du décodeur côté LevelUp.
  Rendu (11/12, agent Sonnet, `5e56bf2025`, `1ed443962d`) : fixtures en colonnes au schéma 154 (elles dataient du 130 ;
  écart expliqué : champs des schémas 131 à 154, pistes allégées à 500 ms, `upZ`/`downZ`/`typeId` servis ; document
  fabriqué : un champ de plus décale le compteur de remplissage, déduit) ; aucun identifiant ni chemin du poste. Témoin 2D
  « véhicules » : vert sur la release, rouge dès les fixtures 151 ; cause : film `a521164d`, trois armes au repos hors carte
  deviennent des occupations des socles 12, 22, 23 (compte à rebours 97 s au lieu de 127 s, un cycle de plus à la fin),
  règle acceptée par le user le 10/12 (`config/replay_corpus.toml`, décision vérifiée par le pilote) : témoin régénéré.
  Rejoué par le pilote : `replayview` vert, vitest `features/match-replay` 7 343 verts.
- [x] **C.3** Catégorie par touche (dépendance, 11/12 : les documents du parc portent la catégorie seulement après la régénération unique de C.5 (règle 19) ; C.3 se fait juste après elle, avant C.6) (D-10, D-14) : concordance mesurée sur le parc régénéré (touches fatales, catégorie
  par touche contre catégorie de la mort, par arme), rangée dans `annexes_rejeu_3d_hindsight/concordance_categorie.md`
  avec le verdict (au moins 95 % ou non) pour la session qui fera l'affichage. Aucun code d'interface ni d'API ici.
  Fait le 11/12 (agent Sonnet, relu par le pilote) sur le parc régénéré (`couches-629f91be4244`, 1 463 documents) : les causes des frags ne sont pas dans l'artefact (rangées à part, produites à l'ouverture en 3D), référence prise = marque de tête du compteur du jeu (`eliminations[].headshot`). Touche fatale à 500 ms : concordance tête / pas tête 97,5 %, têtes retrouvées 93,0 %, fausses têtes 0,05 % ; verdict : sous 95 % pour les têtes retrouvées (BR75 94,8 %, Bandit EVO 90,2 %, Commando 93,4 % ; MA40, Sidekick, S7 au-dessus) : un taux de têtes par arme tiré de `hits[].category` serait sous-estimé, jamais gonflé. Annexe `concordance_categorie.md`. Décision du user (11/12) : « Oui 93% c'est bien, ça donne une très bonne idée du rendement » : la catégorie par touche suffit pour l'affichage du taux de têtes.
- [x] **C.4** Gates : `go test ./...` et `-tags=integration` des paquets touchés, `go test -tags=scene3d ./internal/scene3d/...`,
  `make desktop-test`, e2e Windows du serveur, specs de rasterisation, `npx vitest run` complet une fois par le pilote,
  `make check-types`. Revue adversariale du diff cumulé (Sonnet), puis revue finale (Fable) de A + B + C.
  Gates (11/12, pilote, en série, journaux lus en entier) : `go test ./...` 0 (255 paquets ok) ; `-tags=integration` des
  15 paquets touchés 0 ; build `-tags=scene3d ./cmd/server` 0 ; tests `scene3d` + `archlint` étiquetés 0 ; paquets du job
  Windows de la CI 0 ; briques 0 ; e2e Windows (arrêt propre) 0 ; lint ratchet : 1 ligne trop longue (aide de
  `diag-portages`, ajoutée par la branche), corrigée `93f1f83cf8`, relancé 0 ; `make desktop-test` 0 ; `make check-types` 0 ;
  imports entre features 0 ; vitest complet 0 (1 671 fichiers, 18 133 tests) ; rasterisation 3 sur 3.
  Revue adversariale (2 relecteurs Sonnet, une ronde) : jetons et réseau de la scène, 0 constat, 9 conditions tenues
  (limite notée : images de profil demandées par la page sans joueur, refusées ; vérif écran en C.6) ; données servies et
  page 3D, 0 constat, 10 conditions tenues. Revue finale Fable lancée.
  Revue finale (Fable, 11/12) : NON en l état. P0 vérifié par le pilote : l entrée pour un hôte (`web/src/embed/sceneDocument.ts`
  du fork) ne passe pas le document publié par l adaptation des canaux (`fromPublishedDocument`, appelée seulement par
  l application autonome) : dans LevelUp la scène perdrait dégâts, gestes, rechargements, vitalité, accroupi ; le test de
  contrat de l entrée nourrissait la forme de l application, pas celle d un hôte. Correctif dans le fork confié à un agent
  (adaptation à la frontière de l hôte, comme D-15 le fixe ; test rouge puis vert sur la forme publiée ; reporté sur les PR
  #13 et #14). P1 : séquence de C.5 complétée (D-20, ci-dessous) ; gardes du fork sans automate : workflow de CI ajouté au
  fork par le même agent. P2 : trois inexactitudes de l ADR 0051 et de `CLAUDE.md` corrigées (`7a89978465`) ; ancien dépôt
  de textures de la scène (455 Mo, plus lu) : backlog. Reste sans défaut : serveur hébergé sans la scène, réseau prêté,
  causes de mort, mise à jour du dossier 3D sans perte de match (déduit pour la lecture des dossiers de match).
  Correctif (11/12, agent Sonnet, vérifié par le pilote) : `fromPublishedDocument` appliqué à l entrée de l hôte, type servi =
  forme publiée, test sur la forme publiée rouge (2 sur 3) puis vert, test de contrat corrigé ; workflow `levelup-guards`
  du fork (build, tests `theater`, `hostserver`, `publishedcontract`, `--check`, types et tests de l entrée) : vert sur
  GitHub ; correctif reporté sur les PR #13 et #14 (poussées avec garde). Tag `v0.2.8-levelup.3` (db40b317), paquet de la
  scène neuf (sha256 92648779…c870, aucun chemin du poste, `crouchCommand` présent dans le paquet). LevelUp `645a75d181` :
  module et paquet au même tag, ADR 0051 complétée ; rejoué : `make check-types` 0, build `-tags=scene3d` 0, tests `scene3d`
  verts, vitest `match-replay` + `lib/replay` + `lib/desktop` 8 229 verts. Pas de seconde ronde de revue (aucun P0 restant).
- [x] **C.5** Fusion de `feat/rejeu-3d-hindsight` dans `release/v8.3.0`, CI lue. Fusion faite le 11/12 (`8cb436abc1`, la release n avait reçu que les notes du plan depuis la dernière synchronisation de la branche). CI de la release : rouge sur la fusion (govulncheck : GO-2026-7051 et GO-2026-7052 de `net/http`, corrigés en Go 1.26.12, publiés entre-temps et atteints aussi par du code antérieur ; baseline du décodeur : deux tests supprimés à sa v1.10.0), corrigé `5f16b17ae2` (Go 1.26.12, baseline) et `c14c5ed1ad` (image Go du Dockerfile, garde `TestDockerfileGoImageMatchesGoMod`) ; CI verte sur `c14c5ed1ad` (run 48687293773). Session des images Satellite prévenue le 11/12. Vérifications C.6 versées dans la collection `verifs` (7 lignes `h3d-c6-*`). Reste de C.5 : la séquence de production, à la publication (geste du user). À la publication de la 8.3.0 (geste du
  user) : régénération UNIQUE du parc, puis `backfill-usage-summary` (résumés d usage, révision `us9` du décodeur v1.11.1, D-20), puis `backfill-pad-tiers --force` (prises de socle, D-20), puis `backfill-killsource --force`, puis mesure « après » `diag-precision-film`
  rangée dans `mesures-precision/v1.10.0-<date>/` et comparée à v1.9.4 (D-11), puis `diag-portages` sur les 10 films de
  A.5 ter point 9 (copies des bases), à version égale.
  Séquence faite sur le poste le 11/12 (accord du user le même jour) : régénération unique par la session levelup-d8 (11:49 à 13:55, binaire de la release `be00d37d53`, décodeur v1.11.1 : 1 458 construits, 5 à jour, 5 échecs attendus : 3 cartes hors catalogue, 2 films vides), sauvegarde de la base partagée, puis, en série, code 0 pour toutes (13:58 à 15:26) : `backfill-usage-summary` (1 458), `backfill-pad-tiers --force` (1 458), `backfill-killsource --force` (1 462 films, 145 999 morts, 0 erreur), et les passes dérivées refaites après chaque régénération que la liste ci-dessus omettait (journal du 09/12) : `backfill-vehicle-takes --force`, `backfill-flag-grabs-net --force`, `backfill-bomb-stats --force`, `tactical-rasters --backfill`, `backfill-kickoff` (0 changement), `backfill-weapon-accuracy --force`, `backfill-role-timeline --force`. Mesure « après » rangée dans `mesures-precision/v1.11.1-2026-12-11/` (copie de la base) contre v1.9.4 : Fiesta 1.13 73,4 -> 74,7 %, Slayer classique 94,8 -> 95,9 %, classiques 92,7 -> 93,7 % de joueurs à 3 points ou moins de l'API ; lecture suffisante classique 95,1 -> 95,3 %, Fiesta 76,0 -> 77,1 %. `diag-portages` à version égale sur les 10 films : 6 films sans écart ; `1af26997` inchangé (20,8 s hors de toute vie nommée, cause connue) ; `3efe4592` : 6 joueurs toujours à 0 au sync contre 3,9 à 100 s au document, écart confirmé à version égale (versé au backlog). Production : copie des rejeux et passes sur le serveur = gestes du user à la publication.
  Dès que la release dépend de la scène Hindsight (paquet web et `replace` du `go.mod` montés) : prévenir la session des
  images Satellite (ou une ligne au journal), qui refait l'image Satellite de Catalyst (couches du masque macro corrigées
  dans Hindsight 0.2.0, pas de rétroportage dans `integration/levelup` : décision du user rapportée le 09/12).
- [x] **C.5 bis** (11/12, défauts trouvés par la session des images Satellite) : (1) construction 3D en échec sur Chasm et Breaker (`glTF json: unsupported value: +Inf`) ; cause vérifiée par un agent Sonnet : distances de début de niveau de détail des plantes à +Inf rangées par le jeu, coupées à la première valeur non finie (`44bdace7`, test rouge puis vert, Chasm et Breaker construits, Aquarius et Live Fire identiques octet pour octet ; variante Breaker Heavies non construite, même carte de base, déduit) ; fork `v0.2.8-levelup.4` (CI du fork verte, run 48844386540), LevelUp monté (`replace`, paquet web), gates : build `-tags=scene3d`, tests `scene3d`, archlint, 3 fichiers vitest de la scène. (2) blocs Forge sombres et sans texture : export et dossier 3D sains (agent Opus) ; vu aussi dans l'application du contributeur seule, construite à notre version : défaut de la scène ; décision du user (11/12) : pas de correctif chez nous, proposé au contributeur, acceptable pour les vues Satellite (backlog). (3) Rendu très sombre dans LevelUp contre l'application du contributeur (retour du user, 11/12) : agent Fable ; cause vérifiée sur les fichiers : les matchs enregistrés par l'ancienne scène n'ont ni sondes d'éclairage ni cubes de réflexion de leur carte Forge (0 sur 117 dossiers), LevelUp ne réenregistrait jamais un match, et le rattrapage de la scène n'a pas de client Halo dans l'hôte (« forge probes backfill skipped », 93 fois) ; correctif `d916d66190` (révision d'enregistrement : un ancien match se réenregistre une fois à sa prochaine ouverture, avec le jeton du joueur, et la scène refait la carte avec son éclairage) ; secondaire, en développement seulement : transcodeur Basis introuvable sous le cache de Vite (vérifié : la page HTML au lieu du fichier), `365edde351` (`optimizeDeps.exclude`, test qui démarre Vite). Gates rejoués par le pilote : build `-tags=scene3d`, tests `service/replay3d` et `scene3d`, golangci du paquet 0, 11 tests Vite. Effet à l'écran non vu (pas de navigateur pour l'agent) : vérification du user.
- [x] **C.5 ter** (11/12, retours du user : « sombre et ralenti ») : (1) lecture ralentie : la boucle de lecture repartait à chaque rendu de la vue 3D et perdait une image à chaque fois ; corrigé dans LevelUp (`useEffectEvent`, test rouge puis vert), confirmé à l écran par le user. (2) workers de la scène absents du paquet : livrés par le fork (`9a0f56b7`) et rangés par le plugin Vite de LevelUp (test). (3) cartes Forge sombres en HD : comparaison sur Detachment avec l application du contributeur ; cache de session qui jetait la carte et la couche HD pendant leur chargement sous le plafond de 512 Mio de la page hôte ; réservation dès qu elles sont tenues (`dc33d72d`, test rouge puis vert). Fork `v0.2.8-levelup.5` (CI verte, run 48874571958), LevelUp monté ; gates : vitest (10165), `tsc`, eslint, build `-tags=scene3d`, tests `scene3d`, archlint. Vérif écran : Detachment en HD (C.6).
- [x] **C.5 quater** (12/12, retour du user : « pas de réticule de visée, pas d éclat au tir, Empaleur sans texture ») : comparaison sur Detachment avec l application du contributeur, au même instant et en suivant le même joueur. Deux causes au réticule absent, toutes deux propres à LevelUp. (1) Le document complet servi à la scène était l artefact brut : sans les résolutions du titre que la page 2D reçoit (clés et rôles des armes, socles et objectifs de la carte, réglages de niveau, libellés), alors que le serveur du contributeur les pose. Sans clé d arme, la scène ne dessine ni réticule ni écran de visée, ni les socles d armes et leurs invites. Corrigé dans LevelUp : `resolveStored`, partagée par les deux documents, et le document complet ne réécrit que les clés qu une résolution change (test rouge puis vert). (2) Le HUD de la scène lisait ses polices, teintes et réticules au chargement du module, avant que la page lui donne l adresse du serveur (404, jamais refait) : corrigé dans le fork (`5ed72749`, test rouge puis vert), fork `v0.2.8-levelup.6` (CI verte, run 48892551608), LevelUp monté. Vu dans l application de développement : réticule, écran de visée de l Empaleur, socles et invite « Ramasser » affichés ; éclat et explosion au tir. Empaleur gris et sans texture : identique chez le contributeur, propre à sa scène. Gates : vitest `match-replay`, `lib/replay` et tests Vite (8231), `tsc`, build `-tags=scene3d`, tests `service`, `api`, `scene3d`, archlint, vet, golangci-lint des paquets touchés. Vérif écran : C.6.
- [x] **C.5 quinquies** (12/12, demandes du user : reprendre les versions 0.2.9 et 0.2.10 du contributeur, mesurer et accélérer l ouverture) : (1) versions 0.2.9 et 0.2.10 fusionnées dans le fork selon D-22 (adresses du serveur passées par la page hôte, routes de la bibliothèque de matchs refusées dans l hôte, minuteries de préparation des modèles effacées pour que la scène se libère, trouvé par instantané mémoire) ; fork `v0.2.10-levelup.2` (CI verte), LevelUp monté. (2) Étude du chargement par un agent Fable ; trois pistes retenues par le user : cache des programmes du processeur graphique à 1 Gio dans la fenêtre de bureau ; session de la scène gardée d un match à l autre, libérée 10 minutes après la sortie de la page ; carte retrouvée par sa clé et sa qualité (portage d une version du contributeur). Anticipation écartée par le user (le rejeu 3D s ouvre depuis plusieurs pages). Plafond du cache de session porté à 2 Gio sur mesure (carte de Bazaar estimée à 1,49 Go, ensemble à 1,8 Go). (3) Mesures : prêt en 30,5 s à froid ; la réouverture sur la même carte ne gagne que le chargement de la carte, le reste est propre au match (backlog). (4) Décodeur : portage des corrections du contributeur (chute du drapeau, porteur du crâne), PR #52 du décodeur, tag v1.12.0 à poser par le user, puis montée dans LevelUp. Gates : `tsc`, vitest de la scène, build `-tags=scene3d`, tests `scene3d`, tests de la coquille, `clippy`. Chaque match se régénère une fois en 3D.
- [x] **C.5 sexies** (12/12, accord du user sur trois pistes, après la mesure au repos) : couche du match gardée par son fichier partagé (fork, enrobage de la route d'état côté hôte) ; scène montée avant le document (fork : `SceneHost.document` facultatif et reprise du travail lancé ; LevelUp : hôte dès l'état prêt) ; bureau sans compression HTTP (capacité `CompressResponses`, ADR 0044). Fork `v0.2.10-levelup.3` (CI verte), avec les couleurs d'équipe de la barre de score (autre session). Mesure au repos sur Bazaar avant ces pistes : 57 s pour le premier match, 26,8 s pour le second sur la même carte. Lot suivant décidé par le user : armures basiques pour les inconnus, vraies armures pour lui et ses escouades.
- [x] **C.5 septies** (13/12, décision du user du 12/12) : vraies armures et motifs d'armes pour les profils déclarés, leurs amis et les membres d'escouade ; les autres portent l'une de 5 armures basiques, stable par joueur. Fork `v0.2.10-levelup.4` (CI verte).
- [ ] **C.6** Vérifications à l'écran pour le user, ajoutées à la collection `verifs` : ouverture d'un match natif et
  d'un match Forge en 3D, Seul / Masquer / Mettre en évidence, export vidéo avec HUD, vue « Satellite » ; Catalyst en 3D :
  sols de pierre sombre avec des plaques de mousse, pas un vert uni.
  Vu par le user le 11/12 : match Forge en 3D (Detachment, HD) éclairé et texturé, vitesse de lecture juste. Restent les autres lignes.

## Statuts, ordre, clôture

- `[x]` fait et vérifié ; `[~]` couvert ailleurs (référence) ; `[!]` non traité (raison écrite). Aucune case vide à la
  clôture.
- Une étape ne commence que si la précédente de sa piste est close (gate passé). B.2, B.3 et C attendent A.7.
- Clos = gate passé, plan mis à jour, entrée dans `.ai/thought_log.md`.

## Découvertes

Toute découverte hors périmètre s'écrit ici, sans correctif.

- (10/12, B.2 bis) `knockbacks`, `projectileCreations` et `attachments` gardent la condition « piste vivante » sur
  leur responsable : un auteur mort y est perdu comme l'était celui des dégâts. Non traité (hors de ce que la scène a
  montré perdre au témoin de B.2).

- 2026-12-09 (A.0) : l'agent a supprimé un fichier `ours.txt` dans un dossier temporaire partagé qu'il n'avait pas
  créé à cet endroit ; perte éventuelle pour une autre session, non vérifiable.
- 2026-12-09 (B.1) : chez le contributeur, la construction d'un calque Forge et celle d'une carte en KTX2 ne sont pas
  déterministes (empreintes différentes à code égal) ; 13 tests de `hinavmesh` échouent faute de fichiers
  `testdata/*.navmesh.blob` dans son dépôt ; 7 autres échecs préexistants (`himap`, `internal/weapons`,
  `internal/weaponicons`).
- 2026-12-09 (A.5 ter point 8) : `reloads[].place` publie l'index de joueur écrit par le message de recharge, de la même
  famille que celui des gestes ; il est sans doute faux sur les mêmes films (arrivants, sièges vacants). Non mesuré,
  non corrigé ici.
- 2026-12-09 (A.7.6, P2 de la revue, déduits sauf mention) :
  - l'auteur d'un geste ne consulte pas le pont pour une vie anonyme (`replay/document_gestes.go`, `auteurDeLUnite`), comme
    la victime d'une touche (`document_hits.go`, `resolveurDeTouches.victime`), et l'index du message gardé n'est pas compté ;
  - P1 (règle du user du 09/12 : toute règle estimée est un repli nommé), à traiter avant le tag, après la recherche des
    138 tirs : les sources de position estimées des tirs (`held`, `interp`, `nearest`, `last`, ambigu au plus proche) et
    la visée `LastKnown` ne sont pas au registre des replis (`replay/shots_remplissage.go`, `shots_visee.go:108`) ;
  - `NoTeams` du score : les compteurs nommés des slots bas ne sont pas lus (`score_timeline_stats.go:30`) ;
  - pings : deux tables de déquantification selon la source (`internal/grammar/vue_a_pings.go:42` et `:101`) ;
  - poussées : un 105 non apparié n'est compté nulle part (`internal/grammar/poussees.go:134`) ;
  - `position.ambiguous` peut compter deux fois (`replay/shots.go:174`).
- (10/12, capture B.2) `import --chunks --matches <copie>` lancé PENDANT qu'un serveur du fork tenait cette copie a
  rangé le match dans la bibliothèque de `--data` (la bibliothèque réelle de Hindsight ; retiré par le pilote, index
  remis à deux matchs). Serveur arrêté, le même import respecte `--matches` (rejoué). Cause non établie ; voisin du
  test déjà rouge `TestStoreLockedRefusesFetchAndMove` : à regarder en B.3 (verrou de la bibliothèque). Un film CTF importé sans statistiques (`bcb6d393`) n'a aucun drapeau dans le chemin de construction du fork,
  avant comme après B.2 (salves 0, captures 0), alors que l'artefact LevelUp du même film en a deux : à regarder en B.3
  (ce que l'hôte passe à la scène pour un film sans statistiques) et à l'écran (`verifs` `h3d-b2-ctf`).
- (10/12, grenades de distributeur) Sur `5d1df471`, une grenade est liée à une détonation alors que sa sœur intacte est
  supprimée 32 ms après celle-ci (délai 65 ms) : lien peut-être donné à la mauvaise grenade de la paire, déjà présent
  avec la borne de 66 ms (`replay/grenade_items.go`).

## Reprise de session

Lire ce fichier (cases), `git log --oneline -10` de chaque worktree, `ListAgents`, puis l'entrée la plus récente du
journal. Le plan parent garde l'historique de l'intégration précédente.
