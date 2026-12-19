# Plan 8.3.1 : construction de l'installeur de bureau, plus rapide

Date : 2026-12-14. Branche : `chore/installeur-rapide`, partie de `release/v8.3.0`. Worktree :
`Downloads/Scripts/LevelUp-wt-installeur-rapide`. Contrat d'exécution : skill `plan-execution` (complément
`levelup-plan`).

## Objectif

Tester un changement sur l'application de bureau installée sans attendre une construction complète.
Critères de succès, mesurés sur le poste de développement, caches chauds :

| Cas | Avant (mesuré le 14/12) | Cible |
|---|---|---|
| Rafraîchir l'installation sans installeur (serveur et front) | 5 min 15 | moins de 30 s |
| Installeur de test, moteur seul | 5 min 15 | moins de 1 min 30 |
| Construction complète (trois livrables) | 5 min 15 | moins de 3 min 30 |

Les trois livrables de la construction complète gardent le même contenu qu'avant.

## Mesures de départ (14/12, poste de développement, caches chauds)

Front 5 s ; ffmpeg 4 s ; ressources 19 s ; serveur Go 2 s (1 min 29 à froid) ; coquille Rust 1 min 12 puis
1 min 18 (recompilée à chaque installeur) ; compression de l'installeur complet 1 min 40 ; du moteur seul 33 s.
Coquille Rust sans changement de configuration : 3 s. Sans optimisation du programme entier : 13 s, exécutable de
7,3 Mo au lieu de 6,4. Compression de l'installeur complet en `zlib` : 33 s pour 272 Mo, au lieu de 240 Mo.

## Décisions

- **D-1** (utilisateur, 14/12) : l'optimisation du programme entier de la coquille Rust est abandonnée (`lto` et
  `codegen-units` retirés du profil de release). `opt-level = "s"`, `panic = "abort"` et `strip` restent.
- **D-2** : la coquille se compile UNE fois, avec la configuration de base (`tauri build --no-bundle`), puis
  chaque installeur s'empaquette par `tauri bundle --config <fichier>`. Vérifié : à l'exécution, la coquille ne lit
  de sa configuration que `plugins.updater.pubkey`, qui est dans la configuration de base.
