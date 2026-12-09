# Inventaire des changements du contributeur dans ses copies de nos briques de carte

Périmètre : `third_party/map-images/` (base v1.0.1) et `third_party/files-reader/` (base v1.0.1) de la référence `hs/main` (eef64907) du clone `installation-08`, comparés au DERNIER tag publié : map-images v1.6.0, files-reader v1.5.1 (clones locaux sans commit après le tag : vérifié). Lecture seule : rien n'a été écrit dans les dépôts ; les extractions et programmes de mesure sont dans le dossier de travail.

## 0. Suppositions et limites (à lire d'abord)

- Supposé : « sa scène » = tout le code de `hs/main` hors `third_party/` (modules `cmd/infinite-theater-3d` et `internal/*`, 46 paquets). Il n'y a PAS de paquet `theater` dans `hs/main` : `theater/` n'existe que dans les branches `integration/levelup` et `essai/vue-dessus-fond`, qui exigent encore map-images v1.5.0 et files-reader v1.3.0 (vérifié, `git show integration/levelup:go.mod`). Notre adaptateur LevelUp (`internal/scene3d`) n'importe que `theater`. Donc, pour compiler la scène de `hs/main`, il faudra aussi un paquet d'accueil de ce genre : ce n'est pas l'objet de cet inventaire.
- « Appelé par la scène » ne compte que le code de production (tests exclus). Un test de sa scène qui appelle un symbole absent ne bloque pas le build.
- Le README compte 177 puces de premier niveau concernant ces deux modules (hors film-decoder), plus 70 sous-puces sous la puce de la ligne 688 (lignes 689-1323 : couches de surface, terrain, objets Forge, arsenal, éclairage...), soit environ 250 changements décrits. Les chiffres « 98 et 12 » du brief correspondent aux seules puces qui commencent par un chemin `map-images/` ou `files-reader/` (107 en tout). Je les ai regroupés en 29 sujets (sections 3 à 5, avec les numéros de ligne du README) ; les sous-puces de la ligne 688 tombent dans les mêmes sujets. L'annexe A donne chaque puce de premier niveau avec son sujet.
- Aucune comparaison de rendu n'a été exécutée (pas de jeu installé requis pour cet inventaire). Les affirmations de risque sur les sorties sont lues dans le code, donc « déduit » sauf mention.

## 1. Méthode (vérifiée)

1. Extraction de `hs/main` dans le dossier de travail (`git archive`), puis de nos tags `v1.6.0` et `v1.5.1` (`git archive`).
2. Programme `go/packages` + `go/types` : charge TOUT le module de la scène avec SES copies (0 erreur de typage), et relève chaque objet exporté de `map-images` et `files-reader` utilisé hors `third_party/` : paquet, type, méthode, champ. Résultat : 933 symboles `map-images` (himap 653, library 273, bitmapdecode 7) et 166 symboles `files-reader` (mapvar 151, himodule 15).
3. Programme `go/parser` : liste les symboles exportés (fonctions, types, méthodes, champs, constantes) de chaque copie et de nos tags ; comparaison par (paquet, nom) puis par signature pour les symboles communs.
4. Contrôle croisé : la scène recompilée contre nos tags (remplacements pointant sur nos extractions, avec un paquet `library` vide) donne 727 erreurs de typage, toutes de type « absent » (symbole, champ ou méthode inconnu) sauf aucune incompatibilité de signature détectée. Les 3 seules signatures qui diffèrent entre les copies et nos tags (`ParcourtInstances`, `Rendu.ArmeReferenceDepuisNavmesh`, `RuntimeGeoAsset.MeshBuffers`) ne sont pas appelées par la scène.

## 2. Totaux (vérifiés par les programmes ci-dessus)

| | map-images | files-reader |
|---|---|---|
| Symboles exportés dans sa copie | 3 234 | 364 |
| Symboles exportés dans notre dernier tag | 914 | 267 |
| Symboles de sa copie absents chez nous | 2 655 (himap 1 970, library 676, bitmapdecode 9) | 155 (tous dans mapvar) |
| Symboles utilisés par sa scène | 933 | 166 |
| Utilisés ET absents chez nous (à publier pour compiler) | 864 (himap 591, library 273) | 79 (tous dans mapvar) |
| Utilisés et déjà chez nous | 69 | 87 |
| Fichiers qui portent ces 864 / 79 symboles | 105 (himap 75, library 30) | 5 (mapvar) |
| Fichiers non test absents chez nous | himap 171 sur 221, library 40 sur 40 (paquet entier absent) | mapvar 6 sur 15 |

