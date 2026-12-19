# Dossier 3D commun aux deux serveurs — étape 0 (P.0, D-39)

Le 2026-11-30. `F:` = fork `installation-08-wt-integ` (`integration/levelup`) ; `L:` =
`LevelUp-wt-3d-integ/apps/go-api` (`feat/rejeu-3d`). Chaque fait est « vérifié » (relu, fichier:ligne) ou
« déduit ».

## Suppositions

- « Serveur de développement » : deux lancements existent. `make dev` (profil `dev`) ne peut pas ouvrir la
  scène : la capacité `UseGameInstall` est réservée au bureau (vérifié, `L:internal/config/deployment.go:357`)
  et `air` compile sans l'étiquette `scene3d` (vérifié, `apps/go-api/.air.toml:12`). `make desktop-dev` la
  compile (vérifié, `scripts/desktop-dev.ps1:57`) sur les données `%LOCALAPPDATA%\LevelUp-dev` (`:73`). Voir
  décision 1.
- Les deux serveurs peuvent lier deux versions du fork (déduit : l'application installée suit une
  release, le développement suit la branche).

## 1. Inventaire

Dossier effectif : réglage `replay_3d.dossier`, sinon `<Data>/cache/replay3d` (vérifié,
`L:internal/domain/title/roots.go:121-135`). Bureau : `dossier` vide, donc
`%LOCALAPPDATA%\LevelUp\cache\replay3d` (vérifié, `app_settings.json` du bureau). Développement : aucun fichier
3D, ni clé `replay_3d` dans `LevelUp/app_settings.json`, ni `cache/replay3d` sous `LevelUp-dev` (vérifié sur
disque) : rien à migrer de ce côté.

| Élément | Écrit par | Quand | Sur disque (bureau) | Partageable |
|---|---|---|---|---|
| `maps/<clé>.glb`, `.high.glb`, `.bvh` | scène | ouverture d'un match | vide | oui |
| `matches/<id>/` (`match.json`, stats, `map.mvar`, `variant*.glb`) | scène, `Register` puis calque | préparation | vide | oui |
| `variant-cache/`, `variant-textures/` | scène | calque d'une carte Forge | absents | oui |
| `weapons/`, `first-person/`, `spartan-pieces/` | scène | une fois | 582, 741, 740 Mo | oui |
| `ekur/`, `tools/ekur/setup.log`, `assets/` | scène | une fois | 179 Mo, 1 Ko, 6 Mo | oui |
| `levelup-queue.json`, `levelup-index.json` | LevelUp | chaque demande, chaque état | 1 Ko chacun | **non** |

Vérifié : `F:internal/store/store.go:31`, `F:internal/server/host_usage.go:53-55`,
`L:internal/service/replay3d/ledger.go:24-25`, liste et tailles lues sur disque. Total : 2,2 Go de
bibliothèques, aucune carte.

## 2. Atomicité et verrou

- Écriture d'un fichier : temporaire puis renommage, partout. Mais les cartes, calques et bibliothèques
  emploient des noms FIXES : `<sortie>.src`, `.tex`, `.tmp` (vérifié, `F:internal/mapmesh/mapmesh.go:246,255,364`,
  `weapons/write.go:38`). Seuls `store.WriteFile` et l'export des peintures prennent un nom aléatoire
  (vérifié, `store.go:245`, `ekursetup.go:154`).
- Verrou : aucun entre processus. La sérialisation est un mutex du lanceur (« process wide », vérifié,
  `F:internal/meshjobs/runner.go:3-5`) et un booléen « un hôte par processus » (`host.go:51,114`). Aucun verrou
  de fichier dans le fork (vérifié par recherche : ni `LockFileEx` ni `flock`).
- Deux processus sur la même carte : chacun la met en file si elle manque (`runner.go:398`), sans recontrôle
  avant de construire (`runner.go:522-558`). Les deux écrivent alors le même `.src` (déduit : contenu mêlé,
  renommage en échec ou fichier faux).
