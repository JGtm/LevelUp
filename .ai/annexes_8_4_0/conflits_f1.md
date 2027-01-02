# Conflits laissés ouverts par F1 (commit 099a8d50 du fork, branches feat/amont-go et feat/amont-web)

Marqueurs diff3 : HEAD = nous, 0a04345d = base (v0.2.11), 4a2f260e = lui. Ligne = début du bloc.

## Go

| Fichier (bloc, ligne) | Ce que chaque côté veut |
|---|---|
| `cmd/infinite-theater-3d/import.go` (1, l.119) | nous : build passe par storedDecodeInput ; lui : build.Input complet avec objectives.ZoneInput et FlagSpawns (a reporter dans storedDecodeInput) |
| `cmd/infinite-theater-3d/serve_coatings_setup.go` (1, l.57) | nous : ctx, closed, wg et stop() (arret propre pour l hote) ; lui : table rebuild des bibliothèques à reconstruire (les deux se combinent) |
| `cmd/infinite-theater-3d/serve_coatings_setup.go` (2, l.211) | nous : goroutine suivie par wg, avec ctx ; lui : markRebuild avant go requeueAfterBuild |
| `cmd/infinite-theater-3d/serve_coatings_setup.go` (3, l.246) | nous : requeueAfterBuild(ctx, module) ; lui : defer markRebuild(module,false) |
| `cmd/infinite-theater-3d/serve_ledger.go` (1, l.211) | nous : replayWithEnrichments avec h.game (dossier du jeu choisi par l hote) ; lui : replayEnriched qui rend aussi le document, avec mesures par etape |
| `cmd/infinite-theater-3d/serve_ledger.go` (2, l.625) | nous : actions() lit doc.Gestures par filmIndex ; lui : nouvel événement spawns() |
| `cmd/infinite-theater-3d/serve_ledger.go` (3, l.650) | nous : suite de actions() (bots, gestes melee/lancer) ; lui : actions() sur doc.Actions (saut, rechargement avec arme) et stances() |
| `cmd/infinite-theater-3d/serve_ledger_test.go` (1, l.38) | nous : roster avec FilmIndex ; lui : autres joueurs d essai |
| `cmd/infinite-theater-3d/serve_ledger_test.go` (2, l.209) | nous : un rechargement n est pas listé ; lui : le rechargement est listé |
| `cmd/infinite-theater-3d/serve_objectives.go` (1, l.89) | nous : variante de la brique publiee (filesmapvar) ; lui : retour buildObjectives au lieu de ZoneInput (sa copie de mapvar) |
| `cmd/infinite-theater-3d/serve_objectives.go` (2, l.161) | nous : paramètre game ; lui : replayEnriched rend aussi le document |
| `cmd/infinite-theater-3d/serve_objectives.go` (3, l.190) | nous : enrichReplayDocument(..., game) ; lui : enrichedDocument rend le document |
| `cmd/infinite-theater-3d/serve_objectives.go` (4, l.249) | nous : signature d enrichReplayDocument avec game ; lui : enrichedDocument (document, sans ré-encodage) |
| `cmd/infinite-theater-3d/serve_weapons_doc_test.go` (1, l.606) | nous : enrichReplayDocument avec game "" puis decodage ; lui : enrichedDocument (suit la signature retenue dans serve_objectives.go) |
| `internal/build/options.go` (1, l.62) | nous : drapeau par EntreeDuDrapeauAvecScripts (brique publiée) ; lui : variables flag, objectives et champ ObjectivesUnnamed (son décodeur) |
| `internal/mapmesh/mapmesh.go` (1, l.655) | nous : readLighting reçoit gameRoot (dossier choisi par l hote) ; lui : lumière lue en parallele, light.set(m) |
| `internal/mapmesh/mapmesh.go` (2, l.899) | nous : readLighting(ctx, gameRoot, t, m) ; lui : lighting.structure(bsp), lectures en tâches parallèles |
| `internal/mapmesh/mapmesh.go` (3, l.972) | nous : lectures en série, conesOf(ctx, gameRoot, ...) ; lui : recopie du résultat des tâches (gameRoot à faire suivre) |
| `internal/meshjobs/runner.go` (1, l.474) | nous : join efface speculative (construction d avance) ; lui : build actif marqué waited et priorité partagée |

## Web

