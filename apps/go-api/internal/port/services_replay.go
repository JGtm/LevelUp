// services_replay.go : interfaces et erreurs du rejeu 2D (artefact servi, fonds de carte, image « Vue 3D »,
// zones nommées, identités de carte, faits et oracle d'un match, cibles de lien).

package port

import (
	"context"
	"errors"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/replaydoc"
)

// ErrReplayNotAvailable est renvoyé quand aucun artefact de rejeu 2D n'existe pour le
// match : la feature s'allume par PRÉSENCE d'artefact (pas de flag global OFF « pour plus
// tard » — règle 11 projet). Le handler le mappe en 404 propre.
var ErrReplayNotAvailable = errors.New("replay: aucun artefact disponible pour ce match")

// ServedReplay est le document de rejeu SERVI, avec ce que le service sait de lui et que le document
// ne dit pas : la fraîcheur de sa cadence. Le champ est décidé par le service, rendu avec le document
// (jamais par un second appel) ; le transport ne fait que l'encoder.
type ServedReplay struct {
	replaydoc.ReplayDocument
	// CadenceStale : le pas du document n'est pas le pas de cuisson courant. Un document sans pas se lit
	// au pas historique.
	CadenceStale bool
}

// ReplayService sert l'artefact de rejeu 2D pré-construit d'un match (trajectoires
// joueurs vue du dessus, produit hors ligne par cmd/replay-build).
type ReplayService interface {
	GetReplay(ctx context.Context, matchID string) (ServedReplay, error)
	// IsAvailable dit si l'artefact du match existe, SANS le lire. La Match View
	// s'en sert pour ne poser un lien « Rejeu 2D » que là où il mène quelque part :
	// un lien vers une page vide serait pire que pas de lien.
	// Contrat : aucune erreur remontée — un artefact illisible, un titre sans rejeu
	// ou un chemin absent valent tous « pas de rejeu » (dégradation gracieuse).
	IsAvailable(ctx context.Context, matchID string) bool
	// AvailableSet liste EN UN SEUL PASSAGE tous les matchs du titre qui ont un
	// artefact. C'est la forme à utiliser dès qu'on interroge la présence de rejeu
	// pour une LISTE de matchs (tableaux Explorer/escouade, des centaines de lignes) :
	// un IsAvailable par ligne serait un os.Stat par ligne.
	// Erreur : l'appelant dégrade sur un ensemble vide (aucune colonne rejeu), jamais
	// un 500 — l'absence de rejeu n'est pas une panne de page.
	AvailableSet(ctx context.Context) (ReplayAvailability, error)
	// MapBackground retourne le CALAGE du fond de carte du match : où l'image se pose
	// dans le repère monde, celui-là même où vivent les trajectoires. Retourne
	// ErrMapBackgroundNotAvailable quand la carte du match n'a pas d'image figée —
	// 21 cartes en ont, pas toutes : le rejeu retombe alors sur son sol structurel.
	MapBackground(ctx context.Context, matchID string) (*replaydoc.MapBackground, error)
	// MapBackgroundImage retourne les octets du fond et son type MIME ("image/png" ou
	// "image/webp", déduit de l'extension réelle du fichier — champ Image du sidecar, D3
	// du plan fonds WebP), même sentinelle d'absence.
	MapBackgroundImage(ctx context.Context, matchID string) ([]byte, string, error)
	// MapBackgroundForMap et MapBackgroundImageForMap servent le MÊME fond, keyé par
	// CARTE (map_id) au lieu du match. La grille de l'onglet Tactique n'a pas de match
	// sous la main : elle liste des cartes. La résolution est la même — et elle n'est
	// écrite qu'une fois (resolveBackgroundKeyDepuis dans le service) : seule change la
	// façon d'obtenir les identités de carte (ReplayMapNameRepo.MapKeysForMap).
	// Mêmes sentinelles d'absence que leurs jumelles par match.
	MapBackgroundForMap(ctx context.Context, mapID string) (*replaydoc.MapBackground, error)
	MapBackgroundImageForMap(ctx context.Context, mapID string) ([]byte, string, error)
	// MapBackgroundPlanImage et MapBackgroundPlanImageForMap servent l'IMAGE PLAN du même fond
	// (plan des composantes du maillage de navigation, même cadre et même calage que l'image du
	// fond), par match et par carte. ErrMapBackgroundNotAvailable quand le fond n'existe pas ou
	// n'a pas de plan.
	MapBackgroundPlanImage(ctx context.Context, matchID string) ([]byte, string, error)
	MapBackgroundPlanImageForMap(ctx context.Context, mapID string) ([]byte, string, error)
	// MapBackgroundReliefImage et MapBackgroundReliefImageForMap servent l'IMAGE DU RELIEF du même
	// fond (hauteurs et drapeaux, même cadre et même calage que l'image du fond), par match et par
	// carte. MapBackgroundReliefData et MapBackgroundReliefDataForMap servent ses DONNÉES : les octets
	// JSON de la cuisson (bornes de hauteur, étages, traits), sans type MIME, le format étant fixe.
	// ErrMapBackgroundNotAvailable quand le fond n'existe pas, n'a pas de relief, ou que les données
	// du relief ne sont plus au calage du fond (relief périmé : le web retombe sur le Plan).
	MapBackgroundReliefImage(ctx context.Context, matchID string) ([]byte, string, error)
	MapBackgroundReliefImageForMap(ctx context.Context, mapID string) ([]byte, string, error)
	MapBackgroundReliefData(ctx context.Context, matchID string) ([]byte, error)
	MapBackgroundReliefDataForMap(ctx context.Context, mapID string) ([]byte, error)
	// MapBackgroundVue3DImage et MapBackgroundVue3DImageForMap servent l'image « Vue 3D » de la carte du match, ou de la
	// carte désignée par son map_id : la carte vue de dessus par la scène 3D, au calage du fond. Source : l'image
	// publiée avec le fond quand son calage copié est celui du fond (toute instance), sinon l'image locale fraîche
	// (instance de bureau seulement). ErrMapBackgroundNotAvailable quand le fond n'existe pas, qu'aucune image
	// n'est servable ou qu'elle est périmée (calage différent de celui du fond : le web retombe sur le Plan).
	MapBackgroundVue3DImage(ctx context.Context, matchID string) ([]byte, string, error)
	MapBackgroundVue3DImageForMap(ctx context.Context, mapID string) ([]byte, string, error)
	// StoreMapBackgroundVue3D range l'image « Vue 3D » que la scène a rendue pour la carte du match, avec une copie du
	// calage auquel elle l'a rendue. ErrMapBackgroundNotAvailable : pas de fond, ou instance sans la capacité ;
	// ErrMapVue3DStale : le calage envoyé n'est plus celui du fond ; ErrMapVue3DInvalid : l'image n'en est pas une, ou
	// n'a pas les dimensions du calage.
	StoreMapBackgroundVue3D(ctx context.Context, matchID string, up MapVue3DUpload) error
	// MapCallouts retourne les ZONES NOMMÉES officielles de la carte du match
	// (polygones monde + libellés FR/EN, catalogue de référence versionné complété du
	// catalogue généré au fil de l'eau). Retourne ErrMapCalloutsNotAvailable quand la
	// carte n'en a pas au catalogue.
	MapCallouts(ctx context.Context, matchID string) (*replaydoc.MapCalloutsEntry, error)
	// SpawnForecast retourne la PREVISION DE REAPPARITION de chaque mort du match : par zone nommee, une
	// fois par seconde du compte a rebours, puis le point reel (cf. replaydoc.SpawnForecast). Un mode
	// non couvert, une carte trop pauvre ou un modele absent se servent en statut `unavailable`, pas en
	// erreur. [ErrReplayNotAvailable] sans artefact de rejeu ; games.ErrCapabilityNotSupported quand
	// le titre ne declare pas `film.spawn_forecast`.
	SpawnForecast(ctx context.Context, matchID string) (replaydoc.SpawnForecast, error)
}