Lecture : sur `map-images`, l'écart n'est pas un détail. Notre module ne contient aucun export de GLB, de matériaux, de lumières, de ciel, d'animations, d'armes, ni le paquet `library`. Sur `files-reader`, tout est déjà publié sauf `mapvar` (lumières, ciel, volumes de réflexion, FX, surcharges d'objets).

Nombre de changements : environ 250 puces du README, regroupées en 29 sujets (M1 à M17, L1 à L5, F1 à F7). Chez nous : 2 sujets déjà présents (F6, M17), 4 en partie (M2, M12, M14, F1), 23 absents, dont 3 que nous ne voulons pas reprendre tels quels (M13 repli de LOD, M15 et F7 traductions) et 1 qui est un test seul (M16). Nécessaires à la compilation de sa scène : 20 sujets sur 29 portent au moins un symbole appelé par la scène et absent chez nous (M1 à M11, L1 à L5, F1 à F4) ; les 9 autres : déjà chez nous, tests, traductions, ou non appelés.

## 3. map-images (v1.6.0 contre sa copie)

Légende : Chez nous = `oui` / `en partie` / `non`. Compil = nombre de symboles appelés par la scène et absents chez nous (« oui » si > 0). Intérêt = intérêt pour LevelUp hors 3D (fonds 2D, relief, plan, calques). Risque = change-t-il une sortie existante de nos modules (fonds publiés, sidecars) ; « nul » = ne fait qu'ajouter des fichiers ou des champs.

### 3.1 Nécessaires à la compilation, triés par intérêt puis par taille

| # | Sujet (lignes README) | Fichiers principaux ; symboles exportés | Chez nous | Compil (appelant principal) | Intérêt | Risque |
|---|---|---|---|---|---|---|
| M1 | Options de cuisson ajoutées : `Progres` (rappel de progression limité à 1 % ou 200 ms), `TextureCaps`, `PasseBC`, `CheminModuleCarte` (module `pc` propre à une carte dont la géométrie vit ailleurs, Live Fire), `CadreMaillage`, `AccepteSansStructure` (23, 58-64, 1379) | `cuisson.go`, `progres_cuisson.go`, `textures_monde.go` ; champs de `OptionsCuisson`, `TextureCaps`, `CapsStandard`, `CapsHigh` | non (6 champs absents, vérifié par comparaison de symboles) | oui, 6 champs + `TextureCaps` (`internal/mapmesh`) | moyen : `Progres` servirait aux tâches longues, `CheminModuleCarte` à Live Fire | nul si zéro-valeur (commentaire : « Zéro = les cotes standard, la sortie d'avant ») ; déduit |
| M2 | Chemin de recherche monde : `GeometrySearchPathMonde` et jumeaux `ds` placés en dernier dans `GeometrySearchPath` (lignes 733-739, sous-puce de 688) | `moduleindex.go` | en partie : notre `GeometrySearchPath` n'ajoute pas les `ds` (vérifié) | oui, 1 (`ambience`, `audiomix`, `footstepsounds`) | nul | OUI sur l'existant : sa version modifie `GeometrySearchPath` (ajoute les modules `ds`), donc l'index change ; une entrée présente seulement en `ds` devient lisible. À mesurer sur les 5 cartes à plan par mode avant de reprendre (déduit) |
| M3 | Lecteur d'écrans d'interface (réticules) : `ReadCuiScreen`, `ExpandCuiScreen`, `ReadCuiResources`, `CuiScreen`, `CuiTree`, `CuiBinding`, `CuiAnimation`..., plus `StringListTexts` exporté (13, 14) | `cui_screen*.go`, `cui_graph.go`, `cui_names.go`, `uslg.go` | non (`uslg.go` existe chez nous sans `StringListTexts`) | oui, 88 (`internal/weaponicons`) | nul | nul (fichiers neufs ; l'export de `StringListTexts` n'altère rien) |
| M4 | Ciel, soleil, brouillard, exposition, atmosphère, étalonnage Forge (12, 18, 20, 25, 38-44, 1358) | `soleil.go`, `ciel*.go`, `ciel_objet.go`, `atmosphere_dwsg.go`, `cvw_dwsg.go`, `brouillard*.go`, `rayons_crepusculaires.go`, `exposition*.go`, `lut.go`, `forge_lighting.go`, `forge_teintes.go` ; `LitCiel`, `LitCielDwsg`, `LitBrouillard`, `LitExposition`, `LitLUT`, `LitGrade`, `EcritGLBCiel`, `AtmosphereForge`, `Soleil`, `ParametresSoleil` | non (aucun fichier) | oui, 70 (`meshbuild`, `mapmesh`, `displaylut`) | nul | nul (additif) |
| M5 | Matériaux et couches de surface : couches à mélange de hauteur, métal, rugosité, mouillé, eau, verre, hologramme, écrans, décalcomanies, passage de blocs BC, textures natives (22, 26-33, 58, 65-67, 82, 96, 98, 109, 110, 114, 115, 660, 1324, 1363-1379, 1381, 1382, 1384, 1395-1398) | `couches*.go` (17 fichiers), `materiaux.go`, `emissif*.go`, `eau*.go`, `verre_*.go`, `hologram.go`, `surface_dure.go`, `decal.go`, `blocs_bc.go`, `textures_*.go`, `styles_forge.go`, `shroud_material.go`, `glb_couches.go`, `glb_surface.go` ; `LitMateriauBrut`, `LitStylesForge`, `ExterniseImagesGLB`, `CleSurfaceBrute`, `MaterialRaw`, `CapsHigh` | non (41 fichiers absents) | oui, 39 (`internal/weapons`, 31) | nul | nul (additif) ; `Texture.Blocs` et `Texture.SRGB` ajoutent des champs à `bitmap.go`, sans changer ses valeurs (déduit) |
| M6 | Effets de particules des armes, lens flares, effets du scénario, films d'alpha (10, 16, 47, 73, 86-88, 94, 108, 111, 658, 661, 1370) | `effet_arme.go`, `effets_scenario.go`, `lens_flare.go`, `lens_scenario.go`, `flocks_scenario.go`, `modele_particule.go`, `film_alpha.go`, `glb_annotation.go` ; `EffetParticules`, `EffectPart`, `LensFlare`, `LitEffetsScenario`, `AnnoteMateriauxGLB`... | non | oui, 119 (`internal/weapons`, 111) | nul | nul (additif) |
| M7 | Spartan, armure, peau, bannière d'équipe, noms d'os, filtres par mode (663, 1418) | `spartan.go`, `armure_defaut.go`, `accessoires_armure.go`, `themes_armure.go`, `pieces_armure.go`, `peau.go`, `glb_peau.go`, `banniere_equipe.go`, `filtres_mode.go`, `noms_os.go` ; `Armurerie`, `ModeleAPeau`, `EcritGLBPeau`, `FiltresMode`, `CleArmure` | non (le sujet « objets d'un mode » existe en `mapvar` : `Object.SpawnsIn`, `Variant.ObjectsIn`, v1.4.0, mais `himap.FiltresMode` non) | oui, 62 (`spartanpieces`, `weapons`, `mapmesh`) | nul | nul (additif) |
| M8 | Arsenal : armes, véhicules montés, grenades, première personne, régions de visée, objets attachés (113, 657, 659, 664, 1330, 1385, 1386, 1389, 1394) | `armes*.go`, `arsenal_*.go`, `grenades.go`, `vehicule_monte.go`, `premiere_personne*.go`, `sight_regions.go`, `objets_attaches.go`, `proxy_atlas.go`, `origine_forge.go`, `taglayout.go`, `vitres_*.go` ; `Arsenal`, `OuvreArsenal`, `OuvreArsenalAvec`, `RigPremierePersonne`, `ModeleMonte`, `Montage` | non (exception : `ErrSansSections` de 664 est déjà là depuis v1.5.0, vérifié) | oui, 57 (`firstperson`, `weapons`, `mapmesh`) | nul | nul (additif) |
| M9 | Animations : clips, graphes, courbes, codec, décorateurs, props animés, piliers mobiles, tournants (107, 1359, 1361, 1390) | `animations*.go` (10), `animation_*.go`, `glb_animations.go`, `glb_poses.go`, `props_animes.go`, `decorateurs*.go`, `mobiles.go`, `tournants.go` ; `ClipAnimation`, `GrapheAnimation`, `NomAnimation`, `EcritGLBPeauAnime` | non | oui, 49 (`mapmesh`, `reloadsounds`, `weapons`) | nul | nul (additif) |
| M10 | Lumières, cônes, sondes, volumes de réflexion, effets caméra (3, 7-9, 15, 17, 19, 21, 24, 46, 48, 49, 55, 106, 1338, 1341, 1347, 1387, 1388, 1402, 1404) | `lumieres.go`, `forge_lumieres.go`, `forge_light_rays.go`, `gobo.go`, `cones.go`, `sondes*.go`, `reflection_*.go`, `camera_fx*.go`, `camerafx_dwsg.go`, `cube_*.go`, `glb_lumieres.go`, `glb_sondes.go` ; `LitLumieres`, `ConeLumiere`, `LitSondes`, `LitCameraFX`, `LitGobos` | non | oui, 28 (`mapmesh`, `meshbuild`) | nul | nul (additif) |
| M11 | Maillage du monde, export GLB, terrain, plantes instanciées, variantes de modèle, couche d'objets de variante (23, 1334, 1375, 1383, 1406-1409, 1413, 688) | `maillage_monde.go`, `maillage_variante*.go`, `glb.go`, `glb_objets.go`, `glb_placements.go`, `glb_plantes.go`, `placements_scenario.go`, `niveau.go`, `marqueurs.go`, `terrain_*.go` (8), `plantes_*.go`, `poids_feuillage.go`, `variantes_modele.go`, `forge_representation.go`, `decoupe.go` ; `CollecteMaillageMonde`, `CollecteMaillageVariante`, `MaillageMonde`, `EcritGLB`, `OptionsVariante`, `PoseGLTF`, `InstanceMarqueur`, `MarqueursDuMode` | non (nos instances et cuissons Forge existent, mais pas cette collecte) | oui, 72 (`mapmesh`, 53) | moyen : placements du scénario et terrain pourraient enrichir le relief (rien n'est prévu) | nul pour les fichiers neufs ; les champs ajoutés à `Mesh` et `Instance` (voir M12) |

### 3.2 Changements de fichiers qui existent chez nous (modifient du code partagé)

| # | Sujet (lignes README) | Fichiers ; symboles | Chez nous | Compil | Intérêt | Risque |
|---|---|---|---|---|---|---|
| M12 | Champs ajoutés : normales (`Mesh.Normales`, `MeshAvecNormales`), jeux UV, `Instance.LODOverrides`, `Mesh.PoidsFeuillage`, `ErrSansSections` (1406, 1409, 664 ; sous-puces des lignes ~1298 pour les normales et les UV) | `geometry*.go`, `instances.go`, `rtgo.go`, `sbsp.go` | en partie : normales, UV et `ErrSansSections` déjà publiés (v1.5.0, vérifié) ; `LODOverrides` et `PoidsFeuillage` absents | non (aucun appel direct de la scène) | nul | faible : `Instance.LODOverrides` porte `json:"lod_overrides,omitempty"`, donc le JSON des instances gagne une clé quand elle est lue ; déduit |
| M13 | Repli de LOD : « garde le plus fin quand aucun niveau ne passe sous le plafond » (1380) | `geometry.go` (`choisitLOD`) | non, et notre comportement est l'inverse : `ChooseLOD` retombe sur le dernier niveau de la liste, soit le plus grossier (vérifié, `geometry.go` ligne 354) | non | nul | OUI : changerait Rendu et Relief des maillages sans niveau sous 40 000 triangles (exemple cité : structure de Live Fire, 60 165 à 64 643 triangles) ; à NE PAS reprendre sans option, ou alors recuire les fonds concernés |
| M14 | Décodage d'image : BC6H, neuf formats, pas de 256 octets, conteneurs d'images (5, 663, 1391) | `bitmapdecode/`, `bitmap.go`, `bitmap_couches.go`, `bitmap_images.go` | en partie : BC6H et pas de 256 octets déjà chez nous (v1.5.0, vérifié par `grep`) ; absents : `DecodeLinear`, `DecodeLinearBC6H`, `LinearWhite`, `ToneMapShared`, `Format.TightLevel`, `LevelSize3D`, `PitchedSize3D`, `ResourceLayout3D` (r10g10b10a2 et HDR linéaire) ; réseau non compressé 512x512x4 (1391) absent | non (les 7 symboles `bitmapdecode` appelés existent déjà) | nul | nul pour l'ajout des fonctions ; le tableau non compressé ne s'applique qu'aux bitmaps qui échouaient (déduit) |
| M15 | Traductions : journaux, clés slog et chaînes d'erreur du français vers l'anglais (669, ~75 appels dans 24 fichiers) ; mêmes fichiers `callouts.go`, `cuisson_navmesh.go`, `noeuds.go`, `sddt.go`, `vehicules.go`... | 24 fichiers déjà chez nous | non pris volontairement chez nous (notre CHANGELOG files-reader : « messages keep their language ») | non | nul | oui sur les textes d'erreur et les clés de journal : à NE PAS reprendre (déduit : un test ou une alerte qui compare ces textes casserait) |
| M16 | Tests seuls ou recherche (34, 35, 104, 1328, 1352, 1374, 1399) | `*_gamefiles_test.go` | sans objet | non | nul | nul |
| M17 | Couche d'objets Forge : références typées des définitions `food`, pivot et échelle des objets, télescopage, palettes de représentation, kits Forge (`kits_forge.go`), filtres par mode (`filtres_mode.go`), origine du modèle (`origine_forge.go`) (lignes ~1020-1125, sous-puces de 688) | `refs_typees.go`, `telescopage_forge.go`, `origine_forge.go`, `kits_forge.go`, `filtres_mode.go`, `maillage_variante_representation.go` | oui pour les trois premiers sujets : références typées (v1.5.0 : `RefsTypeesDuGroupe`) et échelle, pivot, télescopage (v1.6.0 : notre CHANGELOG cite sa copie comme source) ; non pour `kits_forge`, `filtres_mode`, `origine_forge` (dont le sujet est couvert en partie par le recentrage de `cuisson_forge.go`) | `FiltresMode` et `kits_forge` comptés dans M7 et M8 | fort, déjà acquis pour l'échelle et le pivot | sans objet pour ce qui est déjà publié |

## 4. library (paquet entier absent de notre module map-images)

Le paquet `github.com/JGtm/halo-infinite-map-images/library` n'existe pas chez nous (vérifié : le dossier n'est pas dans v1.6.0 ; `go build` répond « does not contain package »). Il compte chez lui 40 fichiers non test, 676 symboles exportés, dont 273 appelés par la scène (presque tous par `internal/weapons`, 269). Origine déclarée : port du projet tiers `infinite-library` (« The Library »). Déduit : une publication demande de vérifier la licence et les crédits de ce projet source avant tout tag (le README du contributeur cite des commits précis de ce projet).

| # | Sujet (lignes README) | Fichiers ; symboles | Chez nous | Compil | Intérêt | Risque |
|---|---|---|---|---|---|---|
| L1 | Particules, apparence, fonctions de couleur : émetteurs, systèmes, drapeaux, fondus proche et lointain, courbe de distance caméra, six dispositions de lit Recharge, décalage de texture, exposition (77-80, 83-85, 89-93, 1403) | `particle_effects.go` (66 symboles appelés), `particle_look.go` (15), `effect_functions.go` (24), `particle_model.go` (3), `cheap_light.go` (17) ; `ParticleEffect`, `ParticleEmitter`, `ParticleSystem`, `ParticleLook`, `MappingFunction`, `DecodeMappingFunction`, `CheapLight`, `ReadCheapLight` | non | oui, 125 | nul | nul (paquet neuf) |
| L2 | Générateurs de matériaux de traînées, rayons, contrails, sillages, tracers, couche de coque (69-72, 74, 76, 81, 1392, 1393) | `generator_*.go` (6 fichiers), `tracer.go`, `beam.go` ; `ReadParticleGenerator`, `ReadTrailMaterial`, `ReadContrailMaterial`, `ReadLitParticleMaterial`, `BeamGenerator`, `ShellOverlayMaterial`, `GroupTracer` | non | oui, 49 | nul | nul |
| L3 | Effets des objets : armes, charge, pièces posées, variantes d'attache, représentations Forge, véhicules (1327, 1329, 1331-1337, 1330) | `weapon_effects.go` (24), `object_attachment_effects.go` (2), `weapon_charging_effects.go` (3), `forge_representation.go` (8), `forge_mp_type.go` (1), `vehicle_chain.go` (9), `vehicle_mounts.go` (5), `vehicle_damage.go` (2), `vehicle_effects.go` (2) ; `ReadObjectEffects`, `ReadWeaponEffects`, `PlacedObjectEffects`, `ReadForgeRepresentation`, `ReadMultiplayerObjectType`, `VehicleChain` | non | oui, 56 | moyen pour `ReadForgeRepresentation` et `ReadMultiplayerObjectType` : le choix du modèle d'un objet Forge intéresse la cuisson Forge (qui lit aujourd'hui sa définition à sa façon) ; nul pour le reste | nul (paquet neuf) ; en revanche l'adopter dans la cuisson Forge changerait les fonds Forge |
| L4 | Mouvement de particules, collision de physique (charmes d'arme), boucliers (1411, 1412) | `pmov.go` (3), `phmo_collision.go` (12), `shield_events.go` (10), `shield_sections.go` (5), `shield_overlay.go` et `shield_biped.go` (0 appelé) | non | oui, 30 | nul | nul |
| L5 | Socle du paquet : ouverture du jeu, index des tags, groupes, étiquettes (`Game`, `OpenModules`, `TagDependencies`, `HashName`, `GroupVehicle`, `GroupProjectile`) | `game.go`, `tag.go`, `groups.go`, `labels.go`, `helpers.go`, `bytes.go`, `tag_links.go` | non (un équivalent partiel existe en himap : `ModuleIndex`, `TagInfo`) | oui, 13 | nul | nul |

## 5. files-reader (v1.5.1 contre sa copie)

Tout `himodule`, `hinavmesh`, `ooz` est déjà chez nous : aucun symbole absent (vérifié). Les 15 symboles `himodule` appelés par la scène existent (v1.3.0 : `Ressources`, `File.Donnees`, `HeaderSize`, `TagDataSize`, `ActualResourceSize`). Seul `mapvar` manque.

| # | Sujet (lignes README) | Fichiers ; symboles | Chez nous | Compil | Intérêt | Risque |
|---|---|---|---|---|---|---|
| F1 | Lecture de la lumière et de l'atmosphère Forge : teintes (ciel, soleil, rebond, diffusion), brouillard, volumétrie, vent, bits de surcharge, palette de couleur du soleil, direction du soleil (`Canvas*`), `AtmosphericFog`, `ColorPick` (50, 56, 57, 1339, 1355, 1357) | `mapvar.go` (46 marques) ; `Lighting.*` (30 champs), `AtmosphericFog`, `SunDirection.CanvasYaw/CanvasPitch`, `SunColorLightingPalette`, `ColorPick` | en partie : `Variant.Lighting`, `Lighting`, `SunDirection` existent (v1.3.0) mais sans ces champs (vérifié : `l.SunTint`, `l.Fog`... inconnus) | oui, 35 | nul | nul si les champs sont ajoutés en fin de structure (règle déjà suivie en v1.3.0) |
| F2 | Surcharges d'objets : armes, équipements, véhicules par objet, canal, classe, palier ; `PropertyOverrides`, `PropSetting` ; temps d'apparition ; type de grenade par socle (36, 37, 683) | `item_options.go` (32 appelés), `props.go` (4), `pad_overrides.go`, `mapvar.go` ; `AllItemOverrides`, `WeaponOverride`, `EquipmentOverride`, `VehicleOverride`, `*OverrideSets`, `PropSetting`, `Variant.GrenadeItems`, `Variant.SpawnTimeOverrides` | non | oui, 37 (`weaponicons` et `placed`) | moyen : lecture de ce qu'une variante Forge fait apparaître sur les socles et à quel rythme | nul |
| F3 | Objets lumière Forge : cônes, fondus, boîte orientée, ombres, rayons, luminosité (`Object.Light*`, `LightRays`, `LightOBB`, `Object.HasLightBag`) (51-54, 105, 1405) | `light.go` (1 appelé : `HasLightBag`) ; `Object.Light*`, `LightRays`, `LightOBB`, constantes `LightDefault*` | non | oui, 1 (`HasLightBag`) | nul | nul |
| F4 | Volumes de réflexion Forge et propriétés FX : `ReflectionVolume`, `FXProperties`, `FXColorOverride`, `Object.FX`, `Object.ReflectionVolume` (1399-1401) | `cubemap.go` (0 appelé), `fx.go` (5 appelés) | non | oui, 6 (`Object.FX`, `FXProperties`, `FXColorOverride`) | nul | nul |
| F5 | Étalement d'une couche de style (`StyleLayer.Spread`) (30) | `mapvar.go` | non | non (non appelé) | nul | nul |
| F6 | Compagnon `_hd1`, ajouts du lecteur de modules utilisés par la construction du monde (662, 682) | `himodule/*` | oui : v1.3.0, repris de sa copie (le CHANGELOG le dit : « come from the modified copy ») | non (déjà chez nous) | fort, déjà acquis | sans objet |
| F7 | Traductions des erreurs (`ooz`, `mapvar`, `hinavmesh`, `himodule`) (675) | 17 fichiers déjà chez nous | non pris volontairement (CHANGELOG v1.3.0 « Not taken ») | non | nul | oui sur les textes d'erreur : à NE PAS reprendre |

## 6. Symboles exportés manquants appelés par sa scène (le minimum à publier)

Liste complète, regroupée par fichier de sa copie, en annexe B. Résumé :

| Module | Paquet | Symboles | Fichiers à publier |
|---|---|---|---|
| map-images | himap | 591 | 75 fichiers (liste en annexe B) plus leurs dépendances non exportées |
| map-images | library | 273 | 30 fichiers sur les 40 du paquet (tout le paquet si l'on veut éviter un tri de dépendances internes ; `shield_overlay.go` et `shield_biped.go` n'ont aucun appel direct) |
| files-reader | mapvar | 79 | 5 fichiers : `mapvar.go`, `item_options.go`, `props.go`, `fx.go`, `light.go` |

Déduit : la liste ne donne que les symboles appelés directement. Publier les fichiers qui les portent entraîne leurs dépendances internes (non exportées, dans le même paquet) ; le nombre exact de fichiers ne se connaît qu'en compilant le tag candidat contre la scène.

## 7. Ce que je n'ai pas pu classer

- Les puces du README qui ne citent aucun fichier (669, 675, 682, 688 : récapitulatifs) : classées par leur sujet. La ligne 688 annonce « 117 fichiers neufs, 15 modifiés » pour map-images, alors que mes comptes donnent 171 fichiers himap neufs, 40 fichiers library et une quarantaine de fichiers modifiés : je me fie au code, pas au README.
- Si les symboles de sa copie sont encore exacts à l'octet près (même lecture des champs binaires) : je n'ai comparé que les noms et signatures, pas les décodages. Aucun jeu n'a été lancé.
- Les `gamefiles` tests (lecture du jeu installé) n'ont pas été exécutés.
- L'effet exact de M2 (`GeometrySearchPath` avec `ds`) et M13 (repli de LOD) sur nos fonds : lu dans le code, pas mesuré.
- Le sujet « 1391 réseau non compressé » : absent chez nous (aucune mention dans notre `bitmap_couches.go`), mais je n'ai pas vérifié si nos cartes touchées en avaient besoin.

## 8. Recommandation en une ligne

La scène ne compilera pas contre nos tags actuels : il faut publier au minimum `mapvar` (5 fichiers, 79 symboles), l'ensemble himap (75 fichiers, 591 symboles) et le paquet `library` (273 symboles), tous additifs ; les deux seuls changements qui modifieraient nos fonds sont à NE PAS prendre tels quels : le repli de LOD (M13) et l'ordre `ds` de `GeometrySearchPath` (M2), à isoler derrière une option.

## Annexe A. Puces de premier niveau du README (hors film-decoder), avec leur sujet

Ligne | Sujet | Chez nous | Debut de la puce
---|---|---|---
3 | M10 | non | - `map-images/himap/lumieres.go` (`Lumiere.OmbreStatique`, `OmbreDynamique`, read in `lumiereDe`), `glb_l
5 | M14 | en partie | - `map-images/bitmapdecode/float3d.go` (`DecodeLinear`), `float3d_test.go` (`TestDecodeLinearRGB10A2`) (L
7 | M10 | non | - `map-images/himap/camerafx_dwsg.go` (`champsCameraFxGrade`, read in `litCameraFxDwsg` as `grade`), `cam
8 | M10 | non | - `map-images/himap/camerafx_dwsg.go` (`litBloomDwsg`, read in `litCameraFxDwsg` as `bloom`), `camerafx_d
9 | M10 | non | - `map-images/himap/lumieres.go` (`Lumiere.Intensite`, `PeriodeIntensite`, `GradateurDirect`, `FacteurEne
10 | M6 | non | - `map-images/himap/effet_arme.go` (`SegmentCourbe.Start`/`Width`/`Exponent`, `courbesMultiSpline`), `eff
12 | M4 | non | - `map-images/himap/ciel_dwsg.go` (`CielDwsg.Rampes`, `litRampesDwsg`, read in `litCielDwsg`, exported in
13 | M3 | non | - `map-images/himap/cui_screen.go`, `cui_screen_read.go`, `cui_screen_tree.go`, `cui_graph.go`, `cui_name
14 | M3 | non | - `map-images/himap/uslg.go` (`StringListTexts`, LOCAL-CHANGE, onyx/nit-reticles): exports the existing `
15 | M10 | non | - `map-images/himap/glb_lumieres.go`, `glb_lumieres_test.go`, `lumieres.go` (comments) (LOCAL-CHANGE, ony
16 | M6 | non | - `map-images/himap/effet_arme.go` (`courbeEnSRGB`, `courbeSRGB1`), `bitmap.go`, `blocs_bc.go` (LOCAL-CHA
17 | M10 | non | - `map-images/himap/camera_fx_reflections.go` (new), `camera_fx_reflections_test.go` (new, synthetic), `c
18 | M4 | non | - `map-images/himap/ciel_objet.go` (new), `glb_ciel_objet.go` (new), `ciel_objet_test.go` (new, synthetic
19 | M10 | non | - `map-images/himap/reflection_volumes.go` (new), `reflection_volumes_test.go` (new, synthetic), `reflect
20 | M4 | non | - `map-images/himap/exposition_compensation.go` (new), `exposition_compensation_test.go` (new), `expositi
21 | M10 | non | - `map-images/himap/gobo.go` (new), `lumieres.go`, `maillage_monde.go`, `glb_lumieres.go`, `glb_lumieres_
22 | M5 | non | - `map-images/himap/glb_couches.go` (`texture`, `ecritPNG`, `ajouteImageDifferee`, `ecritImagesDifferees`
23 | M1 | non | - `map-images/himap/cuisson.go` (`OptionsCuisson.Progres`, an optional `func(fait, total int)` called as 
24 | M10 | non | - `map-images/himap/sondes.go`, `glb_sondes.go` (LOCAL-CHANGE, onyx): each `stlm` probe region's sky visi
25 | M4 | non | - `map-images/himap/ciel_dwsg.go` (new), `ciel_dwsg_test.go` (new), `ciel_dwsg_gamefiles_test.go` (new, g
26 | M5 | non | - `map-images/himap/couches_hauteur.go`, `couches_hauteur_test.go`, `couches_noms.go`, `glb_couches.go`, 
27 | M5 | non | - `map-images/himap/couches_style.go`, `emissif.go`, `emissif_test.go`, `emissif_plasma_grenade_gamefiles
28 | M5 | non | - `map-images/himap/materiaux.go`, `materiaux_melange_test.go` (LOCAL-CHANGE): an alpha-blended material 
29 | M5 | non | - `map-images/himap/eau_degrade.go` (new), `eau_degrade_test.go` (new), `materiaux.go` (LOCAL-CHANGE, ony
30 | M5 | non | - `map-images/himap/styles_forge.go` (`teinteTrio`, `hsvDe`, `rgbDeHsv`) and `files-reader/mapvar/mapvar.
31 | M5 | non | - `map-images/himap/couches_hauteur.go` (`litMatiereCouleur`, `metalBlancNoir`), `couches_noms.go`, `couc
32 | M5 | non | - `map-images/himap/couches_hauteur.go` (`nomsMetalRemap`, `paireMetal`, `litMatiereCouleur`, `MatiereCou
33 | M5 | non | - `map-images/himap/couches_hauteur.go` (`drapeau`), `couches_hauteur_test.go` (LOCAL-CHANGE, onyx): the 
34 | M16 | sans objet (test) | - `map-images/himap/styles_census_gamefiles_test.go` (new, gamefiles, env-gated): a variant's per-object 
35 | M16 | sans objet (test) | - `map-images/himap/sun_geometry_gamefiles_test.go` (LOCAL-CHANGE): the baked-sun probe named the sun lig
36 | F2 | non | - Placed objects by one rule (LOCAL-CHANGE, onyx): `files-reader/mapvar/props.go` (new, `PropertyOverride
37 | F2 | non | - Per-placement grenade type of the recharge pads (LOCAL-CHANGE, onyx): `files-reader/mapvar/pad_override
38 | M4 | non | - `map-images/himap/soleil.go` and `soleil_test.go` (LOCAL-CHANGE, onyx): the `dwsg` dynamic sun's +0x28 
39 | M4 | non | - `map-images/himap/exposition.go` and `exposition_test.go` (LOCAL-CHANGE): export the decoded exposure f
40 | M4 | non | - `map-images/himap/exposition.go` (`ReglagesExposition.Sensibilite`, `sensibiliteCfxs`, `resoutSensibili
41 | M4 | non | - `map-images/himap/brouillard_profondeur.go`, `brouillard_profondeur_test.go` (new), `brouillard.go` (`B
42 | M4 | non | - `map-images/himap/rayons_crepusculaires.go`, `rayons_crepusculaires_test.go` (new), `brouillard.go` (`B
43 | M4 | non | - `map-images/himap/atmosphere_dwsg.go`, `atmosphere_dwsg_test.go` (new), `ciel_dwsg.go` (`CielDwsg.Atmos
44 | M4 | non | - `map-images/himap/cvw_dwsg.go`, `cvw_dwsg_test.go` (new), `ciel_dwsg.go` (`CielDwsg.CVW`, read in `litC
46 | M10 | non | - `map-images/himap/cones.go`, `glb_cones.go`, `cones_test.go` (new), `bitmap.go`, `maillage_monde.go`, `
47 | M6 | non | - `map-images/himap/lens_scenario.go`, `lens_scenario_test.go` (new), `flocks_scenario.go`, `flocks_scena
48 | M10 | non | - `map-images/himap/lumieres.go`, `glb_lumieres.go`, `glb.go` (LOCAL-CHANGE, onyx): export the baked type
49 | M10 | non | - `map-images/himap/forge_light_rays.go` (new, LOCAL-CHANGE, onyx): resolve a Forge light's god-ray cone 
50 | F1 | en partie | - Forge Bounce Tint (LOCAL-CHANGE, onyx, 2026-12-02): `files-reader/mapvar/mapvar.go` reads root[1][39] f
51 | F3 | non | - Forge cone camera fades (LOCAL-CHANGE, onyx, ported from the uncommitted cone decode 6a65c387 and re-me
52 | F3 | non | - Forge light bag by the game's own properties (LOCAL-CHANGE, onyx, 2026-12-04; the Forge light serialize
53 | F3 | non | - Forge light box and shadow start (LOCAL-CHANGE, onyx, fix/forge-light-obb, 2026-12-04): `files-reader/m
54 | F3 | non | - Placed lights by the game's light record (LOCAL-CHANGE, onyx, fix/placed-lights, 2026-12-05; Library fo
55 | M10 | non | - Forge light beam axis and own up (LOCAL-CHANGE, onyx, fix/forge-light-cones, 2026-12-05): `map-images/h
56 | F1 | en partie | - Forge Light & Atmosphere override bits (LOCAL-CHANGE, onyx, fix/forge-override-bits, 2026-12-04): `file
57 | F1 | en partie | - Forge Sky Light tints and volumetric fog color (LOCAL-CHANGE, onyx, fix/look-audit, 2026-12-04): `files
58 | M1 | non | - `map-images/himap/textures_monde.go` (modified, LOCAL-CHANGE): the hard-surface side joins the
65 | M5 | non | - `map-images/himap/couches_hauteur.go`, `couches_hauteur_test.go` (LOCAL-CHANGE): a degrade's roughness 
66 | M5 | non | - `map-images/himap/couches.go`, `couches_noms.go`, `couches_speculaire.go`, `glb_couches.go`, `couches_s
67 | M5 | non | - `map-images/himap/couches_noms.go`, `couches_forerunner_test.go` (LOCAL-CHANGE, onyx): the Forerunner l
69 | L2 | non | - `map-images/library/generator_trail.go` and `generator_trail_test.go` (new, LOCAL-CHANGE): port the tra
70 | L1 | non | - `map-images/library/generator_particles.go` (LOCAL-CHANGE): port the shared generator field reader and 
71 | L2 | non | - `map-images/library/generator_contrail.go` and `generator_contrail_test.go` (new, LOCAL-CHANGE, onyx): 
72 | L2 | non | - `map-images/library/tracer.go` (new, LOCAL-CHANGE, onyx fix/s7-trac): port of infinite-library's tracer
73 | M6 | non | - `map-images/himap/effet_arme.go` (LOCAL-CHANGE): permit requesting all model markers for first-person g
74 | L2 | non | - `map-images/library/generator_beam.go` and `generator_beam_test.go` (new, LOCAL-CHANGE, onyx): port the
76 | L2 | non | - `map-images/library/generator_shell_overlay.go` (new, LOCAL-CHANGE, onyx, not in infinite-library): rea
77 | L1 | non | - `map-images/library/particle_effects.go` and `particle_effects_test.go` (LOCAL-CHANGE): read and test l
78 | L1 | non | - `map-images/library/particle_effects.go` and `particle_effects_test.go` (LOCAL-CHANGE, onyx): read an e
79 | L1 | non | - `map-images/library/particle_effects.go` (LOCAL-CHANGE, onyx): read an emitter's two tint override mode
80 | L1 | non | - `map-images/library/particle_effects.go` (LOCAL-CHANGE, onyx): read the effect root flags (+0x24, `Part
81 | L1 | non | - `map-images/library/cheap_light.go` and `cheap_light_test.go` (new, LOCAL-CHANGE): port the synthetic-t
82 | M5 | non | - `map-images/himap/couches.go`, `couches_noms.go`, `couches_diffus_test.go` (LOCAL-CHANGE): port the Lib
83 | L1 | non | - `map-images/library/effect_functions.go`, `effect_functions_test.go` (LOCAL-CHANGE, onyx): port the Lib
84 | L1 | non | - `map-images/library/particle_effects.go` and `map-images/himap/effet_arme.go` (LOCAL-CHANGE, onyx): rea
85 | L1 | non | - `map-images/library/particle_effects.go`, `particle_effects_test.go` and `map-images/himap/effet_arme.g
86 | M6 | non | - `map-images/himap/effet_arme.go` (LOCAL-CHANGE, onyx): read a particle system's near and far fades (nea
87 | M6 | non | - `map-images/himap/effet_arme.go` (LOCAL-CHANGE, onyx fix/pp-charge): `SystemeParticules.Index`, a syste
88 | M6 | non | - `map-images/himap/lens_flare.go` (LOCAL-CHANGE, onyx): `EffectEventsOf` also collects an event's decal 
89 | L1 | non | - `map-images/library/particle_look.go` and `particle_effects_test.go` (LOCAL-CHANGE, onyx): port the Lib
90 | L1 | non | - `map-images/library/particle_look.go` and `particle_effects_test.go` (LOCAL-CHANGE, onyx, fix/equip-ico
91 | L1 | non | - `map-images/library/particle_look.go` (LOCAL-CHANGE, onyx, fix/pp-shot): `fresnelCores` (c7e13323): a d
92 | L1 | non | - `map-images/library/particle_look.go` and `particle_effects_test.go` (LOCAL-CHANGE, onyx, fix/grad-boar
93 | L1 | non | - `map-images/library/particle_effects.go` (LOCAL-CHANGE, onyx): read a particle system's Priority (+0x00
94 | M6 | non | - `map-images/himap/effets_scenario.go` (LOCAL-CHANGE, onyx): read a scenario effect placement's flags (+
96 | M5 | non | - `map-images/himap/emissif.go`, `materiaux.go`, `glb.go` (LOCAL-CHANGE, onyx): `Materiau.TeinteDecal`, a
98 | M5 | non | - `map-images/himap/shroud_material.go` (new, LOCAL-CHANGE, onyx): `LitMateriauBrut`, a minimal exported 
104 | M16 | sans objet (test) | - `map-images/himap/bandit_strings_gamefiles_test.go` (LOCAL-CHANGE): checks the game's English and Frenc
105 | F3 | non | - `files-reader/mapvar/mapvar.go` (modified, LOCAL-CHANGE): read a light object's god-ray cone from its p
106 | M10 | non | - `map-images/himap/forge_lumieres.go` and `forge_lumieres_test.go` (new, LOCAL-CHANGE): convert a varian
107 | M9 | non | - `map-images/himap/tournants.go` and `tournants_gamefiles_test.go` (new, LOCAL-CHANGE, onyx), with hooks
108 | M6 | non | - `map-images/himap/film_alpha.go` (LOCAL-CHANGE, onyx/pool-turbine) and `films_recharge_gamefiles_test.g
109 | M5 | non | - `map-images/himap/verre_couches.go` and `verre_couches_test.go` (new, LOCAL-CHANGE, onyx/fix/floor-glas
110 | M5 | non | - `map-images/himap/verre_opacite.go` and `verre_opacite_test.go` (new, LOCAL-CHANGE, onyx/fix/aquarius-w
111 | M6 | non | - `map-images/himap/effets_scenario.go` and `effets_scenario_gamefiles_test.go` (new, LOCAL-CHANGE, onyx)
113 | M8 | non | - `map-images/himap/armes.go`, `vehicule_monte.go` (LOCAL-CHANGE): the arsenal memoizes each render model
114 | M5 | non | - `map-images/himap/emissif.go`, `emissif_test.go`, `glb.go`, `glb_couches.go`, `internal/mapmesh/mapmesh
115 | M5 | non | - `map-images/himap/emissif.go`, `emissif_test.go`, `glb.go`, `glb_couches.go` (LOCAL-CHANGE, onyx, fix/a
657 | M8 | non | - `map-images/himap/grenades.go`: export the grenade projectiles by rank (`ProjectilesDeGrenade`) so the 
658 | M6 | non | - `map-images/himap/effet_arme.go`: add the flow-mapped billboard particle shader 0461c4a7 (the plasma gr
659 | M8 | non | - `map-images/himap/armes.go`: expose the existing object-model extraction for vehicle tags to the replay
660 | M5 | non | - `map-images/himap/couches.go`: read the inferred base gradient of Breaker's frigate shader; its additio
661 | M6 | non | - `map-images/himap/lens_flare.go` (new, with `lens_flare_gamefiles_test.go`): read an effect's lens flar
662 | F6 | oui (v1.3.0) | - `files-reader/himodule/module.go`, `projection.go` (with `hd1_test.go`, new): read a `.module_hd1` comp
663 | M14 | en partie | - `map-images/bitmapdecode/` (new package, from The Library's `mapextractor/bitmapdecode`, 2026-11-21): o
664 | M8 | non | - `map-images/himap/objets_attaches.go` (new, with `objets_attaches_test.go` and `objets_attaches_gamefil
669 | M15 | non pris volontairement | - `himap`: log messages, slog attribute keys, and error/panic strings translated from French
675 | F7 | non pris volontairement | - `files-reader`: all user-visible error strings (`errors.New`/`fmt.Errorf` messages) in `ooz`,
682 | F6 | oui (v1.3.0) | - `files-reader`: module reader additions needed by the world mesh build (10 files).
683 | F2 | non | - `files-reader/mapvar/pad_overrides.go`, `pad_overrides_test.go` (new) and `mapvar.go`
688 | recapitulatif (voir M1 a M17) | - | - `map-images`: world mesh collection and GLB export for the 3D viewer: structure, decor
1324 | M5 | non | - `himap/emissif_fonctions.go`, `emissif.go`, `materiaux.go`, `glb.go` (LOCAL-CHANGE): retain
1327 | L3 | non | - `library/weapon_effects.go` (LOCAL-CHANGE): port attachment variant names from infinite-library 6eba6a2
1328 | M16 | sans objet (test) | - `library/particle_effects_test.go`, `library/vehicle_effects_test.go` (LOCAL-CHANGE): compare attachmen
1329 | L3 | non | - `library/weapon_effects.go` (LOCAL-CHANGE): `ReadObjectEffectsWithVariants` reads the attachment varian
1330 | M8 | non | - `himap/armes.go` (LOCAL-CHANGE): `OuvreArsenalAvec` opens the arsenal with extra modules first on its g
1331 | L3 | non | - `library/object_attachment_effects.go` (LOCAL-CHANGE, new): `PlacedObjectEffects` reads a placed object
1332 | L3 | non | - `library/object_attachment_effects.go`, `library/weapon_effects.go` (LOCAL-CHANGE): `PlacedObjectEffect
1333 | L3 | non | - `library/forge_representation.go` (LOCAL-CHANGE, new): `ReadForgeRepresentation` resolves a placed obje
1334 | M17 | oui pour echelle/pivot/refs typees, non pour le reste | - `himap/forge_representation.go` (LOCAL-CHANGE, new): `ForgeRepresentationIndex` (the game's record choi
1335 | L3 | non | - `library/weapon_effects.go` (LOCAL-CHANGE): `ReadObjectEffects` reads the effect fields (attachments an
1336 | L3 | non | - `library/weapon_charging_effects.go` (LOCAL-CHANGE, new): `ReadWeaponChargingEffects` reads each trigge
1337 | L3 | non | - `library/weapon_effects.go` (LOCAL-CHANGE): `objectAttachments` keeps an attachment that names a `lens`
1338 | M10 | non | - `himap/lumieres.go`, `niveau.go`, `glb_lumieres.go` (LOCAL-CHANGE): scenario-indexed active lights and 
1339 | F1 | en partie | - `files-reader/mapvar/mapvar.go` (LOCAL-CHANGE): `SunColorLightingPalette` identifies the Forge lighting
1341 | M10 | non | - `himap/lumieres.go`, `himap/glb_lumieres.go` (LOCAL-CHANGE, onyx): each placed light's "Fog
1347 | M10 | non | - `himap/lumieres.go` (LOCAL-CHANGE, onyx): the rest of the light record's shared parameters in
1352 | M16 | sans objet (test) | - `himap/lumieres_gamefiles_test.go` (LOCAL-CHANGE, onyx, 2026-12-03): counts only the local lights
1355 | F1 | en partie | - Forge lighting (LOCAL-CHANGE, infinite-library 4bb2f03): `files-reader/mapvar/mapvar.go`, `mapvar/light
1357 | F1 | en partie | - Forge zero defaults and wind (LOCAL-CHANGE, infinite-library 4a54423): `files-reader/mapvar/mapvar.go`,
1358 | M4 | non | - `map-images/himap/forge_lighting.go` (LOCAL-CHANGE, onyx): the tint picks' colors resolved in the Forge
1359 | M9 | non | - Recharge's moving pillars (LOCAL-CHANGE, infinite-library 48a4c9b): `himap/mobiles.go`, `mobiles_test.g
1361 | M9 | non | - Recharge pillar phase (LOCAL-CHANGE, infinite-library 4bbe8f2): `map-images/himap/mobiles.go`, `mobiles
1363 | M5 | non | - Coh texture binding (LOCAL-CHANGE, onyx; infinite-library coh-binding.md): `map-images/himap/couches_ha
1365 | M5 | non | - Energy Sword blade Hologram material (LOCAL-CHANGE, onyx; ported from infinite-library e3eca56d, `fix/s
1366 | M5 | non | - Wetness layer (LOCAL-CHANGE, onyx; infinite-library wetness-dxil.md, DXIL of ad1c73c1 / program 5b53188
1368 | M5 | non | - Forward water material (LOCAL-CHANGE, onyx; infinite-library docs/research/water-dxil.md): `map-images/
1369 | M5 | non | - Gradient-only see-through layers (LOCAL-CHANGE, onyx; infinite-library water-dxil.md section 4.1(a)): `
1370 | M6 | non | - See-through films and layered see-through materials (LOCAL-CHANGE, onyx; infinite-library docs/research
1371 | M5 | non | - Base layer's second control map (LOCAL-CHANGE, onyx; infinite-library detail-layer-dxil.md section 6.1,
1372 | M5 | non | - Macro control map (LOCAL-CHANGE, onyx; DXIL of e0ef557f pixel 693bf529 L1585-1620, same block in 437649
1373 | M5 | non | - Material processing kind (LOCAL-CHANGE, onyx; infinite-library composite-dxil.md, "Follow-up: the heigh
1374 | M16 | sans objet (test) | - `map-images/himap/sondes_gamefiles_test.go` (LOCAL-CHANGE, onyx): its half-float decoder is renamed `fl
1375 | M11 | non | - Depth-only alpha clip read by name (LOCAL-CHANGE, onyx; infinite-library poster-clip-dxil.md, DXIL of s
1376 | M5 | non | - Holographic sign border mask (LOCAL-CHANGE, onyx; infinite-library docs/research/buena-wall.md section 
1377 | M5 | non | - Screens family (LOCAL-CHANGE, onyx; DXIL of shader `170fd0e8`'s pixel program `01f8ba5a`): `map-images/
1378 | M5 | non | - Native-size layer textures on large surfaces (LOCAL-CHANGE, onyx; Jordan 2026-11-24, threshold picked 2
1379 | M5 | non | - BC passthrough (LOCAL-CHANGE, onyx): `map-images/himap/blocs_bc.go` (new), `bitmap.go` (`Texture.Blocs`
1380 | M13 | non (comportement inverse) | - LOD fallback keeps the finest (LOCAL-CHANGE, onyx): `map-images/himap/geometry.go` (`choisitLOD`). When
1381 | M5 | non | - Masked decals (LOCAL-CHANGE, onyx): `map-images/himap/decal.go` (`masqueDecalDuShader`, `masqueDecal`, 
1382 | M5 | non | - Texture read time (LOCAL-CHANGE, onyx): `map-images/himap/textures_monde.go`. A map build's `resoutText
1383 | M11 | non | - Layer UV streams (LOCAL-CHANGE, onyx; ported from infinite-library branch decode/layer-uv-streams, docs
1384 | M5 | non | - Per-layer UV sets (LOCAL-CHANGE, onyx; generated by infinite-library TestLayerUVSetCensus with LAYER_UV
1385 | M8 | non | - `himap/premiere_personne_rig.go` (LOCAL-CHANGE): `RigPremierePersonne.PreparerExport` runs the GLB writ
1386 | M8 | non | - `himap/premiere_personne_rig.go` (LOCAL-CHANGE): `Arsenal.ModeleArmePremierePersonne` exposes the first
1387 | M10 | non | - Native probe Y frame (LOCAL-CHANGE, onyx; ported from infinite-library c0332be5, docs/research/native-p
1388 | M10 | non | - Native probe moments and normal bias (LOCAL-CHANGE, onyx; ported from infinite-library c0332be5, docs/r
1389 | M8 | non | - Dropped proxy shells (LOCAL-CHANGE, onyx; ported from infinite-library a664f8e0, docs/research/livefire
1390 | M9 | non | - Clump vertex normals and tangents (LOCAL-CHANGE, onyx; ported from infinite-library 276b8a40, docs/rese
1391 | M14 | en partie | - Uncompressed texture arrays (LOCAL-CHANGE, onyx/nit-grenades2, 2026-12-01): `map-images/himap/bitmap_co
1392 | L2 | non | - `map-images/library/generator_lit.go` and `generator_lit_test.go` (new, LOCAL-CHANGE, onyx): port the l
1393 | L2 | non | - Lit trails (LOCAL-CHANGE, onyx/nit-grenades2): `map-images/library/generator_trail.go` reads 544876ba (
1394 | M8 | non | - Sight regions (LOCAL-CHANGE, onyx, 2026-12-02): `map-images/himap/sight_regions.go` (new: `Arsenal.Forc
1395 | M5 | non | - Foliage translucency (LOCAL-CHANGE, onyx, fix/grass-color, 2026-12-02): `map-images/himap/couches_trans
1396 | M5 | non | - Clump control channels (LOCAL-CHANGE, onyx, fix/grass-color, 2026-12-02): `map-images/himap/couches_tou
1397 | M5 | non | - Default-family mask red (LOCAL-CHANGE, onyx, perf/instanced-meshes, 2026-12-05): `map-images/himap/glb_
1398 | M5 | non | - Wetness height (LOCAL-CHANGE, onyx, perf/instanced-meshes, 2026-12-05): `map-images/himap/couches_mouil
1399 | F4 | non | - Forge Cubemap bag census (LOCAL-CHANGE, onyx; infinite-library forge-cubemap-blob.md): `files-reader/ma
1400 | F4 | non | - Forge Reflection Volumes (LOCAL-CHANGE, onyx; infinite-library forge-cubemap-blob.md): `files-reader/ma
1401 | F4 | non | - Forge FX properties (LOCAL-CHANGE, onyx; infinite-library forge-schema.md "MapVariant.FXProperties"): `
1402 | M10 | non | - Forge Reflection Volumes export (LOCAL-CHANGE, onyx): `map-images/himap/forge_reflections.go`, `forge_r
1403 | L1 | non | - Particle exposure override (LOCAL-CHANGE, onyx, fix/shield-arcs, 2026-12-04): `map-images/library/parti
1404 | M10 | non | - `map-images/himap/forge_lumieres.go`, `glb_lumieres.go`, `forge_lumieres_test.go` (LOCAL-CHANGE, onyx, 
1405 | F3 | non | - `files-reader/mapvar/mapvar.go`, `light_rays_test.go`, `map-images/himap/forge_light_rays.go`, `forge_l
1406 | M11 | non | - Instanced plants (LOCAL-CHANGE, onyx, perf/instanced-plants, 2026-12-04): `map-images/himap/instances.g
1407 | M11 | non | - Plant LOD levels (LOCAL-CHANGE, onyx, perf/plants-lod-pick, 2026-12-04): `map-images/himap/plantes_nive
1408 | M11 | non | - Every repeated mesh instanced (LOCAL-CHANGE, onyx, perf/instanced-meshes, 2026-12-05): `map-images/hima
1409 | M11 | non | - Forge foliage weight (LOCAL-CHANGE, onyx, fix/forge-foliage, 2026-12-05): `map-images/himap/poids_feuil
1411 | L4 | non | - `map-images/library/pmov.go` (new; LOCAL-CHANGE, onyx fix/particle-speed-input): the particle movement 
1412 | L4 | non | - `map-images/library/phmo_collision.go` (new; LOCAL-CHANGE, onyx feat/weapon-charms): the physics model 
1413 | M11 | non | - Default model variant (LOCAL-CHANGE, onyx, fix/default-variant, 2026-12-05): `map-images/himap/variante
1416 | hors perimetre (film-decoder) | - | - Score layer of an FFA and of caller-named slots (LOCAL-CHANGE, onyx, growing-film kills, 2026-12-06): `
1418 | M7 | non | - `map-images/himap/spartan.go` (modified, infinite-theater-3d, 2026-12-06): `Arsenal.ModeleAPeauObjet` r

Puces par sujet : F1 6, F2 3, F3 6, F4 3, F6 2, F7 1, L1 15, L2 7, L3 8, L4 2, M1 2, M10 21, M11 7, M13 1, M14 3, M15 1, M16 6, M17 1, M3 2, M4 12, M5 40, M6 13, M7 1, M8 9, M9 4, hors perimetre (film-decoder) 1, recapitulatif (voir M1 a M17) 1
## Annexe B. Symboles exportes appeles par sa scene et absents de nos tags (a publier)

Regroupes par module, paquet et fichier de SA copie. `Type{A, B}` = champs et methodes de `Type` appeles. Un type liste seul = utilise sans membre appele ou membres deja couverts.

### map-images (v1.6.0) : 864 symboles

- `himap/accessoires_armure.go` (10) : Accessoire{Entrees, ID}; Arsenal{AccessoiresDuModele, ModeleAccessoire}; EntreeAccessoire{Marqueurs, Modele}; MarqueurAccessoire{Nom, Rotation, Translation}
- `himap/animation_effect_events.go` (4) : ClipEffectEvent{Effect, Frame, Marker}; GrapheAnimation{EffectEvents}
- `himap/animation_functions.go` (3) : AnimationFunction{Name, Values}; Arsenal{ReloadFunctions}
- `himap/animations.go` (13) : AnimationGraphe{CreeeA60Hz, Groupe, Images, Membre, Rang, Type}; AnimationSurcouche; GrapheAnimation{Animations, Entrees, ID, Parents}; LitGrapheAnimation
- `himap/animations_codec.go` (5) : ClipAnimation{Animation, Graphe, Images}; GrapheAnimation{Decode}
- `himap/animations_modes.go` (7) : EntreeMode{Animation, Etiquettes, Graphe}; GraphesAnimation{ClipNomme, Nommee}; NiveauxModes
- `himap/animations_noms.go` (2) : NomAnimation; NomEtiquette
- `himap/animations_pose.go` (1) : GrapheAnimation{MemeSquelette}
- `himap/animations_spartan.go` (6) : Arsenal{GraphesDuModele, GraphesDuSpartan}; GraphesAnimation{Propre, Resout, Tous}
- `himap/armes.go` (7) : Arsenal{Arme, Close, SurfaceCote}; ErrSansModele; OuvreArsenal; OuvreArsenalAvec
- `himap/armes_animation.go` (4) : Arsenal{EtiquettesAnimationArme}; EtiquettesArme{Classe, Type}
- `himap/arsenal_equipements.go` (1) : Arsenal{Equipement}
- `himap/arsenal_roster.go` (1) : Arsenal{RosterArmes}
- `himap/banniere_equipe.go` (17) : Arsenal{BanniereEquipe}; AttacheEffet{Effet, Marqueur}; BanniereEquipe{Embleme, Emblemes, ImageTissu, Marqueur, Tissu}; CoucheBanniere{Additif, Alpha, Decalage, Hauteur, Largeur, Pivot}; ErrSansBanniere
- `himap/brouillard.go` (4) : Brouillard{AppliqueForge}; ErrSansBrouillard; LitBrouillard
- `himap/camera_fx.go` (2) : LitCameraFX; ReglagesCameraFX
- `himap/ciel.go` (3) : Ciel; EcritGLBCiel; LitCiel
- `himap/ciel_dwsg.go` (2) : CielDwsg; LitCielDwsg
- `himap/cones.go` (6) : ConeLumiere{Longueur, Position}; ConesDecodes; LitConesLumiere; LitDefinitionsCones
- `himap/cui_graph.go` (1) : ReadCuiResources
- `himap/cui_names.go` (1) : CuiName
- `himap/cui_screen_read.go` (68) : CuiAnimatedComponent{Colors, ID, Reals}; CuiAnimatedProperty{Ending, Iterations, Keys, Name}; CuiAnimation{Components, Input, Name}; CuiBinding{Conversion, Flags, SourceID, SourceName, SourceProperty, SourceType, TargetID, TargetProperty}; CuiColor{A, B, G, Name, R, Resource}; CuiComponentPtr{Component, Name}; CuiExpression{ID, Text}; CuiKeyframe{Color, Duration, Real, Resource, Transition}; CuiLong{Name, Resource, Value}; CuiOverlay{Animations}; CuiProperties{Colors, ComponentPtrs, Longs, Reals, StringIDs, TagRefs}; CuiReal{Name, Resource, Value}; CuiScreen{Bindings, Expressions, Resources, StateGroups, StringLists}; CuiStateGroup{ContextID, Name, States}; CuiStringID{Name, Value}; CuiTagRef{Group, ID}; CuiTagRefProperty{Name, Value}; CuiVisualState{Animation, Trigger}; ReadCuiScreen
- `himap/cui_screen_tree.go` (17) : CuiID; CuiInstance{Key, Screen}; CuiNode{ID, Name, Order, Parent, Props, Screen, Type}; CuiOverlayFor; CuiTree{Instances, Local, Node, Nodes}; ExpandCuiScreen
- `himap/cuisson.go` (6) : OptionsCuisson{AccepteSansStructure, CadreMaillage, CheminModuleCarte, PasseBC, Progres, TextureCaps}
- `himap/effet_arme.go` (71) : Arsenal{BitmapParticule, EffetDeParticules, EspaceBitmap, MarqueursDuModele, ModeleDeLArme, TagArme}; DecodeMappingFunction; EffetParticules{CameraCurve, CameraRange, Skipped, Systems}; EmetteurParticules{Appearance, AxisScale, Billboard, Direction, Flags, ParticleFlags, Properties, RelativeAngles, Shape, StartingOffset}; FonctionParticule{Color, Colors, Curves, Input, Max, Min, Modifier, ModifierInput, Periodic, RangeInput, Ranged, Type}; MarqueurArme{Model, Nom, NomNoeud, Rotation, Translation}; RenduParticule{Appearance, BlendMode, Constants, Model, Particle, Shader, Textures}; SegmentCourbe{Coefs, End, Exponent, Start, Width}; SystemeParticules{CameraMode, CameraRange, Coordinate, Emitter, Event, EventDuration, EventFlags, FarFade, Flags, Index, Location, NearFade, Render, SizeScale}; TextureParticule{Bitmap, Name}
- `himap/effets_scenario.go` (6) : EffetScenario{Drapeaux, Effets, Orientation, Position}; LitEffetsScenario
- `himap/emissif_fonctions.go` (21) : AnimeDecalageX; AnimeDecalageY; AnimeEchelleX; AnimeEchelleY; FonctionJeu{Max, Min, Periodiques}; ParametreAnime{Donnees, Entree, Fonction, Octet, Periode, Sorte}; Periodique{Frequence, Max, Min, Onde, Phase}
- `himap/exposition.go` (3) : ErrSansExposition; LitExposition; ReglagesExposition
- `himap/filtres_mode.go` (4) : FiltresMode{Ecarte, Exclus, Inclus}
- `himap/flocks_scenario.go` (1) : LitFlocksScenario
- `himap/forge_light_rays.go` (3) : CatalogueGobosForge; CatalogueRaysForge; ConesDesLumieresForge
- `himap/forge_lighting.go` (38) : AtmosphereForge{BounceIntensity, BounceTint, BounceTintRgb, FogDepthScale, FogFalloffDown, FogFalloffUp, FogInscatter, FogIntensity, FogNearFalloff, FogOffset, InscatterTint, InscatterTintRgb, SkyDirectionalRgb, SkyFogIntensity, SkyIntensity, SkyLightIntensity, SkyLightTint, SkyLightTintRgb, SkySunIntensity, SkyTint, SkyTintIntensity, SkyTintRgb, SunTint, SunTintIntensity, SunTintRgb, VolumetricColor, VolumetricColorRgb, VolumetricDensity, VolumetricEnabled, VolumetricFar, VolumetricNear, WindPitch, WindSpeed, WindYaw}; ForgeColorPick{Index, Palette}
- `himap/forge_lumieres.go` (3) : ForgeLampe{Gobo}; GobosForge; LumieresForge
- `himap/forge_reflections.go` (1) : VolumesReflexionForge
- `himap/forge_teintes.go` (2) : LitMateriauxForge; TeinteForge
- `himap/glb.go` (1) : EcritGLB
- `himap/glb_animations.go` (8) : CadenceAnimation; ClipGLB{Cadence, Chemin, Clip, Nom}; EcritGLBPeauAnime; NomTypeAnimation
- `himap/glb_annotation.go` (2) : AnnoteMateriauxGLB; NombreJSON
- `himap/glb_images_externes.go` (1) : ExterniseImagesGLB
- `himap/glb_peau.go` (1) : EcritGLBPeau
- `himap/glb_reflection.go` (1) : ProbeReflexion
- `himap/glb_surfaces_brutes.go` (2) : Arsenal{Nuancier}; CleSurfaceBrute
- `himap/gobo.go` (1) : LitGobos
- `himap/grenades.go` (2) : Arsenal{ProjectilesDeGrenade}; GroupeReglagesGrenades
- `himap/lens_flare.go` (31) : Arsenal{CheapLightTag, EffectEventsOf, LensFlareTag, TagGenerateur}; CheapLight; EffectEvent{Decals, Delay, Duration, Generators, Lenses, Lights}; EffectPart{Radius, Type}; LensFlare{CutoffAngle, FalloffAngle, FarFade, Flags, NearFade, OcclusionDirection, OcclusionInnerRadius, OcclusionOffset, OcclusionPixels, OcclusionReflection, Reflections}; LensReflection{Bitmap, Flags, Radius}; LensReflectionNoRender
- `himap/lens_scenario.go` (4) : LensFlareScenario{Lens, Orientation, Position}; LitLensFlaresScenario
- `himap/lumieres.go` (4) : LitLumieres; Lumiere{Forge, Rays}
- `himap/lut.go` (6) : Grade; LUT{Format, Lineaire, Taille}; LitGrade; LitLUT
- `himap/maillage_monde.go` (32) : CollecteMaillageMonde; GroupeMaillage{Borne, Sommets, Triangles}; MaillageMonde{AtmosphereForge, BSP, Brouillard, CameraFX, CielDwsg, Cones, ConesDecodes, Decor, Exposition, Flocks, Gobos, Grade, HorsBoite, HorsCadre, LensFlares, Lumieres, Materiaux, Poses, Reflexions, ReflexionsForge, Soleil, Sondes, Structure, SurfacesBrutes, SurfacesBrutesDe, Terrain}
- `himap/maillage_variante.go` (19) : BilanVariante{Poses}; CleObjetVariante{RepresentationID, SansRepresentation, TypeID}; CollecteMaillageVariante; OptionsVariante{CatalogueForge, CheminModule, Filtres, GrenadeItems, Invisibles, Objets, RacineDeploy, SaletesMvar, StylesForge, StylesMvar, Teintes, TextureCaps}
- `himap/maillage_variante_poses.go` (3) : PosesVariante{DebugObjects, Geometries, Triangles}
- `himap/marqueurs.go` (12) : ErrMarqueursIllisibles; GroupeMarqueurs{Instances, Nom}; InstanceMarqueur{Noeud, Permutation, Region, Rotation, Translation}; MarqueursDuMode; PoseGLTF; SansNoeud
- `himap/materiaux.go` (3) : CheminsMateriaux; Materiau{Melange, Shader}
- `himap/modele_particule.go` (4) : Arsenal{ModeleDeParticule}; ModeleParticule{Sommets, Triangles, UV}
- `himap/moduleindex.go` (1) : GeometrySearchPathMonde
- `himap/niveau.go` (4) : SourcesLumiere{EtatDuMonde, ModuleEtat}; SourcesLumiereDe
- `himap/noms_os.go` (1) : NomDuNoeud
- `himap/pieces_armure.go` (13) : Armurerie{Marqueurs, Noeuds, Noms, Piece, Pieces, Regions}; Arsenal{OuvreArmurerie}; CleArmure{Permutation, Region, String}; ErrPieceSansGeometrie
- `himap/premiere_personne.go` (8) : Arsenal{ArmesPremierePersonne, GraphesDepuis, SourcesArme}; ErrSansPremierePersonne; SourcesArme{Arme, Graphe, Mode}
- `himap/premiere_personne_bras.go` (1) : Arsenal{OuvreBrasPremierePersonne}
- `himap/premiere_personne_rig.go` (19) : ActionRig{Action, Clip, Variante}; Arsenal{ModeleArmePremierePersonne, RigPremierePersonne, RigPremierePersonneSansBras}; IdentiteModele{Forcees, ID, Permutations}; ModeleAPeau{ClonePourExport}; RigPremierePersonne{Absentes, Actions, ArmeEnAttente, Clips, Modele, PreparerExport}
- `himap/reflection_probes.go` (1) : ReflectionProbesOf
- `himap/reflection_volumes.go` (1) : ReflectionVolume
- `himap/shroud_material.go` (7) : LitMateriauBrut; MaterialRaw{Animated, Constants, Shader, Textures, TransformReg}
- `himap/sight_regions.go` (2) : Arsenal{ExtraitTag, ForceRegions}
- `himap/soleil.go` (12) : ErrSansSoleil; GroupeEtatDuMonde; LitParametresSoleil; ParametresSoleil{Azimut, Latitude, Soleil}; Soleil{AvecCouleur, AvecIntensite, Couleur, Intensite}
- `himap/sondes.go` (3) : LitSondes; SondesLumiere{Regions}
- `himap/sondes_forge.go` (2) : FichierSondesForge; LitSondesForge
- `himap/spartan.go` (10) : Arsenal{ModeleAPeau, ModeleAPeauObjet}; ModeSpartan; ModeleAPeau{Armure, Comptes, Influences, Maillage, Noeuds, Noms}
- `himap/styles_forge.go` (2) : LitStylesForge; StyleForge
- `himap/textures_monde.go` (3) : CapsHigh; CapsStandard; TextureCaps
- `himap/themes_armure.go` (6) : Arsenal{ThemesDuModele}; ThemeArmure{Base, Lu, Nom, Ocur, Permutation}
- `himap/uslg.go` (1) : StringListTexts
- `himap/variantes_modele.go` (1) : VarianteModele
- `himap/vehicule_monte.go` (12) : Arsenal{ObjetMonte, ResetAssetCache}; ModeleMonte{Hlmt, Mode, Variante}; Montage{Enfant, Enfants, Modele, Objet, Parent}
- `library/beam.go` (8) : BeamGenerator{AlphaBlend, MaxInstances, MaxLifetime, Name, Shader}; BeamSystem{Generators}; Game{BeamSystem}
- `library/cheap_light.go` (17) : CheapLight{CameraFade, Color, Flags, Intensity, Override, Radius}; Game{CheapLight}; GroupCheapLight; LightFunction{Colors, Function, Input, Modifier, ModifierInput, RangeVariable}; ReadCheapLight
- `library/effect_functions.go` (24) : CurvePiece{Coefs, End, Exponent, Start, Width}; DecodeMappingFunction; MappingFunction{Color, Colors, Curves, Input, Max, Min, Modifier, ModifierInput, Periodic, RangeInput, Ranged, Type}; PeriodicWave{Frequency, Max, Min, Phase, Wave}
- `library/forge_mp_type.go` (1) : ReadMultiplayerObjectType
- `library/forge_representation.go` (8) : ForgeModelVariant{Name, Valid}; ForgeRepresentation{CrateVariant, Group, Object}; Game{ForgeObjectModelVariant}; ReadForgeRepresentation
- `library/game.go` (6) : Game{Close, Extract, Lookup, Tags}; OpenModules
- `library/generator_beam.go` (3) : BeamMaterial{Textures}; Game{BeamMaterialOf}
- `library/generator_contrail.go` (4) : ContrailMaterial{Textures}; GeneratorContrail; ReadContrailMaterial
- `library/generator_lit.go` (4) : GeneratorLitParticles; LitParticleMaterial{Textures}; ReadLitParticleMaterial
- `library/generator_particles.go` (9) : Game{ShaderGeneratorKind}; GeneratorBeam; GeneratorParticles; GeneratorProperty; GeneratorShield; GeneratorTrail; ParticleGenerator{Textures}; ReadParticleGenerator
- `library/generator_shell_overlay.go` (6) : Game{ShellOverlayMaterialOf}; ShellOverlayMaterial{Floats, Ints, Properties, Textures}
- `library/generator_trail.go` (4) : ReadTrailMaterial; TrailMaterial{Ints, Textures}
- `library/groups.go` (2) : GroupProjectile; GroupVehicle
- `library/labels.go` (1) : HashName
- `library/object_attachment_effects.go` (2) : EffectAttachment{DrawnIn}; PlacedObjectEffects
- `library/particle_effects.go` (66) : EffectPart{CameraMode, Delay, Duration, Event, Flags, Group, ID, Location, Offset, RadiusModifier, ScalesA, ScalesB, SecondaryLocation}; ErrNoParticles; Game{ParticleEffect}; LodEventsParallel; ParticleEffect{CameraCurve, CameraRange, DeathDelay, ForceLooping, LodFlags, LoopStartEvent, Parts, Skipped, Systems}; ParticleEmitter{AccelerationEnd, AccelerationStart, Appearance, AxisScale, Billboard, Direction, EmitterFlags, Flags, Interpolant, InterpolantEnd, Movement, ParticleFlags, Properties, RelativeAngles, Shape, Tint2OverrideMode, TintOverrideMode}; ParticleSystem{Accessibility, BoundRadius, CameraMode, CameraOffset, CameraRange, Coordinate, Emitters, Event, EventDelay, EventDuration, EventFlags, FarFade, Flags, GameMode, Index, Location, NearFade, Particle, Priority, SizeScale}
- `library/particle_look.go` (15) : Game{ParticleLook, ShaderParameters}; ParticleLook{Appearance, Blend, CenterOffset, Constants, Model, Program, Shader, SpriteRect, Textures}; ParticleTexture{Bitmap, Name}; ShaderConstantHash
- `library/particle_model.go` (3) : Game{ParticleMesh}; ParticleMesh{Positions, UV}
- `library/phmo_collision.go` (12) : ConvexShape{ConvexRadius, Planes, Vertices}; Game{ModelPhysics, PhysicsModel}; PhysicsBody{Keyframed, Node, Shape, ShapeType}; PhysicsModel{Bodies, SelfPairs}
- `library/pmov.go` (3) : Game{MovementTemplate}; MovementTemplate{Physics}
- `library/shield_events.go` (10) : Game{ShieldEventGenerators, ShieldEvents}; ShieldEvent{Effect, Marker, Name}; ShieldEventBreak; ShieldEventDepleted; ShieldEventGenerators{Delay, Duration, Generators}
- `library/shield_sections.go` (5) : MalleableValue{Base}; ModelDamageSection{RechargeTime, StunDuration, StunTime}; ShieldDamageSection
- `library/tag.go` (4) : TagDependencies; TagDependency{Group, ID}
- `library/tracer.go` (11) : Game{TracerSystem}; GroupTracer; Tracer{EdgeFadeCutoff, EdgeFadeRange, Material, OriginFadeCutoff, OriginFadeRange, Properties}; TracerMaterial{AlphaBlend, Textures}; TracerSystem{Tracers}
- `library/vehicle_chain.go` (9) : Game{ObjectChain, VehicleChain}; VehicleChain{HasVariant, ID, Model, MountsOf, RenderModel, Variant}
- `library/vehicle_damage.go` (2) : Game{VehicleDamage}; VehicleDamage{Destruction}
- `library/vehicle_effects.go` (2) : ReadVehicleEffects; VehicleEffects{Attachments}
- `library/vehicle_mounts.go` (5) : ModelMount{ChildGroup, ChildMarker, ChildObject, ChildVariant, ParentMarker}
- `library/weapon_charging_effects.go` (3) : ReadWeaponChargingEffects; TriggerCharging{Effect, Time}
- `library/weapon_effects.go` (24) : AttachmentAlwaysCreate; AttachmentScaleFromObject; EffectAttachment{Effect, Flags, Marker, PrimaryScale, SecondScale, Variants}; ObjectFunction; PartAttachment{Group, Marker, PrimaryScale, SecondScale, Tag}; ReadObjectEffects; ReadObjectEffectsWithVariants; ReadWeaponEffects; WeaponEffects{Attachments, Functions, ID, Parts}

### files-reader (v1.5.1) : 79 symboles

- `mapvar/fx.go` (5) : FXColorOverride{Index, PaletteType, Set}; FXProperties{ColorOverrides}
- `mapvar/item_options.go` (32) : AllItemOverrideSets; AllItemOverrides{Equipment, Vehicles, Weapons}; EquipmentOverride{ChannelKey, ClassKey, EquipClass, Equipment, ForceRandom}; EquipmentOverrides{Global, PerChannel, PerClass}; VehicleOverride{ChannelKey, ClassKey, ForceRandom, Vehicle}; VehicleOverrideSets{PerChannel, PerClass}; WeaponOverride{ChannelKey, ClassKey, ForceRandom, Weapon}; WeaponOverrideSets{PerChannel, PerClass, PerTier}
- `mapvar/light.go` (1) : Object{HasLightBag}
- `mapvar/mapvar.go` (37) : AtmosphericFog{DepthScale, FalloffDown, FalloffUp, Inscatter, Intensity, NearFalloff, Offset, SkyIntensity}; ColorPick{Index, Palette}; Lighting{BounceIntensity, BounceTint, Fog, InscatterTint, SkyDirectionalTint, SkyIntensity, SkyLightIntensity, SkyLightTint, SkySunIntensity, SkyTint, SkyTintIntensity, SunTint, SunTintIntensity, VolumetricColor, VolumetricDensity, VolumetricEnabled, VolumetricFar, VolumetricNear, WindPitch, WindSpeed, WindYaw}; Object{FX}; SunColorLightingPalette; SunDirection{CanvasPitch, CanvasYaw}; Variant{GrenadeItems}
- `mapvar/props.go` (4) : PropSetting{Hash, Key}; PropertyOverrides