| Fichier (bloc, ligne) | Ce que chaque côté veut |
|---|---|
| `MR/export/exportHud.ts` (1, l.6) | nous : pingGlyphUrl() (adresse du serveur de l hote) ; lui : import de model/pingFeedLine |
| `MR/export/exportHud.ts` (2, l.151) | nous : urls.add(pingGlyphUrl()) ; lui : ensurePingGlyph() asynchrone |
| `MR/export/exportHud.ts` (3, l.264) | nous : option own masque le HUD du joueur suivi ; lui : équipe de gauche de l observateur pour le score |
| `MR/export/exportHud.ts` (4, l.801) | nous : glyphe par pingGlyphUrl() ; lui : plaque, liseré et couleurs de la ligne de ping |
| `MR/scene3d/activeCamo3d.ts` (1, l.117) | nous : ressource partagée libérable (held) ; lui : remet camo à null au changement de base |
| `MR/scene3d/activeCamo3d.ts` (2, l.130) | nous : garde held.base ; lui : retient camo et sort sans fichier |
| `MR/scene3d/armorLibrary3d.ts` (1, l.302) | nous : IO par défaut avec serverUrl ; lui : fabrique armorLibraryIO(ktx2) (garder serverUrl dans sa fabrique) |
| `MR/scene3d/deaths3d.ts` (1, l.115) | nous : filtre Seul/Masquer par victime et tueur ; lui : boucle des croix sous show.kills |
| `MR/scene3d/deaths3d.ts` (2, l.134) | nous : corps dessiné si victime visible ; lui : seconde boucle, corps gardés jusqu à la réapparition |
| `MR/scene3d/flights3d.ts` (1, l.531) | nous : projectile collé sur l os (pose publiée ignorée), carriedOf ; lui : pose appliquée, this.carried |
| `MR/scene3d/itemOutline3d.ts` (1, l.232) | nous : materials() ressource partagée ; lui : hullMaterials.push |
| `MR/scene3d/itemOutline3d.ts` (2, l.243) | nous : markers libérable ; lui : liste hullMaterials exportee (à rendre libérable aussi) |
| `MR/scene3d/meshFetchBatcher.ts` (1, l.19) | nous : préfixes de bibliothèques sous la base du serveur ; lui : exclut les fichiers de modèle d arme du lot |
| `MR/scene3d/objectiveNavpoints3d.ts` (1, l.408) | nous : flèche avec hudSet() ; lui : arrowEl(style) |
| `MR/scene3d/objectiveNavpoints3d.ts` (2, l.444) | nous : images avec hudSet() ; lui : spriteEl |
| `MR/scene3d/objectiveNavpoints3d.ts` (3, l.792) | nous : parts exportées avec hudSet() ; lui : markOf (hudSet à remettre dans markOf) |
| `MR/scene3d/objectives3d.ts` (1, l.430) | nous : clearTimeout avant le retour ; lui : ce retour supprimé |
| `MR/scene3d/outline3d.ts` (1, l.269) | nous : uniform uHighlight (mise en évidence) ; lui : OBSERVER_OUTLINE, remplissage, intensités |
| `MR/scene3d/outline3d.ts` (2, l.319) | nous : doc add() avec highlighted ; lui : setOpacity et contour gardé sous camouflage |
| `MR/scene3d/outline3d.ts` (3, l.343) | nous : add(root, fx, highlighted) ; lui : add sans filtre de camouflage, couleur linéaire |
| `MR/scene3d/outline3d.ts` (4, l.560) | nous : poids et uHighlight ; lui : OBSERVER_OUTLINE et passe de tuiles |
| `MR/scene3d/outlineShaders3d.ts` (1, l.67) | nous : commentaire avec mise en évidence ; lui : commentaire du motif de remplissage |
| `MR/scene3d/outlineShaders3d.ts` (2, l.197) | nous : scaleOf(here) sur la ligne intérieure ; lui : intensité et toScreen |
| `MR/scene3d/outlineShaders3d.ts` (3, l.217) | nous : rayon x uHighlight.x ; lui : sortie anticipée par tuiles |
| `MR/scene3d/padNavpointMarkers3d.ts` (1, l.868) | nous : parts exportées avec hudSet() ; lui : markOf (hudSet à remettre dans markOf) |
| `MR/scene3d/pingMarkers3d.ts` (1, l.331) | nous : parts avec hudSet() ; lui : extraction en markOf, variable enemy |
| `MR/scene3d/replayScene3d.ts` (1, l.575) | nous : attente du shield shell par after() ; lui : attend aussi hudCanvases |
| `MR/scene3d/replayScene3d.ts` (2, l.4150) | nous : release (releaseLayer, resetCopies) ; lui : mapPieces() avant unbatchDraws |
| `MR/scene3d/scopeLens3d.ts` (1, l.415) | nous : cible du masque en ressource partagée ; lui : variables de module et nobody |
| `MR/scene3d/scopeLens3d.ts` (2, l.442) | nous : setScopeLensSubjects via cvwMask() ; lui : accepte null et refait la scène du masque |
| `MR/scene3d/scopeLens3d.ts` (3, l.496) | nous : cvwOverride() ; lui : forgetShown et cvwOverride |
| `MR/scene3d/sessionAssetCache3d.ts` (1, l.24) | nous : clé par identité (mapKey de l hote) ; lui : clé par adresse du fichier de carte (son travail remplace le nôtre, voir étude 1.3) |
| `MR/scene3d/weaponModels3d.ts` (1, l.371) | nous : releaseTexture sur chaque texture ; lui : disposeScene (libère aussi les masques) |
| `MR/ui/Replay3DView.tsx` (1, l.156) | nous : fabriques newWeaponModels/newArmorLibrary ; lui : downloadMapModel avec mapFile |
| `MR/ui/Replay3DView.tsx` (2, l.447) | nous : mapKey par identité, pin() dès la prise ; lui : mapPinned |
| `MR/ui/Replay3DView.tsx` (3, l.469) | nous : carte lue par mapIdentity ; lui : mapFileAddress puis clé mapFile |
| `MR/ui/Replay3DView.tsx` (4, l.505) | nous : reprise du préchargement (preload3d) ; lui : downloadMapModel(meshPath, mapFile) |
| `MR/ui/Replay3DView.tsx` (5, l.551) | nous : storeMapModel(mapIdentity) puis pin() ; lui : storeMapModel(mapFile) |
| `MR/ui/Replay3DView.tsx` (6, l.570) | nous : compile puis posedModel ; lui : commentaire et ordre changés (acquire déplacé) |
| `MR/ui/Replay3DView.tsx` (7, l.595) | nous : scene.setHudView ; lui : argument killEffectsRef |
| `MR/ui/Replay3DView.tsx` (8, l.636) | nous : release si pinned ; lui : release de mapPinned |
| `MR/ui/Replay3DView.tsx` (9, l.683) | nous : newArmorLibrary ; lui : armorLibraryIO(textureLoader) |
| `MR/ui/Replay3DView.tsx` (10, l.708) | nous : newWeaponCoatLibrary ; lui : armorLibraryIO(textureLoader) |
| `MR/ui/Replay3DView.tsx` (11, l.1121) | nous : HUD avec hudKills, followedShown, killFeed, scoreBar ; lui : HUD monté dès le préchauffage, hideHud |
| `MR/ui/ReplayHud3d.tsx` (1, l.23) | nous : damageArcUrl (fonction) ; lui : importe aussi arcLayerStale |
| `MR/ui/ReplayHud3d.tsx` (2, l.189) | nous : props followedShown, killFeed, scoreBar et warmHudSet ; lui : prop warmShield |
| `MR/ui/ReplayHud3d.tsx` (3, l.533) | nous : option killFeed ; lui : followedXuid passé au fil |
| `MR/ui/ReplayHud3d.tsx` (4, l.542) | nous : lieu masqué si joueur masqué ; lui : cornerReading |
| `MR/ui/ReplayHudFeed3d.tsx` (1, l.24) | nous : pingGlyphUrl avec serverUrl ; lui : constante supprimée (déplacée dans model/pingFeedLine) |
| `MR/ui/ReplayHudFeed3d.tsx` (2, l.57) | nous : masque avec pingGlyphUrl() ; lui : rend null sans url |
| `MR/ui/ShieldBar3d.tsx` (1, l.13) | nous : adresses en fonctions ; lui : warps servis (HUD_WARP_SHIELD_NAME) |
| `MR/ui/ShieldBar3d.tsx` (2, l.318) | nous : quadImage() / chaseImage() ; lui : warp servi au lieu de la constante |
| `MR/ui/freezeWatch3d.ts` (1, l.123) | nous : serverUrl sur /api/freezes/watch ; lui : sampler et classes de blocage |
| `MR/ui/hudWiresPaint.ts` (1, l.12) | nous : hudWiresUrl (adresse) ; lui : opacité du HUD et warp servi |
| `MR/ui/useVariantLayer.ts` (1, l.96) | nous : couche réservée dès la prise, pin() (clé identity) ; lui : variable pinned |
| `MR/ui/useVariantLayer.ts` (2, l.160) | nous : commentaire du cleanup ; lui : même commentaire raccourci |
| `MR/ui/useVariantLayer.ts` (3, l.217) | nous : remet pinned à false ; lui : release simple |
| `web/src/screens/MatchViewScreen.tsx` (1, l.915) | nous : weaponsPath par serverUrl ; lui : vue portée dans une fenêtre, View3D, intro, fil des éliminations |
| `web/src/ui/BuildActivity.tsx` (1, l.23) | nous : serverUrl dans le chargement des travaux de carte ; lui : effet remplacé (ferme le panneau au repos) |

