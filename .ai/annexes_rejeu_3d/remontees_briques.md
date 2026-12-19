# Remontées vers les briques pour importer l'application 3D du contributeur

Date : 2026-11-29. Lecture seule : aucun build, aucun test, aucune écriture hors de ce fichier, aucune lecture du jeu.
Légende : (V) vérifié, fichier:ligne relu ou `diff`/`cmp`/`grep` rejoué ce jour ; (D) déduit, avec ce qui le vérifierait.
Dépôts : `app` = application du contributeur (HEAD `2b783f4a`) ; `lecteur` = `halo-infinite-files-reader` ; `cartes` = `halo-infinite-map-images`.
Comparaisons : copie `app/third_party/<brique>` contre sa base v1.0.1 (cache des modules), fins de ligne neutralisées, puis base contre version publiée.

## 0. Trois constats qui changent le cadrage

1. **Le « conflit de calibration » n'oppose pas la copie à la v1.2.0.** `lecteur/himodule/module.go`, `resources.go` et `mapvar/mapvar.go` sont identiques octet pour octet en v1.0.1 et en v1.2.0 (`cmp`, V). Les v1.1.0 et v1.2.0 n'ont ajouté que le maillage de navigation (`git log v1.0.1..v1.2.0` : 2 commits, 11 fichiers, aucun de ces trois ; V). La calibration « de la v1.2.0 » est celle d'origine ; la copie la remplace. Le portage de la copie s'applique donc sans conflit de texte sur la v1.2.0 (D : les fichiers touchés n'ont pas bougé en amont).
2. **Les 18 718 lignes « d'export 3D » sont en majorité des lecteurs de fichiers du jeu, pas de l'export.** Sur 96 fichiers neufs de `himap`, 17 portent `glb` dans leur nom (2 724 lignes, V) ; le reste lit des tags (matériaux, bitmaps, animations, lumières, sondes, soleil, terrain, kits Forge). 46 des 96 emploient des symboles privés de la brique (V, `grep` sur la liste de la section 2.3).
3. **Deux modifications de la copie changent la sortie de fonctions que LevelUp emploie déjà** (bornes de déquantification des `rtgo`, échelle et références des objets Forge) : section 2.2. Elles ne sont pas des points d'accroche.

Origine du code : le commit `b6122fe1` de `app` (2026-11-13, 146 fichiers, +19 043 lignes) se décrit comme le portage de modifications faites sur `libs/himap` et `libs/gamefiles` d'une copie de LevelUp (V, message du commit). Aucun commit de LevelUp ne contient `CollecteMaillageMonde`, `Module.Ressources` ni `BornesRendu` (V, `git log --all -S`, vide) : ce code n'a jamais été dans notre historique.

## A. Lecteur de fichiers : copie contre v1.2.0

### A.1 Écarts de production (17 fichiers diffèrent ; 12 ne portent que la traduction des messages, V)

| # | Ajout de la copie | Où (copie) | En v1.2.0 | Entre en addition ? |
|---|---|---|---|---|
| L1 | `Object.Scale *Vec3` (échelle par axe, chemin `#8/23[0]/0`), `readScale` | `mapvar/mapvar.go:91,298` | Absent (V) | Oui (champ neuf) |
| L2 | `Object.RepresentationID *int32`, `Object.StyleID *int32` | `mapvar.go:62,64` | Absent (V) | Oui, mais la copie les INSÈRE avant `TypeID` : les poser en fin de structure (un littéral sans noms de champs casserait ; D, aucun trouvé dans LevelUp) |
| L3 | `Object.ModeForge int`, constante `ModeForgeTelescopique = 3` | `mapvar.go:57,94` | Absent (V) | Oui |
| L4 | `Variant.Styles map[int32][]StyleLayer`, type `StyleLayer` | `mapvar.go:100,329,335` | Absent (V) | Oui |
| L5 | `Variant.StyleGrimes`, type `StyleGrime` | `mapvar.go:105,393,398` | Absent (V) | Oui |
| L6 | `Variant.Lighting`, types `Lighting`, `SunDirection`, constante `SunColorOverrideOn` | `mapvar.go:109-143` | Absent (V) | Oui |
| L7 | `PadSpot.Forward`, `PadSpot.Up` | `mapvar/socles.go:96-99,133` | Absent (V) | Oui |
| L8 | `Object.HasLabel(name)`, constante `LabelInfectionInclude` (non listés dans l'inventaire précédent) | `mapvar/objectives.go:177-182` | Absent (V, `grep` vide) | Oui |
| L9 | `File.HeaderSize`, `TagDataSize`, `ActualResourceSize` ; `File.Donnees(octets)` | `himodule/module.go:117-131` | Absent (V) | Oui |
| L10 | `Module.Ressources(f) ([]File, error)` ; `ResourceBlob` réécrit par-dessus, même sortie | `himodule/resources.go:52-69` | Absent ; `ResourceBlob` présent `resources.go:49` (V) | Oui (D pour l'égalité de sortie : même boucle, mêmes entrées, lecture du diff) |
| L11 | Compagnon `.module_hd1` lu à `data_offset - hd1Delta` | `himodule/module.go:209-274` | Présent autrement : calibration `module.go:162-250` | Changement de comportement, pas d'API (section A.2) |
| L12 | Traduction des messages d'erreur (15 fichiers) | transversal | Absent, volontairement | Ne pas remonter (déjà statué pour le décodeur) |

Tests de la copie : `himodule/hd1_test.go` est synthétique, sans octet du jeu (archive fabriquée, V lignes 12-30) : recevable dans la brique. Les quatre tests `mapvar` neufs (`echelle`, `forge_styles`, `lighting`, `representation`) lisent des `.mvar` de `testdata` que la brique possède et que la copie a retirés (V, liste d'omissions de `app/third_party/README.md:201-206`) : à rebrancher sur les fixtures de la brique.

### A.2 Le compagnon `.module_hd1`

Ce que fait la v1.2.0 (V, `lecteur/himodule/module.go`) : projette tout le compagnon en mémoire, essaie les bases candidates 0, `hd1Delta`, `taille - hd1Delta` et `hd1Delta` aligné à 4 Ko (l.220-236), garde celle où le plus d'entrées témoins (400 au plus) tombent dans le fichier avec un premier octet `0x8?` (l.207-217), exige la moitié des témoins (l.185). Sans base retenue, le compagnon est fermé et toute entrée hd1 rend l'erreur « compagnon absent ou non calibré » (l.242).

Ce que fait la copie (V, `app/third_party/files-reader/himodule/module.go`) : base fixe `-hd1Delta` (l.242-258), refus du compagnon si UNE entrée hd1 sort du fichier, lecture par `ReadAt` des seuls octets de l'entrée (l.263-274), plus de projection du compagnon (jusqu'à 5,4 Go).

Verdict : **même défaut, une seule correction.** La base de la copie est négative ; la v1.2.0 écarte toute base négative (`if v >= 0 && v < hd1Len`, l.229) : la bonne base ne peut jamais être candidate (V, lecture du code). Les deux lectures ne répondent pas à deux besoins ; la copie corrige, la v1.2.0 échoue en silence et rend une erreur par entrée. La justesse de la règle elle-même repose sur trois éléments : la mesure du contributeur sur 38 compagnons (6 962 entrées, la dernière finit à la fin du fichier ; `module.go:29-38` de la copie), la même règle dans `infinite-rs` (cité l.34-36), et le test synthétique. Les deux premiers sont (D) pour nous : affirmés dans un commentaire, non rejoués.

Forme proposée : reprendre la règle déterministe, supprimer la calibration (elle ne peut réussir que par hasard, et un succès par hasard sert de mauvais octets), garder le refus si une entrée sort des bornes. Pas de repli sur l'ancienne calibration, pas d'option : l'API ne change pas (`Open`, `Extract`, `ResourceBlob` inchangés, V).

Effet pour LevelUp. Usages de `himodule` dans `apps/go-api` : `cmd/weapon-sounds` (32 fichiers), `cmd/chatter-build` (3), `internal/gamefilescorpus` (3) (V, `grep`). Aucun n'appelle `UseHd1` (V). Une entrée hd1 passe d'« erreur » à « octets » : `ResourceBlob` d'un tag dont une ressource est en hd1 passe d'échec à succès. Pour la brique des cartes v1.4.0, aucun lecteur de bitmap n'existe (V, pas de `bitmap*.go`) ; le risque est ailleurs : si des tampons de sommets de `rtgo` vivent en hd1, des instances aujourd'hui « illisibles » et sautées se dessineraient (D).

Ce qui ne se tranche qu'avec le jeu :
- `TestEmpreinteLecteurDeModules` (`cartes/himap/empreinte_himodule_gamefiles_test.go`, tag `gamefiles`) : avant et après. La copie y a changé deux empreintes sur trois (`academy_weapon_drills`, `fo05_desert`) et affirme que le lecteur publié ne rend déjà plus les valeurs figées le 2026-09-05 (commentaire l.63-68 de sa copie, D) : à constater d'abord sur la v1.4.0 telle quelle.
- La mesure des 38 compagnons : à rejouer par un test `gamefiles` neuf dans le lecteur (première entrée à l'offset 0, toutes dans les bornes, dernière à la fin du fichier). La copie n'en porte pas ; son `TestCensusBitmaps` (`himap/census_bitmaps_gamefiles_test.go:536`) le couvre indirectement.
- Les fonds de carte : recuire deux cartes témoins avant/après la seule montée du lecteur et comparer les images (aucun test nommé ne fige l'image cuite d'une carte réelle sous tag `gamefiles` ; D, recherche par mots clés).

## B. Brique des cartes : copie contre v1.0.1, puis contre v1.4.0

### B.1 Les 21 fichiers modifiés (V : diff par fichier, lignes de traduction écartées)

| Fichier `himap/` | Nature | Détail | Amont v1.0.1 -> v1.4.0 |
|---|---|---|---|
| `callouts.go` | Traduction seule | | inchangé |
| `cuisson_navmesh.go` | Traduction seule | | inchangé |
| `equipement_energie.go` | Traduction seule | | inchangé |
| `objet_isole.go` | Traduction seule | | inchangé |
| `sbsp_region.go` | Traduction seule | | inchangé |
| `sbsp_region_externe.go` | Traduction seule | | inchangé |
| `tagblocks_diag.go` | Traduction seule | | inchangé |
| `uslg.go` | Traduction seule | | inchangé |
| `sddt.go` | Traduction seule | | **modifié (41 lignes)** |
| `points_apparition.go` | Neutre | littéral `"bloc"` -> constante `GroupeBloc` | inchangé |
| `vehicules.go` | Commentaire corrigé + traduction | les deux identifiants « de repli » sont les bras à la première personne ; valeurs inchangées | inchangé |
| `regions.go` | Accroche interne | `sousBlocsParOffset` (une lecture au lieu d'une par instance) | inchangé |
| `sbsp.go` | Accroche interne | `tagInfo.dataSize`, `dataRefs`, `blockAbsSection` | inchangé |
| `noeuds.go` | Accroche (champs) | `Noeud.InvAxes`, `InvPos` (matrice inverse de liaison) | inchangé |
| `instances.go` | Accroche (champs) | `Instance.Materiaux`, `BSPInstances.GlobalID`, lecture du bloc de matériaux par instance | inchangé |
| `moduleindex.go` | Accroche | `GeometrySearchPathMonde`, `ModuleIndex.entree` (privé, 9 fichiers neufs l'emploient), `moduleScenario`, `modulesCarteDeportee`, `jumeauAny` | inchangé |
| `cuisson.go` | Accroche | 4 champs d'`OptionsCuisson` (`CadreMaillage`, `AccepteSansStructure`, `CheminModuleCarte`, `TextureCaps`), `ParcourtInstances` (boucle sortie de `PeupleRendu`), `ouvreBSPDans`, `ouvreBSPMonde`, `horsPasseVisible` | **modifié (62 lignes)** |
| `geometry.go` | Accroche + **comportement** + **cassant** | `Mesh.Parts`, `UV`, `Normales`, type `PartMaillage`, `BornesRendu` ; bornes de déquantification changées ; méthode exportée `Bounds` SUPPRIMÉE | inchangé |
| `rtgo.go` | Correction + **comportement** | `ErrSansSections` (un `mode` sans sections était lu à l'offset -1) ; `BoundsAbs` posé aussi sur un `rtgo` ; un `rtgo` sans boîte devient illisible | inchangé |
| `cuisson_forge.go` | **Comportement** (deux corrections) | échelle de l'objet appliquée (l.717-729) ; `refsTypeesDuGroupe` au lieu de `refsInlineDuGroupe` (l.625, 657) | **modifié (90 lignes)** |
| `deploy_root.go` | Propre à l'application | recherche du jeu par `libraryfolders.vdf` et balayage des lecteurs C à Z | **modifié (25 lignes)** ; la v1.4.0 publie `CandidatsInstallation` (`candidats_installation.go:79`) pour le même besoin |

Bilan : 9 traductions seules, 2 neutres, 7 accroches, 3 changements de comportement, 1 propre à l'application.

### B.2 Les trois changements de comportement, à instruire avant tout code

1. **Bornes de déquantification d'un `rtgo`.** v1.4.0 : bornes PAR maillage (`geometry.go:214-235`, bloc `Per Mesh Data`). Copie : boîte unique du tag pour tous ses maillages (`geometry.go:254-268`, `rtgo.go:146`), les bornes par maillage devenant `BornesRendu`. `Mesh()` déquantifie avec ces bornes (v1.4.0 `geometry.go:344`, copie l.389) : tout `rtgo` dont un maillage a des bornes différentes de la boîte du tag change de sommets, donc **le fond cuit de toute carte native peut changer** (V pour le code, D pour l'ampleur). Qui a raison ne se lit pas dans le code : témoin cité par la copie, `TestGlobauxBienResolus` (`himap/carte_globaux_gamefiles_test.go:30`, `gamefiles`), à lancer sur les deux lectures.
2. **Échelle des objets Forge.** v1.4.0 pose `Scale: {1,1,1}` et dit l'échelle « mesurée ABSENTE du format » (`cuisson_forge.go:675-685`, V). La copie la lit dans le `.mvar` (L1) et l'applique : **le fond de toute carte Forge qui porte un objet mis à l'échelle change**.
3. **Références typées des définitions Forge.** La copie exige le fourCC du groupe à +0xc ; d'après son en-tête (`refs_typees.go:9-12`), quatre types de générateur sur 4 235 changent de modèle, 4 116 restent identiques (D : mesure du contributeur).

Les trois sont présentés comme des corrections. Les prendre = sortie changée pour LevelUp (fonds à recuire, calages à revérifier). Les refuser = l'export du contributeur doit porter sa propre lecture, donc dupliquer `Mesh()`.

### B.3 Fichiers neufs : 99 de production, 18 718 lignes (V)

De quels symboles privés de la brique dépendent-ils ? Méthode : 298 noms non exportés déclarés en tête de fichier dans `himap` v1.0.1 (hors tests), cherchés dans les 96 fichiers neufs de `himap`, commentaires retirés (D : expression régulière, collisions possibles avec des variables locales).
- 51 noms employés : 21 fonctions, 9 méthodes, 5 types, 16 constantes. 7 sont des aides triviales à recopier (`u16`, `u32`, `i32`, `f32`, `f32Brut`, `abs`, `borne`) : restent **44**.
- Le cœur est le lecteur de tags : type `tagInfo` (37 lignes d'usage) et ses méthodes `blockAbs` (89), `subBlockTarget` (43), `rootBlockIndex` (31), `rootBlockRefs` (18) ; `meilleurTagInfo` (22), `tagCandidates` (12) ; références `refsInlineDuGroupe` (9), `dependancesDuGroupe` (6) ; accès aux maillages `ouvreAsset` (8), `nouvelAsset`, `chooseLOD`, `lods`, `lodEntry`, `bufferDesc` ; résolution de modèle `modeleDuHlmt`, `modeleParType`, `modeleParHlmtRecursif`, `refModele`, `liensBlocs`.
- S'y ajoutent 13 aides privées que la copie a posées dans les fichiers modifiés (B.1) : `entree` (9 fichiers), `sousBlocsParOffset` (7), `horsPasseVisible` (7), `blockAbsSection` (4), `refsTypeesDuGroupe` (3), `premiereBoite`, `moduleScenario`, `modulesCarteDeportee`, `ouvreBSPMonde`, `jumeauAny`, `cheminDefinitionsForge`, `dataRefs`.
- 10 fichiers neufs posent 20 méthodes sur des types de la brique (`tagInfo` 8, `RuntimeGeoAsset` 8, `Instance` 3, `BSPInstances` 1) : `decorateurs`, `decoupe`, `emissif_fonctions`, `geometry_normales`, `geometry_uv`, `grenades`, `maillage_monde`, `origine_forge`, `peau`, `terrain_melange` (V). Hors du paquet, une méthode devient une fonction, ou reste dans la brique.

Combien deviendraient exportés : 44 + 13 = 57 au plus si l'on exporte tel quel ; environ 30 avec une façade resserrée du lecteur de tags (type opaque, 5 méthodes, 2 ouvertures, références, accès aux LOD, résolution de modèle) (D : à dessiner, pas compté sur un prototype).

Lecteurs génériques qui ont leur place dans la brique plutôt que dans l'export :

| Fichiers | Lignes | Pourquoi dans la brique |
|---|---|---|
| paquet `bitmapdecode` (`bitmapdecode.go`, `float.go`, `raw.go`) | 477 | Décodeur de formats DXGI, sans lien avec GLB ; seul importateur de `bcn` avec `terrain_melange.go` (V). Paquet de premier niveau, conforme à l'ADR 0041 |
| `himap/bitmap.go`, `bitmap_images.go` | 281 | Lecture d'un tag `bitm` et de ses niveaux de mip ; emploient `tagCandidates`, `blockAbs`, `ModuleIndex.entree`, `Module.Ressources` (L10) |
| `himap/geometry_uv.go`, `geometry_normales.go` | 219 | Remplissent `Mesh.UV` et `Mesh.Normales` depuis `lodEntry` et `chooseLOD` : indissociables de `Mesh()` |
| `himap/refs_typees.go` | 35 | Appelé par `cuisson_forge.go` modifié (B.2 point 3) |
| `himap/objets_attaches.go` | 210 | Suite de `ErrSansSections` (un modèle sans géométrie pose ce que sa variante attache) |
| `himap/materiaux.go`, `emissif.go`, `emissif_fonctions.go` | 984 | Lecture des tags `mat ` : générique, mais gros et lié aux formes de ses shaders ; **au choix de l'utilisateur** (dans la brique, ou chez lui derrière la façade) |

Dépendance `github.com/woozymasta/bcn` v0.7.0 : licence MIT, Go pur, `go 1.25` (V, `LICENSE` et `go.mod` du module au cache) : compatible AGPL, à citer dans `NOTICE.md`.

Reste réellement « export 3D » : les 17 `glb*.go` (2 724 lignes), `terrain_glb.go`, `maillage_monde.go` et la collecte. Tout le reste est de la lecture de tags que la décision (1) laisse chez lui, à condition que la façade existe.

### B.4 Conflits à prévoir avec la v1.4.0

- `cuisson.go` : l'amont a refondu la chaîne native autour du maillage de navigation (`rogneLeRenduNatif`, `finitRenduNatif`, `OptionsNavmesh`) ; la copie a découpé `peupleRenduNatif` en `ouvreBSPRetenu` / `ouvreBSPDans`. Même zone, fusion à la main (V pour les deux diffs, D pour l'effort).
- `cuisson_forge.go` : l'amont a retiré `NavmeshReference`, `RogneAuNavmesh`, `MaillageNiveauHaut` au profit de `Navmesh` et de `finitRenduForge` ; les trois retouches de la copie sont ailleurs dans le fichier (l.480-729) : conflit faible (D).
- `deploy_root.go` : deux réponses au même besoin ; garder `CandidatsInstallation`, abandonner la recherche de la copie. L'application adapte son appel.
- `sddt.go` : traduction seule côté copie, rien à porter.
- Les 57 fichiers propres à la v1.4.0 (relief, plan, silhouette, candidats) n'existent pas dans la copie : aucun conflit, mais son `go.mod` passe de lecteur v1.0.1 à v1.3.0.

## C. Plan

### C.1 Lecteur de fichiers v1.3.0 (d'abord)

Contenu : L1 à L10 (additions) et L11 (correction hd1). Taille : environ 230 lignes dans `mapvar`, 150 dans `himodule`, 9 dans `objectives.go`, plus `hd1_test.go` et quatre tests `mapvar` ; README et `example_test.go` à compléter (ADR 0043). À éviter : insérer des champs au milieu de `Object` (L2), reprendre la traduction (L12), garder les deux lecteurs du compagnon. Préalable : `TestEmpreinteLecteurDeModules` avant/après et le test `gamefiles` neuf des 38 compagnons.
Cassant : rien dans l'API (V : aucun symbole retiré, aucune signature changée dans le diff). Changement de sortie : les entrées hd1 se lisent ; à écrire dans la note de version.

### C.2 Cartes v1.5.0 (exige le lecteur v1.3.0)

Contenu minimal conforme à la décision (1) :
- champs et fonctions d'accroche de B.1 (7 fichiers, environ 450 lignes hors traduction) ;
- façade du lecteur de tags (environ 30 noms) ;
- lecteurs génériques de B.3 (environ 1 200 lignes sans les matériaux, 2 200 avec) et la dépendance `bcn` ;
- `ErrSansSections`.
À éviter absolument : supprimer `RuntimeGeoAsset.Bounds` (cassant, donc `/v2`) : le garder et AJOUTER `BornesRendu`. Ne pas reprendre `deploy_root.go` ni la traduction.
Sous décision : les trois changements de B.2. Sans eux la v1.5.0 est purement additive et ne change aucun fond.
Coût durable : chaque nom de la façade est tenu par la promesse semver (ADR 0043, « Cost of publishing »).

### C.3 PR finale dans l'application

Retirer les `replace` du lecteur et des cartes (celui du décodeur est un autre chantier, section 1 de l'inventaire) ; déplacer environ 80 fichiers de production (15 000 à 17 000 lignes) et leurs tests (96 fichiers, 12 926 lignes) vers ses paquets ; réécrire les appels aux 44 + 13 symboles privés vers la façade dans 46 fichiers ; transformer les méthodes posées sur des types de la brique en fonctions ; renommer 95 identifiants `himap.X` importés par `cmd/` et `internal/` ; passer à `CandidatsInstallation`. Taille : environ 30 000 lignes déplacées, quelques centaines réellement réécrites (D). Ses tests `gamefiles` restent chez lui. Journaux de la brique de nouveau en français.

### C.4 Risques pour LevelUp

- **Régénération des fonds** : aucune si B.2 est refusé et si le test d'empreintes montre que la correction hd1 ne touche pas la géométrie ; possible sur toutes les cartes natives (point 1) et sur les cartes Forge à objets mis à l'échelle (point 2) si B.2 est pris.
- **Champs JSON neufs** : `Instance.Materiaux` (`materials,omitempty`) et `BSPInstances.GlobalID` (`global_id`, sans `omitempty`) ; `cmd/mapstruct-build/extract.go:183` sérialise en JSON (V pour l'appel, D pour le type sérialisé) : vérifier que sa sortie ne change pas.
- **Mémoire** : la copie ne projette plus le compagnon ; chaque entrée hd1 alloue sa taille compressée (V) : gain pour un balayage.
- **`go.mod` de LevelUp** : deux montées de `require`, plus `bcn` en dépendance indirecte.

## Ce que seul l'utilisateur tranche

1. Prendre ou non les trois changements de sortie de B.2 dans la v1.5.0 (fonds à recuire), après les tests `gamefiles` nommés.
2. Où s'arrête « son export » : façade du lecteur de tags publiée (environ 30 noms sous semver), ou accueil des lecteurs de tags dans la brique.
3. Matériaux et émissifs (984 lignes) : dans la brique ou chez lui.
4. Accepter la dépendance `bcn` (MIT) dans la brique des cartes.
5. Supprimer la calibration hd1 sans repli, sur la foi du test des 38 compagnons.
