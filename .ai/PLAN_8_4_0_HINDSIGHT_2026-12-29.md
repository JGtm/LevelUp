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

- [ ] **D1** Vieux films : genre de coup, queue du tir, versions des messages. Contrôle : sur les 13 films 1.8, au moins 94 %
  des listes de messages lues jusqu'au bout (0 % aujourd'hui) ; comptes des builds 1.9 à 1.13 identiques.
- [ ] **D2** (après D1) Montants de dégât, canon du tir, mode alternatif, téléportations et lunette en milieu de trame, pings
  (libellé inversé corrigé), horloge de prolongation. Contrôle : tests par message, corpus témoin sans perte.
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
  donc publiée seulement avec `Options.VitessesDesCorps`, éteinte par défaut.
- [ ] **D5** (après D2) Sorties de lunette. Contrôle : portées qui traversent une touche reçue, avant et après.
- [ ] **D6** (après D2) Lien projectile vers tir. Contrôle : liens résolus comptés, aucun lien perdu.
- [ ] **D7** Schéma 177, révisions, goldens, chronique ; revue adversariale (Sonnet) ; CI ; étiquette `v1.13.0` et publication.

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
- [ ] **F3** Page (36 fichiers), dessin dans la page. Opus pour `Replay3DView.tsx`, `replayScene3d.ts`, `exportHud.ts` (fusion de
  sens : un branchement perdu ne casse pas la compilation), Sonnet pour le reste.
- [ ] **F4** Frontière du document (horloge, dégâts, canaux neufs), test de contrat. Sonnet. Après D7.
- [ ] **F5** Paquet web et troisième worker. Sonnet.
- [ ] **F5 bis** (D-11) Son cache d'encodage de textures, qui ne sert chez lui qu'aux armes, branché sur les cartes et les couches de
  match, avec un plafond de disque et un retrait des plus anciennes. Contrôle : fichiers produits identiques octet pour octet ;
  second mode de Solitude autour de 4 s (23,5 s sans), autre carte Forge autour de 19 s (24 s sans). Sonnet, après F2.
- [ ] **F6** Revue finale du fork par un contexte neuf (Fable), CI, étiquette `v0.2.11-levelup.2`.

## Piste V : vitesse, études en lecture seule (Fable)

- [ ] **V1** Décodeur : où passe le temps des deux côtés, à travail égal ; idées de l'un utiles à l'autre. Rapport `vitesse_decodeur.md`.
- [x] **V2** Cartes, fait le 2026-12-29 (`vitesse_cartes.md`) : les gains se cumulent. Construction, notre version contre la sienne :
  Aquarius 43 s -> 17 s, Solitude 43 s -> 29 s (poste chargé). Nos gains d'ouverture sont complémentaires des siens. Nos anciennes
  branches de vitesse n'apportent plus rien telles quelles. Retenu : F5 bis. Limite de mémoire de construction (3,6-4,0 Go ->
  2,5 Go pour 1 à 3 s de plus) : backlog, utile aux postes de 16 Go.

## Piste C : coquille de bureau

- [x] **C1** Caches graphiques (D-6), fait le 2026-12-29 (`0bd936baeb`, relu par le pilote) : 512 Mio des deux côtés, descente par
  paliers, rien d'effacé. `cargo test`, clippy et fmt verts. Cache de ce poste : 49 Mio, donc pas de gain attendu ici ; la
  correction protège les gros caches. À vérifier en L2 : relance de l'application juste après une mise à jour (WebView2 refuse
  une fenêtre aux arguments différents tant que son ancien processus vit), et l'intérêt des trois arguments
  « anti-ralentissement en arrière-plan » pendant un rendu de clip.

## Piste L : LevelUp

- [ ] **L1** Montée du décodeur, du `replace` et du paquet web ; clé de carte retirée ; ADR 0051 amendée. Contrôle : build et tests
  `scene3d`, `archlint`, `tsc`, tests web de la scène, `go test ./...`, tests d'intégration des paquets touchés.
- [ ] **L2** Ouverture et mémoire avec l'outil du 14/12, sur une application de test. Contrôle : au plus 20 % plus lent que la
  référence, aucune perte du contexte graphique en 6 ouvertures. Sinon, repli de D-4.
- [ ] **L3** Revue finale du diff (Fable), CI de la release, vérifications à l'écran versées à la liste du user, journal, reports.

À la publication, sur accord du user : régénération unique, puis les rattrapages que le contenu retenu exige (résumé d'usage,
prises de socle, causes de mort) et les passes dérivées du 11/12.

## Statuts, ordre, clôture

`[x]` fait et vérifié ; `[~]` couvert ailleurs (référence) ; `[!]` non traité (raison). Aucune case vide à la clôture. Une étape ne
commence que si celles dont elle dépend sont closes : contrôle passé, plan à jour, entrée au journal.

## Découvertes

Hors périmètre : noter ici, ne pas corriger.

## Reprise de session

Lire les cases, `git log --oneline -10` de chaque dossier de travail, puis la dernière entrée du journal.