`MR/` = `web/src/features/match-replay/`.

## Résolutions déjà faites, à relire

Go :
- `internal/ekurport/write.go` et `write_test.go` : version du contributeur entière ; notre test `TestRunWriterPoolPanicBecomesError` retiré (son `TestWriteArchivePanicBecomesError` et la garde de `internal/parallel` le remplacent).
- `internal/haloapi/client.go` : `ErrAuthRejected` et `httpError{status, auth}` gardés, `ErrUnreachable` et `StatusOf` ajoutés.
- `internal/meshjobs/runner.go` : champs `waited` et `speculative`, `took`, et son calcul `elapsed` réunis. Le bloc restant décide du sort de `speculative` quand une demande rejoint.
- `cmd/infinite-theater-3d/serve_startup.go` : import `himap` seul (`weaponicons` n'est plus utilisé).
- 17 fichiers Go où notre seul changement était le chemin d'import (spartanpieces, weaponicons, weapons, deux tests) : sa version avec chemins réécrits.
- Imports des deux briques réécrits partout (62 fichiers) puis gofmt ; restent les 3 lignes publiées (`serve_objectives.go` de cmd et de hostserver, `serve_objectives_test.go`).
- 20 fichiers de son décodeur rangés par git sous `cmd/infinite-theater-3d/` supprimés (l'étude en annonçait 21 : aucun autre fichier de cmd absent de ses deux parents).
- `go.mod` : le nôtre, `klauspost/compress` passé en dépendance directe (seul écart rendu par `go mod tidy -diff` sur une copie) ; `go.sum` inchangé.

Web :
- Réunis : imports (activeCamo, armorLibrary, scopeLens, Replay3DView, replayScene, outline3d.test), props de Replay3DView, constantes et `setPatternTime` d'outline3d, `finishPicture`/`screenFamilyHook` et `renderTopDownImage`/`framePlayers` de replayScene3d, `lighting.dispose`, `sessionRenderer3d`, tests exportHud, shadowSplit et useVariantLayer.
- `actionLayers3d.ts` : ordre Deaths, KillEffects, Carriers.
- `replayScene3d.ts` : `installMapCensus` et `installReplayScreenHook` ajoutés à côté de nos désinstallations ; le recensement de carte n'a pas de désinstallation dans `releaseSceneSession` (garde `sharedResources3d`).
- `SetupGate.tsx` : conflit dû aux fins de ligne seules, fusion propre.

Docs :
- `docs/TODO.md` : son texte, plus nos 9 lignes. `third_party/README.md` : fusion propre une fois les fins de ligne normalisées.
- `docs/REFERENCE.md` (vers la ligne 165) : les deux paragraphes « When serve finds a game installation » sont gardés et se contredisent en partie ; à fondre.

## A savoir

- `tools/sync-library-himap.mjs` (le sien) réécrit les imports vers `github.com/JGtm/...` : le relancer déferait nos chemins.
- Erreur de compilation déjà visible hors conflits : `internal/refdata/labels.go:261` (`LaunchSpeeds`, demande au décodeur, étude section 5). Elle bloque `internal/weapons` et `internal/mapmesh`.
- Fichiers supprimés parce que supprimés chez lui : `internal/weapons/ranked*.go`, `OptimizeBanner*`, `padNavpointHostAspect.test.ts`, `nyexc-arms.json`, `himap/sbsp.xml`, `library_test.go`.
- `internal/hostserver` non touché (à régénérer).
