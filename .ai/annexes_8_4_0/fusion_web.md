# Fusion web, hors vue et scène (branche feat/amont-web, commit 5c296bf2)

## État

Vérifié :
- 21 fichiers à marqueurs résolus ; aucun marqueur hors des 5 fichiers de l'autre agent.
- Gardes vertes sans exception ajoutée : adresses du serveur, `serverBaseSites`, ressources partagées (statique), `locales`.
- `tsc` : 20 erreurs (`tsconfig.json`), toutes dans `Replay3DView.tsx`, `useVariantLayer.ts`, `sessionAssetCache3d.ts`, avec les blocs de l'autre agent résolus « lui » en mémoire seulement. `tsconfig.embed.json` : les mêmes plus une (voir « Rouges »).
- Tests ciblés (77 fichiers), avec la même résolution en mémoire : 813 verts, 6 rouges, 2 sautés. Sans elle, 10 suites ne se chargent pas (marqueurs de `exportHud.ts` et `sessionAssetCache3d.ts`).

## Rouges restants

- `sessionAssetCache3d.test.ts`, 5 tests : fichier de l'autre agent.
- `sharedResources3d.test.ts`, « keep no listener of the released renderer » : les écouteurs partent et aucune ressource ne reste, mais le moteur de rendu n'est pas ramassé, même avec une scène vide. Déduit : ses nouvelles installations dans `scene3d/sessionRenderer3d.ts` (fusion automatique) le retiennent. Retirer l'abonnement `onDiagnostics(follow)` seul ne suffit pas. À traiter avec la libération de session ; à rejouer une fois la scène résolue.
- `tsc -p tsconfig.embed.json` : `cameraLook3d.ts:907`, `window.__it3dDraw` n'est déclaré que dans `ui/DrawThread3DView.tsx`, que l'entrée d'intégration n'importe pas. Fichier hors de ma liste, non corrigé ; il bloquera la porte « tsc : 0 erreur ».

## Choix quand une intention a changé

- Contour sous camouflage : son comportement (le contour reste pour tous). Le test « camouflage hides a player the host did not highlight » devient « drawn under camouflage, highlighted or not ».
- Mise en évidence du contour : le canal bleu du masque porte maintenant son motif de remplissage. La marque est passée dans le canal d'équipe (valeur 2). Tests de chaînes du nuanceur adaptés, avec en plus le seuil de décodage.
- Effets d'élimination (nouvelle couche à lui) : branchés sur Seul / Masquer. Deux joueurs en jeu, donc même règle que la croix de mort : masqué seulement si le tueur ET la victime le sont. Victime masquée : l'effet se joue au lieu de la mort, sans os du corps. Autre choix possible : suivre le tueur seul. Test dessiné ajouté.
- HUD du joueur suivi masqué : le score de combo et sa plaque sont masqués aussi (avant la fusion, ils n'existaient pas dans ce filtre).
- Projectile collé : resté collé sur l'os. `projectileAttach.pose` arrive en trois entiers 16 bits d'échelle non établie ; appliquer sa pose demande que la frontière du document la donne en réels, puis `pose.applyMatrix4(os)`.
- `pickupHullMaterials()` rend un tableau neuf tiré de la ressource partagée (son tableau de module n'aurait pas été libéré).
- Le glyphe de ping vit dans `model/pingFeedLine.ts`, adresse calculée à l'usage.
- `ui/BuildActivity.tsx` : sa version ; notre appel passé par `serverUrl` n'existe plus chez lui.
- Test `firstPersonArms3d` : le faux client d'API expose `serverUrl` et `getServerBase` à la place de `API_BASE_URL`.

## Besoins envers les fichiers de l'autre agent

- `exportHud.ts` : importer `pingGlyphUrl` et `ensurePingGlyph` de `../model/pingFeedLine`.
- `replayScene3d.ts`, bloc de libération vers la ligne 4150 : combiner `mapPieces?.()`, `unbatchDraws`, `lighting.releaseLayer`, `glowAnimation.resetCopies`. Vers 575 : garder `after<null>(EFFECT_POOLS_WAIT_MS, null)` et ajouter son attente `hudCanvases`.
- `replayScene3d.ts` : `setScopeLensSubjects(null)` accepté à la destruction ; `pickupHullMaterials()` rend une copie.
- `Replay3DView.tsx` : passer `followedShown`, `killFeed`, `scoreBar`, `hudKills`, `warmShield` à `ReplayHud3d` ; fabriques `newWeaponModels` / `newArmorLibrary` avec `armorLibraryIO(textureLoader)`.
- `playerVisibility3d.test.ts` lit des chaînes dans `replayScene3d.ts`, `Replay3DView.tsx`, `replayExportScene3d.ts` : à rejouer après sa résolution.

## Horloge de manche (lot suivant)

`ScoreBanner` lit `roundClockMsAt(doc.roundClock, frame)`. Le nom `roundClock` entre en collision avec le champ du document publié : la frontière du document doit fournir sa forme sous ce nom ou sous un autre.

## Points à voir à l'écran

- Joueur mis en évidence : contour plus épais et plus clair, motifs de remplissage intacts, camouflage compris.
- Joueur masqué : ni corps, ni plaque, ni combo ; effet d'élimination selon la règle ci-dessus.
- Barre de bouclier et halo après un changement de match (ressources libérées puis refaites).
- Texte français des deux libellés « Effets d'élimination ».

## Découvertes non traitées

- Les lignes de ping d'un joueur masqué restent dans le fil du HUD (antérieur à la fusion).
- Les textures du `WeakMap` `levelTextureCache` (`shieldSurfaceGpu.ts`) ne sont pas libérées par `releaseSceneSession`.
- Les crochets `window` de `mapCensus3d.ts` ne sont pas retirés.
