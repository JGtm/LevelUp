# PLAN — Temps forts d'un match : détection, puis clips vidéo en 3D (2026-11-15)

Statut : **CLOS le 2026-12-07 (item T.11 du plan `.ai/PLAN_BACKLOG_2026-12-06.md`, qui a traité les six oublis relevés le 2026-12-06 : items T.1 à T.10 ; reports au registre). Historique : rédigé le 2026-11-15, mis à jour le 2026-11-29, validé par le user le même jour (« Oui go »), en exécution. S'exécute APRÈS la
clôture du lot du plan `.ai/PLAN_REJEU_3D_2026-11-15.md` qui monte la scène 3D dans la page match
(section « Dépendance », bloc du 2026-11-29). D-1 à D-6 tranchés le 2026-11-15 (« ok bien »), D-5 et D-6
amendés par D-8 (messages du user du 2026-11-25) ; D-7 (rangement des temps forts détectés) : statut non
tranché, question au user ; D-10 (réglages des clips) à instruire puis à trancher avant l'item C.2.
Exécution en pistes parallèles (section 1 bis) : Sonnet par défaut, Haiku, Opus si nécessaire, Fable pour l'étape 0 et la revue finale.**
Contrat d'exécution : skill `plan-execution` (ordre strict dans chaque piste, un item clos et vérifié avant le suivant,
aucune case vide à la clôture, zéro fix hors périmètre, découvertes en section 8). Grille relue : skill
`plan-review` et son complément `levelup-plan` (relue le 2026-11-29, constats corrigés dans ce texte).
Statut des items : `[x]` fait, `[~]` couvert ailleurs (référence écrite), `[!]` non traité (justification écrite) ;
aucune case vide à la clôture.

**Amendé le 2026-11-29** (mise à jour du plan après les décisions du user du 2026-11-25 et la façade de la
scène 3D faite le 2026-11-29). Ce bloc prime sur les sections qu'il contredit.

- **D-8 — cadrage des clips, décidé par le user le 2026-11-25** (entrée du journal du 2026-11-25, entrée du
  backlog « Clips vidéo des temps forts rendus depuis le rejeu 3D »). Amende D-5 et D-6.
  - Les temps forts deviennent des **clips vidéo rendus depuis le rejeu 3D**.
  - Caméra : la **vue subjective (1re personne) du joueur qui réalise le temps fort**, et elle seule. Le choix
    de caméra de D-5 (3e personne, suivi cinématique) est retiré.
  - Rendu sur l'**application de bureau seulement**, **en arrière-plan**, sans affichage. Le serveur hébergé
    n'a ni carte graphique ni fichiers du jeu : aucun rendu ni section de clips chez lui.
  - Joueurs traités : les **joueurs sélectionnés** ; par défaut le joueur actif ; les amis sont une option.
  - Rangement : une **section à part dans la page Médias**, distincte des captures du joueur. D-6 disait « dans
    Médias, avec les captures, marqué clip généré » : c'est remplacé.
- **Ce que la façade apporte (vérifié le 2026-11-29 dans le fork, branche `integration/levelup`).** La scène 3D
  se monte dans la page par `mountScene(el, host)` (`web/src/embed/mountScene.tsx`, interface `SceneHandle`,
  méthode `exportSource` ligne 83). Le handle rend `exportSource()` (`mountScene.tsx:175`), un `Replay3DExportSource`
  (`web/src/features/match-replay/export/replay3dExportStore.ts:72`) : `beginExport(setup)` (:74),
  `exportFrame(frame)` rend un canvas 2D image par image (:85), `exportPendingLoads()`, `endExport()` (:96).
  `host` accepte déjà `followedXuid` et `cameraMode` (conception : `annexes_rejeu_3d/facade_conception.md`
  § 2.3). La façade rend donc les images ; **elle n'encode rien**.
- **Qui encode la vidéo (vérifié).** L'encodage est dans la page, pas dans la façade. Chez le contributeur :
  `replayVideoEncoder.ts` (même dossier `export/`) ouvre un `VideoEncoder` WebCodecs (:842), un conteneur MP4
  par `mediabunny` (`Mp4OutputFormat` :803, écriture en flux `StreamTarget` :804), 60 i/s par défaut en 3D
  (`EXPORT_FPS_3D` :119), le son encodé par la même brique (`canExportAudio`, `audioEncoderConfig`). LevelUp a
  déjà le même module pour son export 2D : `apps/web/src/features/match-replay/export/replayVideoEncoder.ts`
  (`openVideoExport` :337, `new VideoEncoder` :380, `Mp4OutputFormat` :349), `mediabunny` dans
  `apps/web/package.json:35`, le mixage des sons dans `features/match-replay/sound/replayAudioMix.ts`.
  Conséquence : **le ffmpeg livré avec le bureau n'est pas nécessaire à l'encodage** (déduit ; C.1 le confirme
  sur WebView2). D-5 est amendé en D-9.
- **Ce qui manque (vérifié).** (1) La boucle de rendu 3D du contributeur (`take3dScene`, relance du rendu quand des
  modèles chargent, `useReplayExport.ts:509-544`) vit dans son hook d'export, hors façade ; le
  `useReplayExport.ts` de LevelUp n'a aucune branche 3D (recherche vide, 2026-11-29). Le lot C écrit donc une
  boucle de rendu de clip, reprise de la sienne, sans toucher à l'export 2D de LevelUp. (2) Rien ne rend en
  arrière-plan : la scène a besoin de WebGL dans une page, et chez lui un onglet caché ralentit (« dix fois plus
  lent que le temps réel » avec `setTimeout`, `replayVideoEncoder.ts:925`, parade `eventLoopYield.ts`). Il
  faut une fenêtre de rendu sans affichage : à mesurer en C.1, la coquille Tauri la crée si besoin (item C.2b).
  (3) Un canal pour remettre le MP4 au serveur de LevelUp : le sien le fait par un `PUT` en flux
  (`internal/server/serve_exports.go:5-7`), mais range le clip dans son dossier de matchs, pas dans la
  bibliothèque de médias de LevelUp (ADR 0046). (4) Le choix du joueur suivi pour un moment : couvert par
  `followedXuid` et `cameraMode` (déduit) ; la ligne « clips en vue subjective » de l'item PR.4 du plan 3D est
  à confirmer par C.1 ; sinon c'est une demande de façade, à faire avant C.2.
- **Dépendance au plan 3D.** Les lots 0 et A (détection, aucune 3D) et la maquette T1 peuvent démarrer dès le
  go ; D-4 impose seulement que rien n'apparaisse sans la 3D. Les lots B, C et D attendent la **fermeture, dans le
  plan 3D, du lot « lecteur 3D »** (commutateur 2D / 3D dans la page match, items C.5 et C.6 du plan 3D à la date
  de ce texte), de la **préparation automatique d'une carte** (D-24 du plan 3D : la carte doit être prête pour
  rendre un clip ; `Prepare` et `Status` de la façade) et de l'**intégration de la façade dans LevelUp** (montage du
  `http.Handler` et de `mountScene`). Les numéros d'items du plan 3D bougent pendant sa réécriture : l'exécutant
  les relit avant de lancer B.2. Fait au 2026-11-29 : façade Go et web écrites sur le fork (PR.3 du plan 3D).
  Pas fait : intégration dans LevelUp, installation de la 3D (lots A et B du plan 3D).
- **Reste à instruire (D-10), avant l'item C.2** : durée et bornes d'un clip, nombre de clips par match, place sur
  le disque, moment du rendu, rendu pendant qu'une partie tourne, sort des clips sur le serveur hébergé, sens de
  « amis ». Proposition de départ dans D-10. Sans décision, C.2 à C.6 ne démarrent pas ; le reste du plan
  avance.
