# Écart de document : ce que la scène 3D lit et que le document de rejeu de LevelUp ne porte pas

Date : 2026-11-30. Item L4.2 du plan du rejeu 3D. Aucun code de changement de document n'a été écrit : cette liste revient au user.

## Ce qui a été comparé, et comment

- Côté scène : le type `ReplayDocumentReady` du fork (`web/src/lib/replay/replayReadyTypes.ts`), tel que la frontière du fork le produit
  (`replayNormalize.ts`, contrôle `replayDocumentSchema.ts`). Commit `896ebd28`.
- Côté LevelUp : le type `ReplayDocumentReady` de `apps/web/src/lib/replay/replayReadyTypes.ts`, produit par `normalizeReplayDocument`, et le
  document Go servi (`apps/go-api/internal/domain/replaydoc`, converti par `internal/service/replayview/convert_document.go`).
- Méthode (vérifié) : les deux types ont été compilés ensemble avec `tsc`, dans un dossier d'essai hors dépôt, puis les clés incompatibles
  ont été listées (clés absentes, clés de type trop faible). Le paquet web de la scène ne livre aucun type : le contrat est transcrit à la main
  dans `apps/web/src/features/match-replay/scene3d/sceneModule.d.ts` et figé par `sceneDocument.types.test.ts`, qui échoue dès que cette liste change.
- Les deux côtés tournent sur le même décodeur de film, v1.6.1 (vérifié : `go.mod` du fork et de LevelUp). L'écart ne vient donc pas d'un
  décodeur différent : il vient de ce que LevelUp ne recopie pas tout ce que le décodeur écrit.
- Registre de LevelUp (vérifié) : `apps/go-api/internal/testutil/replay_non_servis_v160.go` liste déjà, par raison et par date (2026-11-24 et
  2026-11-25), ce que le décodeur écrit et que l'API ne publie pas, « tant qu'aucun lecteur ne le lit ». La scène est ce lecteur.
- « Lu par » ci-dessous vient d'une recherche dans les sources de la scène du fork (vérifié pour les fichiers cités ; le caractère complet de
  la liste est déduit : une recherche textuelle ne prouve pas l'absence d'un accès indirect).

## Résultat en une phrase

Huit clés de premier niveau du document ne passent pas du document de LevelUp au document de la scène : `ammoReads`, `drawnWeapons`,
`killCauses`, `damages`, `shots`, `gestures`, `reloads`, `actions`. Six demandent de changer le document servi (`ammoReads`, `drawnWeapons`,
`damages`, `shots`, `gestures`, `reloads`) ; `killCauses` est déjà prévu par D-31 ; `actions` se règle côté web. Aucun ne demande de changer
le décodeur.

## 1. Champs absents du document servi, requis par le type de la scène

| Clé | Ce que la scène en fait | Lu par (fichiers de la scène) | Où est la cause | Ce qu'il faut |
|---|---|---|---|---|
| `ammoReads` | lectures de munitions par arme : compteur de munitions du HUD, rechargement affiché, ramassage et apparition de munitions | `model/hud3d_logic`, `pickupAmmo`, `reloadMagazine`, `spawnAmmo`, `weaponInHand`, `scene3d/firstPersonEvents3d`, `weaponIdleEffects3d` | le décodeur l'écrit ; `replaydoc.ReplayDocument` n'a pas le champ (registre « non servis », calque du schéma 127) | **Changement du document servi** : miroir du type Go, conversion, contrat OpenAPI, types web, normalisation |
| `drawnWeapons` | arme sortie ou rangée par vie : arme en main, son de rechargement | `model/weaponInHand`, `scene3d/firstPersonEvents3d`, `sound/reloadSound` | idem | idem |
| `killCauses` | cause de chaque mort (arme, mêlée, grenade, véhicule…) pour le tableau et le fil | `model/replayScoreboardLogic`, `lib/replay/killsFromDocument` | pas un champ du décodeur : le fork l'ajoute à la racine du document ; LevelUp l'a prévu en D-31 (`theater.KillCauses`, fichier par match, clé `killCauses`, bureau seulement) | Rien de plus que D-31 ; ni décodeur ni régénération du parc |

## 2. Champs présents mais incomplets dans le document servi

| Clé | Ce qui manque | Ce que la scène en fait | Cause | Ce qu'il faut |
|---|---|---|---|---|
| `damages` | la victime (`slot`) et l'auteur (`by`) de chaque ligne de dégâts ; LevelUp ne sert ni `Damage.Slot` ni `Damage.By` (registre, motif « champ posé par le schéma 127 ») | arcs de dégâts, impacts sur le bouclier, ondes de choc, HUD | LevelUp sert la liste sous le nom `damage` ; la frontière du fork la renomme `damages`. Elle écarte toute ligne sans `slot` : **avec le document actuel de LevelUp, la scène recevrait zéro ligne de dégâts**, sans erreur | Servir `slot` et `by` (**changement du document**) ; le renommage `damage` vers `damages` est du web seul |
| `shots[].o` | le décalage du tir dans l'image (`Shot.O`, non servi) | placement fin du tir et de l'éclair dans l'image | cause : champ non servi | Le fork remplit `o` à 0 quand il manque : la scène marche, avec un léger décalage des tirs. Exact seulement si le document le sert |
| `gestures[].ms`, `reloads[].ms`, `reloads[].copies` | l'instant en ms des gestes et rechargements (`Gesture.Ms`, `Reload.Ms`, `Reload.Copies`, non servis) | `actions`, voir ci-dessous ; rechargements de l'arme tenue | champs non servis | Servir ces trois champs (**changement du document**) |
| `actions` | n'existe pas côté LevelUp : le fork la **dérive** de `gestures` et `reloads` par `lib/replay/filmActions.ts` (absent de LevelUp) | choix du clip du corps, bras en 1re personne, mouvement | écart de nom et de calcul, pas de donnée | Porter `filmActionsOf` côté web (code du fork, avec crédit) ; il reste vide ou faux tant que `ms` n'est pas servi |