// MapVue3DUpload est ce que la page envoie pour ranger l'image « Vue 3D » d'une carte : l'image, son type MIME et le
// calage auquel la scène l'a rendue (celui que le serveur lui avait servi pour le fond).
type MapVue3DUpload struct {
	Calibration MapVue3DCalibration
	ContentType string
	Data        []byte
}

// MapVue3DCalibration est le calage d'un fond tel que la page le connaît : l'origine monde du coin haut gauche, le
// pas en unités du jeu par pixel et les dimensions de l'image. Comparé EXACTEMENT à celui du fond.
type MapVue3DCalibration struct {
	MetersPerPixel float64
	OriginX        float64
	OriginY        float64
	WidthPx        int
	HeightPx       int
}

// ErrMapVue3DStale : le calage envoyé avec l'image « Vue 3D » n'est plus celui du fond (le fond a été recuit entre le
// moment où la page l'a lu et celui où elle envoie l'image). L'image n'est pas rangée.
var ErrMapVue3DStale = errors.New("replay: calage de l'image Vue 3D différent de celui du fond")

// ErrMapVue3DInvalid : le corps envoyé n'est pas une image PNG ou WebP, ou ses dimensions ne sont pas celles du calage.
var ErrMapVue3DInvalid = errors.New("replay: image Vue 3D illisible ou aux mauvaises dimensions")

