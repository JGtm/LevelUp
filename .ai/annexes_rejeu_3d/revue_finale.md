# Revue finale du rejeu 3D (branche `feat/rejeu-3d`)

Date : 2026-11-30. Lecture seule, une ronde, par un contexte qui n'a pas écrit le code.
Diff relu : `git diff origin/release/v8.3.0...feat/rejeu-3d` (294 fichiers, environ 16 100 lignes ajoutées).
Contrat : `CLAUDE.md`, `docs/adr/0051-rejeu-3d-integration.md`, plan `.ai/PLAN_REJEU_3D_2026-11-15.md`
(décisions D-14 à D-36, lots 1 à 5).

## Ce qui a été lu, et ce qui ne l'a pas été

- Lu en entier : `internal/scene3d/`, `internal/service/replay3d/` (hors tests), `internal/analysis/replay3dcache/`,
  `internal/analysis/replay3dqueue/`, les handlers et le câblage du rejeu 3D, le réglage `replay_3d`, les causes
  des frags, le branchement sur la synchronisation, et côté web le dossier `features/match-replay/scene3d/`,
  les réglages 3D et les requêtes.
- Lu dans le module de la scène (fork, version exigée par `go.mod`) : la façade `theater/`, la suppression
  (`internal/server/host_remove.go`) et la règle de visibilité (`playerVisibility3d.ts`).
- Rejoué : `go list -deps ./cmd/server` sans et avec l'étiquette `scene3d`.
- Non fait : aucun test lancé, aucun build web, rien vérifié à l'écran. Les tests ont été lus par leurs noms,
  pas un par un. L'export vidéo 3D (`export3dFrames.ts`) et la barre d'outils de la scène ont été survolés.
- Chaque constat dit « vérifié » (relu dans le fichier ou commande rejouée) ou « déduit » (raisonné, avec ce qui
  le prouverait).

## Bilan

| Gravité | Nombre |
|---|---|
| P0 | 0 |
| P1 | 6 |
| P2 | 8 |
| Jetés (ne passent pas la recevabilité) | 5 |

Les numéros de ligne sont ceux de la branche relue. Le triage reste au pilote : les gravités sont proposées.

---

## Axe 1. Rien d'actif ni de compilé hors du bureau

### C-1 (P2, déduit). Le build web de l'hébergé contient le morceau de la scène et le transcodeur

- Où : `apps/web/vite.scene3d.ts:31-33` et `apps/web/src/features/match-replay/scene3d/SceneMount.tsx:22-23`.
- Déclenchement : n'importe quel `npm run build`, dont celui du `Dockerfile` de l'hébergé. L'import dynamique
  produit toujours un morceau à part, et le plugin copie `basis_transcoder.js` et `.wasm` « à chaque build ».
- Conséquence : le site hébergé sert par adresse directe le code web de la scène (AGPL avec clause 7(b), plus
  three.js) et le transcodeur Basis (Apache-2.0). Aucune page ne les charge, mais ils sont distribués. Les
  mentions de l'axe 8 valent donc aussi pour l'hébergé. Le build de l'hébergé dépend aussi de l'archive jointe
  à la pré-version du fork : si elle disparaît, `npm ci` échoue.
- Preuve à faire : lister `dist/assets/` après un build et y chercher le morceau et `assets/assets/`.

### C-2 (P2, vérifié). `GET /settings/replay-3d` existe hors du bureau et rend des chemins du serveur

- Où : `apps/go-api/internal/api/handlers/settings.go:109`, `settings_replay_3d.go:120-136`.
- Déclenchement : un utilisateur connecté de l'hébergé appelle la route. Elle n'est pas sous la capacité
  `UseGameInstall`, à la différence des autres routes du lot.
- Conséquence : la réponse porte `dossier_defaut` et `dossier_effectif`, des chemins absolus du serveur. Même
  motif que `GET /settings/film-archive`, qui existait avant : c'est une copie d'une dette, pas une faille neuve.