## 3. Champs optionnels que la scène lit et que le document servi ne porte pas

Leur absence ne fait pas échouer le typage (le champ est optionnel), mais le rendu est dégradé (déduit : le code lit ces champs, rien n'a été
rendu à l'écran).

| Champ | Lu par | Effet de l'absence |
|---|---|---|
| `attachments` (pièces accrochées au corps, schéma 127) | `scene3d/armorPlan3d`, `armory3d`, `gameShotEffects3d`, `ragdollBones3d` | aucune pièce accrochée |
| `tracks[].fullRate` (trajectoire à la cadence native, `Track.FullRate`) | `scene3d/fineTracks3d`, `tracks3d`, `flights3d`, `export/replayVideoEncoder` | mouvement lu à la cadence normale du document, moins fin |
| `stances[].ms0`, `ms1` | `scene3d/posturesFilm3d` | postures datées à l'image, pas à la milliseconde |
| `grenades[].deto`, `projectiles[].fullRate`, `.attach`, `.z` | `scene3d/flights3d`, `stuckGrenades3d`, `shots3d`, `model/grenadeFx` | détonation d'une grenade collée, vol à la cadence native, projectile collé à un corps : non rendus ou approchés |

Le registre de LevelUp nomme ces champs comme non servis ; seul le décodeur (qui est public) les porte.

## 4. Écarts de type sans effet pour la scène

Ces clés font différer les deux types, mais la scène ne les lit pas (déduit : aucune lecture trouvée dans ses sources) : aucune action.

- `coverage` : le type de LevelUp ne porte pas les compteurs neufs du schéma 127 ; la scène ne lit que `translocations`, `zones.catalog`,
  `keyframes.records`, `originResolved`, que LevelUp sert (vérifié dans `replaydoc/coverage.go`).
- `chatter[].priority` et `.line` : volontairement non servis (registre, 2026-11-25, « ne sert à rien à l'écran »).
- `medalLabels` : le fork lit des libellés par langue sous `i18n_text`, LevelUp sert une propriété par langue à plat (ADR 0040) ; la scène
  ne lit pas les médailles.
- `announcements`, `padCandidates`, `vitals` : non lus.
- Clés que LevelUp porte et que la scène ignore : `shieldCycles`, `cadenceStale`.

## 5. Décisions

**Décision du pilote du 2026-11-30.** La scène recevra, au bureau seulement, le document complet stocké dans l'artefact de rejeu, plus
`killCauses`, par une route réservée au bureau, sans élargir le document public. Vérifié par le pilote : un artefact du parc au schéma 128
porte déjà `ammoReads`, `drawnWeapons`, `damage` avec `slot`, `shots`, `gestures` et `reloads`. Cela rend sans objet la décision 1 ci-dessous
(extension du document public) et confirme la variante de la décision 2. La route reste à écrire (L4.3 et suivants) ; elle n'est pas codée ici.
Reste côté web : le renommage `damage` vers `damages` et la dérivation de `actions` (section 2), qui s'appliquent au document complet.

Texte d'origine, avant la décision :

1. **Servir à la scène les calques du schéma 127 et les champs de pose** (`ammoReads`, `drawnWeapons`, `Damage.Slot` et `.By`, `Shot.O`,
   `Gesture.Ms`, `Reload.Ms` et `.Copies`, puis les champs optionnels de la section 3) : c'est une extension du document servi à tout le
   monde (poids, contrat OpenAPI, règle 18 : la scène est alors le lecteur de production). Sans cela, la scène s'ouvre mais sans munitions,
   sans dégâts et sans clips de rechargement.
2. **Variante à étudier avant de trancher** (déduit, non vérifié) : un chemin réservé au bureau qui sert à la scène le document complet du
   décodeur depuis l'artefact de rejeu, sans élargir le document public. La conversion `toReplayDocument` part du document complet du
   décodeur (vérifié), donc l'artefact stocké contient déjà ces champs si le parc a été régénéré avec la v1.6.x ; à confirmer en lisant un
   artefact avant de s'y fier.
3. Aucun changement de décodeur n'est requis par cette liste : tous les champs existent dans le décodeur v1.6.1 (vérifié), sauf `killCauses`,
   que le serveur ajoute (D-31).
