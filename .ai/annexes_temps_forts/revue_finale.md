# Revue finale R.1 : rejeu 3D, fond Vue 3D, temps forts et clips

Date : 2026-12-02. Branche `feat/temps-forts`, tête `94d3f1975b`, diff contre `origin/release/v8.3.0` (989 fichiers).
Relecteur en lecture seule. Aucun test lancé : chaque constat est établi par lecture du code (« vérifié » = relu
dans le fichier cité).

## Ce qui a été lu, et ce qui ne l'a pas été

Lu en entier :
- la file des clips (`service/clips`), son câblage (`api/wire/clips.go`, `cmd/server/boot_clips.go`), ses routes ;
- le rangement d'un clip en média (`ops/media_clip.go`, `platform/duckdb/clip_media_repo.go`) et la migration ;
- le fond Vue 3D côté serveur et côté web ;
- le service des temps forts (calcul, rattrapage, liste d'un périmètre, vue d'un match) ;
- le montage des routes et des capacités (`api/server_desktop.go`, `server_replay_3d.go`, `server_apiv1.go`, bootstrap) ;
- le moteur de rendu web (`features/_shared/clips/engine`, `features/match-replay/export/clip*`).

Lu en partie : la préparation 3D (`service/replay3d` : boucle, même carte, registre persistant, commandes ; pas
`space.go`, `shared.go`, `folder.go`).

Non lu : `internal/replay3dmove`, l'adaptateur `internal/scene3d`, les scripts `apps/desktop/scripts`, les écrans
Réglages, Tâches et Galerie, les 268 fonds de carte recuits, le détecteur (exclu du périmètre). Un défaut dans ces
zones n'est pas écarté par cette revue.

## Constats recevables

Format : `fichier:ligne` | condition | conséquence | gravité | axe.

### C1 : une construction 3D peut démarrer pendant le rendu d'un clip