Remarque sans gravité : `OpenReplay3D` branche le notifieur de la synchronisation sur tous les profils
(`api/wire/replay3d.go:75`). Sur l'hébergé, chaque cycle appelle `EnqueueAuto`, qui sort tout de suite faute de
scène. Aucun effet mesurable.

Conditions vérifiées qui tiennent : 9
(sans l'étiquette, `go list -deps ./cmd/server` rend 0 paquet de la scène, de `ooz` ou de `himap`, rejoué ; avec
l'étiquette, 41 paquets de la scène ; routes `scene3d`, `replay/3d/*`, `desktop/replay-3d/*` et
`game-install` montées sous `UseGameInstall` seulement ; `UseGameInstall` vraie pour le profil `desktop` seul ;
`can_view_replay_3d` = scène ouverte ET capacité du titre, et la scène ne s'ouvre jamais sans la capacité de
déploiement ; `PATCH /settings` avec `replay_3d` refusé en 400 hors bureau ; garde d'import de la scène à liste
vide et garde de licence à deux parcours ; le bouchon rend `ErrUnavailable` ; côté web, le paquet ne se charge que
par l'import dynamique de `SceneMount` et aucune requête 3D ne part tant que la vue 3D n'est pas offerte et choisie.)

---

## Axe 2. Jetons (ADR 0023 et 0038)

Aucun défaut recevable.

Conditions vérifiées qui tiennent : 9
(`Register` pose le joueur de la demande dans le contexte ; la source n'est appelée que pendant `Register`, vérifié
dans le fork, `internal/server/host.go:235-239` : une construction ne lit jamais l'API Halo ; le joueur d'une
demande automatique est celui dont le cycle de synchronisation vient d'insérer le match ; celui d'une demande
du joueur est le joueur du chemin, sous les gardes de propriété et de participation au match ; le jeton vient de
`tokencache.ResolveFreshPlayerTokens` pour ce xuid, jamais de la mise en commun ; le filet 401/403 re-dérive le
jeton du même joueur et ignore un jeton posé pour un autre porteur ; un contexte sans joueur est refusé avant
toute requête ; aucune lecture d'environnement ni de `sync_meta` ; le fichier de variante public se télécharge
sans jeton.)

À savoir, sans constat : la personnalisation des autres joueurs du match se lit avec le jeton du joueur de la
demande (vue publique). C'est le contrat de la façade, pas un croisement de jetons. La file garde le xuid dans
un fichier du dossier 3D : après un redémarrage la demande repart avec le jeton de ce même joueur.

---

## Axe 3. La synchronisation jamais bloquée ni ralentie

### C-3 (P1, vérifié). Un match dont le film n'est pas encore à l'archive perd sa préparation automatique, et le message dit le contraire

- Où : `apps/go-api/internal/sync/replayartifacts/artifacts.go:306`, `internal/service/replay3d/feed.go:233-237`,
  `internal/i18n/messages/replay3d.toml:45-47`.
