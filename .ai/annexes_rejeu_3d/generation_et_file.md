# Rejeu 3D : préparation, file et parcours du joueur (L0.1)

Date : 2026-11-30. Lecture seule : aucun code, aucun build lancé. Sources lues : `internal/replayregen`
de LevelUp et ses lecteurs web (`features/_shared/replayGeneration`), la façade du fork sur la branche
d'intégration (`theater/theater.go`, `internal/server/host.go`, `internal/meshjobs/runner.go`,
`internal/store`), les deux annexes `audit_optimisations.md` et `facade_conception.md`, le journal et
les fichiers de l'application du contributeur sur le poste. Chaque point est marqué « vérifié » (relu
dans le fichier, le journal ou le disque) ou « déduit ».

## 0. Ce qui manque pour conclure

- **Taille d'une carte native : non mesurée.** Les cinq matchs construits sur le poste sont tous sur
  des cartes Forge (vérifié : fiches des cinq matchs, modules `fo08_wetland` et `fo09_academy`).
  Aucune carte native n'est sur le disque. La mesurer demande un build : je m'arrête sur ce point.
  Seul chiffre connu, celui du contributeur : jusqu'à 850 Mo en Standard et 1,4 Go en High pour
  Streets (`docs/KNOWN-ISSUES.md` du fork, vérifié pour la citation, pas pour la mesure).
- **Les fichiers du poste sont à l'ancien format (3).** Le fork est au format 7, qui range les
  textures Forge dans un dépôt commun (`variant-textures`, absent du poste). Les tailles Forge
  ci-dessous sont donc un majorant (déduit).

## 1. File côté LevelUp : borne et ordre

Constats :
- La file de la scène est en mémoire, sans borne, un build à la fois. `Prepare` en Standard range à la
  suite, dans l'ordre d'arrivée ; `Prepare` en High passe devant (vérifié : `host.go`, `Prepare` ;
  `runner.go`, `Enqueue` et `EnqueueFirst`). Elle se perd à la fermeture. Elle ne sait donc ni
  « les plus récents d'abord », ni se borner, ni reprendre.
- Deux matchs sur la même carte se rangent sur un seul build (vérifié : `enqueueLocked`).
- La file 2D de LevelUp fait ce qu'il faut : demandes dans un fichier écrit à chaque changement,
  reprise à l'ouverture, un film à la fois, doublon sans effet, plafond de 10, attente pendant une
  partie, rang servi à la page (vérifié : `demand.go`, `demand_store.go`, `demand_run.go`, `deps.go`).
- Durées lues au journal (vérifié) : calque Forge en Standard 24,7 s et 58 s ; canevas 2,8 s ; calque
  en High 54,5 s et 1 min 30 ; canevas en High 8,1 s et 13,7 s. Carte native : 2 min en Standard,
  8 min en High selon le contributeur. 17 matchs d'affilée : 37 min et 8 Go de mémoire en pointe
  (mesure du contributeur).

Recommandation :
1. LevelUp tient sa propre file, sur le modèle de la file 2D : un fichier dans le dossier 3D, relu à
   l'ouverture. Elle donne les matchs à la scène **un par un** : le suivant part quand le précédent
   est prêt ou en échec. C'est le seul moyen de tenir l'ordre, la borne et la pause.
2. Borne : **10 matchs** en préparation automatique, les plus récents d'abord. Un onzième match
   pousse le plus ancien hors de la file ; ce match se préparera à son ouverture. Dix matchs font au
   pire environ 22 min (déduit de 37 min pour 17).