`apps/go-api/internal/service/replay3d/feed.go:139` (prise d'une demande 3D), avec
`apps/go-api/internal/service/clips/claim.go:189` et `:262` (suivi du rendu) |
Un clip est en cours de rendu. Pendant ce rendu, un cycle de synchronisation se termine et met en file la
préparation automatique d'un nouveau match (`EnqueueAuto`), ou le joueur demande une préparation depuis une page de
rejeu. La boucle 3D ne consulte que la porte du mode jeu : elle prend la demande tout de suite. De son côté, la file
des clips ne regarde la préparation 3D qu'au moment de donner un clip (`blockReason`, `claim.go:32`) ; pendant le
rendu, `Progress` et `Supervise` n'abandonnent que pour une partie. |
Le clip se rend en parallèle d'une construction 3D. L'invariant « aucun rendu de clip en parallèle d'une
construction 3D » n'est tenu que dans un sens. Sur le poste : carte graphique et mémoire partagées entre les deux
(le rendu seul a un pic mesuré de 6,7 Gio), rendu ralenti, risque de calage puis d'échec `render_stalled`. |
**P1** | axe 1 (concurrence).
Vérifié : aucune occurrence de « clip » dans `service/replay3d` ni dans `api/wire/replay3d*.go` ; les tests de la
file (`claim_test.go:71`, `:101`) ne couvrent que l'attente avant la prise.

### C2 : un match dont le film manque retient tous les clips, sans construction en cours

`apps/go-api/internal/api/wire/clips.go:148` (`st.Active != nil || st.QueueLength > 0`) et
`apps/go-api/internal/service/replay3d/commands.go:313` (`queueLength` compte toute la file) |
Une synchronisation met en file la préparation automatique d'un match dont le film n'est pas encore à l'archive. La
demande est remise en file avec une date de reprise (`requeueForFilm`, `feed.go:240`), jusqu'à huit reprises, soit
environ deux heures. Elle reste comptée dans la longueur de la file. |
Pendant tout ce temps, la file des clips répond « en pause : préparation 3D » alors que rien ne se construit. Les
clips demandés ne partent pas, et le motif affiché ne correspond à aucune activité visible dans l'onglet Tâches. |
**P2** | axe 3 (état affiché) et axe 1.
Vérifié par lecture. Déduit : la fréquence dépend du nombre de matchs synchronisés sans film ; elle se mesure avec
le compteur `replay3d_film_retried_total`.

### C3 : un arrêt entre le rangement du média et l'écriture de la file produit un second média

`apps/go-api/internal/service/clips/queue.go:125` (un clip « en cours » au fichier repart en file) et
`apps/go-api/internal/service/clips/claim.go:61` (`NextTask` ne consulte pas la bibliothèque avant la prise) |
Le MP4 est reçu, `IngestRenderedClip` a validé la transaction (`ops/media_clip.go:105`), puis fait la miniature
(`:112`, appel à ffmpeg) et le CHECKPOINT (`:117`, jusqu'à 30 s). Le serveur s'arrête ou plante avant
`markReady` (`receive.go:85`) : le fichier de la file porte encore le clip « en cours ». Au démarrage suivant, le
clip repart en tête et se rend de nouveau. Le doublon n'est vérifié qu'à la demande (`settledByLibrary`,
`queue.go:256` et `:264`), pas à la reprise. |
Un second rendu, dont les octets diffèrent, donc une autre empreinte : deux médias pour le même moment dans la
Galerie. L'invariant « médias créés une seule fois » casse dans cette fenêtre de quelques secondes par clip. |
**P2** | axe 1 (persistance).
Vérifié par lecture. Déduit : que deux rendus du même moment n'ont pas les mêmes octets (à vérifier en comparant
l'empreinte de deux rendus).

### C4 : la colonne « Clip » annonce une durée qui n'est pas celle du clip

`apps/go-api/internal/service/highlights/moment_view.go:46` et `:67` (`clip_duration_s` = bornes du moment), contre
`apps/web/src/features/match-replay/export/clipWindow.ts:24` et `:131` (minimum 8 s, maximum 20 s, coupe après la
mort) |
Un moment d'un seul acte : le détecteur le borne à 3 s avant et 2 s après (`analysis/highlights/params.go:182`),
soit 5 s au plus. |
Le tableau affiche « 5 s » sous « Clip » (info-bulle « Durée proposée du clip de ce moment », `highlights.toml:52` ;
« Durée du clip que ce moment donnerait », `media/highlights/i18n.ts:79`). Le clip rendu dure 8 s. La somme des
secondes cochées dans la barre « Générer les clips » (`useClips.ts`, `totalSeconds`) est fausse du même écart. La
section Tâches affiche aussi les bornes du moment (`clipJobsLogic.ts`, `momentSecondsOf`). |
**P2** | axe 3 (durées).
Vérifié par lecture des deux côtés.

### C5 : au-delà de 200 clips terminés, un clip présent s'affiche « sans clip »

`apps/go-api/internal/service/clips/deps.go:102` et `queue.go:199` (la liste des terminés est bornée à 200), lue par
`apps/web/src/features/_shared/clips/useClips.ts:78-84` (l'état d'un moment vient de la file seule) |
Plus de 200 clips terminés (prêts, en échec ou annulés), ce que l'absence de plafond rend atteignable. |
Les moments dont le clip est sorti de la liste retrouvent une case à cocher et un état vide, alors que leur clip
est dans la Galerie. Une nouvelle demande est sans effet (la bibliothèque la règle), mais elle remet le clip en
tête et en fait sortir un autre. |
**P2** | axe 3 (état des clips).
Vérifié par lecture.

### C6 : la page du match affirme « aucun moment détecté » quand le détecteur n'est pas passé

`apps/web/src/lib/highlights/highlightsLogic.ts:55` (le 404 `highlights_not_available` devient l'état `empty`) |
Un match sans fichier de temps forts : rejeu pas encore généré, ou rattrapage pas encore passé après
l'installation de la version. |
La section affiche « Temps forts · 0 » et « Aucun moment marquant détecté sur ce match », alors que rien n'a été
cherché. L'onglet Médias, lui, distingue ce cas (`matches_awaiting_highlights`). |
**P2** | axe 3.
Vérifié. Note : l'en-tête de `MatchHighlightsSection.tsx` décrit ce comportement comme voulu ; au pilote de dire
si c'est une décision de maquette.

### C7 : champs servis sans lecteur de production, et une méthode de port jamais appelée

`apps/go-api/internal/domain/clip.go:108`, `:127`, `:128`, `:132`, `:147`, `:155` ; `domain/highlights.go:34`,
`:154` ; `port/clips.go:83` avec `api/wire/clips.go:233` |
Toujours. |
Règle 18 : `media_path`, `pause_reason`, `fail_reason` (vue d'un clip), `clip_count`, `min_free_bytes` (état de la
file), `end_match_ms` (moment), `scoped_matches` (résumé d'un périmètre) et `frame_interval_ms` (page des temps forts
d'un match) n'ont aucun lecteur dans `apps/web/src` hors types et tests. Règle 7 : `ClipMediaStore.Usage` est
implémentée mais jamais appelée (le total passe par `clipsUsage`, qui appelle `ops` directement). |
**P2** | axe 5.
Vérifié par recherche dans `apps/web/src` (hors `generated.ts`, tests et fixtures) et dans `apps/go-api/internal`.

## Conditions vérifiées qui tiennent : 19

1. Aucune écriture par match des temps forts en base : un fichier par match, à côté de l'artefact.
2. Le clip s'écrit sous le verrou d'indexation, par le handle RW du processus, en une transaction (ligne et
   rattachement), suivie d'un CHECKPOINT sur contexte détaché.
3. Le rattachement au match est un INSERT dans la table d'historique ; la lecture passe par la vue `_latest`.
4. La migration n'ajoute que trois colonnes non indexées, est inscrite dans l'ordre canonique et sa dépendance.
5. Lectures de `shared_social` par `OpenReadForQuery`, avec le prédicat de visibilité.
6. Doublon à la demande décidé sur la bibliothèque, pas sur la liste des terminés ; un média introuvable compte
   comme absent.
7. Un fichier de clip n'est jamais écrasé (`uniqueClipPath`, `O_EXCL`) ; aucun chemin ne supprime un média.
8. File des clips : écriture atomique, reprise d'un rendu interrompu en tête, sans le compter comme un échec.
9. Un clip en réception n'est repris ni par la surveillance ni par un second envoi.
10. Aucun clip n'est donné pendant une partie, une synchronisation, une régénération ou une préparation 3D ; une
    partie qui démarre abandonne le rendu et le remet en tête.
11. Routes des clips, de la préparation 3D, de la scène et du dépôt Vue 3D montées seulement sous `RenderClips` ou
    `UseGameInstall` ; tâche de rendu coupée hors bureau.
12. Le service du fond Vue 3D ne range ni ne sert rien sans l'option passée sous la capacité du bureau.
13. `can_render_clips` = capacité de profil, scène ouverte et capacité de titre ; le web ne lit jamais le profil.
14. Titre sans temps forts : `ErrCapabilityNotSupported` rendu proprement ; aucun test de slug.
15. Fond Vue 3D : calage comparé à chaque lecture, image périmée tenue pour absente, type et dimensions contrôlés,
    nom de fichier jamais cru sur parole, écritures sérialisées.
16. `endExport` appelé dans un `finally` sur tous les chemins de `paintFrames` ; l'encodeur est abandonné en cas
    d'erreur.
17. Le moteur de rendu ne se monte pas dans la page de rendu elle-même ; aucune tâche n'est demandée pendant un
    export de la page.
18. Aucun xuid réel ni chemin du poste dans les ajouts du diff ; la vérité terrain versionnée ne porte que des
    clés neutres.
19. Cache de la liste des temps forts : par joueur, clé avec la langue, résultat incomplet non gardé.

## Écarté faute de preuve

- L'image Vue 3D peut être demandée à la scène pendant le rendu d'un clip (la page de rendu se dit « au repos »).
  Le rendu de l'image est synchrone et remet la cible de rendu : aucune image de clip corrompue n'est démontrée.
- Un clip dont le média est « introuvable » et dont le nouveau rendu aurait la même empreinte serait repris sur la
  ligne introuvable : dépend d'un rendu identique à l'octet près, non établi.

## Résumé

Un P1 : la boucle de préparation 3D ignore le rendu d'un clip, donc une construction peut démarrer pendant ce
rendu. Six P2 : clips retenus par un film manquant, second média possible après un arrêt au mauvais moment, durée
de clip affichée fausse, état « sans clip » au-delà de 200 clips terminés, « aucun moment détecté » sans détection,
champs sans lecteur et méthode morte. Aucun P0. Les règles d'écriture de `shared_social`, les frontières
bureau / hébergé et `endExport` tiennent. La revue ne couvre pas tout le diff : voir la liste des zones non lues.
