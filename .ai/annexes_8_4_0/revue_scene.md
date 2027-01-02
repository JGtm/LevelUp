# Revue adversariale de la fusion de la scène 3D (étape F6)

Date : 2026-12-29. Relecteur : contexte frais, lecture seule, rien corrigé, rien commité.

Objet : fork `installation-08`, branche `feat/amont-2026-12-29`, tête `57e91e34`
(parents : nous `e2c18690`, lui `4a2f260e`, base `0a04345d`). Consommateur : LevelUp
`feat/hindsight-840`, commit `e667ae01ca`.

Vocabulaire : « vérifié » = relu dans le code ou commande rejouée ; « déduit » = raisonné,
avec ce qui permettrait de le vérifier.

## Verdict

Aucun P0. Un P1. Sept P2. Aucun de nos ajouts n'a été trouvé perdu. Aucune suppression de
fichier ne détruit une donnée non reconstructible ; une seule touche l'autre serveur (P2-1).

## P1

### P1-1 Les modèles d'armes construits à la demande ignorent le dossier du jeu de l'hôte

- Où : `internal/hostserver/serve_weapons.go:194` et `internal/hostserver/serve_firstperson.go:149`
  (branches `h.weaponModels == nil`, neuves, absentes à `e2c18690`).
- Ce qui se passe (vérifié) : dans l'hôte, le lot des modèles d'armes est coupé (décision
  tranchée), donc ces deux routes construisent elles-mêmes à la première demande. Les deux appels
  passent `DataDir` et `Map`, jamais `GameRoot`. `weapons.resolveGameRoot("")` et
  `firstperson.ResolveModule` retombent alors sur la détection automatique : variable
  d'environnement, bibliothèques Steam, registre Windows.
- Scénario : un joueur porte un modèle d'arme personnalisé (champ `weapon_model` de son
  équipement, `internal/armor/manifest.go:76`). La page demande
  `/api/weapons/<arme>@model-<id>.glb` (`replayScene3d.ts:1613`). Le serveur lit le jeu détecté
  et non celui du réglage de LevelUp. Trois effets :
  1. dossier du jeu vide côté hôte (« rien ne se construit ») : une construction part quand même ;
  2. dossier réglé différent de l'installation détectée : construction depuis le mauvais jeu, ou
     erreur 500 si rien n'est détecté ;
  3. la construction tourne dans la requête HTTP : hors de la file des constructions, sans le
     verrou entre processus, sans la priorité basse, pendant la lecture.
- Réfutation tentée : sur un poste où le réglage et l'installation Steam détectée sont le même
  dossier, le résultat est le même fichier ; il reste l'effet 3. Le chemin est bien atteint :
  la route est montée (`host_routes.go`) et le test
  `TestHostWeaponModelBuildsHaveNothingToBuild` ne couvre que la route du lot, pas celle-ci.
- Correctif : passer `GameRoot: h.game` aux deux appels et refuser (409 typé) quand `h.game`
  est vide ; au mieux, faire passer la construction par la file.
- Lié (P2) : `h.weapKeys.Map` est lu une fois à l'ouverture (`host.go`, `open()`). Sur un dossier
  de données neuf il est vide, et ces deux routes répondent 409 `no_map_module` jusqu'au
  redémarrage du serveur, même après la construction des bibliothèques. Correctif : relire la clé
  au moment de la demande.

## P2

### P2-1 `RemoveMap` efface le maillage Forge encore courant pour un serveur 8.3 qui partage le dossier

- Où : `internal/hostserver/host_remove.go` (`olderMeshKeys`, clés `fgate2`, `fgate1`, `fcrep1`).
- Vérifié : la clé `fgate2` est « ancienne » pour ce code, mais c'est la clé COURANTE du serveur
  8.3. `holdKeys` ne verrouille que les clés neuves : le fichier part sans tenir le verrou de
  l'autre serveur ni lire sa dernière ouverture.
- Scénario : dev en 8.4 et bureau en 8.3 sur le même dossier. L'éviction automatique de LevelUp
  (`service/replay3d/space.go`) ou un retrait manuel d'une carte Forge supprime le maillage que
  le 8.3 sert. Le 8.3 le reconstruit à la prochaine ouverture (minutes). Aucune donnée perdue.
- Correctif : ne retirer une ancienne clé que sous son verrou, ou la laisser à l'outil de
  nettoyage par empreinte.