3. Une demande du joueur (ouverture d'un rejeu, bouton de haute définition) passe devant tout le
   reste et ne compte pas dans la borne.
4. `Register` (lectures auprès du service Halo) se fait quand le match arrive en tête de file, pas à
   la synchronisation : un match sorti de la file ne coûte aucune lecture (déduit).

## 2. Pendant une partie

Constats : la scène n'a pas de pause. Un build lancé ne s'arrête que par annulation (vérifié :
`runner.go`). La file 2D attend la fin de la partie par une sonde relue à intervalle fixe (vérifié :
`service.go`, `waitTurn`).

Recommandation : même règle que la 2D, avec la même sonde.
- Partie en cours : la file automatique ne donne aucun nouveau match à la scène. Le build déjà lancé
  va à son terme (une minute en Forge, deux sur une carte native).
- La file repart à la fermeture du jeu.
- Une demande du joueur passe quand même, en Standard comme en haute définition.

## 3. Disque : plafond 20 Go, garde de 10 Go libres

Mesures sur le poste (vérifié, tailles des fichiers) :

| Quoi | Taille |
|---|---|
| Match Forge en Standard (canevas + calque), cinq matchs | 72 à 203 Mo, moyenne 116 Mo |
| Le même en haute définition, en plus | 218 à 303 Mo |
| Copie du calque dans `variant-cache` | 150 Mo pour un calque (doublon du fichier du match) |
| Bibliothèques communes (armes 527, bras 1 134, armures 690, peintures 178, divers 15) | 2,5 Go |
| Dossier entier : bibliothèques + cinq matchs | 4,3 Go |
| Carte native | non mesurée ; 850 Mo et 1,4 Go selon le contributeur |

Lecture : 20 Go tiennent environ 170 matchs Forge en Standard, ou une vingtaine de cartes natives au
pire (déduit). Le disque du poste a 277 Go libres (vérifié).

Recommandation :
1. Plafond de 20 Go sur les cartes et les calques seulement. Les bibliothèques (2,5 Go) s'affichent à
   part et ne sont jamais supprimées (D-11).
2. Garde : avant de donner un match à la scène, LevelUp exige 10 Go libres après une construction
   estimée à **1 Go en Standard et 1,5 Go en haute définition** (le pire chiffre connu). À resserrer
   quand une carte native sera mesurée. Règles déjà écrites : `analysis/replay3dcache`
   (`CheckFreeSpace`, `PlanEviction`), vérifié sur la branche `feat/rejeu-3d`.
3. Au-dessus du plafond : suppression des cartes ouvertes il y a le plus longtemps. Jamais la carte du
   rejeu ouvert, jamais un build en cours.
4. La façade ne sait ni mesurer ni supprimer (vérifié : sept fonctions, aucune des deux). Elle ne sait
   pas non plus annuler un calque, ni un build en attente, ni dire où en sont les bibliothèques
   (vérifié : la route d'annulation ne vise que la carte en cours ; `PrepareLibraries` ne rend rien).
   À ajouter au paquet `theater` du fork :

```go
// Usage est la place occupée sous Config.DataDir, en octets.
type Usage struct {
    Libraries int64      // bibliothèques communes
    Maps      []MapUsage // une entrée par carte construite
    Other     int64      // dépôts partagés que la façade n'attribue à aucune carte
}

// MapUsage est la place d'une carte et des calques de ses matchs, toutes qualités.
type MapUsage struct {
    MapKey   string   // clé de la carte dans le dossier de la scène
    Bytes    int64
    MatchIDs []string // matchs enregistrés sur cette carte
}

func (h *Host) Usage() (Usage, error)

// RemoveMatch retire les fichiers construits et enregistrés d'un match. La carte reste.
func (h *Host) RemoveMatch(matchID string) (freed int64, err error)

// RemoveMap retire une carte, les calques de ses matchs et leurs copies partagées.
// ErrBuilding quand un build de cette carte est en cours.
func (h *Host) RemoveMap(mapKey string) (freed int64, err error)

// Cancel retire de la file ou arrête les builds du match à cette qualité, carte et calque.
func (h *Host) Cancel(matchID string, q Quality) Status

// LibrariesStatus est l'état d'ensemble des bibliothèques communes.
func (h *Host) LibrariesStatus() Status

var ErrBuilding = errors.New("theater: a build of this map is running")
```

Les deux premières sont celles de la question 3. `Cancel` et `LibrariesStatus` viennent des états
« annulation » et « première activation » du parcours : sans elles, ces deux états ne se pilotent pas.

## 4. Sens du repère « rejeu 3D » et index

Constats : rien ne dit d'avance si une carte est prise en charge. On le sait après `Register`, qui
nomme la carte ou échoue (vérifié : `host.go`). Les échecs de build ne sont gardés qu'en mémoire par
la scène (vérifié : `runner.go`) : après un redémarrage, un match en échec se lit « absent ».

Recommandation :
- **Sens du repère** : « ce match s'ouvre en 3D ». Il s'affiche quand le rejeu 2D existe ET que la
  scène a reconnu la carte du match, sans échec définitif. Il reste affiché quand le plafond a
  supprimé la carte : elle se régénère à l'ouverture (règle D-13).
- Un match ancien, jamais passé par la file, n'a pas le repère. Sa page propose « Générer le rejeu
  3D ». Le repère n'annonce donc jamais une 3D qui échouerait.
- **Index** : un fichier dans le dossier 3D, tenu en mémoire, écrit par le service seul, de façon
  atomique. Par match : clé de carte, dernier état connu par qualité (reconnu, prêt, échec et sa
  raison), taille, date de dernière ouverture. Listes et filtre lisent la mémoire : aucun accès disque
  par ligne, aucune écriture en base.
- L'index garde les échecs, que la scène oublie. À l'ouverture, LevelUp rapproche l'index de `Usage()`.

## 5. Parcours du joueur, état par état

Emplacement : le bandeau de la vue 3D, à la place de la scène dans la page de rejeu. La vue 2D reste
utilisable dans tous les états. Routes : celles de L3.7, plus une route d'annulation.
Abréviations : `state` = `GET /players/{slug}/matches/{id}/replay/3d/state` ; `prepare` =
`POST …/replay/3d/prepare` ; `cancel` = `POST …/replay/3d/cancel` (à ajouter) ; `bureau` =
`GET /desktop/replay-3d/state` ; `purge` = `POST /desktop/replay-3d/purge`.

| # | État | Ce que la page affiche (texte exact) | Ce que le joueur peut faire | Appel |
|---|---|---|---|---|
| 1 | Première activation | Onglet Jeux, avant : « Le rejeu 3D lit les fichiers de Halo Infinite installés sur ce poste. Première préparation : environ 3 Go et une dizaine de minutes. Le rejeu 2D reste disponible. » Bouton « Activer le rejeu 3D ». Pendant : « Préparation des éléments communs : 42 % » | Activer, puis continuer à utiliser l'application ; désactiver | réglage du lot 2, `PrepareLibraries`, `LibrariesStatus` ; `bureau` |
| 2 | Match en file | « Rejeu 3D en file d'attente : position 3. » Sous le texte : « La vue 2D reste disponible. » | « Générer maintenant » (passe devant), « Retirer de la file » | `state` ; `prepare` ; `cancel` |
| 3 | En construction | « Génération du rejeu 3D : 64 % ». Avant le premier pourcentage : « Préparation des données du match… » | « Annuler » ; quitter la page sans rien perdre | `state` (lit `Status`) ; `cancel` |
| 4 | Prêt | La scène s'affiche. Notification si le joueur avait demandé le match et quitté la page : « Rejeu 3D prêt : {carte}, {mode}. » | Regarder ; « Passer en haute définition » | montage de la scène ; `state` |
| 5 | Périmé | « Ce rejeu 3D date d'une version précédente. Il se régénère avant de s'ouvrir. » puis la barre de l'état 3 | Rien à faire : la régénération part à l'ouverture ; « Annuler » | `state` rend `outdated`, `prepare` |
| 6 | Échec | Réessayable : « La génération du rejeu 3D a échoué. » Définitif : « Cette carte n'a pas de rejeu 3D pour l'instant. » | « Réessayer » dans le premier cas ; rien dans le second | `state` ; `prepare` |
| 7 | Place insuffisante | « Place insuffisante pour générer ce rejeu 3D : il manque 2,4 Go sur le disque. » | « Libérer l'espace », « Changer de dossier » (ouvre l'onglet Jeux) | `state` ; `purge` |
| 8 | Application fermée pendant une construction | À la réouverture, même page : état 2 ou 3, depuis le début du match interrompu. Aucun message d'erreur. | Comme les états 2 et 3 | file relue à l'ouverture, `Register` puis `Prepare` |
| 9 | Demande en haute définition | Bouton « Passer en haute définition ». Après le clic, la scène reste affichée en qualité standard, avec « Haute définition : 30 % ». À la fin, la scène se met à jour sans recharger. | Continuer à regarder ; « Annuler la haute définition » | `prepare {quality: high}` ; `state` ; `cancel {quality: high}` |
| 10 | Annulation | « Génération annulée. » puis retour au bouton « Générer le rejeu 3D » | « Générer le rejeu 3D » | `cancel` (façade : `Cancel`) ; `prepare` |

Précisions :
- État 1 : durée déduite. Le journal montre 1 min 57 pour les armes seules ; un commentaire du fork
  parle de dix minutes pour l'ensemble. Place : 2,5 Go mesurés. Les deux chiffres se resserrent à la
  première activation réelle, lue au journal.
- État 3 : pendant une partie, pour un match de la file automatique, le texte de l'état 2 devient
  « En attente de la fin de la partie. » (même phrase que la 2D).
- État 5 : la scène ne dit « périmé » que pour un fichier à un ancien format, donc après une mise à
  jour de LevelUp qui monte la scène (vérifié : `jobModuleOutdated`, `glbFormatCurrent`). Après une
  mise à jour du jeu, les matchs suivants portent un nouveau numéro de build et se construisent à
  neuf ; les anciens fichiers restent lus comme prêts (vérifié pour la clé du calque, déduit pour la
  suite). Le titre « périmé après une mise à jour du jeu » du plan ne correspond donc à aucun état
  distinct : le texte parle de « version précédente », sans nommer le jeu.
- État 6, échec définitif : `Register` ne reconnaît pas la carte, ou les fichiers du jeu sont absents.
  Dans ce second cas le texte est « Fichiers de Halo Infinite introuvables : vérifier le dossier du jeu
  dans l'onglet Jeux. »
- État 8 : la scène arrête le build en cours à la fermeture ; les fichiers temporaires sont écrits à
  part puis renommés (vérifié : `mapmesh.go`). Le ménage des temporaires n'est lancé que par
  `PrepareLibraries` (vérifié : `serve_startup.go`) : à appeler à chaque ouverture, pas seulement à
  l'activation.
- État 9 : le mot « High » du contributeur devient « haute définition » à l'écran.

## 6. Site hébergé

Constat : sans l'étiquette de build, un bouchon rend « indisponible » (D-30).

Recommandation :
- Listes, tuiles, filtre de l'Explorer : rien. Ni repère, ni filtre.
- Page de rejeu : à l'endroit du bouton de la vue 3D, une ligne inactive « Vue 3D : dans
  l'application de bureau », avec un lien vers la page de téléchargement.
- Le web lit une capacité de `/bootstrap` (ADR 0044), jamais le profil de déploiement. Capacité à
  faux : aucune route 3D n'est appelée.

## 7. Forme des réponses d'état

État d'un match, une entrée par qualité :

```
{ "standard": Q, "high": Q }
Q = {
  "state":            "unavailable | absent | queued | building | ready | outdated | failed | no_space",
  "position":         3,      // rang dans la file de LevelUp, 1 = le suivant ; 0 hors file
  "step":             "registering | building",   // état building seulement
  "progress":         0.64,   // 0 à 1, étape building seulement
  "waiting_for_game": false,
  "reason":           "map_unknown | game_files_missing | build_failed",   // état failed
  "retryable":        true,   // état failed
  "missing_bytes":    0       // état no_space
}
```

État du bureau : `enabled`, `libraries` (`state`, `progress`), `queue_length`, `active_match_id`,
`waiting_for_game`, `maps_bytes`, `libraries_bytes`, `cap_bytes`, `free_bytes`.

- **Rang** : oui, calculé par LevelUp sur sa file. La scène n'en rend pas (vérifié : `Status` porte
  état, fraction et erreur, rien d'autre).
- **Étape** : deux, tenues par LevelUp : préparation des données (`Register`), puis construction. La
  scène ne rend pas ses propres étapes par la façade.
- **Pourcentage** : oui, celui de la scène : moyenne de la carte et du calque (vérifié :
  `aggregateStatus`). Il peut rester bas puis sauter quand la carte est déjà prête.
- **Durée estimée** : non. Les builds mesurés vont de 2,8 s à 1 min 30 en Forge, et jusqu'à 8 min
  pour une carte native selon le contributeur ; le format a changé depuis ces mesures. Un chiffre
  affiché serait faux une fois sur deux. Seule la première activation annonce une durée, en ordre de
  grandeur.
- `no_space` et `position` sont posés par LevelUp, jamais par la scène. Lecture par la page toutes les
  2 s tant qu'un état bouge, puis arrêt (cadence de la page du contributeur, selon l'audit).
- Types dans `internal/domain`, libellés dans les dictionnaires de la feature, dans chaque langue.

## 8. Ce qui revient au user

1. Mesurer une carte native : un build, une carte, à annoncer avant. Sans elle, la garde d'espace
   reste sur le chiffre du contributeur.
2. Sens du repère : « s'ouvre en 3D, carte reconnue » (recommandé) ou « prêt tout de suite ».
3. Site hébergé : la ligne qui renvoie au bureau (recommandé) ou rien.
4. Façade : `Cancel` et `LibrariesStatus` en plus de la mesure et des deux retraits prévus. Accord
   à donner pour la piste PR.
5. Libellé « haute définition » pour le « High » du contributeur.
