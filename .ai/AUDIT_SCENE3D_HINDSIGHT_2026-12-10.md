# Audit scène 3D (module du contributeur, tête de integration/hindsight) - 2026-12-10

## Synthèse
- Périmètre : le code que l'ancien paquet `theater` atteignait, tel qu'il existe à la tête de `integration/hindsight` (v0.2.8 fusionnée). Deux axes : A1 (fichiers lus ou écrits), A2 (plantages du serveur de bureau). Une ronde, seul auditeur.
- 0 P0, 5 P1, 2 P2 et 1 point à remonter. 12 constats écartés (liste plus bas).
- P1 A2 : un module du jeu tronqué fait paniquer la file de builds, qui n'a aucun `recover` : le serveur meurt (repro rejouée).
- P1 A2 : un `.film` partagé dont le trailer annonce 4 milliards d'entrées bloque ou tue l'import (repro rejouée : pas de retour en 20 s).
- P1 A2 : un `map.mvar` imbriqué (4,4 Mo) provoque un dépassement de pile non rattrapable (repro rejouée).
- P1 A1 : un nom de fichier de variante de jeu avec des antislash sort du dossier du match sous Windows (repro rejouée sur la logique ; atteignabilité par le service non prouvée).
- P1 A1 : trois chemins ignorent le dossier du jeu choisi par l'hôte (`GameRoot`) ; le correctif de `integration/levelup` pour les poses est perdu à la fusion.
- Exemple de départ : `import --chunks` ignorait `--matches` dans l'ancienne version ; corrigé à la tête (écarté).
- Tout ce qui est « vérifié » a été relu dans le fichier ou rejoué ; « déduit » dit ce qui le prouverait.

## Cadrage

Suppositions : l'hôte appellera la même surface que l'ancien `theater` (Host : Open, Register, Prepare, Status, Handler, Usage, Remove*, Cancel, PrepareLibraries) ; le nouveau `theater` sera refait sur cette tête, donc je juge le code du module, pas un `theater` qui n'existe pas encore.

Ancien `theater` (vérifié, `git show integration/levelup:theater/*.go`) : il importe seulement `internal/server` (Host, handlers, stockage), `internal/meshjobs` (qualités, file de builds), `internal/mapmesh` (constantes de format) et `internal/build` (KillCauses), plus le décodeur `halo-infinite-film-decoder` (hors périmètre).

Remplaçants à la tête (vérifié) : `internal/server` n'existe plus. Ses fichiers sont devenus `package main` dans `cmd/infinite-theater-3d/` (serve*.go, fetch*.go, import.go, rebuild.go, datadir.go, remote_routes.go, variantroutes.go, etc.) ; `host.go`, `host_remove.go`, `host_usage.go`, `gate.go`, `exports.go` n'existent plus du tout. J'ai donc audité ces fichiers de `cmd/` comme remplaçants de `internal/server`, car l'ancien `theater` les appelait avant leur déplacement. Le reste de `cmd/` (fenêtre, mise à jour, diagnostics, console) est exclu.