- **D-3** : `build-installer.ps1 -Quick` construit le seul installeur « moteur seul », compressé en `zlib`
  (`tauri.quick.conf.json`), sans archive du paquet, dans `target/release/installers-quick`. Il affiche la commande
  d'installation par-dessus l'existant et avertit si l'empreinte du paquet installé diffère de celle construite
  (il faut alors l'installeur complet). Il n'installe rien lui-même.
- **D-4** : `refresh-install.ps1` remplace, dans une installation existante, le serveur, `web\` (hors `web\titles`,
  qui appartient au paquet), `config\` et `docs\`. Le serveur porte l'empreinte du paquet INSTALLÉ. Le script
  refuse si l'application tourne depuis ce dossier ou si l'installation est absente. Il ne touche ni à la coquille,
  ni au paquet, ni aux données. Paramètre `-InstallDir` (défaut : `%LOCALAPPDATA%\Programs\LevelUp`).
- **D-5** : la CI (`release.yml`, travail `desktop-build`) appelle `build-installer.ps1` au lieu de recopier ses
  étapes. La signature se déclenche par `-SigningKey <fichier>` ou par la variable `TAURI_SIGNING_PRIVATE_KEY`
  déjà posée (voie de la CI, sur un tag seulement).
- **D-6** : le gcc de msys64 n'est ajouté au `PATH` que si aucun `gcc` n'y est déjà (poste : inchangé ; CI : son
  propre gcc, comme aujourd'hui).
- **D-7** : la compilation du serveur de bureau vit dans UN script, `apps/desktop/scripts/build-server.ps1`,
  appelé par `build-installer.ps1`, `refresh-install.ps1` et `scripts/desktop-dev.ps1`. Garde-rail :
  un test d'`archlint` refuse `-tags=scene3d` associé à `go build` dans un autre script ou workflow.
- **D-8** : le numéro de version ne bouge pas dans ce lot (geste de release).
- Réservé à l'utilisateur : la branche de destination (la 8.3.1 n'a pas encore de branche de release), la fusion.

## Blocages connus

- Le test d'installation de bout en bout (`e2e-install.ps1`) refuse de tourner sur un poste où LevelUp est
  installé : il ne se joue qu'en CI.
- `release.yml` ne se déclenche que sur `release/**` et sur un tag : le verdict de la CI sur D-5 n'arrive qu'à la
  première poussée sur une branche de release. Contournement : gates locaux G2 à G5 et relecture.

## Étapes (une seule piste, exécuteur Sonnet ; pilote : mesures, témoins, git, journal)

Effort : moyen. Chemin critique : étape 1 (tout le reste s'appuie sur le script refait).

### Étape 1 : script de construction (D-1, D-2, D-3, D-6, D-7)

- [x] 1.1 `Cargo.toml` : `lto` et `codegen-units` retirés ; commentaire de `release.yml` sur le LTO corrigé.
- [x] 1.2 `build-server.ps1` : compile le serveur (`-Out`, `-Version`, `-Fingerprint`, `-Strip`), règle D-6.
- [x] 1.3 `build-installer.ps1` : compilation unique puis `tauri bundle` par installeur ; `-Quick` ;
      signature par fichier ou par variable d'environnement.
- [x] 1.4 `tauri.quick.conf.json`.
- [x] 1.5 `scripts/desktop-dev.ps1` appelle `build-server.ps1`.
- [x] 1.6 Garde-rail d'`archlint` (D-7).

Gate : `cargo test`, `cargo clippy --all-targets -- -D warnings`, `cargo fmt --check` ; G2, G3, G4 ; test
d'`archlint` neuf vert, et rouge si on remet la ligne dans un script.

### Étape 2 : rafraîchissement sans installeur (D-4)

- [x] 2.1 `stage-bundle.ps1 -EngineOnly` : assemble le seul moteur (ni paquet, ni empreinte, ni archive).
- [x] 2.2 `refresh-install.ps1`.

Gate : G5.

### Étape 3 : CI (D-5)

- [x] 3.1 `release.yml` : le travail `desktop-build` appelle `build-installer.ps1 -SkipWeb -OutDir` ; les
      contrôles (version, empreinte du serveur, présence, signature) restent des étapes de la CI.

Gate : `go test ./internal/archlint/` vert ; le fichier YAML se lit ; relecture ligne à ligne des entrées et
sorties de chaque étape conservée. Verdict de la CI : à la première poussée sur une branche de release (report
admis : ressource externe).

### Étape 4 : commandes et documentation

- [x] 4.1 `Makefile` : `desktop-installer-quick`, `desktop-refresh`.
- [x] 4.2 `docs/COMMANDS.md` et `docs/FR/COMMANDS.md`.
- [x] 4.3 `CLAUDE.md` : les deux commandes dans « Commandes utiles ».

Gate : relecture ; `make -n desktop-installer-quick desktop-refresh`.

## Gates communs (pilote)

- **G2** construction complète : trois livrables ; la liste des fichiers de chaque installeur (7-Zip) égale celle
  des installeurs de référence du 14/12 à 19 h, noms hachés de `web\assets` mis à part ; durée relevée.
- **G3** `-Quick` : un seul installeur, même liste de fichiers que le moteur seul de G2 ; durée relevée.
- **G4** signature avec une clé jetable (`tauri signer generate`) : `.sig` de l'installeur moteur seul et de
  l'archive présents, par `-SigningKey` puis par la variable d'environnement.
- **G5** rafraîchissement sur une COPIE de l'installation (`-InstallDir`) : `check-version.sh` valide la version
  et l'empreinte du serveur posé ; les fichiers du paquet gardent leur somme ; `web\assets` égale celui du front
  compilé ; refus constaté quand l'installation est absente ; durée relevée.
- Revue adversariale : une ronde, Sonnet, sur le diff cumulé, avant la demande de fusion.

## Découvertes

- Cache Go de la CI (`setup-go`) : restauré mais jamais réenregistré, le code de LevelUp y est recompilé à
  chaque fois (3 min 39). Hors périmètre (décision de l'utilisateur, 14/12).
- Détails relevés pendant l'exécution : voir le journal.

## Journal

- 2026-12-14 : plan écrit, témoins « avant » relevés (listes de fichiers des deux installeurs de 19 h).
- 2026-12-14 : étapes 1 à 4 écrites par l'exécuteur, relues par le pilote. Gates passés dans le worktree :
  - G1 : `cargo test`, `cargo clippy --all-targets -- -D warnings`, `cargo fmt --check` verts.
  - G2 : construction complète 2 min 46 à chaud (4 min 24 dans le worktree neuf, dépendances du front à
    installer et Rust à froid) ; listes de fichiers identiques aux installeurs de référence, 3 898 fichiers pour
    le complet et 409 pour le moteur seul, noms hachés de `web\assets` mis à part ; coquille de 7,3 Mo.
  - G3 : `-Quick` en 50 s, 409 fichiers, 54 Mo ; le dossier `installers` n'est pas touché.
  - G4 : deux `.sig` (moteur seul, archive) par `-SigningKey` comme par la variable d'environnement ; `-Quick`
    avec signature refusé.
  - G5 : rafraîchissement d'une copie de l'installation en 14 s ; aucun fichier hors moteur modifié (3 514 sommes
    comparées), `web\assets` égal à celui du front compilé, `check-version.sh` valide version et empreinte, refus
    constaté sur un dossier sans installation.
  - `go test ./internal/archlint/` vert ; garde-rail neuf prouvé rouge par une ligne fautive temporaire.
  - Étape 3 : YAML relu ; verdict de la CI attendu à la fusion dans `release/v8.3.1` (report admis).
- 2026-12-14 : `make desktop-e2e` cherchait l'installeur dans un dossier que le script vide ; chemin corrigé vers
  `target/release/installers` (constat né du chantier).
- 2026-12-14 : `ci.yml` garde sa propre ligne de compilation sous l'étiquette (contrôle sans binaire livré) :
  exception datée dans le garde-rail.
- 2026-12-15 : revue adversariale (Sonnet, une ronde, lecture seule) : aucun P0 ni P1. Corrigés : le garde-rail
  lit une commande coupée par une continuation de ligne et compte `go install` ; le rafraîchissement copie tout
  sous `.refresh-new` puis échange par renommages (une copie qui échoue laisse l'installation intacte) ; phrase
  de `COMMANDS.md` sur le dossier `installers` précisée. Non retenus : gcc déjà présent sur le `PATH` préféré à
  celui de msys64 (D-6, voulu) ; secret de signature vide sur un tag (déjà refusé par une étape antérieure).
  G5 rejoué après correction : aucun écart, fichiers orphelins de `web\assets` et de `config\` retirés.
- 2026-12-15 : mesure sur copie neuve du dépôt, caches Go, cargo, npm et ffmpeg vides : installeur complet en
  13 min 51, téléchargements compris ; application de développement (serveur puis `cargo build`) en 1 min 51,
  dépendances déjà téléchargées.
- 2026-12-15 : fusionné dans `release/v8.3.1` (PR 236). CI de l'installeur verte en 15 min 30, test d'installation
  de bout en bout compris (20 min avant). Constat : le cache cargo, retrouvé sous sa clé exacte, n'est pas
  réenregistré ; avec le nouveau profil la coquille recompilait ses 314 dépendances à chaque passage (4 min 51).
  Corrigé : `Cargo.toml` entre dans la clé du cache.
- 2026-12-15 : correction du cache fusionnée (PR 237). Deux passages de la CI de l'installeur mesurés : le
  premier enregistre le cache (coquille en 4 min 56), le second le retrouve (coquille en 50 s) et dure 11 min 23
  en tout, test d'installation compris. Plan clos : tous les items sont faits, aucun report.