### P2-2 Deux versions sur le même dossier se reconstruisent les cartes à tour de rôle

- Vérifié : les formats se comparent par égalité (`glbFormatCurrent`, `serve_jobs.go`), pas par
  « au moins ». Chaque serveur juge périmé le fichier de l'autre et le réécrit ; la page de
  l'autre peut recevoir 409 `map_rebuilt` en plein chargement (`serve_mapfile.go`).
- Déduit (comportement de l'ancienne version, à vérifier en lisant `renameStaleCoatingLibraries`
  au tag `v0.2.10-levelup.5`) : un serveur 8.3 dont l'empreinte de l'export change renomme tout
  `<data>/weapons` puis le supprime, y compris `r181` et `models` écrits par le 8.4.
- Le code neuf, lui, n'écrit ni ne supprime jamais l'ancien dossier des bibliothèques (vérifié).
- Correctif : aucun dans le code ; consigne d'exploitation : pas deux versions de scène sur le
  même dossier 3D au-delà de la bascule, ou dossier propre par version.

### P2-3 Des goroutines survivent à `Close`

- Où : `host.go` (`Close` = `coatingsSetup.stop()`, `jobs.Stop`, `unbind()`).
- Vérifié : ne sont pas attendues : le rognage du cache d'encodage (lancé avec
  `context.WithoutCancel`, `encodecachelimit.go` ; `WaitEncodeCacheTrim()` existe mais n'est pas
  appelé), `backfillCharms(context.Background(), root)`, `removeStaleBuildTemps`,
  `realignLibraries` (`serve_startup.go`, via `inBackground`).
- Scénario : arrêt du serveur de bureau pendant un rognage : des suppressions de fichiers du cache
  continuent après le « arrêt terminé ». Le cache se reconstruit ; pas de fichier à moitié écrit
  (suppressions seules). Gêne surtout les tests et l'arrêt propre annoncé par le contrat.
- Réfutation : `backfillCharms` ne fait pas de réseau chez LevelUp (identifiants refusés sans
  joueur dans le contexte, `scene3d/credentials.go`) ; il lit et écrit sous le dossier de données.
- Correctif : `Close` appelle `WaitEncodeCacheTrim()` et les tâches de démarrage prennent le
  contexte de l'hôte, suivies par un `WaitGroup`.

### P2-4 `IT3D_CPUPROFILE` lue dans le processus de l'hôte

- Où : `internal/hostserver/serve_jobs.go` (`profileJob`), à chaque construction.
- Vérifié : si la variable est posée, un fichier `.pprof` par construction est écrit dans le
  dossier qu'elle désigne, hors du dossier de données. Contredit la règle « `IT3D_EKUR_DIR` seule
  variable lue par la scène » (ADR 0051).
- Correctif : `profileJob` neutre dans l'hôte (ligne dans `shims.go`), ou option explicite.

### P2-5 Index des armures basiques figé à l'ouverture

- Où : `host.go`, `withBasicArmor(spartanPiecesDir(root), …)` évalué une fois.
- Vérifié : sur un dossier qui n'a que l'ancien dossier `spartan-pieces`, le chemin retenu est
  l'ancien. Après la première construction de `spartan-pieces/r6`, les cinq armures basiques des
  inconnus restent lues dans l'ancien index jusqu'au redémarrage.
- Correctif : passer une fonction qui résout le dossier à chaque lecture.

### P2-6 Priorité « attendue » qui reste posée après une annulation

- Où : `internal/meshjobs/runner.go`, `dropQueuedLocked`.
- Vérifié : le compteur `urgent` est décrémenté sans rappeler `shareLocked()`. Après l'annulation
  d'une construction attendue encore en file, `jobpriority.Waited(true)` reste posé jusqu'à la
  fin de la construction suivante : une construction d'avance tourne à pleine priorité.
- Reste de la concurrence (vérifié par lecture, tests du paquet verts) : construction d'avance
  rejointe par `EnqueueFirst` (passe `waited`, quitte `speculative`), annulation, `Exclusive`
  sous `r.mu`, ordre « verrou entre processus puis `r.mu` » : pas d'interblocage trouvé.
- Correctif : appeler `shareLocked()` à la fin de `dropQueuedLocked`.

### P2-7 Jeu en cours de téléchargement : aucun signal typé pour l'hôte