// ErrMapBackgroundNotAvailable est renvoyé quand aucun fond de carte figé n'existe pour la
// carte du match. C'est une ABSENCE NORMALE, pas une panne : toutes les cartes n'ont pas
// d'image (production hors ligne, jeu installé requis), et le client dégrade sur le sol
// reconstruit. Distinct de ErrReplayNotAvailable : un rejeu peut exister sans fond.
var ErrMapBackgroundNotAvailable = errors.New("replay: aucun fond de carte pour ce match")

// ErrMapCalloutsNotAvailable est renvoyé quand la carte du match n'a pas de zones
// nommées au catalogue. ABSENCE NORMALE : une carte Forge dont la variante n'a pas encore
// été lue, ou dont la variante ne pose aucune zone. Le client dégrade en n'affichant pas
// le calque zones.
var ErrMapCalloutsNotAvailable = errors.New("replay: aucune zone nommée pour ce match")

// MatchMapKeys sont les identités de carte d'un match. Le map_id (asset UGC) est la clé du
// fond d'une carte FORGE — un canevas partagé par des dizaines de cartes ne peut pas keyer
// un fond ; les noms affichés mènent au module installé des cartes NATIVES (catalogue de
// bornes).
type MatchMapKeys struct {
	// MapID est l'asset UGC du match (match_registry.map_id) ; vide quand la base ne le
	// porte pas.
	MapID string
	// Names sont les noms de carte candidats, du plus fiable au moins fiable.
	Names []string
	// PairName est le pair_name BRUT du match (match_registry.pair_name) : la clé du
	// choix des rôles d'objectif servis avec le rejeu (lot 4 — le service le normalise
	// via analysis.NormalizeModeLabel). Vide quand la base ne le porte pas ; il peut
	// aussi être un UUID brut — l'appelant dégrade alors par absence, il ne devine pas.
	PairName string
}

// ErrMatchMapUnknown : la base ne porte AUCUNE identité de carte pour ce match (ni map_id ni
// nom, ou match absent du registre). C'est une DONNÉE ABSENTE, pas une panne de lecture — la
// distinction est le contrat : le décodeur de la source des kills met un tel match de côté au
// lieu de le retenter à chaque cycle (revue du correctif J7, 2026-09-27). Toute autre erreur
// d'un [ReplayMapNameRepo] est une panne.
var ErrMatchMapUnknown = errors.New("carte inconnue pour ce match")

// ReplayMapNameRepo résout la carte d'un match. Le document de rejeu ne porte aucune
// identité de carte (il est décodé des seuls chunks du film) : c'est la base qui la nomme.
type ReplayMapNameRepo interface {
	// MapKeysForMatch retourne les identités de carte du match (map_id + noms candidats).
	// Erreur = carte inconnue, l'appelant dégrade sans fond. [ErrMatchMapUnknown] quand la
	// base n'en porte aucune ; toute autre erreur est une panne de lecture.
	MapKeysForMatch(ctx context.Context, matchID string) (MatchMapKeys, error)
	// MapKeysForMap retourne les mêmes identités à partir du SEUL map_id, pour les
	// surfaces qui raisonnent par CARTE et non par match (grille de l'onglet Tactique).
	// Le map_id est alors déjà connu ; ne manquent que les NOMS candidats, qui restent
	// nécessaires — le fond d'une carte native est keyé par son module installé, pas par
	// son asset. `PairName` est toujours vide : il n'existe qu'au niveau d'un match.
	// Erreur = carte inconnue, même dégradation que ci-dessus.
	MapKeysForMap(ctx context.Context, mapID string) (MatchMapKeys, error)
}