- Déclenchement : le notifieur est posé en `defer` avec la liste complète des matchs insérés, calculée avant la
  cuisson. Il part donc aussi pour les matchs dont le film n'a pas été rangé pendant ce cycle : film pas encore
  finalisé côté Halo (`film.reporte`, `cuisson.go:157`), lot coupé par le plafond du cycle (`artifacts.go:340-345`,
  la liste notifiée n'est pas coupée), budget de cycle épuisé, titre sans catalogue. La boucle 3D prend la demande
  aussitôt, `ReadChunk0` rend « film absent », la demande est close en échec `film_missing`. Rien ne la remet en
  file : le cycle suivant ne notifie que ses propres insertions, et le rattrapage des films en retard de la 2D
  n'est pas notifié (`inseresRecentsDAbord` ne garde que la priorité « inséré »).
- Conséquence : le match le plus récent, celui que le joueur vient de finir, est le plus exposé. Il n'a pas le
  repère 3D dans les listes, et à l'ouverture le bandeau affiche « Le film de ce match n'est pas encore dans
  l'archive : le rejeu 3D se prépare dès qu'il y est », ce qui est faux : il faut cliquer « Réessayer ». Le
  commentaire de `enregistres.go:19` (« le film de ces matchs est à l'archive ») est faux sur ces sorties.
- Fréquence : non mesurée. Compter `replay3d_failed_total` et les lignes « rejeu 3D non préparé »
  `reason=film_missing` sur quelques soirées de jeu le dira.

Conditions vérifiées qui tiennent : 7
(`EnqueueAuto` ne lit ni base ni réseau et ne tient son verrou que le temps d'une écriture de fichier ; le
notifieur ne rend pas d'erreur et ne peut pas faire échouer le cycle ; chaque échec est journalisé et compté, sept
compteurs ; une préparation automatique ne démarre pas pendant une partie, par la même porte que la régénération
2D, une demande du joueur passe ; aucune écriture en base, la file et l'index sont des fichiers ; la scène ne
reçoit qu'un match à la fois ; à la fermeture la boucle s'arrête avant la scène.)

---

## Axe 4. Suppressions et garde du disque

### C-4 (P1, vérifié). Les éléments communs se construisent sans garde d'espace libre

- Où : `apps/go-api/internal/service/replay3d/service.go:127-133` (`PrepareLibraries` à chaque ouverture).
- Déclenchement : activer le rejeu 3D, ou redémarrer l'application, sur un disque qui a moins que la garde
  (10 Go) de libre. `spaceDecision` n'est appelée que pour les matchs (`commands.go:99`, `feed.go:230`).
- Conséquence : les armes, armures, bras et peintures se construisent quand même et peuvent remplir le disque
  qui porte aussi les bases DuckDB. L'ADR 0051 D-4 écrit que rien ne se construit quand l'espace libre passerait
  sous la garde. La taille des éléments communs n'est pas dans le diff : à mesurer sur le poste (`libraries_bytes`).

### C-5 (P2, vérifié pour le code, déduit pour l'ampleur). Le plafond ne compte pas le dépôt de textures, et la place affichée non plus

- Où : `apps/go-api/internal/service/replay3d/space.go:144-149` et `commands.go:316-320`.
- Déclenchement : des matchs sur cartes Forge, dont les calques d'objets rangent leurs images dans le dépôt
  partagé. La façade le compte à part (`Usage.Textures`, « not part of any MapUsage ») ; le service additionne
  les seules cartes.
- Conséquence : le dossier dépasse le plafond réglé sans qu'aucune carte ne soit retirée, et l'onglet Jeux
  affiche moins que la place réelle (`Textures` et `Other` ne sont servis nulle part). Le plan (L3.5) écrit que
  le plafond compte le dépôt de textures ; le code et son commentaire d'en-tête disent l'inverse. Le libellé
  « Place maximale pour les fichiers 3D » promet plus que ce que le plafond tient.
- Preuve à faire : lire `Usage()` sur un dossier réel et comparer `Textures` à la somme des cartes.

### C-6 (P2, vérifié). Changer le dossier des fichiers 3D abandonne l'ancien sans le dire

- Où : `apps/go-api/internal/api/handlers/settings_replay_3d.go:102-110`, `service/replay3d/service.go:177-204`.
- Déclenchement : le joueur change `dossier` alors que des cartes sont construites.
- Conséquence : la scène se rouvre sur le nouveau dossier, vide. L'ancien garde ses cartes et ses éléments
  communs (jusqu'à plus de 20 Go), que l'application ne montre plus et ne sait plus supprimer ; les demandes en
  file restent dans l'ancien fichier de file ; les éléments communs se reconstruisent. Le commentaire dit que
  « le déplacement d'un dossier qui en contient est le fait du service des fichiers 3D » : aucun code ne déplace
  rien. Aucun texte de l'onglet Jeux ne prévient.

### C-7 (P2, vérifié). « Supprimer les fichiers » à la désactivation peut ne rien supprimer, sans message

- Où : `apps/web/src/features/settings/Replay3DDeactivate.tsx:27-37`.
- Déclenchement : une construction tourne sur une carte au moment où le joueur désactive et choisit de supprimer.
  La purge de cette carte rend 409, la boucle s'arrête à la première erreur, l'erreur ne va qu'à la console, et
  la désactivation se poursuit.
- Conséquence : les cartes restantes restent sur le disque alors que le joueur a demandé leur suppression. La
  scène étant fermée, l'onglet Jeux n'affiche plus de place occupée ni de bouton : il faut réactiver pour les
  retirer.

Conditions vérifiées qui tiennent : 9
(LevelUp ne supprime rien lui-même dans le dossier 3D : tout passe par `RemoveMap` et `RemoveMatch` de la scène,
qui valident l'identifiant, restent sous le dossier et refusent un lien, vérifié dans le fork ; une suppression
est refusée, rien n'étant retiré, quand une construction lit ces fichiers, rendu en 409 ; le plafond s'applique
après chaque construction, sans retirer la carte qui vient d'être construite, celle du rejeu ouvert ni les
éléments communs ; la garde d'espace s'applique à la demande du joueur et avant chaque construction de match, un
refus est l'état `no_space` rendu en 200 ; file et index écrits atomiquement ; la demande interrompue par un
arrêt reste au fichier et reprend ; un fichier illisible ou d'une autre version repart d'un état vide, journalisé ;
le plafond a un plancher de 1 Go ; le dossier par défaut vient de `PathResolver`, un chemin relatif est refusé ;
la purge d'un rejeu 2D emporte son fichier de causes.)

---

## Axe 5. Un titre sans `film.replay_3d`

### C-8 (P2, vérifié). La carte d'accueil « Où est installé Halo Infinite ? » s'affiche aussi sur un titre sans la capacité

- Où : `apps/web/src/features/settings/GameInstallHomeCard.tsx:16-19`, montée dans `features/home/HomePage.tsx`.
- Déclenchement : application de bureau, question jamais répondue, titre courant Halo 5.
- Conséquence : l'accueil de Halo 5 porte une carte qui propose une fonction que ce titre n'a pas. La carte ne
  lit que la capacité de déploiement, pas celle du titre.

Conditions vérifiées qui tiennent : 7
(la clé est absente pour Halo 5 et « not_exposed » pour le titre de test ; les routes `replay/3d/*` et la scène
répondent 404 pour un titre sans la capacité ; `EnqueueAuto` sort avant tout pour ce titre ; `can_view_replay_3d`
se calcule par titre courant ; le repère et le filtre des listes lisent l'index filtré par titre ; aucun test sur
le nom du titre dans le diff ; les états se dégradent en réponse propre, jamais en panique.)

---

## Axe 6. Seul / Masquer

### C-9 (P1, vérifié). Masquer un bot n'a aucun effet en 3D, et « Seul » sur un bot laisse les autres bots affichés

- Où : `apps/web/src/features/match-replay/scene3d/scene3dHostLogic.ts:50-53`.
- Déclenchement : un match avec des bots. (a) Le joueur masque un bot : la 2D le masque, la liste `hidden`
  passée à la scène ne garde que des xuid, la 3D continue de le montrer. (b) Le joueur met un bot « Seul » dans
  un match à plusieurs bots : le dernier affiché n'a pas de xuid, la liste `solo` reste vide, les autres bots
  restent affichés en 3D.
- Conséquence : la vue 3D et la mini-carte 2D posée dans son coin ne montrent pas les mêmes joueurs. Le lot L4.7
  demande les mêmes ensembles que la 2D, et les bots comptent partout.
- Cause : la façade ne nomme que des xuid (« a hide list cannot name it »). La correction passe par le fork
  (nommer un bot par son emplacement ou sa clé), donc par une décision du pilote.

Conditions vérifiées qui tiennent : 6
(les listes viennent du même état du panneau des joueurs que la 2D ; « Seul » a la même définition, tout le roster
masqué sauf un ; un élément qui nomme plusieurs joueurs est dessiné dès qu'un des siens est montré, et ce qui
n'appartient à personne reste affiché, vérifié dans `playerVisibility3d.ts` du fork ; les listes ne dépendent
pas de la présence : un joueur figé n'est pas retiré par elles ; le joueur de la fiche ouverte reçoit le contour
renforcé ; un joueur dans les deux listes est caché.)

Non vérifié : que la scène dessine bien un joueur présent mais figé. C'est du code du contributeur, à voir en
lecture à l'écran.

---

## Axe 7. Langues, couleurs, vocabulaire

### C-10 (P2, vérifié). Un texte d'échec d'export en dur, et un texte traduit sans lecteur

- Où : `apps/web/src/features/match-replay/export/useReplayExport.ts:408` et
  `features/match-replay/i18n/scene3d.i18n.ts:46`.
- Déclenchement : export vidéo en vue 3D alors que la scène n'a pas fini de charger.
- Conséquence : la fenêtre d'export affiche « scene 3D non chargee », en français sans accents, quelle que soit la
  langue. Le texte prévu pour ce cas, `exportWaitsForScene`, existe dans les deux langues et n'est lu nulle part.
  Les messages d'échec voisins sont écrits de la même façon : c'est une copie de plus d'une dette existante.

Conditions vérifiées qui tiennent : 6
(`config/locales.toml` liste fr et en ; chaque clé de `replay3d.toml` et de `settings.replay_3d.*` existe dans les
deux ; les dictionnaires web sont typés par langue, les manifests portent les deux ; aucune valeur hex ni classe
de couleur hors des palettes et de `globals.css`, recherche sur tout le diff ; le texte anglais de la scène est
journalisé, jamais affiché ; vocabulaire tenu : « haute définition », « générer ».)

---

## Axe 8. Licences et crédits

### C-11 (P1, vérifié). Les mentions livrées ne portent ni le contributeur ni les tiers de la scène

- Où : `apps/desktop/THIRD_PARTY_NOTICES.md:42-54` (seule la section Oodle est ajoutée) ; `NOTICE` à la racine
  n'est pas touché par le diff.
- Déclenchement : construire l'installateur depuis cette branche. Le paquet livre `THIRD_PARTY_NOTICES.md`,
  `NOTICE` et `LICENSE`.
- Conséquence : il manque la ligne de copyright du contributeur et ses attributions, que la clause 7(b) impose
  dans toute copie ; Basis Universal (Apache-2.0, qui demande de reprendre sa notice) ; meshoptimizer (MIT) ;
  le code porté d'Ekur (GPL-3.0-or-later) ; `bcn` (MIT) ; le portage de ww2ogg si les sons de la scène sont
  embarqués. Le dépôt ne cite le contributeur que dans `docs/ACKNOWLEDGMENTS.md`, qui n'est pas livré.
- Statut : c'est l'item R.4 du plan, encore ouvert. Il doit être fait avant la première distribution, et il
  vaut aussi pour le site hébergé si C-1 se confirme.

Conditions vérifiées qui tiennent : 5
(le décodeur Oodle GPLv3 n'est lié qu'avec l'étiquette et par `internal/scene3d` seul, deux tests ; sa mention et
sa source figurent dans les mentions du bureau ; l'ADR 0051 écrit la décision et le motif ; le `replace` vers le
fork et sa règle de retrait sont écrits dans `go.mod` et l'ADR ; le paquet web et le module Go désignent le même
commit du fork, `ff7a9a1f`, et un test le tient.)

---

## Axe 9. Règle 18 et code mort

### C-12 (P1, vérifié). `killCauses` est ajouté au document 2D servi au bureau, et personne ne l'y lit

- Où : `apps/go-api/internal/service/replay_service.go:266`, `internal/api/wire/registry_replay_service.go:48-51`.
- Déclenchement : au bureau, chaque lecture du rejeu 2D d'un match qui a un fichier de causes.
- Conséquence : la clé part dans le document de la page 2D. La scène, elle, lit ses causes dans le document
  complet de la route `replay/3d/document` (D-35), qui les ajoute de son côté. Côté web, le champ du document 2D
  n'est que recopié par `replayNormalize.ts:259`, jamais lu. La raison écrite au contrat (« Lecteur : la scène
  3D ») ne vaut plus depuis D-35. Un fichier lu et sérialisé à chaque ouverture pour rien, et un champ sans
  lecteur de production.
- Décision à prendre par le pilote : retirer l'ajout au document 2D, ou garder et écrire le lecteur.

### C-13 (P1, vérifié). Des champs d'état servis sans lecteur

- Où : `apps/go-api/internal/domain/replay_3d_state.go:69,71,94-101,104-109,113,116-118,125,137-139` et
  `internal/domain/settings_replay_3d.go:64`.
- Déclenchement : chaque lecture de l'état d'ensemble, de l'état d'un match, ou chaque libération.
- Conséquence : aucun fichier de production du web ne lit `queue[]` (ses six champs), `active_match_id`,
  `waiting_for_game` de l'état d'ensemble, `min_free_bytes`, `enabled`, le nom, la taille et la dernière ouverture
  d'une carte, `freed_bytes`, `removed_maps`, `satisfied`, `reason`, `missing_bytes`, `dossier_effectif`. Recherche
  faite sur `apps/web/src` hors tests et hors déclarations de types. La règle 18 demande un lecteur de production
  par champ servi.
- Décision à prendre par le pilote : les retirer, ou afficher la file et la liste des cartes dans l'onglet Jeux.

Conditions vérifiées qui tiennent : 4
(la règle du repère est unique et tenue par un garde ; `has_replay_3d` est lu par les listes, le bouton de rejeu
et le filtre ; aucun fichier au-dessus de 500 lignes dans le lot ; le bouchon sans étiquette est appelé par le
câblage dans les deux builds.)

---

## Axe 10. Le document de rejeu servi à l'hébergé

Aucun défaut recevable.

Conditions vérifiées qui tiennent : 5
(l'option des causes n'est posée que sous `UseGameInstall` ; sans elle le fichier n'est jamais lu ; la clé est
omise quand elle est vide ; trois tests portent « sans fichier le document ne change pas », « hors bureau rien
n'est ajouté » et « seule la clé s'ajoute » ; l'artefact stocké n'est pas touché, les causes sont un fichier à
part.) Les tests n'ont pas été lancés. Le contrat généré gagne le champ `killCauses` pour tous les profils : c'est
attendu, les octets servis à l'hébergé ne changent pas.

---

## Constat hors axe

### C-14 (P2, vérifié). « Libérer l'espace » depuis le bandeau peut vider tout le cache sans rien régler

- Où : `apps/go-api/internal/service/replay3d/space.go:209-229`,
  `apps/web/src/features/match-replay/scene3d/useReplay3dPreparation.ts:77-80`.
- Déclenchement : le disque est plein pour une autre raison que les fichiers 3D (par exemple 2 Go libres et
  3 Go de cartes). Le joueur clique « Libérer l'espace » sur le bandeau « place insuffisante ».
- Conséquence : toutes les cartes sont retirées une à une, sans confirmation, la garde refuse toujours, puis la
  demande de préparation repart et retombe sur « place insuffisante ». Le joueur a perdu ses cartes construites et
  n'a rien gagné. Le résultat `satisfied=false` existe mais n'est pas lu (C-13).

---

## Constats jetés

- Arrêt du serveur : la phase de fermeture de la scène a 5 s alors que le pire cas théorique en demande 16.
  Pas de séquence concrète qui casse quelque chose : une phase qui dépasse continue en arrière-plan.
- Débit des lectures Halo de la scène séparé de celui de la synchronisation : aucun refus du service observé.
- Calcul des causes des frags dans le processus du serveur plutôt que dans un enfant : pas de mesure mémoire.
- `slog.Warn` sans contexte dans `titleCapability` : préférence, la dette de lint est gelée.
- Marqueur 3D gardé pour un match dont le plafond a retiré la carte : c'est le comportement écrit.

## Suite proposée

1. C-3, C-4, C-9, C-11, C-12, C-13 : à corriger ou à trancher avant la fusion dans la release. C-9 et C-12
   demandent une décision (fork, contrat du document).
2. C-1, C-2, C-5 à C-8, C-10, C-14 : au backlog avec leur fichier et leur ligne.
3. Une seconde ronde n'est pas utile : aucun P0.