- Où : `serve_startup.go`, `gameProblem` (`StillDownloading`).
- Vérifié : aucune bibliothèque n'est mise en file et le motif part sur la sortie d'erreur.
  `LibrariesStatus` ne le rapporte pas : LevelUp affiche des bibliothèques « à construire » sans
  raison. De même, `LibrariesStatus` ne lit pas la table `rebuild` : faux « prêt » d'au plus 2 s.
- Correctif : exposer le motif dans `LibrariesStatus` (erreur typée, comme `ErrGameNotFound`).

## Nos ajouts : rien de perdu

Méthode (vérifié) : 765 fichiers de notre apport (`0a04345d..e2c18690`, hors décodeur et
générés), chaque ligne ajoutée de plus de 14 caractères cherchée dans la tête. 42 fichiers ont des
lignes absentes, 1 fichier a disparu (`internal/firstperson/library_test.go`, supprimé comme chez
lui, prévu). Les lignes absentes relues s'expliquent par `mapKey` retiré, un import déplacé, une
ligne réécrite avec ses paramètres, ou une décision tranchée.

| Point sensible | État | Preuve |
|---|---|---|
| Seul / Masquer sur les avatars | tenu | `replayScene3d.ts:4250` (`placeAvatars`) |
| Seul / Masquer sur les couches | tenu | tableau ci-dessous |
| HUD exporté : `solo`, `hidden`, `killFeed`, `scoreBar` | tenu | `replay3dExportStore.ts:61-75`, `replayExportScene3d.ts:222` |
| Mini-carte à l'export | tenu | `replayExportScene3d.ts:265` |
| Vue de dessus « Satellite » | tenue | `topDownImageExport3d.ts`, `mountScene.tsx` (`renderTopDownImage`) |
| Couleurs d'équipe de l'hôte | tenues | `mountScene.tsx` (`hostTeamColors`) |
| Arrêt propre de la préparation des revêtements | tenu | `serve_coatings_setup.go` (`ctx`, `closed`, `wg`, `stop()`) |
| Refus de jetons typé | tenu | `internal/haloapi/client.go`, `theater/auth_rejected_test.go` (vert) |
| Dossier du jeu de l'hôte | tenu sauf P1-1 | `coatingsSetup{game}`, `h.game` |
| Durcissements de 1.2 | présents | `gamecms_path_test.go`, `serve_bvh_budget_test.go`, `internal/store/legacy.go` |

Lectures du jeu sans le dossier de l'hôte, ANTÉRIEURES à la fusion (non comptées) :
`serve_display_lut.go:36` (`displaylut.ReadHDROutput("")`) et `lazyEmblemDrawer`
(`weaponicons.NewTagReader()`).

## Couches et Seul / Masquer

Fichier : `web/src/features/match-replay/scene3d/actionLayers3d.ts` sauf mention.

| Couche | Appartient à un joueur | Filtrée | Preuve (ligne) |
|---|---|---|---|
| Avatars et étiquettes | oui | oui | `replayScene3d.ts:4250` |
| Morts (`deaths`) | oui | oui | 119, 129 |
| Effets de mort (`killEffects`) | oui | oui | 143, 159 |
| Tirs (`shots`) | oui | oui | 420 |
| Arcs en chaîne (neuf) | oui | oui | 458 |
| Projectiles en vol (`flights`) | oui | oui | 248, 262, 283 |
| Équipement | oui | oui | filtre par porteur |
| Véhicules | oui (occupant) | oui | 212 |
| Objectifs portés | oui (porteur) | oui | 582, 633, 640 |
| Balises d'objectif (neuf) | oui (porteur) | oui | 532 |
| Marqueurs de signalement (`pingMarkers`, neuf) | oui | oui | 227 |
| Effets d'arme au repos (`weaponIdleEffects`, neuf) | oui | oui | 508, 615 |
| Porteurs (`carriers`) | oui | oui | 79 |
| Effets de niveau (`LevelEffects`, neuf) | non | sans objet | |
| Effets d'objets Forge (`ForgeObjectEffects`, neuf) | non | sans objet | |
| Objets à ramasser (`Pickups`) | non | sans objet | |
| Balises de socle (`PadNavpoints`, neuf) | non | sans objet | |
| Sons (charge, santé, boucles de projectile ; neufs) | oui | NON | comme tous les sons avant la fusion : pas une régression, à trancher |

Mise en évidence (contour) : gardes `outline3d.test.ts` et lecture de `outline3d.ts` ; la valeur
d'équipe du canal est conservée. Non vérifié à l'image (pas de navigateur).

