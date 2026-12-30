# Plan 8.4.0 : reprendre la branche actuelle de Hindsight (décodeur et scène 3D)

Contrat d'exécution : skills `plan-execution` et `levelup-plan`. Études de l'étape 0 : `.ai/annexes_8_4_0/`
(`inventaire_decodeur.md`, `etude_fusion_scene.md`, `mesure_decodeurs.md`, `veille_amont.txt`).

## Objectif

LevelUp 8.4.0 affiche la scène 3D du contributeur telle qu'elle est au 2026-12-29 et lit les films avec ses corrections,
sans perdre nos ajouts (Seul, Masquer, Mettre en évidence, mini-carte, export, vue Satellite).

Critère de succès : ouverture du rejeu 3D pas plus lente que la référence du 14/12 (22 s premier match, 12 s match
suivant), aucun compte de l'API lu moins bien qu'avec le décodeur v1.12.2, CI verte.

## Décisions

- **D-1** (user, 2026-12-29) : on prend sa branche maintenant, sans attendre sa prochaine version ; version 8.4 créée
  depuis `release/v8.3.6`. Écart assumé à la règle « on fusionne ses versions publiées ».
- **D-2** (user, 2026-12-29) : les deux décodeurs sont comparés sur nos films, en lecture seule.
- **D-3** (pilote) : code amont figé au commit `4a2f260e`. Rien de plus récent n'entre dans cette version.

Validées par le user le 2026-12-29 (« ok lance le plan, fil séparé pour plus tard ») ; l'accord couvre les commits, les
branches poussées et les étiquettes du décodeur et du fork, pas la fusion dans `main` ni la régénération des rejeux :

- **D-4** : fusion en deux marches. Sa version publiée `v0.2.11` d'abord (étiquette de repli), puis `4a2f260e`. Si la seconde
  marche échoue à ses contrôles d'ouverture ou de mémoire, la 8.4.0 sort sur la première.
- **D-5** : pas de dessin dans un fil séparé en 8.4.0. Il ferait perdre la carte gardée entre deux matchs. Entrée de backlog.
- **D-6** : caches graphiques de l'application de bureau corrigés (512 Mio et 512 Mio au lieu de 1 Gio et 256 Mio), avec une
  descente par paliers : Chromium jette tout le cache s'il dépasse la limite de plus de 80 Mo.
- **D-7** : un seul décodeur, le nôtre, en v1.13.0 ; schéma du document 177 (au-dessus de son 176) ; aucun canal en double.
- **D-8** : horloge de manche : notre liste `roundClock` reste, la prolongation s'ajoute dans un champ neuf, sa scène est
  adaptée dans le fork.
