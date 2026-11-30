# Les copies modifiées du contributeur peuvent-elles céder la place aux briques publiées ?

Date : 2026-11-29. Lecture seule : aucune écriture dans un dépôt, aucun build ni test, aucun push.
Légende : (V) vérifié (fichier relu, `grep`, `diff`, comptage rejoué) ; (D) déduit (dit ce qui le vérifierait).
Pas de compilation : toute affirmation « compile / ne compile pas » est (D) ; la preuve serait un `go build ./...` sur une branche de l'application avec les `replace` retirés.

## 0. Ce qui est comparé

| Élément | Valeur | |
|---|---|---|
| Application du contributeur | `installation-08`, HEAD `2b783f4a` (2026-11-23) | V |
| Ses `require` / `replace` | `go.mod` l.6-8 : decoder v1.3.6, map-images v1.0.1, files-reader v1.0.1 ; l.18-22 : trois `replace` vers `./third_party/{film-decoder,map-images,files-reader}` (le quatrième, `webview_go`, n'est pas concerné) | V |
| Dossier files-reader | `third_party/files-reader` (nom exact confirmé) | V |
| Versions publiées de LevelUp | `apps/go-api/go.mod` l.13-15 : files-reader v1.2.0, film-decoder v1.6.1, map-images v1.4.0 ; lues dans `<cache des modules Go>/github.com/!j!gtm/` | V |
| Ses copies ont-elles bougé depuis la lecture du 23/11 (tête `a66b791`, dépôt LevelUp `.ai/V8.3/annexes_decodeur_v160/inventaire_contributeur.md`) ? | `git diff a66b791..HEAD -- third_party` : vide. L'inventaire du 23/11 vaut donc pour ce clone. | V |
| Note de migration du 24/11 | PAS dans le dépôt : le plan dit « écrite hors dépôt, envoi = geste de l'utilisateur » (`PLAN_DECODEUR_V160_2026-11-23.md` P.9). Dans le dépôt : l'inventaire (`inventaire_contributeur.md`), le portage thème par thème (`portage_complet_contributeur.md`, `portage_des_gestes_contributeur.md`), le journal des six intégrations (`journal_des_integrations.md`) et la liste « Non porté » en fin de plan. | V |

Décompte des marques `LOCAL-CHANGE` (`grep -rn`, V) :

| Dossier | Marques | dont traduction de messages | dont dans des tests | Fichiers marqués |
|---|---|---|---|---|
| film-decoder | 240 (le chiffre du demandeur) | 164 | 23 | 198 |
| map-images | 359 | 78 | 55 | 149 |
| files-reader | 29 | 15 | 2 | 17 |
| (webview_go, hors sujet) | 8 | | | 2 |

Les marques ne couvrent PAS tout : dans le décodeur, 76 marques seulement portent un ajout fonctionnel ; les autres ajouts (pistes à pleine cadence, arme en main, dégâts, gestes, munitions, postures) n'ont pas de marque (V : `piste` absente du `grep`). Pour eux j'ai pris l'inventaire du 23/11 (73 fichiers ajoutés, 249 modifiés contre la v1.3.6, par empreinte git) et vérifié chaque présence côté publié par `grep` ce jour.

## 1. Décodeur de film : copie (schéma document 130, faits 25) contre v1.6.1 (document 127, faits 31)

Écart de forme du document (V : comparaison des balises `json` de tous les types de `replay/`) :
- clés racine seulement chez le contributeur : `actions`, `damages`, `killCauses` (3) ;
- clés racine seulement dans la v1.6.1 : `announcements`, `attachments`, `chatter`, `damage`, `eliminations`, `gestures`, `hits`, `medalLabels`, `medals`, `reloads`, `respawnCountdowns`, `roundClock`, `rules`, `scoreActions`, `shotStats`, `vitals` (16) ;
- son schéma côté web (`web/src/lib/replay/replayDocumentSchema.ts`) est un objet strict de « 72 clés » : les 16 clés neuves y seraient signalées inconnues (le garde ne bloque pas le rendu, il alimente un badge d'administration, d'après son en-tête) (V pour le texte, D pour l'effet).

### 1.1 Fonctionnalités

| # | Fonctionnalité (ses marques ou ses fichiers) | Statut | Preuve côté publié / décision | V/D |
|---|---|---|---|---|
| D1 | Hauteur des projectiles `Projectile.Z` (schéma 126) | Présente, même nom | `replay/projectiles.go:47` | V |
| D2 | Projectiles à pleine cadence `Projectile.FullRate` (127) | Présente, même nom | `replay/projectiles.go:50` ; type `FullRateFlight` `projectiles_plein_debit.go:36` | V |
| D3 | Projectiles collés `Projectile.Attach` (128) | Présente, **forme différente** | `projectiles.go:53`, `projectiles_colles.go:29` ; la pose est `[3]uint32` BRUTE, la copie publie `[3]float32` déquantifié sur [-2,2] u. Le plan a refusé de figer une plage (« aucune plage figée »). Le web doit déquantifier lui-même (3 lecteurs : `stuckGrenades3d.ts`, `flights3d.ts`, `shots3d.ts`) | V (types), D (nombre de lecteurs web à adapter) |
| D4 | Détonation d'un lancer sans vol `Grenade.Deto` (129) | Présente, même nom | `replay/grenades.go:90` (champ), `:136` (pose) | V |
| D5 | Candidats de socle `ReplayDocument.PadCandidates` (130) | Présente, même nom | `replay/document.go:261` | V |
| D6 | Socles d'équipement, `DeployedEquipment` (`powerup_pads.go`, `catalog.go`, `build_ground_weapons.go`) | Présente, même nom | `replay/catalog.go:131`, `powerup_pads.go:79` (`cat.DeployedEquipment[id]`), `build_ground_weapons.go:178` | V |
| D7 | `MapWeaponPadDTO.Forward/Up/Scale` | Présente, **type Go différent** | `replay/map_weapon_pads.go:86-90` : `*[3]float32` ; la copie : `[]float32`. JSON identique. Le code de l'application (`cmd/.../serve_placed_weapons.go:83`, `axisOf(...)`, `serve_weapons_doc_test.go:159,471`) ne compile plus tel quel | V |
| D8 | Seconde famille du Stalker Rifle `0xadb78225` (`filmshell/catalogue.go:145,238,286`) | **Absente** | `filmshell/catalogue.go` publié ne cite que `daf193c7` (l.141, 233). Le plan l'a marquée « non statuée ». LevelUp connaît l'id (`weapon_icons_table.go:94`) | V |
| D9 | Table des scores cibles `replay.ScoreTarget` (`score_target_table.go`, 64 lignes) | **Absente, volontairement** (règle de la brique : pas de table par variante ; l'hôte injecte `ScoreInput.TargetScore`, `score_timeline.go:41`) | **Propre à l'application** : peut vivre dans `internal/build` (appelant : `internal/build/options.go:35`) | V |
| D10 | `filmcache.ParseManifest` / `NewSource` | Présente, même signature | `filmcache/source_par_chemin.go:19,32` | V |
| D11 | `decfilm.LoadMapQuantCatalogBytes` | Présente, même signature (seuls les noms de paramètres changent : `origine, octets`) | `decfilm/catalogue_octets.go:16` | V |
| D12 | Codec `REPLAYINPUTS30`, faits 23 à 25 | Présente autrement : le codec monte à `REPLAYINPUTS31`, faits 31 | `replay/filmfacts.go:261`, `filmfacts_schemas.go:140`. Conséquence : les fichiers de faits déjà écrits chez lui sont refusés (version différente) et se régénèrent ; ses documents cuits au schéma 130 aussi | V (constantes), D (régénération complète nécessaire) |
| D13 | Pistes à pleine cadence `tracks[].fullRate` | Présente, même nom | `replay/document_tracks.go:169`, `tracks_plein_debit.go:68`. Manque seulement `stickT`, `sx`, `sy` (manche de déplacement) : AUCUN lecteur chez lui (`grep stickT\|\.sx` dans `web/src` hors `generated.ts` : 0) | V |
| D14 | Visées sans position, sur tout film | Présente autrement | Plan v1.6.0 : « visées sans position lues sur tout film, versées dans la pleine cadence » (`6995a51`) ; compteurs `fullRateAimOnlySamples`/`aimOnlyNoLife` absents, jamais lus (V : 0 lecteur) | V pour l'absence de lecteur, D pour l'équivalence exacte de contenu |
| D15 | Direction du tir par la visée (`shots_visee.go`) | Présente, identique | identique déjà à la v1.5.0 (inventaire, `diff`) | V |
| D16 | Décalage du tir dans la frame `Shot.O` | Présente, même nom | `replay/document_tracks.go:65` | V |
| D17 | Tri des tirs par (frame, décalage) | Absente, volontairement | Plan : « nous gardons l'ordre du film » ; le client trie par (`t`, `o`) | V (plan), D (son effet visuel) |
| D18 | Tireur par place de contrôle (`places_de_controle.go`) | Présente, lecture réécrite | `replay/places_de_controle.go:109` ; compteur `overlaps` (`ControlPlaceCoverage`) absent, 0 lecteur | V |
| D19 | Arme tirée en main `drawnWeapons[]` | Présente, même nom et mêmes balises | `replay/document_arme_tiree.go:31`, `document.go:317` | V |
| D20 | Munitions portées `ammoReads[]` | Présente, même nom ; `ms` en `int` (copie : `int64`) | `replay/ammo_reads.go:44` | V |
| D21 | Dégâts par place `damages[]` (`Damage{T, Slot, By *uint32, Src *uint32}`) | Présente autrement : clé `damage[]`, `slot` et `by` en `uint32 omitempty` (pas de pointeur), pas de `src` ; ajoute attaquant, victime, effet, arme, points de bouclier et de corps, y compris dégâts à zéro point | `replay/document_damage.go:41,56-57`. Le champ `src` de la copie (identifiant de source `jpt!`) a pour équivalent probable `effect` (D : même grandeur ? à confirmer sur un film). Lecteurs côté application : `serve_ledger.go:331-346` (`d.By`, `d.Src`), 6 fichiers web | V (formes), D (équivalence de `src`) |
| D22 | Gestes : coup de mêlée, lancer amorcé, rechargement (`actions[]`, genres `reload`, `melee`, `throwStart`) | Présente autrement : `gestures[]` (`melee`, `throwStart`, champ `place` et non `slot`) et `reloads[]` (`place`, `ms`, `copies`) | `replay/document_gestes.go:35-60`, `document_reloads.go:28`. Les noms de genre sont identiques à ceux que lit `serve_ledger.go:348`. Son lecteur de rechargements (`reloadStarts.ts:29`) sépare « début » (1 copie) de « coupure » (>1 copie) : `copies` porte le même fait. À faire côté application : correspondance place -> slot via `roster[].filmIndex` | V (formes), D (équivalence du comptage de copies) |
| D23 | Causes des morts `killCauses[]` (`KillCause`, `Options.KillCauses`) | **Absente, volontairement** | Plan « Non porté » : LevelUp a ses éliminations. La v1.6.1 publie `eliminations[]` (tueur, victime, `headshot`, `perfect`, `document_eliminations.go:48`) mais pas de `class` ni de `category`. Lecteurs chez lui : `serve_context.go:27,403` (catégorie du kill), `web/src/lib/replay/killsFromDocument.ts:48`, `replayScoreboardLogic.ts` | V |
| D24 | Postures de la vue de contrôle (accroupi, glissade, saut) | Présente autrement | `replay/document_stances.go` : genres lus `crouch`, `slide`, `clamber`, `sprint`, commandes `crouchCommand`/`jumpCommand`/`moveCommand`, dérivé `jumpDerived`. Le web lit `clamber`, `sprint`, `slide`, `jumpDerived` : tous publiés | V |
| D25 | Lecture du bloc de type 1 (`type1_datums.go`, 13 895 o) | Propre à la copie, sans lecteur | `LireBlocDeDatums` n'est appelée que par des tests `research` (V : `grep`) ; rien de publié | V |
| D26 | Traduction des messages et clés de journal en anglais (164 marques, 158 fichiers) | **Absente, volontairement** | Le plan dit de ne pas la remonter. Effet : journaux et erreurs de la brique en français. Aucun test de l'application ne compare une chaîne de la brique (V : les `strings.Contains(err.Error(), ...)` de `cmd`/`internal` visent ses propres messages) | V |
| D27 | Noms anglais des replis dans les journaux (`english_names.go`, 155 lignes) | Absente, volontairement | journaux seulement | V |
| D28 | Instruments `research`, sonde `score_keyframe_probe_test.go`, tests de forme et plafonds (`taille_test.go`, `structure_test.go`, `ordre_imports_test.go`) | Propre à la copie ; la brique publiée a les siens | tests de la brique, non lus par l'application | V |

Bilan décodeur (28 lignes, vérifié par recompte) : présentes sous le même nom 11 (D1, D2, D4, D5, D6, D10, D11, D13, D15, D16, D19), présentes autrement 9 (D3, D7, D12, D14, D18, D20, D21, D22, D24), absentes à remonter 1 (D8), absentes à garder chez l'application 2 (D9, D23), abandons sans perte 5 (D17, D25, D26, D27, D28 ; plus le manche de déplacement de D13).

## 2. Brique des cartes (map-images) : copie contre v1.4.0

La copie part de la v1.0.1 (V : `go.mod`, README) ; 195 fichiers neufs dont 99 de production (18 718 lignes) et 96 de test (12 926 lignes), 21 fichiers de production modifiés, plus dépendance `github.com/woozymasta/bcn v0.7.0` (V : `third_party/map-images/go.mod`, la v1.4.0 n'a pas cette dépendance).

Contrôle de la v1.4.0 : aucune occurrence de `glb`, `EXT_mesh_gpu_instancing`, `emissive`, `BC6H`, `Arsenal`, `RosterArmes`, `ErrSansSections`, `ProjectilesDeGrenade` dans son code (V : `grep -rl`, 0 fichier chacun). Ses 57 fichiers propres (relief, plan, silhouette, navmesh partagé, candidats d'installation) n'ont rien à voir avec les ajouts du contributeur.

| # | Fonctionnalité | Fichiers neufs (production) | Statut | V/D |
|---|---|---|---|---|
| M1 | Export du monde en GLB (`glb*.go`, tampon, surfaces, poses, annotations, images externes) | 16 | Absente | V |
| M2 | Matériaux, couches, textures, découpe, bitmaps, vitres | 17 | Absente | V |
| M3 | Décodeur d'images `bitmapdecode` (BC6H, neuf formats DXGI, pas de ligne de 256 octets) | 3 (paquet entier, absent) | Absente | V |
| M4 | Émissifs, animations d'émissifs, lumières, sondes, soleil, ciel, lentille | 7 | Absente | V |
| M5 | Animations, rig de première personne, bras | 15 (+ `animation_functions.go`) | Absente | V |
| M6 | Armes, armures, Spartan, peau, bannières, grenades, effets de particules | 14 | Absente | V |
| M7 | Terrain, décor (herbe), mélange de palette | 10 | Absente | V |
| M8 | Forge : kits, origine, filtres de mode, styles, télescopage, variantes, références typées, objets attachés, marqueurs | 14 | Absente | V |
| M9 | Maillage du monde, niveau | 2 | Absente | V |
| M10 | 21 fichiers modifiés (`cuisson.go`, `deploy_root.go`, `geometry.go`, `moduleindex.go`, `cuisson_forge.go`, `rtgo.go`, `instances.go`, ...) : options `CadreMaillage`, `AccepteSansStructure`, `CheminModuleCarte`, `TextureCaps`, normales, `dataRefs`, `ErrSansSections`... | 21 | Absente (les fichiers existent côté publié, les ajouts non) | V pour 4 champs d'`OptionsCuisson` absents, D pour le reste |
| M11 | Traduction de messages (78 marques) | transversal | Abandon sans perte (comme D26) | D |

Bilan : 0 de ces fonctionnalités ne se retrouve dans la v1.4.0. L'application importe 124 identifiants de `himap` : 29 identiques (BoiteDesAncres, Callout, Canevas*, CartesForge, DeployRoot, LevelsDir, ModuleIndex, OptionsCuisson (type), ReadModuleCallouts, Region, Transforme...), 95 absents (92 types ou fonctions, 3 méthodes d'`Arsenal`). Plus les 3 identifiants de `bitmapdecode` (`Format`, `Lookup`, `Tight`). (V)

## 3. Lecteur de fichiers (files-reader) : copie contre v1.2.0

| # | Fonctionnalité | Statut | Preuve | V/D |
|---|---|---|---|---|
| F1 | `mapvar` : mode Forge de l'objet (`Object.ModeForge`, `ModeForgeTelescopique`), `RepresentationID`, `Scale`, `StyleID` | Absente | `Object` publié : `mapvar.go:46-71`, aucun de ces champs | V |
| F2 | `mapvar` : styles Forge (`Variant.Styles`, `StyleLayer`, `StyleGrimes`, `StyleGrime`) | Absente | idem | V |
| F3 | `mapvar` : éclairage de la variante (`Variant.Lighting`, `Lighting`, `SunDirection`, `SunColorOverrideOn`) | Absente | idem | V |
| F4 | `mapvar` : axes des socles `PadSpot.Forward/.Up` (`socles.go:96,133`) | Absente côté lecteur (la v1.6.1 du décodeur remplit `Forward`/`Up` depuis `Object.Forward`, qui existe : `mapvar.go:51`) | `socles.go:77` publié : pas de `Forward` dans `PadSpot` | V (absence), D (le contournement du décodeur couvre le besoin du rejeu) |
| F5 | `himodule` : lecture du compagnon `.module_hd1` à `data_offset - hd1Delta`, refus d'un compagnon dont une entrée sort des bornes, lecture par `ReadAt` au lieu d'une projection de 5,4 Go | Absente / comportement différent | La v1.2.0 garde une calibration à quatre bases candidates (`module.go:162-250`, `hd1BaseScore`, `hd1BaseCandidates`) ; la copie dit que « l'ancienne calibration n'allait à aucun des 38 compagnons installés » | V (code), D (l'effet sur les bitmaps : exige le jeu installé) |
| F6 | `himodule` : `Module.Ressources`, `File.Donnees`, champs `File.ActualResourceSize/HeaderSize/TagDataSize` | Absente | `himodule/resources.go` publié : seulement `ResourceIndex`, `ResourceBlob`. 13 appels dans `internal/weaponicons/*` | V |
| F7 | Traduction de messages (15 marques, 15 fichiers) | Abandon sans perte | | V |
| F8 | Fichiers neufs de la v1.2.0 absents de la copie (`himodule/navmesh.go`, `hinavmesh/composante.go`, `natif.go`) | Gain pour lui (rien à reprendre) | | V |

Bilan : 6 fonctionnalités absentes (F1 à F6), taille estimée en section 5.

## 4. Symboles que l'application importe

Méthode : pour chaque `pkg.Identifiant` trouvé dans `cmd/`, `internal/`, `tools/` (hors `third_party`, script d'extraction par expression régulière), comparaison de la ligne de déclaration (`func`/`type`) dans la copie et dans le module publié ; puis comparaison des champs de structure et des méthodes (local seul) croisée avec l'usage dans l'application. Limites : un champ ou une méthode nommés comme un autre champ passent pour « utilisés » (faux positifs écartés à la main) ; les types non déclarés avec `type X struct` en tête de ligne ne sont pas vus (D).

304 identifiants lus, 14 paquets :

| Paquet | Lus | Identiques | Changés ou absents |
|---|---|---|---|
| film-decoder `replay` | 71 | 66 | 3 absents : `ScoreTarget`, `KillCause`, `PlayerAction` ; 2 faux positifs |
| film-decoder `decfilm` | 37 | 36 | 1 compatible (`LoadMapQuantCatalogBytes`, noms de paramètres) |
| film-decoder `types`, `filmcache`, `finalise`, `highlightevent`, `killicon`, `damagetag`, `equipenergy`, `memguard` | 27 | 27 | 0 |
| files-reader `mapvar` | 38 | 33 | 5 absents : `Lighting`, `SunDirection`, `StyleGrime`, `StyleLayer`, `SunColorOverrideOn` |
| files-reader `himodule` | 4 | 3 | 1 absent : `Module.Ressources` (+ `File.Donnees`, méthode non listée dans les identifiants) |
| map-images `himap` | 124 | 29 | 95 absents (dont `Arsenal` et ses 19 usages, `OuvreArsenal` 18, `EcritGLB*`, `MaillageMonde`, `ParametresSoleil`, ...) |
| map-images `bitmapdecode` | 3 | 0 | paquet entier absent |

Écarts de champs et de types sur des structures qui existent des deux côtés, utilisés par l'application (V) :

| Structure | Écart | Où l'application le lit |
|---|---|---|
| `replay.Options` | champ `KillCauses` absent | `internal/build/options.go:58` |
| `replay.ReplayDocument` | champs `Damages`, `Actions`, `KillCauses` absents (remplacés par `Damage`, `Gestures`, `Reloads`, `Eliminations`) | `serve_ledger.go:331,348`, `serve_context.go:27,403`, `internal/build/real_film_test.go:69,72`, web |
| `replay.Damage` | champ `Src` absent ; `By` passe de `*uint32` à `uint32` | `serve_ledger.go:339-342`, `serve_ledger_test.go:40-41` |
| `replay.MapWeaponPadDTO` | `Forward`, `Up`, `Scale` : `[]float32` -> `*[3]float32` | `serve_placed_weapons.go:83`, `serve_weapons_doc_test.go` |
| `replay.FullRateTrack` | `stickT`, `sx`, `sy` absents | aucun lecteur |
| `replay.ProjectileAttach` | `Pose` : `[3]float32` -> `[3]uint32` | web seulement (D) |
| `mapvar.Object` | `ModeForge`, `RepresentationID`, `Scale`, `StyleID` absents | `serve_weapons_doc_test.go:456`, cuisson himap |
| `mapvar.PadSpot` | `Forward`, `Up` absents | `serve_placed_weapons.go` (via `Object`) |
| `mapvar.Variant` | `Lighting`, `StyleGrimes`, `Styles` absents | `cmd` de carte Forge |
| `himodule.File` | `ActualResourceSize`, `HeaderSize`, `TagDataSize` absents | `internal/weaponicons/*` |
| `himap.OptionsCuisson` | `AccepteSansStructure`, `CadreMaillage`, `CheminModuleCarte`, `TextureCaps` absents | cuisson des cartes |
| `himap.Mesh`, `himap.Instance`, `himap.BSPInstances` | `UV`, `Materiaux`, `GlobalID` absents | export de maillages |

Compte des écarts à lever : identifiants absents 107 (3 décodeur, 6 lecteur de fichiers dont `Module.Ressources`, 98 cartes dont 3 de `bitmapdecode`) ; 1 identifiant compatible ; 11 structures dont des champs manquent ou changent de type (décodeur 5, lecteur de fichiers 4, cartes 3 au moins) ; plus la méthode `File.Donnees`.

## 5. À remonter dans une brique, avec taille estimée

| Brique | À remonter | Taille (D, d'après les diffs de la copie) | Remarques |
|---|---|---|---|
| film-decoder | Stalker `0xadb78225` (D8) : 3 lignes dans `filmshell/catalogue.go` (nom, cadences, fusion) | ~6 lignes + un test | Pas de changement de forme du document ; le plan l'a laissé « non statué » (mesure M6 : nom confirmé sur un film où l'arme tire). Peut aussi rester un trou sans autre conséquence qu'un hexadécimal à l'écran (D) |
| film-decoder | Optionnel : `KillCause` / `Options.KillCauses` / `killCauses[]` | ~110 lignes + chronique + figeage de forme ; **monte `SchemaVersion` donc impose à LevelUp une régénération du parc** | À éviter : la voie propre est de garder cette donnée chez l'application, qui la calcule déjà dans `internal/build/options.go:195` depuis `decfilm.Result.Kills` (publié) et peut l'ajouter au JSON servi (D) |
| files-reader | Section F1 à F4 (`mapvar` : mode Forge, styles, éclairage, axes de socle) | ~230 lignes (`mapvar.go` 422 contre 200 lignes ; `socles.go` +5) + 4 fichiers de test (`echelle`, `forge_styles`, `lighting`, `representation`) | Nouvelle version mineure (v1.3.0) ; sans aucune donnée du jeu |
| files-reader | F5 et F6 (`himodule` : décalage hd1, `Ressources`, `Donnees`, champs de `File`) | ~150 lignes (`module.go` ~100, `resources.go` ~40, `projection*.go` ~10) + `hd1_test.go` | Conflit à trancher avec la calibration de la v1.2.0 : les deux lecteurs du compagnon ne peuvent coexister (D) |
| map-images | M1 à M10 | 99 fichiers de production neufs (18 718 lignes) + 21 fichiers modifiés + `bitmapdecode` + `go.mod` (dépendance `bcn`, licence à vérifier) ; ~96 tests (12 926 lignes) dont beaucoup `gamefiles` | Une version mineure au moins (v1.5.0), APRÈS la nouvelle version du lecteur de fichiers (le `go.mod` de la v1.4.0 exige files-reader v1.2.0). La règle « aucun fichier extrait du jeu dans une brique » (ADR 0041) vaut aussi ici : ses tests ne doivent contenir aucune donnée du jeu |

À garder chez l'application, sans remontée (propre à l'application ou adaptation de son code) :
- table des scores cibles (64 lignes, vers `internal/build`) ;
- passage de `damages`/`actions`/`killCauses` à `damage`/`gestures`+`reloads`/`eliminations` : Go (`serve_ledger.go`, `serve_context.go`, `serve_placed_weapons.go`, tests) et web (clé racine, schéma strict de 72 clés à passer à 85, ~10 fichiers : `damageArcs.ts`, `hud3d_logic.ts`, `shieldImpacts3d.ts`, `reloadStarts.ts`, `killsFromDocument.ts`, `replayScoreboardLogic.ts`, ...) ;
- déquantification de la pose des projectiles collés côté web ;
- régénération de ses documents et fichiers de faits (schéma 130 -> 127, faits 25 -> 31).

## 6. Conclusion

- Brique décodeur seule : faisable sans remontée préalable obligatoire. Au besoin : 1 remontée de 6 lignes (Stalker). Les 9 présences « autrement » et les 2 absences volontaires demandent des changements dans l'application (Go et web), pas dans la brique. L'application garde ses deux autres copies (les `replace` de map-images et de files-reader) ; la v1.6.1 exige seulement v1.0.1 de ces deux briques (V : `go.mod` du décodeur) et n'importe, de leurs paquets, que `mapvar` et `himap` (D : à confirmer par un `go build`).
- Les trois briques ensemble : pas faisable telle quelle. Deux remontées préalables, dans cet ordre : files-reader (~380 lignes), puis map-images (~19 000 lignes de production et ~13 000 de test, plus la dépendance `bcn`). Aucune de ces fonctionnalités n'est dans les versions publiées.
- Dans tous les cas, passer à la v1.6.1 change le contenu et le schéma du document (130 -> 127) : tout ce qu'il a déjà cuit se régénère.