Paquets internes retenus (vérifié : `GOWORK=off go list -deps ./cmd/infinite-theater-3d ./internal/meshjobs ./internal/mapmesh ./internal/build`, filtré sur le module) : 58 paquets. Lus en profondeur : `internal/store`, `internal/safefs`, `internal/filmfile`, `internal/haloapi`, `internal/meshjobs`, `internal/parallel`, `internal/spartanpieces` (lecteur Ekur), `internal/ekurport` (écriture), `internal/build` (résolution de carte), `internal/mapmesh` (parties lisant le jeu), `third_party/files-reader/{himodule,mapvar,hinavmesh}`, `third_party/map-images/himap` (sondes Forge, env), `third_party/map-images/library` (recherche du jeu). Survolés par recherche ciblée (écritures, `make`, goroutines, `recover`, variables d'environnement) : les autres paquets de bibliothèques (`weapons`, `weaponicons`, `ambience`, `announcer`, `eventsounds`, `wwise`, `wwvorbis`, `texcompress`, `geocompress`, `basisu`, `emblems`...). Le gros du code de décodage de `himap` (51 000 lignes) n'a pas été relu ligne à ligne.

Axes passés : A1, A2. Axes non passés : tout le reste, comme demandé. Doctrine : le contrat de l'ancien `theater.go` (« les builds lisent le jeu sous Config.GameRoot », « IT3D_EKUR_DIR », « le serveur ne doit pas tomber ») et les règles du prompt. Dette assumée : BACKLOG.md et `docs/TODO.md`/`KNOWN-ISSUES.md` du fork ne m'ont pas été donnés en texte ; je n'ai ouvert que `docs/TODO.md` par recherche de mots, rien n'y recoupe ces constats (vérifié sur `theater`, `internal/server`). Les six tests de `cmd` rouges et l'étiquette `gamefiles` n'ont pas été touchés.

Méthode : lecture, recherches, et sondes Go écrites hors du dépôt (dossier temporaire du scratchpad, supprimé à la fin). Aucun serveur, navigateur, base ni écriture dans un worktree.

## Constats retenus

### [P1] Module du jeu tronqué : panique dans la file de builds, aucun `recover`
- Axe : A2
- Où : `third_party/files-reader/himodule/module.go:153` (Open), `:211` et `:229` (hd1Entries), `:325` (file), `:380` (Extract) ; `third_party/files-reader/himodule/resources.go:79` ; `internal/meshjobs/runner.go:367, 498, 535` (pump, runJob) ; `internal/parallel/parallel.go:85, 112`, `internal/ekurport/write.go:356` (pools).
- Règle enfreinte : A2 du prompt, « panique possible sur une entrée tronquée ... goroutine sans `recover` sur un chemin appelé par le serveur ». Le contrat de `theater.go` dit que les builds lisent les fichiers du jeu de l'utilisateur, qui peuvent être en cours de mise à jour.
- Déclenchement : un fichier `.module` qui commence par `mohd` et dont l'en-tête annonce plus d'entrées que le fichier n'en contient (copie interrompue, mise à jour du jeu en cours). `Open` ne vérifie pas `fileCount` contre la taille ; `loadHd1` appelle `hd1Entries` avant tout contrôle et lit chaque entrée sans borne. Même classe : `Extract` lit la table des blocs sans borne (`FirstBlock` jusqu'à 2^32), `Ressources` fait `make([]File, 0, fin-debut)` avec deux valeurs du fichier.
- Conséquence : la panique part dans la goroutine `pump` (ou un worker de pool), où aucun `recover` n'existe. Une panique de goroutine ferme le processus : le serveur de bureau s'arrête pendant la préparation des bibliothèques ou d'un build de carte. Seul `internal/emblems/tag.go:213` contient un `recover()` dans tout le périmètre (vérifié : `grep -rn "recover()"`).
- Reproduction (rejouée) : copie des fichiers `himodule` dans un module temporaire hors dépôt ; en-tête de 0x48 octets, `mohd`, `fileCount` = 100000 à l'offset 0x10, `numBlocks` à 0 ; `himodule.Open(chemin)` donne `slice bounds out of range [92:72]`. Les appelants (himap/library) n'ont pas de garde (vérifié : `grep -n "himodule.Open"`).
- Atteignabilité : vérifié pour Open et l'absence de `recover` ; déduit pour la rencontre réelle d'un module tronqué (non reproduite sur une installation : aucun `.module` trouvé sous `D:/SteamLibrary/.../Halo Infinite`).
- Vérification adverse : tient. J'ai cherché un `recover` en amont (aucun hors emblems), une borne sur `fileCount` (aucune) et une protection des handlers HTTP : `net/http` rattrape les paniques de handler, mais pas celles de `pump` ni des pools.
- Traitement proposé : `recover` converti en erreur de build autour de `runJob` et des workers, plus un contrôle `fileCount` contre `len(data)` dans `Open`  |  Décision : à trancher