// ReplayModeGate est la capacite OPTIONNELLE d'un [ReplayMapNameRepo] qui sait quels matchs le
// rejeu 2D ne gere pas (PvE Firefight, decision du 2026-10-15). Le service de rejeu la detecte
// par assertion : sans elle, aucun mode n'est ecarte (tests, outils sans base).
//
// LE VERDICT VIENT DU REGISTRE (`sqlfrag.SQLModeNonGere`), jamais d'un nom de mode ni d'un slug.
type ReplayModeGate interface {
	// ModeNonGere dit si ce match (identifiant complet) est d'un mode non gere. Un match absent
	// du registre n'est pas non gere.
	ModeNonGere(ctx context.Context, matchID string) (bool, error)
	// ModesNonGeresShortIDs rend les matchs non geres en forme COURTE, en UNE lecture, pour
	// filtrer une liste d'artefacts.
	ModesNonGeresShortIDs(ctx context.Context) (map[string]struct{}, error)
}

// MatchPlayerFact et MatchFacts sont des ALIAS de leurs types de domaine
// (`internal/domain/match_facts.go`), où ils ont été déplacés le 2026-08-24.
//
// POURQUOI ILS ONT DÉMÉNAGÉ, ET POURQUOI L'ALIAS RESTE. Ces faits traversent désormais une
// SECONDE porte que `port` ne peut pas servir : `domain.BuildQueuePayload` les transporte
// jusqu'à l'ouvrier distant, qui n'a aucune base pour les résoudre. Or `domain` n'importe
// jamais `port` — les laisser ici rendrait la file de construction impossible à typer sans
// cycle d'import.
//
// L'alias (et non une redéclaration) est ce qui rend le déplacement INVISIBLE : `port.MatchFacts`
// et `domain.MatchFacts` sont le MÊME type pour le compilateur, si bien qu'aucun des appelants
// existants n'a eu à changer. Ne pas le transformer en type distinct : ce serait deux types à
// tenir synchronisés, et le défaut « copy-paste config » du dépôt.
type MatchPlayerFact = domain.MatchPlayerFact

// MatchFacts est CE QUE LA BASE SAIT DU MATCH ET QUE LE FILM NE DIT PAS. Défini et documenté
// dans `internal/domain/match_facts.go` (dont la mesure de ce que coûte son absence).
type MatchFacts = domain.MatchFacts

// ReplayFactsRepo lit les faits d'un match pour le constructeur d'artefact de rejeu.
type ReplayFactsRepo interface {
	// FactsForMatch retourne les faits du match. Un match absent du registre rend des faits
	// VIDES sans erreur : l'appelant dégrade (artefact sans compteurs de joueur), il n'échoue pas.
	FactsForMatch(ctx context.Context, matchID string) (MatchFacts, error)
}

// ReplayOracleRepo lit les VERITES OFFICIELLES d'un match que la cuisson du rejeu ne lit pas
// (`domain.MatchOracle`) : l'oracle du banc de verite (`internal/replayverite`). Port SEPARE de
// ReplayFactsRepo parce que ce qui passe par l'un est une entree de cuisson, et ce qui passe par
// l'autre ne doit jamais en devenir une.
type ReplayOracleRepo interface {
	// OracleForMatch rend l'oracle du match ; un match sans ligne rend un oracle VIDE sans erreur.
	OracleForMatch(ctx context.Context, matchID string) (domain.MatchOracle, error)
}

// ReplayLinkTarget est la cible de lien d'un match. Défini et documenté dans
// `internal/domain/replay_link.go`.
type ReplayLinkTarget = domain.ReplayLinkTarget

// ReplayLinkRepo résout, pour un LOT de matchs, de quoi construire un lien vers leur page
// de rejeu : un joueur connu qui y a participé, et le nom de carte.
//
// Port SÉPARÉ de ReplayFactsRepo bien que le même type concret l'implémente : les faits
// servent à CONSTRUIRE un artefact, ces cibles à ANNONCER un artefact déjà construit. Deux
// besoins, deux contrats — un appelant qui n'a besoin que du second ne doit pas dépendre
// du premier.
type ReplayLinkRepo interface {
	// LinkTargetsForMatches rend une entrée PAR MATCH TROUVÉ au registre, indexée par
	// match_id. knownXUIDs borne la recherche de participant aux joueurs de l'instance ;
	// vide = aucun lien résolu (les entrées sortent avec le nom de carte seul).
	LinkTargetsForMatches(ctx context.Context, matchIDs, knownXUIDs []string) (map[string]ReplayLinkTarget, error)
}