- **D-9** : on reprend ses corrections UNE À UNE dans notre décodeur, jamais sa copie entière : sur 63 films elle perd des
  portages de drapeau (1 429 s d'erreur contre 565 s) et des lignes de score (301 joueurs contre 85), et décode deux fois
  plus lentement (658 s contre 324 s). Une règle qui n'améliore aucun compte, ou qui en dégrade un, n'entre pas. Genre 30 non
  publié. Aucune statistique de dégâts changée.
- **D-10** : une seule régénération des rejeux, à la publication (règle 19), sur accord du user.

- **D-12** (user, 2026-12-30) : effets d'élimination cosmétiques désactivés par défaut (scène `v0.2.11-levelup.3`) ; pas de
  petites optimisations de l'ouverture, seulement un gain de plusieurs secondes.
- **D-11** (user, 2026-12-29) : vérifier si nos optimisations et les siennes s'additionnent (piste V), décodeur et construction
  des cartes. Un gain n'entre que mesuré, à sortie identique.

## Pistes

Chemin critique : D1 -> D2 -> D5/D6 -> D7 -> F2/F4 -> F6 -> L1 -> L2.

| Piste | Dossier de travail | Branche |
|---|---|---|
| D décodeur | `halo-infinite-film-decoder-wt-840` (et un dossier par lot parallèle) | `feat/reprises-840` depuis `v1.12.2` |
| F fork de la scène | `installation-08-wt-840` | `feat/amont-2026-12-29` |
| C coquille de bureau | `LevelUp-wt-840-coquille` | `fix/caches-graphiques` depuis `release/v8.4.0` |
| L LevelUp | `LevelUp-wt-840` | `feat/hindsight-840` depuis `release/v8.4.0` |

Caches de compilation : `go-build-v840-<piste>`, supprimés à la clôture de la piste. Au plus deux tâches lourdes à la fois.

## Piste D : décodeur v1.13.0

Contenu détaillé des lots : `inventaire_decodeur.md`, section 2. Modèle : Sonnet, sauf D1 et D2 en Opus (lecture au bit près :
une erreur décale tout ce qui suit sans faire échouer la compilation).

- [x] **D1** Vieux films, fait le 2026-12-29 (`46886e8`, relu par le pilote, fusionné dans `feat/reprises-840`). Listes de messages
  lues : 1.8 0 -> 99,86 %, 1.9 95,5 -> 99,96 %, 1.10 95,4 -> 99,8 %, 1.4.1 0 -> 95 %, 1.5.1 0 -> 91 % ; dégâts lus en 1.10
  129 506 -> 192 621 ; 1.11 à 1.13 identiques. Formes anciennes propres à 1.4.1 et 1.5.1 trouvées ici (absentes chez lui). Genre 30 :
  aucun message réel, rien publié. Reprises en D2 : genres 27 (1.10) et 12, 14, 106 (1.8 à 1.10), prouvés.
- [x] **D2** Messages, fait le 2026-12-29 (`fca62c9` à `073efbe`, relu par le pilote, fusionné dans `feat/reprises-840` par
  `4ed57b1`, build, vet et suite relancés : seuls rouges attendus). `damage[].amt` (codes signés, accord 95,8 % avec nos points sur
  141 873 lignes), `shots[].secondBarrel` (6 979), `controlSpans[]` (584 modes alternatifs, 212 gâchettes pour Pistolet à plasma et
  Ravageur), `overtimeClock[]` (34 films), deux lignes d'ennemi et une de lieu pour les pings, lunettes de plus de 30 s 55 -> 17,
  téléportations 5 -> 7, genres 12, 14, 27, 106 ouverts sur les builds prouvés, numérotation des vieux builds appliquée au
  rattrapage des frags. Coût non mesurable. À D7 : examiner les frags rattrapés à part de dégâts aberrante en 1.5.1 (29 -> 38), ne
  filtrer que si un trou net les sépare des vraies ; deux goldens de plus (`golden_minibobine_familles.tsv`,
  `equivalence/minifilm.tsv`) ; retirer le nom de joueur des essais de recherche de `replay/`.
- [x] **D3** Drapeau, fait le 2026-12-29 (`71e5462`, `9ea9a75`, relu par le pilote). Sur 26 films CTF, manquants avant -> après :
  captures 40 -> 2, vols 113 -> 9, prises 295 -> 31, retours 100 -> 5, aides 45 -> 2 ; aucun événement en trop pour un humain ;
  événements sans joueur 199 -> 0 ; temps porteur 565 -> 563 s. Décision du pilote (cadre de D-9) : en grande bataille, les
  actions de drapeau nommées par l'entrée de l'entité sont publiées, parce qu'elles concordent avec l'API ; frags et aides de ces
  films restent refusés. `WithSeats` non porté : à retirer dans le fork (F2). À la clôture : `objectives.Rev` et son golden.
- [x] **D4** Vies, socles, canaux, fait le 2026-12-29 (`0e1d6de`, règles relues par le pilote, fusionné avec D3 dans
  `feat/reprises-840` ; seuls rouges : la forme du document et la révision des objectifs, attendues jusqu'à D7). Les 202 retraits
  à expliquer étaient un artefact de comparaison (socles appariés par position, sans l'arme) : aucun retrait hors aperçu. Joueur
  immobile : test rouge puis vert, vies en trop 155 -> 152. Aperçus écartés : 821, prises nommées 3 143 -> 3 153. Décision du pilote
  (cadre de D-9) : on garde nos 821 et non ses 969, ses deux autres voies de retrait n'ont pas de preuve. Canaux neufs :
  `grenadeSwaps` (830), sprint et escalade à la milliseconde, valeur du surbouclier. Vitesse du corps : +29,5 % de poids compressé,
  donc option `Options.VitessesDesCorps`. CORRIGÉ le 2026-12-29 : la scène ne recalcule PAS la vitesse, sans elle les corps suivent
  la grille de positions et peuvent trembler. LevelUp allume donc l'option (L1) : 2,1 -> 2,7 Mo par rejeu en moyenne, environ
  0,9 Go de plus pour le parc.
- [x] **D5** Sorties de lunette, fait le 2026-12-29 (`6dd7763`, `337c983`, relu par le pilote, fusionné dans `feat/reprises-840`) : visées
  qui traversent une touche reçue, armes concernées ou inconnues, 1 239 -> 4 ; durée totale 24 630 -> 22 469 s. Règle du coup
  contredite par le film 1 fois sur 985, règle du changement d'arme 2 sur 371. Table des 26 armes contrôlée sur le jeu installé.
  Deux replis nommés et comptés, champ `coverage.scope`.
- [x] **D6** Lien projectile vers tir, fait le 2026-12-29 (`4359cff`, `b8465db`, relus par le pilote, fusionnés par `f1a2b6a`). Le film écrit
  le créateur du projectile (accord 2 592 sur 2 592 avec les vrais lanceurs) : cette lecture passe avant toute estimation. Liens
  4 698 -> 4 411 : 219 bons gagnés, 504 mauvais retirés (fusils et pistolets surtout), aucun vrai lien perdu, ambigus 352 -> 23. Restent deux
  replis comptés (visée à plus de 105 degrés sans créateur lu, type `572976be` jamais lié). DÉCISION du pilote : le départage par la vitesse,
  repris puis retiré, ne résolvait plus que 2 liens ; `LaunchSpeeds` n est donc repris ni dans le décodeur, ni dans le fork, ni dans LevelUp.
  La précision par arme ne lit pas ce lien (vérifié : écrit à un seul endroit, lu nulle part).
- [x] **D8** (D-11) Rejets rapides des balayages bit à bit, fait le 2026-12-29 (`c3fb22c`, relu, fusionné dans `feat/reprises-840`) :
  temps de décodage -20 % puis -14 % sur les deux tours de six films (17 % en moyenne), sortie identique octet pour octet sur 13
  films, tests d'égalité avec l'ancienne lecture. Fait monter aussi l'empreinte de la couche `source` (D7).
- [x] **D7** (publié en `v1.13.0`, puis `v1.13.1` pour trois garde-rails de LevelUp : lancer `archlint` contre le décodeur local AVANT d'étiqueter) Schéma 177, révisions, goldens, chronique ; revue adversariale (Sonnet) ; CI ; étiquette `v1.13.0` et publication.
  Clos en local le 2026-12-29 (`61004d9` à `3724211`, relu, suite relancée par le pilote), mesure sur 63 films dans `mesure_v1130.md`. PR 55 du
  décodeur. Revue par deux contextes neufs : 0 P0, 1 P1, 4 P2. P1 (joueur différent entre l'action et le portage du drapeau) mesuré à
  0 cas sur 1 053 prises et vols : rien à corriger. Les 4 P2 corrigés dans `597415c`, dont 69 valeurs de surbouclier en double sur
  149 épisodes, vues sur les vrais films.

Contrôle commun : mesure rejouée sur les 63 films avec `D:/LevelUp/outils-gestes/mesure-decodeurs-840` ; écarts frags, morts et
aides au plus 700, 606 et 271 ; durée totale de décodage au plus 10 % au-dessus de 324 s.

## Piste F : fork de la scène

Étapes et contrôles : `etude_fusion_scene.md`, tableau « Étapes fermées et gates ».

- [x] **F0** Fusion de `v0.2.11` (`e2c18690`, relue par le pilote) : décodeur publié v1.12.2, aucune route neuve, aucun test rouge
  nouveau (11 rouges identiques sur les deux versions de départ). Poussée sur `integration/hindsight` ; étiquette de repli
  CI verte (run 52540284484), préversion `v0.2.11-levelup.1` publiée le 2026-12-29 avec son paquet web.
- [x] **F1** Fusion de `4a2f260e` (`099a8d50`), résolutions mécaniques, contrôles relus par le pilote : copie du décodeur absente,
  serveur hôte inchangé, 35 fichiers à fusionner à la main (9 Go, 26 web), liste dans `conflits_f1.md`.
- [x] **F2** Serveur, fait le 2026-12-29 (`2c3d95a0`, relu par le pilote, `fusion_go.md`) : build, vet, générateur et tests de l'hôte
  verts ; 38 routes sur 108 ; aucun appel à sqlite3. Restent dans l'hôte six groupes de fichiers de lancement, nécessaires à la
  compilation. `publishedcontract` rouge jusqu'à v1.13.0. Ce qui attend le décodeur (second canon, compte d'ennemis d'un ping,
  vitesses de lancer) est listé dans `fusion_go.md` et se fait en F4.
- [x] **F3** Page, fait le 2026-12-29 (`57e16b3c`, relu par le pilote, `fusion_web.md` et `fusion_vue.md`) : 26 fichiers, tous nos
  ajouts rebranchés, clé de carte retirée au profit de la sienne, ressources neuves libérées à la fermeture. `tsc` à 0 erreur, 7 430
  tests verts, 0 rouge. Serveur et page réunis dans `feat/amont-2026-12-29`.
- [x] **F4** Frontière du document. Page faite le 2026-12-29 (`57e91e34`, relue) : horloge de manche et prolongation, zone touchée, canaux
  neufs, repli de la charge des armes. Projectile collé : reste sur l'os, l'échelle de sa pose n'est pas prouvée. RESTE, après D7 : forme de
  `amt`, reprises Go du tableau de `fusion_go.md`, `publishedcontract` vert.
- [x] **F5** Paquet web, fait le 2026-12-29 (`205a5272`, relu) : three embarqué avec le même correctif que son application, trois workers,
  tout fichier atteint est livré, +11 %. Deux filtres anciens corrigés : pings d'un joueur masqué, fil de médailles à l'export.
- [x] **F5 bis** Cache d'encodage, fait le 2026-12-29 (`fcc0f4e6`, `cache_encodage.md`). CORRECTION de V2 : le serveur s'en servait déjà
  pour les cartes et les couches, dans la 8.3 aussi (vérifié à `acb62008`) ; l'étude mesurait des commandes qui ne l'avaient pas. Aucun
  gain neuf pour le joueur. Reste utile : plafond de 2 Gio (il n'y en avait aucun ; 1,5 Go sur ce poste), entrées abîmées refaites,
  disque plein toléré.
- [x] **F6** (publié : `v0.2.11-levelup.2`, commit `eee8d479`, CI verte) Revue finale du fork par un contexte neuf (Fable), CI, étiquette `v0.2.11-levelup.2`.
  Revue faite le 2026-12-29 (`revue_scene.md`) : 0 P0, 1 P1 (deux routes d'armes sans le dossier du jeu de l'hôte, relu par le
  pilote), 7 P2, aucun ajout perdu. Tout se corrige avant l'étiquette, sauf P2-2, couvert par la garde de format de LevelUp (format de
  carte 156 -> 160 vérifié : un serveur 8.3 se replie sur son propre dossier). Corrections faites (`6e3769eb` à
  `8e724ef8`, relues, tests et générateur relancés) ; les icônes d'armes, du HUD et des rangs lisent aussi le dossier du jeu de l'hôte.
  À brancher en L1 : `theater.ErrGameDownloading` (état `failed`) comme `ErrGameNotFound`, et relancer `PrepareLibraries()` ensuite.
  Seul / Masquer ne s'applique pas aux sons, avant
  comme après la fusion : le user demande le 2026-12-29 qu'ils coupent aussi les sons des joueurs masqués (L4).

## Piste V : vitesse, études en lecture seule (Fable)

- [x] **V1** Décodeur, fait le 2026-12-29 (`vitesse_decodeur.md`) : sa copie descend de notre v1.3.x, d'avant nos optimisations ; il n'a
  rien de plus rapide que nous. Temps processeur sur 6 films : 63 s contre 146 s. Dans notre code : 20 % de gain prouvé, retenu en D8. Ses
  deux couches neuves (postures, horloge de manche) coûtent 10 à 25 % si on les copie : D2 les écrit dans la marche existante.
- [x] **V2** Cartes, fait le 2026-12-29 (`vitesse_cartes.md`) : les gains se cumulent. Construction, notre version contre la sienne :
  Aquarius 43 s -> 17 s, Solitude 43 s -> 29 s (poste chargé). Nos gains d'ouverture sont complémentaires des siens. Nos anciennes
  branches de vitesse n'apportent plus rien telles quelles. Retenu : F5 bis. Limite de mémoire de construction (3,6-4,0 Go ->
  2,5 Go pour 1 à 3 s de plus) : backlog, utile aux postes de 16 Go.

## Piste C : coquille de bureau

- [x] **C1** Caches graphiques (D-6), fait le 2026-12-29 (`0bd936baeb`, relu par le pilote) : 512 Mio des deux côtés, descente par
  paliers, rien d'effacé. `cargo test`, clippy et fmt verts. Cache de ce poste : 49 Mio, donc pas de gain attendu ici ; la
  correction protège les gros caches. Vérifié en L2 le 2026-12-30 : relance immédiate avec des arguments différents réussie 3 fois sur 3 ; les trois
  arguments n'apportent rien (clip rendu fenêtre réduite ou cachée sans eux), non repris. Question d'origine : relance de l'application juste après une mise à jour (WebView2 refuse
  une fenêtre aux arguments différents tant que son ancien processus vit), et l'intérêt des trois arguments
  « anti-ralentissement en arrière-plan » pendant un rendu de clip.

## Piste L : LevelUp

- [x] **L1** (fait le 2026-12-29 : décodeur `v1.13.1`, scène `v0.2.11-levelup.2` ; Go complet, intégration et web complet, 18 909 tests, verts) Montée du décodeur, du `replace` et du paquet web ; clé de carte retirée ; ADR 0051 amendée. Contrôle : build et tests
  `scene3d`, `archlint`, `tsc`, tests web de la scène, `go test ./...`, tests d'intégration des paquets touchés.
- [x] **L2** (fait dans la nuit du 29 au 30/12, `mesure_ouverture_3d.md`) Ouverture et mémoire sur une copie isolée. Contrôle : au plus 20 % plus
  lent que la référence, aucune perte du contexte graphique en 6 ouvertures. Tenu : premier match 18,2 à 19,6 s (référence 22 s), autre match sur la
  même carte 11,1 à 11,5 s (référence 12 s), 0 perte. Pas de repli. Contre la 8.3.5 mesurée la même nuit : retour sur un match déjà vu 2 s
  plus lent (9,6 s contre 7,7 s), page jusqu'à 0,7 Go de plus, lecture et clips plus rapides.
- [x] **L4** (demande du user, 2026-12-29 ; fait le même jour, `bc25df38e5`, relu, fusionné dans `release/v8.4.0`) Seul et Masquer coupent les sons des joueurs masqués. LevelUp joue lui-même le son des vues 2D
  et 3D (la scène est muette, vérifié) : un seul correctif, dans `features/match-replay/sound`, export compris. Branche
  `feat/sons-joueurs-masques`. Contrôle : piste identique sans joueur masqué, tests par famille de sons, garde-rail
  (`soundOwners.guard.test.ts`). Clips des temps forts : tous les sons, comme leur image. Reste une ligne à écouter dans `verifs` (L3).
- [x] **L3** (revue finale faite le 2026-12-29 : aucun P0 ni P1, trois P2 corrigés dans `70c00230cc` et `db20ead946` ; CI et Release vertes sur
  `8998688920` ; 13 lignes `hs840-*` versées à la liste `verifs` ; reports au registre et au backlog le 2026-12-30) Revue finale du diff (Fable), CI de la release, vérifications à l'écran versées à la liste du user, journal, reports.

À la publication, sur accord du user : régénération unique, puis les rattrapages que le contenu retenu exige (résumé d'usage,
prises de socle, causes de mort) et les passes dérivées du 11/12.

## Statuts, ordre, clôture

`[x]` fait et vérifié ; `[~]` couvert ailleurs (référence) ; `[!]` non traité (raison). Aucune case vide à la clôture. Une étape ne
commence que si celles dont elle dépend sont closes : contrôle passé, plan à jour, entrée au journal.

## Découvertes

Hors périmètre : noter ici, ne pas corriger.

## Reprise de session

Lire les cases, `git log --oneline -10` de chaque dossier de travail, puis la dernière entrée du journal.