- Worktrees, modèles et jalons : section 1 bis (worktrees au même endroit que ceux des autres plans, sous
  `Downloads/Scripts` à côté du dépôt, jamais sous `C:\t` ; Sonnet par défaut ; Fable pour l'étape 0 et la revue
  finale ; gates par lot ; vérifications à l'écran groupées à la fin).

**Amendé le 2026-11-17** par le plan maître `.ai/PLAN_MAITRE_8_3_0_2026-11-17.md` (ordre entre plans, fichiers
partagés, borne de 4 agents d'écriture commune aux quatre plans ; ses worktrees `C:/t/tf-<piste>` sont
remplacés par ceux de la section 1 bis, car `C:\t` est vidé après 72 h).
Ce plan garde son propre go. Points portés ici :
- les maquettes B.1 et D.1 se dessinent DANS les cadres validés de la refonte du rejeu (Standard, Cinéma,
  Plein cadre) ; les repères de la barre de lecture y figurent dans les DEUX barres (celle du Standard et la
  barre d'une ligne) ;
- B.3 écrit `ui/ReplayTransport.tsx` après l'item E.2 de la refonte ;
- la table des médailles du film est montée : `release/v8.3.0` porte le décodeur v1.4.1 ;
- un besoin de changer le décodeur ou le document de rejeu revient au user avant tout code.

Constats relus le 2026-11-15 sur `origin/release/v8.2.0` (`0ccbed4e2c`) et sur le projet csstat
(`<poste>\Downloads\Scripts\csstat`, `docs/highlights-pipeline.md`). L'exécutant les RE-VÉRIFIE
sur sa base, `release/v8.3.0` (le user a sorti la 3D et les temps forts de la 8.2.0 pour la 8.3.0 le
2026-11-15) : le plan 3D aura changé le rejeu entre-temps.

---

## 0. Objectif et critère de succès

Idée venue du projet csstat d'un ami du user (CS2). Il trouve les meilleurs moments d'un
match, les note, calcule les bornes du clip, puis le filme en pilotant le jeu et ffmpeg. Le user
(2026-11-15) :
- la détection ne doit pas reposer sur les seules médailles, même si elles couvrent l'essentiel ;
- sans la 3D, des temps forts en 2D ne valent pas la peine d'être regardés ;
- l'aboutissement est le clip vidéo rendu par notre lecteur 3D ;
- le plan s'exécute après la 3D.

Rien n'est repris du code de csstat : seule l'idée et la démarche (noter, regrouper, borner, fusionner)
sont reprises, avec crédit dans l'ADR et la note de version.

| Lot | Effort | Ce que le user verra | Critère de succès |
|---|---|---|---|
| 0 | moyen | Une page de vote sur des moments candidats | Vérité terrain écrite (votes du user, sur ses propres matchs) ; mesure « médailles seules » contre « médailles et contexte » sur le même jeu |
| A | lourd | Rien à l'écran | Détecteur pur testé, qui atteint le seuil de D-2 sur la vérité terrain ; temps forts rangés par match, chacun porté par le joueur qui le réalise |
| B | moyen | Temps forts listés sur la page match et repères dans la barre de lecture du rejeu 3D | Maquette validée AVANT code ; sauts exacts au début du moment, caméra sur le joueur du moment ; rien hors bureau sans 3D (D-4) |
| C | lourd | « Créer le clip » sur un temps fort ; clip rendu en arrière-plan, vue subjective du joueur du moment, rangé dans la section « Clips » de la page Médias | Rendu par la scène 3D (façade, `exportSource()`), encodage MP4 par le module d'export de LevelUp (WebCodecs, D-9), fichier lu sans erreur, durée = bornes ± 1 image ; file d'un rendu à la fois, jamais de rendu en lot sans accord ; rien hors bureau |
| D | moyen | Page « Temps forts » sur plusieurs matchs (joueur, session, escouade) | Lecture par périmètre (ADR 0036) ; état vide conforme |

Effort : rapide, moyen ou lourd, d'après le nombre de couches touchées (Go, web, coquille) et le risque
(algorithme, écriture de données, rendu).

## 1. Décisions à trancher AVANT exécution

- **D-1 — signaux de détection.** **Tranché (user, 2026-11-15, « ok bien ») : proposition retenue.** Proposition : les médailles plus le contexte que le document de rejeu
  porte déjà.
  - **Médailles** : avec leur instant, comme le font `highlight_events` et, une fois le décodeur monté, la
    table des 157 médailles lues dans le film.
  - **État du joueur à l'instant de chaque élimination** : vie et bouclier (`Point.sh`, `Point.hp`). Une
    élimination à presque rien de vie vaut plus.
  - **Rapport de force** : nombre d'adversaires vivants autour (pistes et vies). Les situations à 1 contre
    plusieurs se lisent sans médaille.
  - **Séries proches du seuil** : des éliminations rapprochées que l'intervalle des médailles ne couvre pas.
  - **Distance et arme** : distance du tir (positions) et arme ou cause de la mort (`killsource`).
  - **Objectifs** : capture de drapeau après un long portage (`FlagCarries`), zone prise ou tenue sous
    pression (`ZoneStates`), bombe (`BombArmings`), crâne (`SkullCarries`).
  - **Moment du match** : score serré, dernière minute, prolongation, élimination ou point décisif
    (`ScoreTimeline`, `comeback.go`).
  - **Équipement et véhicules** : élimination au grappin, au répulseur, en véhicule ou contre un véhicule
    détruit.
  - **Densité d'action** : pic d'intensité (`analysis/narrative/intensity.go`, à réutiliser, pas à recopier).

  Chaque signal entre au modèle seulement si le lot 0 montre qu'il améliore le résultat sur la vérité
  terrain.
- **D-2 — seuil de qualité.** **Tranché (user, 2026-11-15, « ok bien ») : proposition retenue.** Proposition : parmi les moments que le détecteur classe dans ses 3 premiers
  par match, au moins 70 % sont votés « bon » par le user. Sur les moments votés « bon », au moins 80 % sont
  retrouvés.
- **D-3 — vérité terrain.** **Tranché (user, 2026-11-15, « ok bien ») : proposition retenue.** Proposition : une page de vote (artefact `verifs`). Pour 12 matchs choisis par le
  user, elle montre environ 10 candidats par match, issus d'un détecteur large, que le user vote « bon »,
  « moyen » ou « nul ». Il peut aussi ajouter un moment oublié par son instant de chrono. Les votes sont
  versionnés en annexe.
- **D-4 — où les temps forts apparaissent.** **Tranché (user, 2026-11-15, « ok bien ») : proposition retenue.** Proposition, suivant le user (« sans 3D pas fou à regarder ») :
  au bureau avec la 3D active seulement. Il n'y a ni liste ni repère en 2D, et le site ne change pas. La
  détection tourne quand même partout où le rejeu existe, pour que les clips et la page D se remplissent dès
  que la 3D est activée.
- **D-5 — rendu du clip.** Tranché le 2026-11-15, **amendé par D-8 et D-9** (2026-11-29). Reste valable :
  - à la demande seulement (« Créer le clip »), une file d'un rendu à la fois, sans rendu automatique de tous
    les temps forts (règle des cuissons en lot) ; la décision D-10 dit si un rendu automatique pour les joueurs
    sélectionnés s'y ajoute ;
  - HUD de la vue subjective : celui de la scène du contributeur (D-16 du plan 3D : la vue 3D et son HUD en vue
    subjective sont les siens) ; sons du rejeu inclus (`sound/replayAudioMix.ts`) ;
  - H.264 et AAC en MP4, lu partout.
  Retiré : « caméra au choix » (D-8 : vue subjective seule) et « encodage par le ffmpeg livré » (D-9).
- **D-6 — rangement des clips.** Tranché le 2026-11-15, **amendé par D-8** : un clip rendu devient un média de la
  bibliothèque existante (ADR 0046 : identité = empreinte du contenu), rattaché au match **et au joueur dont c'est
  la vue**. Il apparaît dans une **section « Clips » à part de la page Médias**, pas mêlé aux captures. Les clips ne
  comptent pas dans le plafond du cache 3D (D-11 du plan 3D) : ce sont des fichiers voulus par le user, jamais
  supprimés automatiquement.
- **D-7 — rangement des temps forts détectés. STATUT NON TRANCHÉ : question au user (voir la fin de ce texte).**
  Proposition du 2026-11-15 : un fichier par match à côté de l'artefact de rejeu
  (`PathResolver.ReplayArtifactsDir`), recalculé depuis le rejeu sans relire le film, avec une révision
  du détecteur (changement de révision = recalcul au démarrage, comme l'ADR 0047). Il n'y a aucune écriture
  par match dans une base partagée, donc aucune exposition au bug ART. La page D lit par périmètre, avec un
  cache invalidé au sync (ADR 0036). Mise à jour du 2026-11-29 : chaque temps fort porte **le joueur qui le
  réalise** (clé : xuid), puisque le clip est la vue de ce joueur (D-8). Le fichier couvre tous les joueurs du
  film, ou seulement les joueurs sélectionnés : l'étape 0.0 chiffre les deux (coût par match, taille du fichier),
  puis le user tranche avec D-7. **Recommandation : adopter la proposition, avec tous les joueurs du film dans le
  fichier** (le détecteur est pur, calculé une fois ; choisir ensuite les joueurs sélectionnés ne demande aucun
  recalcul, et la révision du détecteur reste le seul déclencheur). Déduit : à confirmer par le coût mesuré en
  0.0.
- **D-14 — rendu des clips transparent pour le joueur. User, 2026-11-30 : « tant que pour l utilisateur c est transparent, oublie pas qu il faut le son aussi pour les temps forts, mais pareil, l utilisateur doit pas les entendre ».** Le clip porte le son du moment (sons du jeu, annonceur, répliques, comme l export vidéo existant), mixé hors haut-parleurs : aucun son ne sort pendant un rendu en arrière-plan, aucune fenêtre ne s affiche, le GPU travaille sans que le joueur le voie. C.1 vérifie que le mixage se fait hors ligne (contexte audio sans sortie) et en même temps que les images ; un clip sans son ou un son entendu pendant le rendu est un échec du lot C.
- **D-11 — qualité de la scène pour un clip : haute définition.** User, 2026-11-30 (« ok pour la règle de départ ») : la préparation automatique du rejeu 3D reste en standard ; un match dont on rend un clip passe d abord en haute définition (le clip est en vue subjective, où la différence se voit en 1080p, déduit). La file des clips (C.3) demande la haute définition par la façade avant le rendu. À confirmer après la comparaison à l écran du plan 3D.
- **D-9 — encodage du clip : le module d'export de LevelUp, pas ffmpeg.** Proposition du pilote du 2026-11-29,
  fondée sur le code lu (voir le bloc d'amendement) et sur D-17 du plan 3D (« l'export vidéo de LevelUp prend la
  vue 3D », décidé par le user le 2026-11-22). Les images viennent de `exportSource().exportFrame`, l'encodage
  H.264 et le MP4 de `openVideoExport` (WebCodecs + `mediabunny`), le son du mixeur existant. ffmpeg ne
  reste utile que pour une opération sur le fichier fini (miniature, remux) ; le service des médias de LevelUp
  ne remuxe que les formats qui l'exigent (`media_serve.go:59`, `RequiresRemux`, vérifié) et sert un MP4 tel
  quel (déduit : à confirmer par un clip de C.1). Si C.1 montre
  que WebCodecs H.264 ou AAC manque dans la fenêtre du bureau, D-9 revient au user avant tout code.
- **D-10 — réglages des clips : À INSTRUIRE (item C.0), tranchés par le user avant C.2.** L'étape 0.0 écrit
  l'instruction (`annexes_temps_forts/clips_instruction.md`), C.1 fournit les chiffres. Points et proposition de
  départ, qui ne valent pas décision :
  1. **Durée et bornes** : les bornes que calcule le détecteur (A.1), plafonnées à 20 s ; proposition : de
     8 à 20 s.
  2. **Nombre de clips** : au plus 3 par match et par joueur sélectionné (même nombre que le seuil de D-2, qui
     juge les 3 premiers moments).
  3. **Disque** : taille mesurée en C.1 × nombre de clips ; proposition : un total affiché dans la section
     « Clips », un avertissement au-delà d'un plafond réglable, jamais de suppression automatique (D-6).
  4. **Moment du rendu** : proposition : à la demande, en arrière-plan, dans la file d'un rendu à la fois ; le
     rendu automatique après la synchronisation, pour les joueurs sélectionnés seulement, n'est ajouté que si le
     user le demande après avoir vu la durée mesurée en C.1 (règle des cuissons en lot).
  5. **Partie en cours** : proposition : la file attend la fin de la partie, comme `replayregen` (mode jeu,
     `waitTurn`) et comme la préparation 3D, car le rendu prend la carte graphique.
  6. **Une préparation 3D en cours** : proposition : un clip attend la fin de la construction de sa carte, jamais
     en parallèle (un travail lourd à la fois sur la machine).
  7. **Serveur hébergé** : aucun rendu, aucune section « Clips » (D-8) ; les clips restent sur le poste du
     bureau. Question ouverte : un clip peut-il se partager vers le site ? Proposition : non, hors périmètre.
  8. **Amis** : les joueurs sélectionnés se choisissent parmi les joueurs déjà connus de LevelUp ; l'étape 0.0 dit
     quelle liste existante sert (profils suivis, escouades ou groupes) ; le joueur actif est coché par défaut.

## 1 bis. Orchestration : pistes parallèles et modèles

Demande du user (2026-11-15) : un plan pensé pour la parallélisation, exécuté par **Sonnet** principalement,
**Haiku** dès que possible, **Opus** si nécessaire, **Fable** pour l'étape 0 et la revue finale.

Les règles d'exécution sont celles de la section 1 bis du plan 3D : pistes, ordre strict dans une piste,
dépendances écrites seulement, un agent par worktree, agents sans commit ni push, au plus 4 agents Sonnet ou
Opus d'écriture à la fois (borne commune aux plans), un seul rendu de clip à la fois sur la machine,
`generated.ts` régénéré par le pilote, `model` explicite.

Précisions du 2026-11-29 :
- **Worktrees** : un par piste, `LevelUp-wt-tf-<piste>`, créés sous `Downloads/Scripts` à côté du dépôt (jamais sous
  `C:\t`, vidé après 72 h), sans jonction vers `data/`. **Branche d'intégration** : `feat/temps-forts`, tirée
  de `release/v8.3.0` (une branche par piste `tf/<piste>`, fusionnée dans `feat/temps-forts` à la fin de la piste,
  sans PR par étape). Question release cible : voir la fin de ce texte.
- **Modèles** : Sonnet par défaut, Haiku pour le mécanique, Opus seulement avec le motif écrit dans la ligne,
  **Fable** pour l'étape 0 (0.0 et 0.3) et la revue finale (R.1).
- **Gates par lot** : chaque lot a son gate avec commandes exactes (sections 3 à 7) ; les agents lancent des
  tests ciblés (`npx vitest run <dossier> --maxWorkers=2`, un paquet Go à la fois). Le pilote lance la suite web
  complète UNE fois sur la branche intégrée et lit la CI après chaque poussée. `make gate-push` n'est pas un gate
  de lot : il se lance une fois avant `main` (geste du user).
- **Revient au user seul** : D-7 et D-10, la fusion vers `main` (une poussée sur `main` déploie la prod), les étiquettes
  et la publication, tout rendu en lot (D-5), la régénération du parc du décodeur.
- **Vérifications à l'écran groupées à la fin** : chaque lot inscrit les siennes à l'artefact `verifs` ; le user
  les fait en un seul passage, avant R.1. Un gate de lot ne les attend pas.
- **Caches Go dédiés** : `GOCACHE=%LOCALAPPDATA%\go-build-tf-<lot>` ; à la clôture du lot,
  `powershell -File scripts/disk-hygiene.ps1 -Lot tf-<lot> -Apply`.

| Piste | Item | Modèle | Attend | Note |
|---|---|---|---|---|
| T0 Étape 0 | 0.0 conception du détecteur et instruction des clips | **Fable** | go | lecture seule : signaux lisibles dans le document de rejeu, analyses existantes à réutiliser (`go-features`), démarche csstat, coût du calcul par match (tous les joueurs du film ou les joueurs sélectionnés, D-7) et du rattrapage ; liste d'amis existante (D-10 point 8). Rendus : `annexes_temps_forts/conception.md` et `annexes_temps_forts/clips_instruction.md` |
| T0 | 0.1 détecteur large jetable | Sonnet | 0.0 | |
| T0 | 0.2 page de vote | Sonnet | 0.1 | le user choisit les 12 matchs et vote |
| T0 | 0.2 votes recopiés en annexe | Haiku | votes du user | |
| T0 | 0.3 mesure M-1, poids et seuils proposés | **Fable** | 0.2 | puis choix du user, Gate 0 |
| T1 Maquettes | B.1 + C.5m + D.1 une seule page de maquettes (liste, repères, section « Clips » de Médias, page multi-matchs) | Sonnet | go ; cadres du rejeu 3D validés | aucun code ; choix du user |
| T2 Rendu | C.1 mesure du rendu d'un clip par `exportSource()` | Sonnet | lot « lecteur 3D » du plan 3D fermé (bloc du 2026-11-29) | l'agent prépare, le user lance |
| T2 | C.0 décisions D-10 | pilote, user | 0.0, C.1 | aucun agent ; la décision est écrite dans le plan |
| T3 Détecteur | A.4 capacité `highlights` | Haiku | go | modèle existant |
| T3 | A.1 + A.2 détecteur et tests | Sonnet ; **Opus** si le seuil D-2 n'est pas tenu après une passe | Gate 0 | |
| T3 | A.3 fichier par match, rattrapage | Sonnet | A.1 | puis Gate A |
| T4 Rejeu et page match | B.2 route | Sonnet | A.3 | |
| T4 | B.3 web | Sonnet | B.1 validé, B.2, lot « lecteur 3D » fermé | puis Gate B |
| T2 | C.2 boucle de rendu d'un clip dans la page de rendu | Sonnet ; **Opus** si C.1 montre un défaut de cadence ou de synchronisation du son | C.0, C.1, Gate A | |
| T2 | C.2b fenêtre de rendu sans affichage (coquille Tauri) | Sonnet | C.1 (seulement si C.1 l'exige) | `apps/desktop` seul, aucune logique métier (ADR 0045) |
| T7 Clips serveur | C.3 file des clips, réglages, envoi du MP4, capacité | Sonnet | C.0, Gate A | parallèle à C.2 (autres fichiers) |
| T7 | C.4 média et section « Clips » (Go) | Sonnet | C.3 | |
| T2 | C.5 web : section « Clips », « Créer le clip », joueurs sélectionnés | Sonnet | C.5m validé, C.2, C.4 | |
| T2 | C.6 tests, puis Gate C | Sonnet | C.2 à C.5 | |
| T2 | C.7 revue adversariale du lot C | Sonnet (relecteur distinct) | Gate C | écriture de médias et file persistée |
| T5 Plusieurs matchs | D.2 lecture par périmètre | Sonnet | A.3 | |
| T5 | D.3 web | Sonnet | D.1 validé, D.2, C.5 | puis Gate D |
| T6 Clôture | R.1 revue finale | **Fable** | Gates A à D, vérifications à l'écran faites | voir section 7 bis |
| T6 | R.2 corrections retenues | Sonnet ; Opus si l'écart est un algorithme | R.1 | une seule ronde |

Chemin critique : fermeture du lot « lecteur 3D » du plan 3D, puis C.1, C.0, C.2. Les lots 0 et A, hors 3D,
passent d'abord pour ne pas laisser le détecteur en dernier.

Vagues : dès le go, T0 (0.0), T1 et T3 (A.4) ; C.1 dès que le lot « lecteur 3D » du plan 3D est fermé ; après
Gate 0, T3 ; après Gate A, T4, T5 ; après C.0 et Gate A, T2 (C.2, C.2b) et T7 en parallèle ; à la fin, les
vérifications à l'écran, R.1, R.2 et la clôture.

## 1 ter. Blocages connus

- **Plan 3D non terminé** : la façade existe sur le fork, mais LevelUp ne l'a pas encore intégrée et l'installation
  de la 3D (lots A et B du plan 3D) n'est pas faite. Contournement : lots 0, A et T1 sans 3D ; C.1 attend.
- **Rendu sans affichage non prouvé** : la scène a besoin de WebGL ; un onglet caché ralentit le contributeur
  (`replayVideoEncoder.ts:925`). Contournement : C.1 compare fenêtre cachée et fenêtre hors écran ; C.2b crée la
  fenêtre dans la coquille.
- **Boucle de rendu 3D absente de la façade** : à écrire dans LevelUp (bloc du 2026-11-29, point 1).
- **Contributeur muet** : la façade vit sur le fork (D-21 du plan 3D) ; un défaut de `exportSource()` se corrige par
  une PR sur le fork, pas dans LevelUp.
- **Médias de LevelUp** : les médias vivent dans la base sociale partagée (`shared_social`) ; leur écriture suit
  les règles ART n°5 (`SharedSocialPersister` + `CHECKPOINT`) d'après la table des chemins de `CLAUDE.md` ; C.4 le
  revérifie dans le code et applique la règle.

## 2. Ce qui existe (relu sur pièces)

- **Événements datés.** `port/highlight_events.go` (`HighlightEventFilters` : kills, morts, médailles avec
  `time_ms`, garde-fou contre le balayage complet).
- **Document de rejeu** (`domain/replaydoc/document.go`) : `Tracks` (positions, vie et bouclier, visée),
  `Shots`, `Projectiles`, `Vehicles`, `EquipmentEpisodes`, `GrappleLines`, `Objectives`, `ScoreTimeline`,
  `FlagCarries`, `ZoneStates`, `BombArmings`, `SkullCarries`, `VipCrown`, `NeutralDeaths`, `Roster`.
- **Analyses réutilisables.** `analysis/narrative/intensity.go`, `analysis/comeback.go`,
  `analysis/comeback_objective.go`, `analysis/first_blood.go`, `analysis/max_killing_spree.go`,
  `analysis/match_impact.go`. Le skill `go-features` est à relire avant de coder.
- **Médailles du film.** Table des 157 médailles dans le décodeur ; montée dans LevelUp (la release porte le
  décodeur v1.4.1 d'après le bloc du 2026-11-17 ; le journal du 2026-11-29 cite la v1.6.1) : l'exécutant relit
  la version montée avant le lot A.
- **Façade de la scène 3D (fork du contributeur, `integration/levelup`, 2026-11-29)** : `mountScene` et
  `exportSource()` pour les images ; Go : paquet `theater` (`Register`, `Prepare`, `Status`, `Handler`). Voir le
  bloc d'amendement du 2026-11-29 pour les fichiers et lignes. Pas encore intégrée dans LevelUp.
- **Encodage vidéo dans LevelUp** : `features/match-replay/export/replayVideoEncoder.ts` (`openVideoExport`,
  WebCodecs, `mediabunny`), `export/useReplayExport.ts` (export 2D, sans branche 3D),
  `sound/replayAudioMix.ts`.
- **Bibliothèque Médias** (ADR 0046) ; ffmpeg livré avec le bureau (ADR 0045), utile aux opérations sur un fichier
  fini, pas à l'encodage du clip (D-9). File à imiter : `internal/replayregen` (demandes persistées, un travail
  à la fois, attente pendant une partie par `waitTurn`, `demand_run.go:62`).
- **csstat, pour la démarche** : note par élimination, regroupement par fenêtre variable, coupures nettes
  (mort du joueur, changement de manche), bornes avant et après adaptées au type de moment, fusion des
  segments proches de même type et de note suffisante, chevauchements tranchés au profit de la meilleure
  note.

## 3. Lot 0 — vérité terrain et mesure

- [x] 0.0 (rendue le 2026-11-30 : `annexes_temps_forts/conception.md` et `clips_instruction.md` ; tous les signaux de D-1 lisibles dans le document de rejeu ; coût de 1 à 26 ms de détection par match en Node, D-7 confirmée ; écarts retenus par le pilote : fichier rangé dans un sous-dossier des rejeux, rattrapage par liste du dossier des rejeux, révision propre au détecteur ; sur environ 1 match sur 7 l élimination ne nomme pas sa victime, question au user) Conception du détecteur par un agent **Fable** (`claude-fable-5-2`), en lecture seule. Il dit
      quels signaux de D-1 le document de rejeu permet de lire, et comment. Il dit aussi quelles analyses
      existantes réutiliser, quel calcul coûte quoi par match, et comment le rattrapage se parallélise sans
      dépasser la mémoire. Il chiffre aussi D-7 (fichier de tous les joueurs du film ou des seuls joueurs
      sélectionnés) et écrit l'instruction des points de D-10 (durée, nombre, disque, moment, partie en cours,
      hébergé, amis), options et recommandation chacune. Rendus : `.ai/annexes_temps_forts/conception.md` et
      `.ai/annexes_temps_forts/clips_instruction.md`.
- [x] 0.1 (fait le 2026-11-30, `annexes_temps_forts/detecteur_large/` : 30 matchs, médiane de 7 candidats par match pour le joueur actif, de 3 à 22 ; bombe et crâne jamais vus, champs vides ; victime absente sur 1 % des éliminations seulement, temps forts moins riches acceptés par le user et champ versé au backlog du décodeur ; correction de la conception : le chrono du match ajoute `originMs − t0FilmMs` à `t × 33 ms`) Détecteur large jetable (tous les candidats plausibles, sans seuil), rangé en annexe.
- [x] 0.2 (page publiée le 2026-11-30, artefact privé https://claude.ai/artifact/WrMEVAWY4a4rxcSiB8Qw6e, votes dans sa base, ligne ajoutée à `verifs` ; 222 moments proposés sur 30 matchs, au plus 10 par match ; retour du user le 2026-11-30 avant tout vote : jugement à l œil trop laborieux, viser des moments plus notables (clutch en fin de partie serrée et intense, éliminations sans bouclier seulement combinées à autre chose), réutiliser l intensité et l engagement ; deuxième version lancée : environ 5 moments par match, chacun avec un lien vers le rejeu 2D à son instant ; votes faits par le user le 2026-11-30 : 139 votes (57 bon, 68 moyen, 14 nul) sur 12 matchs, pages 1 et 2 confondues, aucun moment oublié ; recopie en cours dans `verite_terrain.json`) Page de vote (D-3) publiée ; 12 matchs choisis par le user ; votes recopiés dans
      `.ai/annexes_temps_forts/verite_terrain.json`.
- [x] 0.3 (élargie par le user le 2026-11-30 : « sers-toi sur tous ces matchs de nos stats custom » : performance, FDA à l instant, engagement et intensité au cours du match, durée de vie moyenne, stats par minute, médailles, contrôle d armes et d objectifs, domination ; clutch = les 30 dernières secondes ou la dernière minute ; propositions à juger par le user, plusieurs agents autorisés ; fait le 2026-11-30 : trois axes analysés (`axes/`), synthèse Fable `propositions.md`, détecteur v3 à 85 % de « bon » sur les votes contre 58 %, 79 % des « bon » retrouvés ; page de jugement publiée https://claude.ai/artifact/RaQ1nENR5MMNFcJonHF84Q ; jugement du user le 2026-11-30 : P1 à P12 gardées (P9, fin serrée marquée, comprise), P13 (rafale de dégâts) et P14 (montée d action) écartées, P15 (bouclier à zéro) à revoir : « pas assez notable en lui-même mais peut rendre intéressant si se combine avec autre règle, notamment les éliminations ou sécurisation et point d objectifs » ; 28 moments rejugés (17 bon, 10 moyen, 1 nul ; six « nul » contredits par les stats passent à « moyen » avec la note « signal insuffisant en lui-même ») ; les 13 fins de match serrées toutes notées « bon » ; votes fusionnés dans `verite_terrain.json` (61 bon, 70 moyen, 8 nul) ; Gate 0 passée) Mesure M-1, par un agent **Fable** : médailles seules contre médailles et chaque signal de D-1, ajouté un par un, sur la
      vérité terrain. Les signaux retenus sont ceux qui améliorent le résultat ; les autres sont écartés et
      notés en annexe.
- **Gate 0 :** votes versionnés, table M-1 écrite, liste des signaux retenus validée par le user.

## 4. Lot A — détecteur

- [x] A.1 (fait le 2026-11-30, `37093ccd88` sur `feat/temps-forts` ; une passe : 89 % de « bon » parmi les moments retenus, 77 % des « bon » retrouvés, objectif 80 % manqué à cause de l écart minimal de 12 s qui jetait un moment ; décision du user le même jour, « ok pour la fusion » : deux moments à moins de 12 s sont fusionnés en un seul, 20 s au plus ; après fusion : 86 % de « bon » parmi les moments retenus, 80,3 % des « bon » retrouvés, 13 fins serrées sur 13 ; Gate A rejouée par le pilote, dont `-tags=integration` sur `sync/replayartifacts` et archlint) Paquet pur `internal/analysis/highlights/` (aucun import de stockage ni de paquet de titre) : note par
      moment (signaux retenus en 0.3, poids nommés), regroupement, coupures, bornes, fusion, tri. **Chaque
      moment porte le joueur qui le réalise** (xuid, D-7 et D-8). Aucune constante magique : poids et seuils dans
      une table nommée, testée. Le skill `go-features` est relu avant (réutiliser `narrative/intensity.go`,
      pas le recopier).
- [x] A.2 (voir A.1 ; test de vérité terrain sauté sans les données locales, vert avec) Tests sur la vérité terrain (seuil D-2, mesuré sur les matchs du joueur actif ; les moments d'un ami
      passent par le même détecteur sans mesure propre : noté dans l'ADR), plus des cas construits : mort au
      milieu d'une série, fin de manche, prolongation, joueur parti.
- [x] A.3 (voir A.1 ; fichier `highlights/<short8>.json.gz`, révision 2, rattrapage un rejeu à la fois, capacité de titre et dégradation testées) Service `internal/service/highlights/` derrière un port de `port/` : fichier par match rangé par
      `PathResolver` (D-7), révision du détecteur dans une constante (rejeu au démarrage sur le modèle de l'ADR 0047
      si la révision change), calcul après chaque cuisson de rejeu et rattrapage au démarrage, joueur suivi par
      joueur suivi, mémoire bornée (jamais de balayage du parc entier en une fois), journalisé
      (`slog.InfoContext`, compte et durée).
- [x] A.4 (faite le 2026-11-30, `33d71ead8e` sur `feat/temps-forts` : clé fine dans `capabilities.toml`, Halo Infinite seul, sur le modèle de `film.spawn_forecast` ; gates rejoués par le pilote ; la clé de titre du registre et le test de dégradation d un appelant arrivent avec le service, A.3) Capacité de titre `highlights` (`capabilities.toml` ; Halo 5 : absente), avec
      `ErrCapabilityNotSupported` en dégradation, testée.
- **Gate A :** `cd apps/go-api && go test ./internal/analysis/highlights/... ./internal/service/highlights/... ./internal/archlint/...`
  (aucun test sauté) ; le test de la vérité terrain de A.2 affiche les deux taux de D-2 (70 % et 80 %) ;
  `go test ./internal/domain/title/...` pour la capacité ; entrée du journal du projet.

## 5. Lot B — temps forts dans le rejeu 3D et la page match

- [x] B.1 (maquette v8 validée par le user le 2026-12-02, https://claude.ai/artifact/YNwTpoqS32sxfm52Y7jhCF ; décisions en fin de plan) Maquette : liste de la page match, repères dans la barre de lecture et panneau du lecteur 3D, dans les
      cadres validés du rejeu. Choix du user AVANT code (une seule page de maquettes avec C.5m et D.1).
- [x] B.2 (`tf/api`, fusionné le 2026-12-02 ; tests `httptest`, contrat OpenAPI) Route `GET /players/{slug}/matches/{id}/highlights` (libellés résolus dans la langue de la
      requête, catalogue `i18n.Msg`), handler mince, port de `port/` ; tests `httptest`.
- [x] B.3 (`tf/b3`, fusionné le 2026-12-02 : section repliée sous Médias, repères dans les deux barres, saut et caméra ; vérification à l écran à faire) Web selon la maquette ; saut au début du moment, caméra sur le joueur du moment (la scène reçoit
      `followedXuid` et `cameraMode` de la façade) ; repères dans la barre de lecture de LevelUp (la barre
      reste à LevelUp, D-16 du plan 3D) ; textes dans chaque langue de `config/locales.toml` ; clés de requête dans
      `lib/query/keys.ts` ; visible seulement selon D-4 (capacité de `/bootstrap`, jamais le profil).
- **Gate B :** `make generate-types`, `make check-types`, `cd apps/go-api && go test ./internal/api/handlers/...`,
  `cd apps/web && npx vitest run src/features/match-replay --maxWorkers=2`, `node tools/lint-cross-feature-imports.mjs`.
  La vérification à l'écran est inscrite à l'artefact `verifs` et faite en fin de plan.

## 6. Lot C — clips vidéo

Rend un clip par la façade de la scène 3D (`exportSource()`), dans la page, et le range dans Médias (D-8, D-9).
Les items C.1 à C.7 attendent la fermeture du lot « lecteur 3D » du plan 3D (bloc du 2026-11-29) ; C.5m ne l'attend pas.

- [x] C.0 (tranché le 2026-12-02 : nombre sans plafond, joueurs = composition entière cochée, hébergé = temps forts affichés sans rendu ; « ok pour les cinq recommandations » : durée = bornes du détecteur de 8 à 20 s, arrêt 1,5 s après la mort, 20 s les mieux notées pour un moment plus long, cadence 60 i/s si C.1 rend 15 s en moins d une minute sinon 30 ; disque = total affiché, avertissement réglable à 10 Go, aucun rendu sous 2 Go libres, aucune suppression ; rendu à la demande ; la file attend la fin d une partie, un rendu en cours est abandonné et remis en tête ; la file attend toute préparation 3D, ordre rejeux, préparation 3D, clips) Le user tranche D-10 (les huit points) sur `annexes_temps_forts/clips_instruction.md` et les chiffres de
      C.1 ; la décision est recopiée dans D-10 avec sa date. Aucun item de C.2 à C.7 ne démarre avant.
- [x] C.1 (mesuré le 2026-12-02 par le pilote sur l installeur n°10, RTX 4080 SUPER : clip de 15 s en 1080p à 60 i/s rendu en 38,3 s (2,6 x le temps réel), 16 Mio, H.264 et AAC présents dans WebView2, son mixé, affichage et radar de la scène dans l image, pic de mémoire privée 6,7 Gio ; verdict : (a) ffmpeg inutile, (b) iframe hors écran dans la fenêtre normale suffit, fenêtre cachée non mesurée, (c) `exportSource()` suffit pour la vue subjective ; cadence retenue 60 i/s par la règle de C.0 ; écart : piste son 19 ms plus longue que les bornes) Mesure sur le poste du user (l'agent prépare, le user lance) : un clip de 15 s en 1080p à 60 i/s rendu
      par `exportSource()` en vue subjective d'un joueur (`followedXuid`, `cameraMode`). Elle écrit dans
      `annexes_temps_forts/mesure_rendu.md` : temps de rendu, mémoire, taille du fichier, cadence tenue en fenêtre
      cachée ET en fenêtre hors écran, présence de WebCodecs H.264 et AAC dans la fenêtre du bureau
      (`canExportVideo`, `canExportAudio`), son synchronisé, un MP4 lu par le service des médias. Verdict écrit :
      (a) ffmpeg nécessaire ou non (D-9) ; (b) fenêtre dédiée nécessaire ou non (C.2b) ; (c) `exportSource()`
      suffit-il pour la vue subjective d'un joueur (sinon, demande de façade au fork avant C.2, PR.4 du plan 3D).
- [x] C.2 (`tf/clip-render`, fusionné le 2026-12-02 ; affichage de la scène composé par l option d export `overlays` du paquet `c014d179`) Boucle de rendu d'un clip, dans une page de rendu de LevelUp : horloge pilotée par le numéro d'image
      (jamais le temps réel), `beginExport` puis `exportFrame` image par image, nouveau rendu quand
      `exportPendingLoads()` rend une promesse (reprise de la boucle `take3dScene`, `useReplayExport.ts:509-544`
      du contributeur), encodage par `openVideoExport` (D-9), sons du rejeu mixés (`replayAudioMix.ts`),
      `endExport` toujours appelé, même en cas d'erreur. Un nouveau module sous
      `features/match-replay/export/` ; l'export 2D de LevelUp n'est pas modifié. Témoin : la suite de
      `features/match-replay/export` passe avant et après avec le même nombre de tests.
- [~] C.2b (non requis : le verdict (b) de C.1 dit qu une iframe hors écran dans la fenêtre normale suffit, livrée par C.5) (seulement si le verdict (b) de C.1 l'exige) Fenêtre de rendu sans affichage ouverte par la coquille
      Tauri sur demande du serveur : `apps/desktop` seul, aucune logique métier (ADR 0045 D-18) ; l'ADR 0045
      est amendé d'une ligne ; `make desktop-test`.
- [x] C.3 (`tf/c3`, fusionné le 2026-12-02, corrections de la revue C.7 comprises) Serveur : réglages des clips (joueurs sélectionnés, joueur actif par défaut ; plafonds de D-10) ;
      file des clips à la manière de `replayregen` (demandes persistées, un rendu à la fois, doublon sans
      effet, annulable, reprise propre après un arrêt, attente pendant une partie et pendant une construction 3D
      selon D-10) ; route qui donne à la page de rendu sa prochaine tâche et route qui reçoit le MP4 en flux
      (modèle : `PUT` en flux de `serve_exports.go` chez le contributeur) ; capacité `can_render_clips` (bureau,
      3D active, titre `highlights`) ; tâche de fond déclarée au profil `desktop` seul (ADR 0044) ; chemins par
      `PathResolver`, journal `slog` du début, de la fin et de l'échec.
- [x] C.4 (`tf/c3` : `media_files.origin`, `clip_moment_id`, `clip_xuid`, migration `add_origin_to_media_files_v1`, écriture par l écrivain social et CHECKPOINT) Média : le MP4 reçu devient un média de la bibliothèque (ADR 0046, identité = empreinte du contenu),
      rattaché au match et au joueur, créé une seule fois pour une même empreinte, dans la section « Clips » ;
      ouvrir le dossier ; supprimer avec la Corbeille (règles de l'ADR 0046) ; jamais supprimé automatiquement.
      L'écriture suit les règles anti-ART (écrivain unique, `SharedSocialPersister` et `CHECKPOINT` si le média vit
      dans `shared_social`, ce que C.4 revérifie dans le code avant d'écrire).
- [x] C.5m (même maquette v8 : clips dans la Galerie, filtre de type, groupes par match, colonne d état) Maquette (dans la page de maquettes de T1) : section « Clips » de la page Médias, bouton « Créer le
      clip », état de la file, réglage des joueurs sélectionnés, états vides. Choix du user AVANT C.5.
- [x] C.5 (`tf/c5`, fusionné le 2026-12-02 : moteur de rendu en iframe hors écran derrière `ClipRenderSurface`, cases, colonne d état, barre « Générer les clips », galerie « Par match » ; suites en cours sur `tf/suite`) Web : section « Clips » de Médias, « Créer le clip » (depuis la liste du lot B), réglage des joueurs
      sélectionnés, état de la file ; textes dans chaque langue de `config/locales.toml` ; clés de requête dans
      `lib/query/keys.ts` ; visible seulement selon la capacité `can_render_clips`, jamais le profil.
- [x] C.6 (statué le 2026-12-07 à la clôture : tests présents et verts dans `service/clips`, `api/handlers` et `features/match-replay/export`, dont doublon, annulation, reprise, attente pendant une partie, réception refusée, média unique, titre sans temps forts) Tests : bornes du clip (nombre d'images = durée × cadence), file (doublon, annulation, reprise,
      attente pendant une partie), échec d'encodage journalisé, média créé une seule fois, capacité absente hors
      bureau (aucune route, aucune section), Halo 5 en dégradation (`ErrCapabilityNotSupported`).
- [x] C.7 (faite le 2026-12-02 : 4 constats recevables, 1 P1 doublon par lecture de `media_files`, 3 P2 ; tous corrigés avec un test qui échouait, `tf/c3`) Revue adversariale du lot par un relecteur Sonnet distinct de l'auteur (écriture de médias, file
      persistée), une ronde ; constats P0 et P1 corrigés avant Gate C.
- **Gate C :** `cd apps/go-api && go test ./internal/service/... ./internal/api/handlers/... ./internal/archlint/...` ;
  `go test -tags=integration` sur les paquets d'écriture de médias touchés ; `make generate-types` ;
  `make check-types` ; `cd apps/web && npx vitest run src/features/match-replay/export --maxWorkers=2` et le
  dossier de la page Médias ; `make desktop-test` si C.2b existe ; la CI lue après la poussée. Trois clips rendus
  et lus par le user (durée = bornes ± 1 image) sont inscrits à l'artefact `verifs` et faits en fin de plan.

## 7. Lot D — page « Temps forts » sur plusieurs matchs

- [x] D.1 (remplacée le 2026-12-02 par l onglet « Temps forts » de Médias, barre de l Escouade, tableau d Explorer allégé ; maquette v8) Maquette (joueur, session, escouade ; règle des nouveaux indicateurs multi-matchs du user :
      sessions, séries temporelles, escouade ; périmètre de joueurs : les joueurs sélectionnés, D-8). Choix du user
      AVANT code (même page de maquettes que B.1 et C.5m).
- [x] D.2 (`tf/api` : POST `/pages/highlights/query`, lecture d Explorer réutilisée, cache invalidé au sync) Lecture par périmètre et cache invalidé au sync (ADR 0036) ; état vide à bloc affiché.
- [x] D.3 (`tf/d3`, fusionné le 2026-12-02) Web selon la maquette, avec « Créer le clip » depuis la liste (même file que C.3, même capacité).
- **Gate D :** `cd apps/go-api && go test ./internal/service/... ./internal/api/handlers/...` ;
  `make generate-types` ; `make check-types` ; `cd apps/web && npx vitest run <dossier de la page> --maxWorkers=2` ;
  `node tools/lint-cross-feature-imports.mjs`. La vérification à l'écran est inscrite à `verifs`.

## 7 bis. Revue finale (piste T6)

- [x] R.1 (faite le 2026-12-02 avant les vérifications à l écran, sur décision du pilote pour gagner du temps : rendu `annexes_temps_forts/revue_finale.md`, 1 P1 et 6 P2 ; seconde revue des zones non lues : 3 P2 d écran, 2 points au backlog) Revue finale par un agent **Fable**, en lecture seule, suivant le skill `adversarial-review`, sur
      tout le diff du plan. Axes :
      - justesse du détecteur sur la vérité terrain ;
      - aucune écriture par match dans une base partagée ;
      - révision du détecteur et rattrapage ;
      - file de rendu, annulation, reprise ;
      - médias créés une seule fois, jamais supprimés automatiquement ;
      - boucle de rendu : `endExport` toujours appelé, aucun rendu en parallèle d'une construction 3D ni
        pendant une partie, export 2D de LevelUp inchangé ;
      - rien hors bureau sans 3D ; aucun rendu ni section « Clips » sur le serveur hébergé ;
      - textes dans chaque langue de `config/locales.toml`.
      Rendu : `annexes_temps_forts/revue_finale.md`, chaque constat avec un fichier, une ligne et un
      scénario d'échec.
- [x] R.2 (11 corrections, chacune avec un test qui échouait, `tf/revue` fusionné dans `feat/temps-forts` ; release élargie reprise ensuite, `tf/release`) Constats vérifiés sur pièces par le pilote. Ceux retenus sont corrigés par Sonnet (Opus pour un
      algorithme), avec un test qui échoue avant. Une seule ronde.
- **Gate R :** chaque constat retenu et corrigé, ou écarté avec motif ; suites complètes une fois par le pilote sur la
  branche intégrée (`cd apps/go-api && go test ./...`, `go test -tags=integration` sur les paquets d'écriture touchés,
  `cd apps/web && npx vitest run`) ; CI verte (`gh run list --branch release/v8.3.0 --workflow CI --limit 1`).
  `make gate-push` n'est PAS lancé ici : il se lance une fois avant `main`, geste du user.

Clôture : vérifications à l'écran faites par le user et leurs retours traités ; entrée `.ai/thought_log.md` (date,
titre, statut, décision, résultats, suite) ; report des `[!]` dans `.ai/REGISTRE_REPORTS.md`, ADR « temps forts :
détection et clips » (EN seul) avec crédit à csstat pour la démarche, note de version.

## 8. Découvertes

(à remplir pendant l'exécution ; rien n'y est traité dans ce plan)

- 2026-11-18 — signal candidat pour le détecteur, à mesurer en 0.1 et 0.3 comme les autres (remarque du user,
  pas une décision : « pas mal pour les highlights de s'appuyer sur le score ! Les petites actions ne vont pas
  rapporter beaucoup mais les points notables si »). Le document de rejeu publie chaque action de score d'un
  joueur avec son nom et ses points (`scoreActions[]` : capture et vol du drapeau, zone capturée, contrôle de
  la colline, destruction de véhicule, aide par IEM, élimination du porteur...). Les temps forts « mode » du
  film en sont l'écho (mesure : `.ai/V8.3/annexes_decodeur_1118/temps_forts_mode.md`). Les points de l'action
  donnent un poids lu dans le film, sans table à écrire : une action à gros points est notable, une petite
  non. Limite connue : aucune action de score publiée en Total Control.

## 9. Reprise de session

Bloc « Amendé le 2026-11-29 » en tête, sections 1 et 1 bis, puis la table de la section 1 bis : pour chaque piste, première case vide des sections 3 à 7 bis
dont la colonne « Attend » est close ; `git worktree list` et `ListAgents` ; `.ai/thought_log.md` (entrées
« temps forts »). Si le plan 3D a changé de numérotation, relire le bloc « Dépendance au plan 3D » et
retrouver le lot « lecteur 3D » par son contenu.

## 9 bis. Étude de csstat (2026-11-30)

`annexes_temps_forts/csstat_highlights.md` (agent Fable, lecture seule ; dépôt privé sans licence : idées seulement, aucun code repris). Le détecteur de LevelUp est déjà plus riche que celui qui tourne dans csstat ; ce qui se reprend est le cycle de vie du clip et l écran. Recommandations 1 et 2 (identité stable d un moment, détail des actes dans le fichier) appliquées au lot A avant le lot B, révision 3 du détecteur (décision du pilote : technique, n affecte pas les moments retenus). Recommandations 3 à 5 (file des clips groupée par match, unicité match-joueur-moment, étapes de rendu nommées, battement, remise en file, notification de fin) à reporter dans le lot C à sa réécriture. Décisions du user du 2026-11-30 (« ok avec tes deux recos ») : **D-12** « écarter un moment » entre dans le produit : supprimer un clip écarte aussi son moment, et chaque rejet est gardé comme un vote de plus pour la vérité terrain (lots B et C) ; **D-13** la fenêtre de 20 s reste, sauf si la mesure sur le parc montre une part notable de moments plus longs Mesure du 2026-11-30 sur les 300 derniers rejeux : 10 514 moments, médiane 5 s, p99 17 s, 14 au-dessus de 20 s (0,1 %, toutes des longues séries d éliminations, 41 s au plus), aucun pour le joueur actif. D-13 close : fenêtre de 20 s ; une série plus longue garde sa durée entière, plafonnée à 45 s (décision du pilote) ; pas de sous-segments.

## 10. Questions au user (2026-11-29) — tranchées le 2026-11-29 (« Oui go ») : les quatre recommandations ci-dessous sont retenues (D-7 adoptée avec tous les joueurs du film ; détecteur et lots 0, A, B pour la 8.3.0, clips du lot C dans la version suivante ; lots 0 et A lancés sans attendre la 3D ; D-9 validée).

1. **D-7, rangement des temps forts détectés** : statut non tranché depuis le 2026-11-15. Recommandation : un
   fichier par match à côté de l'artefact de rejeu, avec tous les joueurs du film, recalculé à chaque changement de
   révision du détecteur. Aucune écriture en base partagée.
2. **Release cible** : les clips entrent-ils dans la 8.3.0 (qui attend la 3D) ou dans la version suivante ? La
   branche `feat/temps-forts` part de `release/v8.3.0` par défaut. Recommandation : le détecteur et les temps forts
   dans la 3D du match (lots 0, A, B) peuvent suivre la 8.3.0 ; les clips (lot C) dans la version suivante, car le
   rendu sans affichage n'est pas encore prouvé.
3. **Démarrer les lots 0 et A avant la fin du plan 3D ?** Ils n'utilisent aucune 3D. Recommandation : oui, ils
   sont le chemin critique de ce plan et ne touchent pas aux fichiers du plan 3D.
4. **D-9, encodage** : valider que le ffmpeg livré n'encode pas le clip (le module d'export de LevelUp le fait).
   Recommandation : oui ; C.1 le confirme sur le bureau.

## Décisions du user du 2026-12-02 (maquette B.1 / C.5m / D.1, v1 publiée le 2/12)

Message du user du 2026-12-02 : les temps forts sans clip servent surtout à choisir les clips à générer ; ligne
directrice « rendre l'expérience cohérente et harmonieuse » (reprendre les normes et composants de l'application).
- **Deux endroits** : page Médias, onglet « Clips » (entrée principale, tri par session, sélection multiple) et page du
  match (section « Temps forts » repliée dans l'onglet Général). D.1 (page multi-matchs à part) est remplacée par ce tri.
- Libellé du bouton : « Générer les clips ».
- Toujours un lien vers le suivi et la gestion de la file (tâches de fond existantes).
- Onglets, tableau et filtres REPRIS de l'existant : tableau des temps forts inspiré de celui d'Explorer (colonnes
  allégées) ; filtre de session = un menu L2 existant (Escouade, Sessions, Tendances ou Explorer), rien de neuf.
- Liste et lecteur des clips = ceux de Médias ; un symbole sur la vignette marque un clip généré depuis le rejeu 3D.
- Repères des temps forts dans la barre de lecture du rejeu : validés.
- Restent ouverts : visibilité hors bureau (D-4/D-8), joueurs cochés par défaut en escouade (D-8), plafond de clips
  par match (D-10).- **Tranchés le 2026-12-02 (message du user)** : hors application de bureau, les temps forts S'AFFICHENT (sans
  génération de clips ; amende D-4 et D-8) ; en escouade, TOUS les joueurs cochés par défaut (amende D-8) ; AUCUN
  plafond de clips par match (amende D-10).- **Retours du user sur la maquette v2 (2026-12-02)** : Médias porte trois onglets « Galerie », « Temps forts » et
  « Clips » (la liste des temps forts ne doit pas pousser les clips hors de vue) ; le tableau garde en plus les
  colonnes F/M/A, FDA, rang et score de performance d'Explorer ; lien vers la file raccourci ; filtres de l'Escouade
  validés ; clips regroupés par match par un effet simple (pile) ; invités du site : état de la file en lecture
  seule ; page du match : section « Temps forts » sous le bloc des médias s'il existe.- **Retours du user sur la maquette v3 (2026-12-02)** : pas d'onglet « Clips » : Médias = « Galerie » + « Temps forts »,
  les clips générés vivent dans la Galerie (filtre et regroupement existants), pastille de la file sur l'onglet Galerie ;
  colonne d'état du clip à symboles (mêmes symboles que les travaux du rejeu 3D) ; lien « Voir la file » ; vue invité
  conservée (lecture seule, sans génération), pour le jour où le rejeu serait servi par le site.- **Maquette validée par étapes jusqu'à la v8 (2026-12-02)** : galerie regroupée par match sans changer la mosaïque
  (fond teinté à 10 % et contour d'1 px à 40 % des teintes `--ac-chart-series-7/2/8/1` et `--ac-bonus`, tournantes, sans
  pastille de libellé) ; colonne « État » avant « Joueur », symboles des travaux du rejeu 3D (pellicule verte = prêt,
  croix grise = annulé). Référence : https://claude.ai/artifact/YNwTpoqS32sxfm52Y7jhCF- **Lancement du code, 2026-12-02 (message du user « lance le code des temps forts »)** : périmètre de la 8.3.0 =
  lots B et D (décision du 2026-11-29 : clips du lot C dans la version suivante). Sans le lot C, aucune case à cocher,
  aucune colonne d'état ni barre « Générer les clips » ne s'affiche (jamais d'action impossible) ; elles arrivent avec C.
  Branche d'intégration `feat/temps-forts`, qui reprend d'abord `feat/rejeu-3d`.- **Clips dans la 8.3.0 (message du user du 2026-12-02, « on met dans la version 8.3.0 »)** : remplace la décision du
  2026-11-29 sur le lot C. Le lot C entre dans la 8.3.0 ; la ligne précédente (« sans le lot C, aucune case à cocher… »)
  ne vaut que tant que le lot C n'est pas livré. Points de D-10 déjà tranchés le 2026-12-02 : nombre (aucun plafond),
  joueurs (tous les joueurs de la composition cochés en escouade), hébergé (temps forts affichés, ni rendu ni génération).- **D.3 livré le 2026-12-02 (`tf/d3`, fusionné dans `feat/temps-forts` en `fc399da1f9`)** : onglets Galerie / Temps forts
  de Médias, barre de filtres de l'onglet Tactique (`useLocalFilterBar` + composition + sessions), tableau d'Explorer en
  mode serveur. Choix du pilote : composition d'arrivée = celle choisie à l'Escouade (tous ses membres), sinon le joueur
  actif seul. Découverte : le filtre de sessions ne propose que les sessions solo (le contrat attend
  `picked_solo_session_labels`) ; une session d'escouade se cible par la composition et la période.- **Retours du user sur le n°12 (2026-12-02)** : rangée des repères du rejeu jugée « très bien » ; colonnes « à l'instant » ajoutées aux tableaux des temps forts (score, dominance, F, D, A, FDA du joueur au début du moment) ; seuls le joueur principal et ses amis (liste d'amis par joueur, `friendstore`) ont leurs temps forts affichés et générables, aucun inconnu ; le fichier par match garde tous les joueurs (D-7), seule la lecture filtre. Branche `tf/instant`.