- La page de la scène peut demander une construction sans passer par la file de LevelUp : toutes les méthodes
  sont montées (vérifié, `L:internal/api/handlers/scene3d.go:49-51`, `F:host.go:184,190`). Le verrou doit donc
  vivre dans le lanceur du fork.
- Seul le ménage des temporaires prévoit un second serveur (6 h, vérifié, `serve_temps.go:20-24`).
- Bibliothèque périmée : renommée `<nom>.stale` au démarrage (vérifié, `serve_jobs.go:568-585`,
  `serve_startup.go:132`), sous l'autre serveur qui la sert (déduit).

## 3. Clé et version

- Carte : `maps/<module>.glb`, ou l'identifiant d'asset pour une carte Forge (vérifié, `serve_mapmesh.go:23-28`).
  Le nom ne porte aucune version ; le format est dans l'en-tête du fichier, `BuildFormat = 7`
  (`mapmesh.go:113`), comparé par ÉGALITÉ (`serve_jobs.go:153-154`). Une carte d'un autre format, plus ancien
  ou plus récent, se lit « périmée » et se reconstruit sur place.
- Conséquence (déduit) : deux versions du fork ne coexistent pas. Chaque serveur reconstruit la carte de
  l'autre, à chaque alternance.
- Bibliothèques : périmées seulement si leur schéma est INFÉRIEUR (`serve_jobs.go:291`) : l'ancien outil
  accepte celles du nouveau.
- Cache des calques : la clé contient la révision de build et le format (`variantroutes.go:102-111`) ; LevelUp
  passe la version du module (`L:internal/api/wire/replay3d.go:28`, `go.mod:23,73`). Deux versions y coexistent.

## 4. Plafond, éviction, purge

Vérifié (`L:internal/service/replay3d/space.go:92-163`) : l'ordre d'éviction lit la dernière
ouverture dans l'index du serveur, la carte ouverte est en mémoire, et chaque serveur applique son propre
plafond au dossier entier. Le refus « construction en cours » de la scène ne voit que son processus
(`F:host_remove.go:65-82`). Un serveur peut donc retirer la carte que l'autre affiche ou construit, et vider
des textures que le calque de l'autre va nommer (`host_remove.go:269-299`).

Règle proposée :

1. Dernière ouverture COMMUNE : un fichier vide par carte, `levelup-opened/<clé>`, dont la date de
   modification est rafraîchie à l'ouverture puis toutes les 10 minutes tant qu'un rejeu est ouvert. Pas de
   document partagé, donc pas d'écriture perdue.
2. Une carte ouverte depuis moins de 15 minutes, par n'importe quel serveur, n'est jamais retirée.
3. Tout retrait se fait sous le verrou de construction du dossier (section 7). Verrou tenu : rien n'est
   retiré, on réessaie après la construction suivante.
4. Plafond : voir décision 3.

## 5. Index et file

Les deux fichiers sont lus et écrits à la racine du dossier 3D (vérifié, `ledger.go:117-133,177-190`).
Dernier écrivain gagnant ; pire, la file est reprise à l'ouverture : un serveur
construirait les demandes de l'autre, avec ses jetons.

Proposition : les ranger sous la racine de données du serveur, `<Data>/replay3d-state/`, par une méthode de
`PathResolver`. Migration : à l'ouverture, si le dossier d'état est vide et que le dossier 3D porte les deux
fichiers, les y déplacer ; le premier serveur les prend, le second part de vide. Un index vide est déjà le
cas prévu (`ledger.go:116-117`, la scène reste la référence).

## 6. Déplacement

Modèle : `levelup film archive-move --to | --default [--resume]` (vérifié, `L:cmd/levelup/cmd_film.go:182-225`) :
marqueur dans la cible, copie puis renommage, origine retirée ensuite, réglage enregistré une fois tout
rangé (`L:internal/filmarchive/deplacement.go:5-16,33`). Aujourd'hui, changer `replay_3d.dossier` ne déplace
rien (vérifié, `L:internal/api/handlers/settings_replay_3d.go:102-110`).