## Suppressions de fichiers

| Suppression | Condition | Fichier d'un autre match ou de l'autre serveur ? |
|---|---|---|
| Révisions de bibliothèques (`internal/librev`, `library_dirs.go`, `serve_oldfiles.go`) | aucune suppression : écriture sous `<nom>/r<révision>`, l'ancien dossier est seulement lu | non |
| `moveStaleCoatingLibrary` (`serve_jobs.go`) | empreinte de l'export changée ; déplace `weapons/r181` et `weapons/models` seulement | non : l'ancien dossier `weapons` n'est pas touché |
| Dépôt de textures (`internal/texdepot`) | aucune suppression | non |
| Cache d'encodage (`encodecachelimit.go`) | total au-dessus de 2 Gio : `.bin` les moins récemment utilisés ; `.tmp` de plus de 6 h | oui, sans dommage : le 8.3 ne rafraîchit pas la date, ses entrées partent en premier, réencodage seulement |
| Temporaires de construction (`removeStaleBuildTemps`) | plus de 6 h, au démarrage (antérieur) | une construction de l'autre serveur de plus de 6 h serait cassée : théorique |
| `RemoveMap` (`host_remove.go`) | demande de l'hôte (manuelle ou éviction par plafond) ; clés neuves sous verrou, anciennes clés Forge SANS verrou | oui : P2-1 |
| `RemoveMatch` | demande de l'hôte, fichiers du match seul | non |

## Autres points regardés, sans constat

- Réseau hors du client prêté, lancement de processus, écriture au registre, route ouverte à
  tort, chemin tiré d'une requête : rien trouvé. Clé de carte validée par `store.ModuleKeyValid`
  (pas de séparateur de chemin). Le registre n'est que LU, par la détection du jeu (P1-1).
- Priorité du processus : `jobpriority` baisse la classe de priorité et `GOMAXPROCS` pendant une
  construction ; antérieur, `Waited` et `WholeMachine` sont neufs (P2-6).
- Frontière du document (`publishedDocument.ts`) : conversion idempotente (pas de double
  conversion) ; `zone` vers `region` par table explicite ; horloge de manche arrondie à la seconde
  et lue en escalier (`hud3d_logic.ts:84`), juste parce que le décodeur publie une lecture par
  seconde ; écart possible d'une demi-seconde, broutille. Le champ `region` n'a pas encore de
  lecteur dans la scène (vérifié par recherche).
- Commits `e2c18690..57e91e34` : auteur en adresse `noreply` GitHub, aucun chemin du poste, aucun
  renvoi à un plan. Le `replace` local de `go.mod` côté LevelUp n'est pas commité (à ne pas
  commiter).
- Mémoire, session de plusieurs matchs : `Replay3DView.tsx:395-560` épingle la carte courante,
  libère les autres (`evictOtherMaps`), libère l'ancienne adresse après reconstruction ;
  `releaseSceneSession` à la fermeture. Lecture seule, voir ci-dessous.

## Tests lancés

- Go (`GOWORK=off`, `-p 2`) : `internal/meshjobs`, `internal/librev`, `internal/texdepot`,
  `internal/hostserver`, `theater` : tous verts.
- Web (vitest, 2 processus) : `publishedDocument`, `playerVisibility3d`, `sessionAssetCache3d`,
  `src/embed` : 12 fichiers, 138 tests verts.

## Ce que je n'ai pas pu vérifier

- Mémoire et contexte graphique sur six matchs enchaînés : pas de mesure, lecture du code
  seulement. À mesurer à l'écran (mémoire du processus et du GPU après le sixième match).
- Rendu à l'image : contour, vue « Satellite », HUD exporté, couches neuves en lecture.
- Fichiers de notre apport non relus ligne à ligne (lignes absentes peu nombreuses) :
  `ekurport/write.go`, `sceneMemory.test`, `outline3d.test`, `pack.test`, `serve_ledger_test`,
  `serve_weapons_doc_test`, 3 à 4 lignes de `host_usage.go` et `host_remove.go`.
- Comportement du serveur 8.3 face aux dossiers du 8.4 (P2-2, seconde partie) : déduit.
- La demande d'un modèle d'arme personnalisé par la page n'a pas été rejouée contre un serveur :
  chemin lu de bout en bout dans le code, pas exécuté.