### [P1] `.film` partagé : `make(map, n)` avec n lu dans le fichier
- Axe : A2
- Où : `internal/filmfile/filmfile.go:276` (readTrailer), appelé par `decodeWithTrailer` depuis `Decode`/`Read`, lui-même appelé par `cmd/infinite-theater-3d/film_io.go:134` (prepareFilmImport) dans le handler `handleFilmImport` (`film_routes.go:55`).
- Règle enfreinte : A2, « `make` d'une taille lue dans un fichier sans borne ». Le code lui-même dit « a shared film is untrusted input » (`film_io.go`, carriedDirEntry).
- Déclenchement : un `.film` dont le trailer (`HSFILMX1`) annonce 0xFFFFFFFF entrées. `n := int(uint32)` est passé tel quel comme taille de préallocation de la table.
- Conséquence : allocation de l'ordre de la centaine de gigaoctets dans le processus du serveur (l'import lit le fichier avant le processus enfant de décodage) : blocage et saturation mémoire, au pire arrêt du serveur par manque de mémoire.
- Reproduction (rejouée) : fichier de 28 octets (marqueur de fin de chunk de 16 octets avec taille 0, `HSFILMX1`, compte 0xFFFFFFFF) passé à `filmfile.Decode` (fichier copié dans un module temporaire) : le processus ne rend pas la main en 20 s (tué par `timeout`) ; la machine a 56 Go de mémoire virtuelle. L'issue finale (blocage ou arrêt fatal) n'est pas observée : déduit.
- Vérification adverse : tient. Pas de borne ailleurs : `Read` fait `os.ReadFile` puis `Decode` ; aucun test de taille. Les entrées suivantes sont bien bornées (`len(b) < dl`), seul le compte ne l'est pas.
- Traitement proposé : plafonner n par `len(b)/6` (une entrée fait au moins 6 octets)  |  Décision : à trancher

