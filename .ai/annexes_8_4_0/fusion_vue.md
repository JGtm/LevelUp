# Fusion de la vue, de la scène et de l'entrée hôte (branche feat/amont-web-vue)

Commits : `95cc8de7` (nos fichiers), `65b170b4` (réunion avec `feat/amont-web`), puis la libération des textures du bouclier.

## Nos ajouts, et où ils sont rebranchés

| Notre ajout | Où il vit maintenant |
|---|---|
| Clé de carte `host.mapKey` / `mapIdentityOf` | Retirée. Son adresse de fichier de carte (`mapFileAddress3d.ts`) sert de clé de cache et d'adresse de téléchargement ; elle passe par `serverUrl`. |
| Réservation de la carte dès la prise | `Replay3DView.tsx`, `pin()` au succès de cache et juste après la mise en cache ; son `acquire` plus tardif est retiré, il aurait doublé la réservation. |
| Plafond de cache réglable | `mountScene.tsx`, inchangé. |
| Préchargement avant le document | `preload3d.ts` (champ `file`), `mapDownload3d.ts`, `mountScene.tsx` : l'adresse est demandée d'abord, rien n'est lancé si la carte est en cache, tout s'annule ensemble. |
| Couche de variante par identité de fichier partagé | `useVariantLayer.ts`, inchangé ; son second `acquire` retiré. |
| Seul, Masquer, Mettre en évidence, porteurs | `replayScene3d.ts` (`placeAvatars`) et couches ; ajouté sur ses arcs électriques en chaîne (`shots3d.ts`), qui suivent leur auteur. |
| Fil des éliminations, barre de score, HUD du joueur suivi | Passés à `ReplayHud3d`, y compris pendant son préchauffage. |
| Option `own` de l'export | `exportHud.ts`, avec son équipe de gauche et ses plaques de ping. |
| Mini-carte, vue de dessus « Satellite », couleurs d'équipe de l'hôte | `replayScene3d.ts` et `mountScene.tsx`, inchangés. |
| `releaseSceneSession` et libération de la scène fermée | Voir ci-dessous. |

Comparaison faite avec les deux parents : les lignes de nous qui manquent relèvent toutes de `mapKey`, d'un import déplacé ou d'une ligne réécrite avec ses paramètres.

## Ce que son code neuf retenait après la fermeture (corrigé)

- Moteur de rendu : `window.__it3dFlatDraw`, l'abonné `onDiagnostics`, et trois maillages « gardiens de programme » jamais retirés de `warmKeepers` (`shotTracers3d.ts`, `trailGenerators3d.ts` ; `ShotTracers` n'avait pas de `dispose`).
- Scène : ses minuteries dans des méthodes (remplacées par `after()`), la fonction de redécodage des textures, la minuterie de 30 s, les crochets `window` de `mapCensus3d` et de `__it3dMeterCompare`, retirés à la fermeture de la scène.
- Textures de `levelTextureCache` (`shieldSurfaceGpu.ts`) : fichier entièrement neuf chez lui, donc libérées avec la session. Test rouge sans, vert avec.

## Choix de sens

- La tâche de préchargement garde pour nom le chemin de carte du match, connu dès le premier rendu ; l'adresse du fichier est portée par la tâche. Sinon la vue attendrait l'adresse, l'hôte annulerait la tâche entre-temps et la carte serait téléchargée deux fois.
- `window.__it3dDraw` est déclaré dans `cameraLook3d.ts`, avec le seul membre lu, et plus dans `DrawThread3DView.tsx`.
- Fil séparé : absent du graphe d'imports du paquet hôte ; seules deux petites aides de son dossier y entrent (`onDrawThread.ts`, `answered.ts`), sans le fil.
- `docs/CHANGELOG.md` modifié parce que sa section « Unreleased » documentait `host.mapKey` pour les hôtes : elle dit maintenant que le champ a disparu et quelle route le serveur doit ouvrir.

## Besoins pour les lots suivants

- Hôte Go : ouvrir `GET /api/matches/{id}/mesh/file`, `GET /api/maps/{key}/mesh.glb`, `GET /api/matches/{id}/weapon-model-builds`. Sans la première, la scène garde une carte par match (repli testé).
- LevelUp : retirer `mapKey` de l'appel à `mountScene`.
- Horloge de manche : `roundClockMsAt`, `roundTransitions` et `readScoreBanner` attendent son objet `{points, overtime}` ; à adapter dans `publishedDocument.ts`.

## À voir à l'écran

- Deuxième match sur la même carte : ouverture sans nouveau téléchargement (une fois la route ouverte).
- Masquer puis Seul en combat au fusil électrique : les arcs en chaîne suivent leur auteur.
- Premier affichage du HUD : rien de visible avant la fin du chargement ; barre de score et fil absents quand l'hôte les coupe.
- Export avec et sans le HUD du joueur suivi, plaques de ping comprises.
- Fermer, rouvrir, puis quitter la 3D : effets de tir et traînées toujours là à la réouverture.

## Découvertes non traitées

- Export : le fil personnel de médailles n'est pas coupé par `own: false` (antérieur).
- Les lignes de ping d'un joueur masqué restent dans le fil (antérieur).
- `ShieldSparks3dLayer` n'est construite nulle part et n'a pas de filtre Seul / Masquer ; à ajouter si elle est rallumée.

## Contrôle final de la branche réunie

- Aucun marqueur dans `web/` ; `npx tsc -b` et `tsc -p tsconfig.embed.json` : 0 erreur.
- `npx vitest run --maxWorkers=2` complet : 742 fichiers verts, 13 sautés ; 7 430 tests verts, 47 sautés, 0 rouge. Aucun rouge, donc rien à comparer à 4a2f260e.
