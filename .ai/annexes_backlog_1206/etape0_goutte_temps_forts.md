# Étape 0 — items 0.2 (goutte d'apparition) et 0.4 (temps forts et clips)

Instruction sur pièces du 2026-12-06, lecture seule, branche `feat/backlog-2026-12-06`. Aucun film décodé : les mesures
lisent des documents de rejeu déjà produits et les fichiers de variante de carte déjà présents sur le poste.

Vocabulaire : « vérifié » = relu dans le fichier ou commande rejouée ; « déduit » = raisonné, avec ce qui le prouverait.

---

## Item 0.2 — Goutte d'apparition

### Conclusion

**Source retenue : l'axe « avant » du point d'apparition de la variante de carte (source 1 de D-4), le premier cap lu
dans les 2 s en repli (source 2), l'anneau seul en dernier (source 3).** L'ordre de D-4 est confirmé par la mesure.
L'axe est déjà lu par la brique des fichiers du jeu ; il n'est exposé nulle part jusqu'au web. **Aucune brique n'est à
modifier.** Chemin recommandé : le sidecar des fonds de carte (LevelUp seul). L'item K.6 devient un item LevelUp Go,
pas un item de la brique des cartes.

### 1. LevelUp lit-il déjà les points d'apparition et leur axe ?