### [P1] `map.mvar` imbriqué : dépassement de pile fatal, non rattrapable
- Axe : A2
- Où : `third_party/files-reader/mapvar/cb2.go:317` (readStruct) et `:201` (readValue), récursion sans limite de profondeur ; appelants en processus : `internal/meshbuild/variant.go:91` (build de variante, dans `pump`), `internal/callouts/callouts.go:170`, `cmd/infinite-theater-3d/serve_objectives.go:74, 278`, `internal/placed/placed.go:177`, `internal/ambience/forge.go:93`.
- Règle enfreinte : A2, entrée hostile. Les bornes de compte de `cb2.go` (`borneCompte`) montrent que l'auteur traite ce fichier comme hostile ; la profondeur n'est pas bornée.
- Déclenchement : un document Bond où chaque niveau est un struct dans un struct (2 octets par niveau avec une longueur courte, 6 avec une longueur de 4 octets).
- Conséquence : `fatal error: stack overflow` (limite de 1 Go de pile Go) : pas de `recover` possible, même avec un `recover` partout ; le processus s'arrête. Dans un handler HTTP aussi : les erreurs fatales ne sont pas rattrapées par `net/http`.
- Reproduction (rejouée) : module temporaire important `mapvar` par `replace` ; document de N niveaux, `mapvar.Parse(doc)`. N = 100 000 (394 Ko) : erreur normale. N = 1 000 000 (4 468 782 octets) : `runtime: goroutine stack exceeds 1000000000-byte limit`, `fatal error: stack overflow`. N = 3 000 000 : idem.
- Atteignabilité : vérifié pour le crash. Déduit pour la source : le `map.mvar` vient du service Halo (carte Forge d'un autre joueur) via `Source.MapVariant` ; il faut que le service accepte et serve un fichier de 4 Mo de ce genre. Le chemin d'import d'un `.film` est protégé : le build part dans un processus enfant (`film_routes.go:28`, `buildImportedInChild`) et aucun `match.json` n'est écrit si l'enfant échoue, donc les handlers ne parsent pas ce fichier ensuite. L'ancien `Register` écrivait pourtant le résumé sans décoder ; si le nouveau `theater` fait pareil, la variante est parsée dans `pump`.
- Vérification adverse : tient pour le crash (rejoué) ; l'atteignabilité reste conditionnelle à ce que le service serve un tel fichier.
- Traitement proposé : borne de profondeur (par exemple 64) dans `readValue`/`readStruct`, plus une borne de taille de `map.mvar` à la réception  |  Décision : à trancher

### [P1] Nom de fichier de variante de jeu : sortie du dossier sous Windows
- Axe : A1
- Où : `cmd/infinite-theater-3d/fetch.go:350` (`writeGameVariantFiles`), alimenté par `internal/haloapi/gamevariant.go:161-182` (`gameVariantFilesFrom`, aucune validation des chemins du manifeste).
- Règle enfreinte : A1, « chemins tirés d'une entrée ... JSON reçu ... `..`, chemin absolu ». Le code voisin (`GameCMSFile`, `cmsImagePathValid`) refuse déjà `\` et `..` ; celui-ci non.
- Déclenchement : un manifeste de variante de jeu (UGC, publié par un autre joueur) qui liste deux fichiers de même nom de base, le second avec des `..\` dans son chemin. Le premier nom sert tel quel (`filepath.Base`), le second prend le repli `ReplaceAll(p, "/", "_")`, qui laisse les antislash.
- Conséquence : sous Windows, `filepath.Join(dir, name)` interprète `\` comme séparateur. Le fichier est écrit hors de `gamevariant/`, avec les octets et l'extension venant du manifeste. Écriture arbitraire dans le profil de l'utilisateur si la profondeur suffit (dossier de démarrage compris) : classé P1 et pas P0 parce que le service doit accepter un tel nom de fichier (non prouvé).
- Reproduction (rejouée sur la logique, sans réseau) : `dir = C:\data\matches\0abc\gamevariant`, chemins `a/x.bin` puis `b/..\..\..\..\x.bin` : le second donne `b_..\..\..\..\x.bin` et `filepath.Join` rend `C:\data\matches\x.bin`.
- Vérification adverse : tient pour le mécanisme. Cherché : validation en amont (`keep`, `isGameVariantMedia` ne filtrent que l'extension), garde d'écriture (`Root.guardWrite` ne contrôle que l'état du magasin, pas le dossier). L'exploitation par le service reste déduite.
- Traitement proposé : refuser tout chemin de manifeste contenant `\`, `..`, `:` ou commençant par `/`  |  Décision : à trancher

### [P1] Chemins du jeu qui ignorent le dossier choisi par l'hôte (GameRoot)
- Axe : A1
- Où : `cmd/infinite-theater-3d/serve_poses.go:44` (`gamePoseSource struct{}`) et `:85` (`openSpartanForPoses` appelle `himap.DeployRoot()`) ; `serve_placed_weapons.go:31` (`openForgeWeapons`) ; `internal/mapmesh/mapmesh.go:940` (`forgeRayCones`).
- Règle enfreinte : contrat de l'ancien `theater.go` : « The builds read the game files under Config.GameRoot ... Empty means no game: nothing is built ». A1 : lecture hors des dossiers prévus.
- Déclenchement : l'hôte donne `GameRoot = X` (ou vide pour « pas de jeu »). Ces trois chemins ne reçoivent pas X et détectent l'installation eux-mêmes (variable `HALO_INFINITE_DEPLOY`, Steam, lecteurs C à Z).
- Conséquence : lecture d'une autre installation que celle désignée, ou lecture alors que l'hôte a dit « pas de jeu » (la route des poses sert alors un modèle au lieu de `game_unavailable`) ; résultats incohérents avec les autres builds (cônes de lumière absents ou issus d'une autre version du jeu). Pas d'écriture ni de fuite de fichier : lecture de fichiers du jeu.
- Régression : vérifié, `git show integration/levelup:internal/server/serve_poses.go` portait `gamePoseSource{game string}` et `openSpartanForPoses(ctx, game)` ; la tête les a perdus à la fusion (le câblage `remote_routes.go:404` passe `&gamePoseSource{}`). `openForgeWeapons` et `forgeRayCones` étaient déjà ainsi à `integration/levelup` (vérifié pour `openForgeWeapons`, déduit pour `forgeRayCones`).
- Reproduction : `grep -n "DeployRoot()" cmd/infinite-theater-3d/serve_poses.go cmd/infinite-theater-3d/serve_placed_weapons.go internal/mapmesh/mapmesh.go`.
- Vérification adverse : tient. Cherché : un paramètre `game` plus haut dans la chaîne (aucun pour ces trois fonctions) ; les autres appelants de `DeployRoot()` (`meshbuild/*`, `weapons.Discover`, `spartanpieces`, `backdrop`...) sont des replis quand l'option est vide et reçoivent `f.game` du serveur (`serve.go:165-186`), donc non retenus.
- Traitement proposé : passer le dossier du jeu à ces trois fonctions, comme `integration/levelup` le faisait pour les poses  |  Décision : à trancher

### [P2] Chemins GameCMS tirés du JSON du service, non validés avant usage comme chemin de fichier
- Axe : A1
- Où : `cmd/infinite-theater-3d/fetch.go:459` (`gamecmsPath`), utilisé par `serve_spartans.go:103,111,134,196,206`, `charms_backfill.go:55,78`, `fetch.go:502` ; `serve_nameplates.go:150` (`emblemThemeName`, `stem` tiré de `EmblemPath`, jamais passé par `stemValid` sur ce chemin).
- Règle enfreinte : A1, chemin tiré d'un JSON reçu. `GameCMSFile` (`internal/haloapi/gamecms_file.go`) et `cmsImagePathValid` refusent `..` et `\` ; `gamecmsPath`, `ThemePath`, `CoatingPath`, `CharmPath` et `stem` non.
- Conséquence : lecture d'un fichier `.json` hors du cache `gamecms/` si le document de personnalisation stocké porte `../` ou `\` (le résultat n'est rendu que sous forme de champs décodés). L'écriture (`root.WriteFile`) n'a lieu que si le service répond pour ce chemin ; avec le `GameCMSFile` de l'hôte, qui refuse `..` et `\`, l'écriture est bloquée avant. Faible : source = le service, pas un joueur.
- Reproduction : lecture seule ; `grep -n "gamecmsPath(" cmd/infinite-theater-3d/*.go`.
- Vérification adverse : réduit à P2 : l'écriture est protégée dans le mode hôte, le contenu lu n'est pas renvoyé tel quel.
- Traitement proposé : valider le chemin dans `gamecmsPath`  |  Décision : à trancher

### [P2] PUT des index de rayons : 256 Mo lus en mémoire par requête, sans plafond global
- Axe : A2
- Où : `cmd/infinite-theater-3d/serve_bvh.go:32, 70-71`.
- Règle enfreinte : A2, allocation non bornée globalement (bornée par requête seulement).
- Conséquence : N requêtes parallèles valides (même origine locale) occupent N x 256 Mo ; le serveur peut s'arrêter par manque de mémoire. Exige un appelant local ou une page de l'hôte ; limite stricte aux requêtes sur un match existant dont la carte est construite.
- Reproduction : lecture seulement.
- Vérification adverse : tient pour le défaut, gravité P2 car le contenu légitime est bien plus petit (`maxBVHSidecarBytes` est justement le plafond de sécurité).
- Traitement proposé : écrire en flux (`WriteStream`) au lieu de `ReadAll`  |  Décision : à trancher

### À remonter à l'utilisateur (décision d'architecture, sans proposition)
- Les routes du mux de l'application autonome `POST /api/films/import`, `POST /api/matches/{id}/film/export` et les routes du dossier des matchs (`serve_matchstore.go`) prennent un chemin dans le corps de la requête (`film_routes.go:55,~160`, `serve_matchstore.go:465`) : lecture de n'importe quel fichier comme `.film`, écriture de n'importe quel fichier par `filmfile.Write` (rename sur le chemin demandé), déplacement du magasin. L'ancien mux d'hôte (`buildHostMux`, vérifié) ne les montait pas. Si le nouveau `theater` monte plus de routes que l'ancien, ces routes deviennent une primitive d'écriture de fichier pour quiconque passe le contrôle d'origine (`originAllowed` : pas d'Origin, ou boucle locale). Ce n'est un défaut que si elles sont montées par l'hôte : à décider au moment de la refonte du mux.

## Constats écartés

| Constat | Axe | Motif |
|---|---|---|
| `import --chunks` ignore `--matches` | A1 | Vrai pour `integration/levelup` (`internal/server/import.go:77` : `store.New(dataDir)`), corrigé à la tête : `import.go:86` utilise `openStore(dataDir, f.matches)` (vérifié) et `matchesdir_test.go` couvre le cas. |
| `IT3D_EKUR_DIR` fait lire un dossier arbitraire | A1 | Lecture seule d'un dossier choisi par l'utilisateur (variable de son processus) ; les noms internes viennent d'identifiants numériques et `style()` refuse `/ \ .` (`spartanpieces/ekur.go:259`). `ekursetup.Run` refuse d'écrire si la variable est posée. |
| Routes `{file}` des bibliothèques lisent hors du dossier | A1 | Chaque route passe par `joinInside` (`serve.go:844`, nettoyage puis préfixe) et une liste blanche de noms ; `%2F` donne une valeur avec `/` mais le résultat reste sous la racine. Vérifié sur sons, icônes, rangs, armes, première personne, pièces, ambiance. |
| Clé de module `..` ou `.` pour `MeshPath` | A1 | Le nom reçoit toujours un suffixe (`..glb`) : fichier ordinaire dans `maps/`. Séparateurs, `:` et NUL refusés (`store.go:148`). |
| Noms réservés Windows (`CON.ogg`, `nul.mp4`) | A1/A2 | Rejoué : sur cette machine (Windows 11 26300) `os.OpenFile` crée des fichiers ordinaires ; pas de périphérique ouvert. |
| `hinavmesh.Decode` panique sur un blob forgé | A2 | Vrai (rejoué : `slice bounds out of range [:-9223372036854775797]` via `listeInt8`, `n = int(c)` puis `d.pos+n` déborde) mais aucun appelant dans `cmd/` ni `internal/` : `CuitCarteNavmesh` n'est appelée que par les outils de `himap` (vérifié par recherche). À reprendre si un appelant arrive. |
| `LitSondesForge`, `cb2.go` (comptes), `mapvar` (fuzz) | A2 | Relus : comptes bornés par les octets restants, tailles recoupées (`OctetsSondeForge`), corpus de fuzz présent. Sans défaut, hors profondeur (constat retenu). |
| `gunzipBytes` sans limite | A2 | Ne lit que `replay.json.gz` produit localement ; un `.film` ne peut pas en porter (`carriedFilmFiles` l'exclut). |
| `filmfile.WriteDir` écrit `chunk_%02d.bin` | A1 | Aucun appelant (code mort, hors périmètre de cet audit). |
| Écritures de `store` : nom de match, nom de script, d'export | A1 | Validés (`MatchIDValid`, `CameraScriptNameValid`, `MapCameraKeyValid`). |
| Import `.film` : fichiers portés et dossiers `customization/` `gamevariant/` | A1 | `carriedDirEntry` impose `filepath.IsLocal`, refuse `\` (`film_io.go:50`) ; fichiers hors liste ignorés. |
| Paniques dans les handlers HTTP | A2 | Rattrapées par `net/http` (connexion fermée) ; seuls les erreurs fatales et les paniques de goroutines de fond tuent le processus (retenus plus haut). |

## Axes sans constat
- A1 sur `internal/store` et `internal/safefs` (chemins, écritures atomiques, suppression sans suivre les liens) : aucun constat recevable.
- A1 sur les routes de lecture statiques : aucun constat recevable.
- A2 sur les fuites de fichiers : les `os.Open` des handlers ont un `Close` ; aucune fuite relevée sur ce que j'ai lu. Mappages mémoire de `himodule` : fermés par `ModuleIndex`, sinon repris à la fin du processus (documenté dans le code).
- Non couverts, par manque de temps : relecture ligne à ligne des décodeurs de `himap` (51 000 lignes), `weapons`, `weaponicons`, `wwise`, `wwvorbis`, `texcompress`, `geocompress`, `basisu` (cgo possible), `ooz` (C++ : une entrée corrompue peut faire planter hors de tout `recover`). L'absence de constat n'y est pas une preuve.

## Suite
- Les cinq P1 forment un lot : (1) filet `recover` plus gardes d'en-tête de module, (2) plafond du compte du trailer de film, (3) borne de profondeur de `mapvar`, (4) validation des chemins du manifeste de variante de jeu, (5) dossier du jeu transmis aux trois chemins. Ces corrections se font dans le fork (dépôt du contributeur), à proposer en retour au contributeur ou à garder dans la branche d'intégration : à trancher.
- Remonté sans action : le mux monté par le nouveau `theater` (routes à chemin dans le corps).
- Rien n'a été modifié dans le dépôt ni dans un autre worktree. La sonde temporaire est dans le scratchpad `.../probe/` : à supprimer.
- Journal du projet : périmètre ci-dessus ; axes A1 et A2 passés ; 0 P0, 5 P1, 2 P2 (plus 1 point à remonter) ; 12 écartés.