Commande proposée : `levelup replay3d move --to D:\LevelUp\replay3d | --default | --adopt [--resume]`.
Garanties :

- scène fermée dans TOUS les serveurs : chaque hôte tient un verrou de présence du noyau dans le dossier ; la
  commande refuse si l'un est tenu, à l'origine comme à la cible ;
- cible absente ou vide ; `--adopt` rejoint un dossier 3D existant sans copier (second serveur) ;
- copie vérifiée (nombre de fichiers et tailles) sous un marqueur de reprise ; renommage direct sur un même
  volume ; aucun lien suivi ;
- file et index rangés dans le dossier d'état du serveur, jamais à la cible ;
- réglage posé à la fin seulement, origine retirée après lui.

## 7. Fork ou LevelUp

Fork (PR proposée à Jordan, portée d'abord par `integration/levelup`) : un point d'accroche
`theater.Config.BuildGate`, pris par le lanceur autour de chaque construction (cartes, calques, bibliothèques,
export des peintures, mise à l'écart d'une bibliothèque périmée), avec recontrôle « déjà prêt » une fois
obtenu ; les retraits le prennent sans attendre et rendent `ErrBuilding`. Plus l'export des constantes de
format (`BuildFormat`, `VariantRevision`). Le fork ne décide d'aucune politique.

LevelUp : le verrou (`platform/filelock`, déjà là), le verrou de présence, le dossier d'état, les
ouvertures communes, la garde de version, la commande, les réglages.

## Risques bloquants

1. Le serveur `make dev` ne peut pas ouvrir la scène (capacité et étiquette de compilation).
2. Aucun verrou entre processus, temporaires à nom fixe : construction simultanée = fichier faux.
3. Format comparé par égalité : deux versions se reconstruisent l'une l'autre.
4. File et index communs : un serveur exécute la file de l'autre ; éviction aveugle.

## Items proposés

- **P.1** — fork. `BuildGate` et export des formats. Tests : lanceur à verrou simulé ; deux lanceurs sur un
  même dossier, constructeur simulé, une seule construction ; retrait refusé verrou tenu. Sonnet, revue
  adversariale (concurrence). Dépendances : aucune.
- **P.2** — LevelUp. Dossier d'état par serveur et migration. Tests : adoption, second serveur vide, ports
  simulés. Sonnet. Dépend de la fusion de T.
- **P.3** — LevelUp. Verrou de construction et verrou de présence, branchés dans `scene3d` ; montée du fork.
  Tests : deux services sur un dossier temporaire. Sonnet. Dépend de P.1.
- **P.4** — LevelUp. Ouvertures communes, fenêtre de 15 minutes, retraits sous verrou, plafond. Tests :
  règles pures de `replay3dcache`, service à deux index. Sonnet. Dépend de P.2, P.3.
- **P.5** — LevelUp. Garde de version : tampon de format à la racine ; le serveur plus ancien se replie
  (décision 2), message dans Jeux, fr et en. Tests de service. Sonnet. Dépend de P.1.
- **P.6** — LevelUp. Commande `replay3d move`, paquet de déplacement. Tests : interruption et reprise,
  volumes distincts simulés, refus scène ouverte, `--adopt`. Sonnet. Dépend de P.2, P.3.
- **P.7** — LevelUp. ADR 0051 amendé, `COMMANDS` fr et en, revue finale (Fable), puis les
  gestes : déplacement du bureau vers `D:\LevelUp\replay3d`, `--adopt` côté développement. Dépend de tout.

## Décisions du user

1. Le serveur de développement qui fait de la 3D est-il `make desktop-dev` (recommandé, rien à changer au
   profil) ou faut-il ouvrir la capacité au profil `dev` ?
2. Versions différentes du fork : le serveur le plus ancien se replie sur son dossier privé (recommandé), ou
   on accepte que chaque serveur reconstruise les cartes de l'autre ?
3. Plafond : un par serveur, le plus petit s'imposant de fait (recommandé, aucun fichier partagé), ou une
   valeur unique rangée dans le dossier commun ?