| Question | Réponse | Preuve | Statut |
|---|---|---|---|
| La brique des fichiers du jeu lit-elle l'axe « avant » d'un objet de la variante ? | Oui, pour TOUS les objets : `Object.Forward` (champ 5 de l'objet) et `Object.Up` (champ 4). | `halo-infinite-files-reader@v1.3.0/mapvar/mapvar.go:15-16, 60-61, 151-152` | vérifié |
| Lit-elle le type « point d'apparition de joueur » ? | Oui, sans le nommer : `Object.Flags` est le champ 7 de l'objet, que libfilmshell nomme `m_type` ; la valeur 7 est le point d'apparition. | `mapvar.go:17, 62, 153-155` ; `libfilmshell/src/map_variant.rs:50 (ENT_TYPE = 7), 187-188, 210 (7 => SpawnPoint)` | vérifié |
| Existe-t-il une fonction qui rend les points d'apparition de JOUEUR ? | Non. `mapvar.SpawnPoints` rend les points d'apparition d'OBJET RAMASSABLE (grenades, équipements), sans axe. | `mapvar/points_apparition.go:3-4, 114-139` (structure `SpawnPoint` : `Pos`, `TypeID`, `Kind`, pas de `Forward`) | vérifié |
| La brique des cartes (`halo-infinite-map-images@v1.5.0`) les lit-elle ? | Non : aucune occurrence de « spawn » ni de « apparition » hors tests. | `grep -rIn -i "PointsApparition\|PointApparition\|spawn"` sur le module, hors `_test.go` : 0 ligne | vérifié |
| Le décodeur (`halo-infinite-film-decoder@v1.7.1`) les lit-il ? | Non pour les joueurs. Il reçoit seulement les points d'objet ramassable (`Options.SpawnPoints`, `MapSpawnPoint{X,Y,Z,Kind}`), pour l'origine des ramassages. | `replay/options.go:206-216`, `replay/pickup_origin.go:76-87` | vérifié |
| D'où viennent les points de la légende « Probabilité de réapparition » ? | Des réapparitions OBSERVÉES dans les rejeux des autres matchs de la carte, regroupées en points candidats ; pas de la variante de carte. Ils ne portent aucune orientation. | `apps/go-api/internal/analysis/tactical/previsions_reapparition.go:13-17` ; `spawns_joueurs.go:11-24` (`SpawnLu` : `Frame, X, Y, Z`) ; `data/.../reference/spawn_model.json` (« réapparitions après mort lues dans les artefacts de rejeu ») | vérifié |
| Le catalogue des socles (`map_weapon_pads.json`) porte-t-il des points de joueur ? | Non : `pads` et `spawn_points` (objets ramassables), 76 cartes dont 70 avec `spawn_points`. | lecture du fichier du poste, clés d'une entrée : `map_id, module, mvar_file, level_id, objects_n, pads, spawn_points` | vérifié |
| Le sidecar des fonds porte-t-il des points d'apparition ? | Non : calage, plan, image plan, relief. | `apps/go-api/internal/mapfondsidecar/sidecar.go:50-62` | vérifié |

Ce que fait libfilmshell (OpenSpartan, licence MIT, `Cargo.toml:7`) : il lit `m_forward` au champ 5 de chaque
`DefinitionEntry` (`src/map_variant.rs:49, 314`), garde les objets de type 7, distingue apparition initiale et
réapparition par `SpawnPointProperties.m_initialSpawnPoint` (`map_variant.rs:56, 67-68, 334-338`), et rattache un
départ de vie au point situé à moins de 2 unités (`src/spawns.rs:64-65`, `PAD_WU = 2.0`). Vérifié.

### 2. Mesure : le premier cap lu concorde-t-il avec l'axe du point le plus proche ?

**Mesurable sans décoder de film, et mesuré.** Script jetable en Go (`goutte/main.go` du dossier temporaire de la
session), qui utilise `mapvar.Parse` de la brique v1.3.0 telle quelle.

- Variantes : les fichiers `.mvar` du dossier de mesure du dépôt principal (`.ai/re_dump/mapvar/`, 114 fichiers, 94
  lus par `mapvar.Parse` ; les 20 autres ne se lisent pas, cause non cherchée, hors sujet de la mesure).
- Points retenus : objets dont `Flags == 7`. Sur les 94 variantes : 7 208 objets, 3 types seulement (`0xA495FE83` :
  6 666 ; `0xEA73181C` : 541 ; `0xA20B55DF` : 1).
- Rejeux : 10 documents pris à intervalle régulier dans le cache des rejeux du poste (un tous les 150, par date).
  Le document ne porte pas l'identifiant de carte : la carte est reconnue par la variante qui place le plus de
  départs de vie à moins de 2 m d'un de ses points.
- Départ de vie = premier point de la piste. Cap = premier point de la piste qui porte `h`, dans les 2 s. Axe =
  `atan2(Forward.Y, Forward.X)` en degrés, même convention que `h` (`replay/document_aim.go:69-70` du décodeur).
- Repère : les positions de la variante et celles du rejeu sont dans le même repère, sans conversion (les
  réapparitions tombent à 0,00 à 0,06 m d'un point). Vérifié par la mesure.

Résultat par match (7 matchs sur 10 dont la carte est dans le dossier de variantes ; les 3 autres se jouent sur une
carte absente du dossier, 0 vie rattachée) :

| Match | Vies | Vies à moins de 2 m d'un point | Cap à la 1re image | Cap dans les 2 s | Écarts mesurés | Médiane | ≤ 10° | ≤ 30° | ≤ 45° | > 90° |
|---|---|---|---|---|---|---|---|---|---|---|
| A | 336 | 319 (95 %) | 0 | 239 (71 %) | 238 | 0,1° | 229 | 236 | 237 | 0 |
| B | 120 | 120 (100 %) | 0 | 110 (92 %) | 110 | 0,3° | 97 | 107 | 108 | 1 |
| C | 107 | 107 (100 %) | 1 | 91 (85 %) | 91 | 0,0° | 86 | 89 | 90 | 0 |
| D | 98 | 94 (96 %) | 0 | 80 (82 %) | 80 | 0,5° | 70 | 77 | 78 | 1 |
| E | 99 | 99 (100 %) | 1 | 82 (83 %) | 82 | 0,2° | 74 | 80 | 81 | 0 |
| F | 80 | 80 (100 %) | 0 | 71 (89 %) | 71 | 0,1° | 69 | 70 | 71 | 0 |
| G (carte reconnue à tort) | 103 | 9 | 5 | 89 | 9 | 88,5° | 0 | 2 | 4 | 1 |
| **Total** | | | | | **681** | **0,1°** | **625 (92 %)** | **661 (97 %)** | **669 (98 %)** | **3** |

Le match G est un témoin négatif utile : quand la variante n'est pas la bonne, presque aucune vie ne tombe à moins de
2 m d'un point et les écarts sont quelconques. Le seuil de 2 m protège donc d'une variante qui a dérivé. Une première
passe sur 5 autres documents donne le même résultat (484 écarts, médiane 0,2°, 438 à 10° ou moins).

Vingt et une vies de trois matchs (B, C, E), les sept premières qui portent un cap dans chacun :

| Match | Vie | Distance au point | Axe du point | Premier cap | Délai du cap | Écart |
|---|---|---|---|---|---|---|
| B | 8 | 0,01 m | 90,0° | 65,3° | 1 254 ms | 24,7° |
| B | 9 | 0,02 m | 135,0° | 135,0° | 594 ms | 0,0° |
| B | 11 | 0,00 m | 180,0° | 178,9° | 528 ms | 1,1° |
| B | 12 | 0,01 m | 225,0° | 225,7° | 726 ms | 0,7° |
| B | 13 | 0,01 m | 270,0° | 275,3° | 1 155 ms | 5,3° |
| B | 14 | 0,01 m | 180,0° | 180,0° | 396 ms | 0,0° |
| B | 15 | 0,01 m | 90,0° | 90,0° | 726 ms | 0,0° |
| C | 5 | 0,71 m | 45,0° | 46,0° | 99 ms | 1,0° |
| C | 6 | 0,81 m | 45,0° | 24,9° | 132 ms | 20,1° |
| C | 7 | 0,81 m | 45,0° | 51,0° | 0 ms | 6,0° |
| C | 8 | 0,01 m | 45,0° | 45,0° | 99 ms | 0,0° |
| C | 9 | 0,01 m | 270,0° | 270,0° | 627 ms | 0,0° |
| C | 11 | 0,01 m | 45,0° | 45,0° | 132 ms | 0,0° |
| C | 12 | 0,01 m | 45,0° | 49,0° | 1 650 ms | 4,0° |
| E | 5 | 0,69 m | 180,0° | 160,0° | 231 ms | 20,0° |
| E | 6 | 0,57 m | 180,0° | 199,3° | 363 ms | 19,3° |
| E | 7 | 0,70 m | 180,0° | 172,7° | 0 ms | 7,3° |
| E | 8 | 0,00 m | 180,0° | 180,0° | 231 ms | 0,0° |
| E | 9 | 0,01 m | 180,0° | 179,9° | 231 ms | 0,1° |
| E | 10 | 0,01 m | 45,0° | 45,0° | 99 ms | 0,0° |
| E | 11 | 0,00 m | 45,0° | 45,0° | 1 518 ms | 0,0° |

Lecture :

- **L'axe du point est la direction dans laquelle le joueur apparaît** : quand le cap arrive tôt, il vaut l'axe au
  dixième de degré. Les écarts viennent du joueur qui a déjà tourné la tête avant la première lecture du cap. L'axe
  est donc PLUS juste que le premier cap lu, pas seulement plus disponible. Vérifié.
- **La source 1 couvre ce que la source 2 rate** : 95 à 100 % des vies ont un point à moins de 2 m, contre 71 à 92 %
  avec un cap dans les 2 s. Les premières vies du match (apparition initiale, position connue bien avant le coup
  d'envoi) n'ont jamais de cap dans les 2 s et sont à 0,6 à 1,4 m d'un point : elles ne sont orientées que par l'axe.
  Vérifié.
- **La source 2 reste nécessaire** : carte absente du catalogue, variante qui a dérivé, vie commencée hors d'un point
  (4 à 5 % des vies sur les grandes cartes). Vérifié sur les matchs A et D.

### 3. Chemin de données jusqu'au web

Trois chemins possibles, tous sans changement de brique des fichiers du jeu (elle expose déjà `Forward` et `Flags`).

| Chemin | Ce qu'il faut toucher | Pour | Contre |
|---|---|---|---|
| **A. Sidecar des fonds de carte (recommandé)** | LevelUp Go : `mapfondsidecar` (champ en plus), `replaydoc.MapBackground` et sa projection, `cmd/mapfond-build` (lecture des objets de type 7, mode « ajout seul » sur le patron de `--relief-seul` et `-plan-seul`). Web : rattachement à 2 m dans `livesMarks.ts`. | Aucune brique, aucun décodeur, aucune régénération de rejeu. Le fond est déjà chargé par le rejeu 2D. L'ajout seul ne recuit aucune image. | Couvre les cartes qui ont un fond publié seulement. Les sidecars doivent être réécrits une fois (geste déjà prévu en piste G). |
| B. Document de rejeu | Décodeur v1.8.0 : entrée de catalogue en plus, option en plus, champ `spawnH` par vie ; LevelUp Go : `cmd/mapopads-build`, `replaybuild/spawnpoints.go`. Web : lecture du champ. | Le rattachement est fait une fois, côté Go, et le document se suffit. | Charge le chemin critique du plan (le décodeur) pour un sujet de priorité basse ; lie la goutte à la régénération du parc. |
| C. Catalogue LevelUp neuf servi par une route à part | Fichier de référence, lecteur, port, route, type généré. | Indépendant des fonds. | Le plus de code pour le même résultat. |

Le chemin A repose sur un fait à tenir dans l'item : `cmd/mapfond-build` a déjà la variante en main pour une carte
Forge (`cuisson_forge.go:143-153`, `mapvar.Parse`) ; pour une carte native il lit aujourd'hui les objectifs du
catalogue (`cuisson.go:41`) et devra ouvrir le `.mvar` du dossier de mesure (déduit de `docs/COMMANDS.md:822` ; se
prouve en relisant `cuisson.go` à l'ouverture de l'item).

### 4. Items de code à prévoir

| Item | Où | Contenu | Taille |
|---|---|---|---|
| K.6 (devient LevelUp Go, plus un item de brique) | `apps/go-api/internal/mapfondsidecar`, `internal/domain/replaydoc`, `internal/replayview`, `cmd/mapfond-build` | Champ `spawns` du sidecar : une liste `{x, y, z, h}` (h en degrés, convention de `Point.H`), tirée des objets `Flags == 7` de la variante ; constante nommée pour le 7 avec le crédit à Den (libfilmshell, MIT, `m_type` et `m_forward`) ; mode d'ajout seul qui ne touche ni image ni calage ; champ servi par la route du fond, contrat régénéré (`make generate-types`). Tests : lecture d'une variante de test de la brique, aller-retour du sidecar, sidecar sans le champ lu comme avant. | Petit : environ 150 lignes hors tests, un agent Sonnet. |
| C.5 | `apps/web/src/features/match-replay/model/livesMarks.ts` (ligne 178) et son test | Cap de la goutte dans l'ordre : axe du point du fond à moins de 2 m du départ de la vie (distance 3D quand la hauteur est connue) ; sinon premier cap de la piste dans les 2 s qui suivent (lecture vers l'avant, à écrire : `heldReading` lit vers l'arrière) ; sinon `null` (anneau). Seuils nommés. | Petit : environ 60 lignes hors tests. |
| G (geste) | commande | Passage du mode d'ajout seul sur les fonds publiés, carte par carte. | Aucun code. |
| Brique | aucune | Rien d'obligatoire. Option non retenue : une fonction nommée `PlayerSpawnPoints` dans `mapvar` (v1.4.0) pour ne pas lire `Flags == 7` hors de la brique ; elle demanderait un tag et une montée pour dix lignes. | Nul. |

Preuve attendue de C.5 (déjà chiffrée ici) : sur un match dont la carte a ses points, plus de 95 % des apparitions
orientées, contre 1 % aujourd'hui (entrée du backlog, `.ai/BACKLOG.md:383-389`).

Découverte notée, non traitée : le nom `Object.Flags` de la brique désigne en réalité le type de l'objet (`m_type`).

---

## Item 0.4 — Temps forts et clips

### a. Plafond de 45 s d'une série longue

**Conclusion : le plafond de 45 s n'existe nulle part dans le code ; un moment de plus de 20 s est ramené aux 20 s les
mieux notées.** Vérifié.

- `grep -rnE "\b45(_000|000)?\b"` sur `apps/go-api/internal/analysis/highlights`, `clipWindow.ts`, `lib/highlights`,
  `ops/media_clip*.go` : aucune occurrence.
- `apps/web/src/lib/highlights/clipDuration.ts:12-14` : `CLIP_MIN_MS = 8_000`, `CLIP_MAX_MS = 20_000`, seule borne
  haute. `clipDurationMs` (ligne 19-21) borne de 8 à 20 s.
- `apps/web/src/features/match-replay/export/clipWindow.ts:5-7, 115-118` : au-delà de 20 s, la fenêtre garde les 20 s
  qui contiennent le plus d'actes.
- Le détecteur Go ne borne pas la durée d'un moment (`params.go` : seuls plafonds = nombre de moments et écart entre
  actes).

Les deux décisions écrites se contredisent : D-13 du 2026-11-30, décision du pilote (« une série plus longue garde sa
durée entière, plafonnée à 45 s », `.ai/PLAN_TEMPS_FORTS_2026-11-15.md:469`), puis C.0 du 2026-12-02, message du user
(« 20 s les mieux notées pour un moment plus long », même fichier, ligne 363). Le code applique la seconde, qui est
la plus récente et celle du user. La partie « 45 s » de T.7 demande donc un mot du user avant d'être codée : soit
elle est statuée `[~]` (C.0 remplace D-13), soit le user rétablit les 45 s. Mesure connue : 14 moments sur 10 514
dépassent 20 s, aucun pour le joueur actif (même ligne 469).

### b. Avertissement de place sur le disque

**Conclusion : l'avertissement n'est affiché que dans l'onglet Tâches de l'administration, section « Clips » ; rien
dans Médias.** Vérifié.

- Seul lecteur de `over_warn` et `warn_message` : `apps/web/src/features/admin/tasks/ClipJobsSummary.tsx:80-84`
  (`grep -rn "over_warn\|warn_message" apps/web/src`, hors tests et types : ce seul fichier). Le total et l'espace
  libre sont au même endroit (lignes 75-88).
- Dans Médias, la seule trace du disque est indirecte : un clip retenu par manque de place passe à l'état « en
  pause » avec sa cause dans l'infobulle de la colonne « État » (`_shared/clips/types.ts:13`, raison `low_disk`).
- Ce que disait D-10, point 3 (`PLAN_TEMPS_FORTS_2026-11-15.md:189-190`) : « un total affiché dans la section
  "Clips", un avertissement au-delà d'un plafond réglable, jamais de suppression automatique ». Tranché en C.0
  (ligne 363) : « disque = total affiché, avertissement réglable à 10 Go, aucun rendu sous 2 Go libres, aucune
  suppression ». La décision nomme la section « Clips », sans dire Médias ni Tâches ; elle a été écrite quand un
  onglet « Clips » de Médias était encore envisagé, onglet supprimé à la maquette v3 (ligne 500 et suivantes : « pas
  d'onglet Clips, les clips générés vivent dans la Galerie »). La section « Clips » qui existe est celle de Tâches :
  la décision est tenue à la lettre, et l'avertissement est absent de l'endroit où le joueur demande ses clips.
- Ce qu'il faut pour T.7 : afficher `warn_message` quand `over_warn` est vrai dans Médias (barre « Générer les
  clips » de l'onglet Temps forts, et Galerie). La donnée est déjà servie par `GET /desktop/clips`
  (`domain/clip.go:160-166`) et déjà lue par `useClipQueue` : web seul, petit.

### c. Signaux « bombe » et « crâne »

**Conclusion : le détecteur n'a aucun signal ni acte de bombe ou de crâne ; les rejeux du poste portent des
événements de crâne (7 matchs) et de bombe (9 matchs).** Vérifié.

- `grep -rn -i "bomb\|skull\|crane\|oddball\|ball" apps/go-api/internal/analysis/highlights/*.go` hors tests : aucune
  ligne. Actes d'objectif connus : drapeau (capture, retour, vol, porteur arrêté), zone (prise, sécurisation),
  véhicule (destruction, détournement) : `types.go:218-226`.
- Table des actions de score reconnues : `apps/go-api/internal/service/highlights/convert.go:35-44`, huit noms, aucun
  de crâne ni de bombe. Une médaille de mode (catégorie « mode » du référentiel) lève tout de même le signal « médaille
  d'objectif » (`convert.go:53`) : un moment de crâne peut donc exister par ses médailles, mais sans acte nommé.
- Données du poste (script `scan_objectifs.js`, un document sur dix, 146 documents) : calque `skullCarries` dans 2
  documents ; actions de score `ballControlResponse` (84 occurrences, 2 documents),
  `ballPickedUpCarrierPersonalScoreResponse` (38, 2 documents), `carrierKilledPlayerResponse` (18, 2 documents).
  Aucune action de score ni calque de bombe dans cet échantillon.
- Le décodeur publie les calques `bombArmings`, `bombCarries` et `skullCarries`
  (`halo-infinite-film-decoder@v1.7.1/replay/document.go:407-424`) : la matière de la bombe existe dans le format
  quand un match d'Assaut est décodé.
- Recensement complet du cache (même script, 1 457 documents lus) :
  - crâne : calque `skullCarries` dans 7 documents ; actions de score `ballControlResponse` (306 occurrences, 6
    documents), `ballPickedUpCarrierPersonalScoreResponse` (140, 6 documents), `carrierKilledPlayerResponse` (84, 6
    documents) ;
  - bombe : calques `bombCarries`, `bombEvents` et `bombStats` dans 9 documents, `bombArmings` dans 8 ; AUCUNE action
    de score de bombe. Forme relevée sur un document (script `forme_bombe.js`) : `bombEvents` porte un type
    (`bomb_detonated` vu), un instant en millisecondes et le joueur ; `bombCarries` porte le joueur et un intervalle
    d'images.
- Conséquence pour T.7 : le crâne se branche par la table des actions de score (trois lignes dans
  `objectiveKinds`, plus les classes d'acte, leur valeur et leurs libellés) ; la bombe ne passe pas par cette table,
  il lui faut une lecture de `bombEvents` et `bombArmings` dans `inputFromDocument`. Matière faible sur le poste :
  7 matchs de crâne et 9 de bombe sur 1 457, donc peu de quoi régler les poids sur du réel.

Découverte notée, non traitée : seuls les deux noms du Ghost entrent dans les actes de véhicule
(`convert.go:42-43`), alors que les documents portent les mêmes actions pour dix autres véhicules.

### d. Miniature animée d'un clip

**Conclusion : un clip reçoit déjà sa miniature animée par la passe des captures, et la Galerie l'anime au survol
comme pour une capture ; l'onglet « Temps forts » n'affiche aucune miniature, ni pour un clip ni pour une capture.**
Vérifié.

- Fabrication : après l'écriture de la ligne du clip, `IngestClip` appelle `EnsureVideoThumbnails`
  (`apps/go-api/internal/ops/media_clip.go:112-117`), la même passe que l'indexeur des captures. Elle prend toute
  vidéo visible du joueur (`media_thumbnails_ensure.go:81-86`), part du fichier d'origine, que la ligne du clip
  renseigne (`media_clip.go:221-227`, `source_path` = le MP4), et produit un WebP animé
  (`media_thumbnails_ensure.go:235-250` vers `generateAnimatedThumbnail`, `media_thumbnails.go:126-143`). Un échec est
  journalisé et n'annule pas le clip.
- Sur le poste : 3 clips dans le dossier des clips d'un joueur, 3 miniatures de même nom dans son dossier `thumbs`
  (comptage par commande, 2026-12-06).
- Galerie : `MediaThumbnailCard` monte `GifHoverThumbnail` pour toute vidéo qui a une miniature
  (`apps/web/src/features/media/MediaViewer.tsx:229-234` ; le survol et le focus pilotent `isHovering`, lignes
  215-218). Une vidéo de la base est servie avec le type `clip` (`features/media/queries.ts:28-31, 50`), qu'elle soit
  une capture ou un clip des temps forts : même rendu pour les deux. `GifHoverThumbnail` fige l'image au repos et
  l'anime au survol (`components/ui/gif-hover-thumbnail.tsx:10-22`).
- Onglet « Temps forts » : aucune miniature. `grep -i "thumb\|<img\|preview"` sur
  `features/media/highlights/*.ts(x)` hors tests : aucune ligne. La colonne « État » est un symbole
  (`_shared/clips/ClipStateCell.tsx:17-33`, pellicule verte quand le clip est prêt).
- Ce qu'il manque exactement pour D-9 (« miniature animée des clips par le système des captures ») :
  1. Go : la vue servie d'un clip (`ClipJobView`, `domain/clip.go:125-149`) ne porte ni le média ni sa miniature,
     alors que le clip interne les connaît (`domain/clip.go:118-120`, `MediaID`, `MediaPath`). Ajouter l'adresse de
     la miniature du média (ou son identifiant) à la vue, et le type écrit à la main côté web
     (`_shared/clips/types.ts:16-47`).
  2. Web : dans l'onglet Temps forts, montrer cette miniature pour un moment dont le clip est prêt (au survol de la
     pellicule ou dans une colonne), avec `GifHoverThumbnail`.
  3. Test : `media_clip_cgo_test.go` ne vérifie pas la miniature (`grep -i thumb` : aucune ligne) ; un cas à ajouter.
  Rien à faire côté fabrication ni côté Galerie.

---

## Fichiers de la mesure (dossier temporaire de la session)

- `goutte/main.go`, `goutte/out1.txt`, `goutte/out2.txt` : mesure de l'item 0.2.
- `scan_objectifs.js`, `scan_objectifs.txt`, `scan_objectifs_complet.txt`, `forme_bombe.js` : recensement de
  l'item 0.4 c.
