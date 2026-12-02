// Package port — services.go : interfaces des services métier.
//
// Sprint 37 : injection de dépendances — les handlers dépendent de ces
// interfaces, pas des implémentations concrètes de internal/service/.
package port

import (
	"context"
	"errors"

	"levelup/go-api/internal/analysis/temporal"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/games/canonical"

	"github.com/JGtm/halo-infinite-film-decoder/objectiveevent"
	"github.com/JGtm/halo-infinite-film-decoder/playerposition"
)

// ---------------------------------------------------------------------------
// Services joueur (per-player, créés par PlayerServiceFactory)
// ---------------------------------------------------------------------------

// CareerService construit les réponses de la page Carrière.
type CareerService interface {
	GetCareerPage(ctx context.Context) (domain.CareerPageResponse, error)
	GetEncounters(ctx context.Context) (domain.CareerEncountersResponse, error)
	// GetHighlightMatchIDs : 15 best + 15 worst match_ids (split par section)
	// + cascade counts (available_experience, available_seasons) pour les
	// dropdowns. L'enrichissement Explorer-format des rows est fait par le
	// handler via MatchHistoryService.
	GetHighlightMatchIDs(ctx context.Context, input domain.HighlightFilterInput) (domain.HighlightMatchesData, error)
	// GetTopEncounters : 10 joueurs les plus croisés au niveau carrière,
	// hors amis configurés du joueur, avec badges narratifs.
	GetTopEncounters(ctx context.Context) (domain.CareerTopEncountersResponse, error)
	// GetRivals : top 10 némésis + top 10 souffre-douleur via killer_victim_pairs.
	GetRivals(ctx context.Context) (domain.CareerRivalsResponse, error)
	// GetCareerCSRs : classements CSR par playlist depuis player_csr_snapshots
	// pour la saison demandée (vide → courante) + saisons proposables.
	GetCareerCSRs(ctx context.Context, seasonID string) (domain.CareerCSRResponse, error)
}

// RelationsService construit la réponse du hub Communauté > Relations
// (page transverse non gatée).
//
// Phase 2 : la segmentation serveur passe le FilterContextInput (expérience,
// saison/période, playlist/mode, vue solo/escouade) reçu en body POST. Un input
// zéro-valeur (corps absent) ⇒ comportement Phase 1 (tous les matchs).
type RelationsService interface {
	GetRelationsPage(ctx context.Context, input domain.FilterContextInput) (domain.RelationsPageResponse, error)
	// GetRelationsMoments construit la section « Moments & Rivalités » (Phase 3a) :
	// heatmap agrégé relation × tranche horaire (top-N) + cartes revanche (top-3
	// rivaux par matchs en ennemi). Hérite de la même segmentation serveur.
	GetRelationsMoments(ctx context.Context, input domain.FilterContextInput) (domain.RelationsMomentsResponse, error)
}

// CrossGameHit décrit la co-occurrence du joueur courant avec une relation sur
// un AUTRE titre géré par l'app : nombre de matchs communs sur ce titre +
// nom d'affichage résolu du titre (pour le libellé du badge cross-jeu).
type CrossGameHit struct {
	TitleDisplayName string // ex. "Halo 5" (résolu via TitleRegistry, jamais littéral)
	MatchesTogether  int
}

// CrossGameCooccurrence calcule, pour un ensemble de xuid de relations, les
// co-occurrences du joueur courant sur les AUTRES titres gérés par l'app.
//
// BEST-EFFORT / LECTURE SEULE / DÉFENSIF : l'implémentation énumère les titres
// via le TitleRegistry (hors titre courant), lit le shared de chaque autre titre
// (xuid global, ADR 0008), et compte les matchs communs par xuid. Toute erreur
// d'accès (DB absente, lock, capability) est avalée (skip + log) — la map
// retournée ne contient QUE les hits >= seuil. Une seule requête batch par
// autre titre (jamais une DB par relation).
type CrossGameCooccurrence interface {
	// CooccurrencesByXUID retourne, pour chaque oppXUID croisé >= seuil sur un
	// autre titre, le hit cross-jeu (titre le plus pertinent). map vide si aucun
	// autre titre disponible / aucune co-occurrence — jamais d'erreur propagée.
	CooccurrencesByXUID(ctx context.Context, oppXUIDs []string) map[string]CrossGameHit
}

// CitationsService construit les réponses Citations et Commendations.
type CitationsService interface {
	GetCitationsPage(ctx context.Context) (*domain.CitationsPageResponse, error)
	GetCommendationsPage(ctx context.Context, playerXUID string) (*domain.CommendationsPageResponse, error)
}

// CommendationTotalsService construit la page Totaux des commendations NATIVES
// (Halo 5, AXE B). Réponse vide pour les titres sans commendations natives.
type CommendationTotalsService interface {
	GetTotals(ctx context.Context) (*domain.NativeCommendationsTotalsResponse, error)
}

// ExplorerService orchestre les requêtes de l'Explorer (matchs communs).
//
// otherXUID est optionnel : s'il est fourni, le service l'utilise directement et
// saute la résolution gamertag→xuid locale (cas du Classement, où le xuid est
// déjà connu et où le joueur peut être absent des données locales).
type ExplorerService interface {
	GetCommonMatches(ctx context.Context, otherGamertag, otherXUID string, page int) (domain.ExplorerPlayerQueryResponse, error)
}

// FiltersService résout le contexte de filtres d'un joueur.
type FiltersService interface {
	Resolve(ctx context.Context, input domain.FilterContextInput) (domain.FilterContextResolved, error)
	// ResolveMatchIDs retourne la liste ordonnée (start_time DESC) des match_id
	// de la sélection — alimente le bouton "Voir les matchs" (parcours prev/next).
	ResolveMatchIDs(ctx context.Context, input domain.FilterContextInput) ([]string, error)
}

// HomeService construit les réponses de la page d'accueil Mission Control.
type HomeService interface {
	GetHomePage(ctx context.Context, gamertag, locale string) (*domain.HomePageResponse, error)
	// GetHomeMatches rend une liste de tuiles de l'Accueil : la suite de l'historique après un curseur,
	// ou les favoris en entier (domain.HomeMatchesRequest). Même construction que la tête de
	// GetHomePage ; curseur illisible : domain.ErrHomeCursorInvalid.
	GetHomeMatches(ctx context.Context, locale string, req domain.HomeMatchesRequest) (*domain.HomeMatchesPage, error)
	GetBattlePass(ctx context.Context) domain.BattlePassResponse
	GetChallenges(ctx context.Context) domain.ChallengesResponse
	// RefreshTrack hydrate (synchroneement) la définition d'un reward track
	// et toutes ses définitions d'items dans la DB metadata (battlepass_item_definitions).
	// Best-effort : silencieux en cas d'erreur (resolver miss, GameCMS down…).
	RefreshTrack(ctx context.Context, trackPath string)
}

// SeasonPassService construit la réponse de la page Season Pass (palmares).
type SeasonPassService interface {
	GetSeasonPassPage(ctx context.Context) (domain.SeasonPassPageResponse, error)
}

// SessionNotifier est notifié des changements de présence active d'un joueur.
// Implémenté par *service.HomeService pour ajuster le TTL cache BP/Challenges
// en fonction de l'état de session (actif → 5 min, inactif → 1 h).
type SessionNotifier interface {
	SetSessionActive(active bool)
}

// MatchHistoryService construit les réponses d'historique de matchs.
type MatchHistoryService interface {
	GetPage(ctx context.Context, req domain.MatchHistoryQueryRequest) (domain.MatchHistoryPageResponse, error)
	ExportCSV(ctx context.Context, req domain.MatchHistoryQueryRequest) ([]domain.MatchHistoryRow, error)
	// OutcomeText résout le TEXTE de l'issue depuis le titre, dans la locale de ctx — réservé
	// à l'export CSV (fichier rendu serveur, sans JS pour localiser une clé). Le JSON de
	// l'API sert la clé (MatchHistoryRow.Outcome) ; le web localise partout ailleurs.
	OutcomeText(ctx context.Context, code int) string
}

// MatchViewService construit la vue détaillée d'un match.
type MatchViewService interface {
	GetMatchView(ctx context.Context, matchID string) (domain.MatchViewResponse, error)
	GetMatchNeighbors(ctx context.Context, matchID string) (domain.MatchNeighbors, error)
	// GetMatchNeighborsFiltered : variante paramétrable Phase 2b. spec=nil/vide
	// → comportement chronologie globale identique à GetMatchNeighbors.
	GetMatchNeighborsFiltered(ctx context.Context, matchID string, spec *domain.MatchFilterSpec) (domain.MatchNeighbors, error)
	// GetObjectiveEvents retourne les events objectif v3 (timeline mode-agnostique)
	// d'un match. Retourne games.ErrCapabilityNotSupported si le titre n'a pas la
	// capability (repo non câblé ou tables absentes).
	GetObjectiveEvents(ctx context.Context, matchID string) ([]objectiveevent.Event, error)
	// GetMatchPositions retourne les positions joueurs keyframe v3 (match-level,
	// §N) d'un match. Retourne games.ErrCapabilityNotSupported si le titre n'a pas
	// la capability (repo non câblé ou table absente).
	GetMatchPositions(ctx context.Context, matchID string) ([]playerposition.PlayerPosition, error)
	// GetReplayContext retourne ce que la page de rejeu lit d'un match (en-tête, lignes du
	// tableau de score, événements du fil, médias), chaque morceau égal à son homologue de
	// GetMatchView, sans les chargements des autres onglets. Mêmes erreurs que GetMatchView.
	GetReplayContext(ctx context.Context, matchID string) (domain.MatchReplayContext, error)
}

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
	// MapBackgroundVue3DImage sert l'image « Vue 3D » de la carte du match : la carte vue de dessus par la scène 3D, au
	// calage du fond (bureau seulement). ErrMapBackgroundNotAvailable quand le fond n'existe pas, que l'image n'a pas
	// été produite, qu'elle est périmée (calage différent de celui du fond : le web retombe sur le Plan) ou que
	// l'instance n'est pas un bureau.
	MapBackgroundVue3DImage(ctx context.Context, matchID string) ([]byte, string, error)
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

// MatchEventsService construit la timeline canonique d'events d'un match
// (kill-feed / timeline, chargée on-demand), avec résolution des gamertags via
// le chokepoint canonique. Capability-gated : retourne games.ErrCapabilityNotSupported
// si le titre n'expose pas de timeline d'events (le handler dégrade en 503).
type MatchEventsService interface {
	GetMatchEvents(ctx context.Context, matchID string, opts canonical.MatchEventOptions) (*canonical.MatchEventTimeline, error)
}

// GamertagResolver résout un set BORNÉ de xuid → gamertag, les xuids d'un MATCH (matchID) : la
// cascade de la vue canonique des noms, lue par l'annuaire du match en portée base (lot A du plan
// perf « lectures par périmètre », ADR 0036 I1). Seuls les xuids que la cascade NOMME (bot,
// alias, participant, kill-feed) sont dans la map ; les autres en sont ABSENTS — le caller laisse
// l'identité sans gamertag et le rendu applique le masquage (front displayPlayerName, même
// libellé qu'analysis.MaskedXuidLabel). Implémenté par duckdb.GamertagRepo.
type GamertagResolver interface {
	ResolveGamertags(ctx context.Context, matchID string, xuids []string) (map[string]string, error)
}

// MatchExclusionService gère le marquage des matchs non pertinents.
type MatchExclusionService interface {
	// SetExclusion marque ou démarque un match comme non pertinent.
	// Retourne ErrRankedMatchNotExcludable si excluded=true sur un match classé.
	// Retourne ErrMatchNotFound si le match_id n'existe pas dans shared.match_registry.
	SetExclusion(ctx context.Context, matchID string, excluded bool) error
}

// MatchRecomputer relance les batches perf_score + LUSR pour propager l'effet
// d'une (dé)exclusion manuelle. Implémenté par sync.MatchRecomputer.
type MatchRecomputer interface {
	// RecomputeAfterExclusion recalcule en force=true le perf_score et le LUSR
	// du joueur. matchID est conservé pour les logs uniquement (le filtrage se
	// fait via le flag is_excluded déjà persisté en DB).
	RecomputeAfterExclusion(ctx context.Context, matchID string) error
}

// MediaService construit la page de la galerie médias et gère l'upload.
type MediaService interface {
	GetMediaPage(ctx context.Context, req domain.MediaPageRequest) (*domain.MediaPageResponse, error)
	SetMediaLike(ctx context.Context, req domain.MediaLikeRequest) (*domain.MediaLikeResponse, error)
	UploadMedia(ctx context.Context, req domain.UploadRequest) (*domain.UploadResult, error)
	GetMatchCandidates(ctx context.Context, filePath string, windowMinutes int) (*domain.MediaMatchCandidatesResponse, error)
	AssociateMediaToMatch(ctx context.Context, req domain.MediaAssociateRequest) (*domain.MediaAssociateResponse, error)
	// ListMediaAuthors retourne les auteurs sélectionnables dans le filtre Auteurs
	// (player_slug + compte + is_self), depuis la DB — gamertag enrichi par le handler.
	ListMediaAuthors(ctx context.Context) ([]domain.MediaAuthor, error)
	// DeleteMedia supprime définitivement un média (fichiers disque + visibilité).
	// L'autorisation propriétaire/admin est appliquée par le service à partir de
	// l'identité résolue par le handler (cf. domain.CanDeleteMedia).
	DeleteMedia(ctx context.Context, req domain.MediaDeleteRequest) (*domain.MediaDeleteResponse, error)
}

// SocialService gère les interactions sociales (favoris de matchs).
type SocialService interface {
	ToggleMatchFavorite(ctx context.Context, req domain.MatchFavoriteRequest) error
}

// SessionsService construit la page des sessions.
type SessionsService interface {
	// SessionOptions rend la règle de découpage du joueur : celle du titre
	// (settings.SessionOptions) avec ses amis résolus, la même que celle des écrivains de
	// session_id. GetSessions appelé avec elle découpe comme la synchro.
	SessionOptions(ctx context.Context) domain.SessionComputeOptions
	GetSessions(ctx context.Context, opts domain.SessionComputeOptions) (domain.SessionsResponse, error)
}

// SessionPageService construit la page détail de session.
type SessionPageService interface {
	GetPage(ctx context.Context, req domain.SessionPageRequest) (domain.SessionPageResponse, error)
}

// SquadService orchestre les pages Escouade et Synthèse.
type SquadService interface {
	GetSquadPage(ctx context.Context, playerXUID, gamertag, teammateXUID string) (*domain.SquadPageResponse, error)
	GetSynthesisPage(ctx context.Context, playerXUID string) (*domain.SynthesisPageResponse, error)
}

// SquadV2Service orchestre la page Squad V2 (multi-coéquipiers, fondations Phase 0).
//
// Vit en parallèle de SquadService (legacy mono-coéquipier) jusqu'à migration
// complète des consommateurs frontend (cf. PLAN_SQUAD_GO_PORTAGE).
type SquadV2Service interface {
	GetSquadPage(
		ctx context.Context,
		titleSlug string,
		mainGamertag string,
		teammateGamertags []string,
		period temporal.Period,
		experienceTypes []string,
		playlists []string,
		maps []string,
		modes []string,
	) (*domain.SquadPageV2Response, error)
}

// SynthesisService orchestre la page Synthèse (Sprint 55 D1 — autonome).
type SynthesisService interface {
	GetSynthesisPage(ctx context.Context, playerXUID string, req domain.SynthesisRequest) (*domain.SynthesisPageV2Response, error)
}

// StatsService construit la page Stats/Séries.
type StatsService interface {
	GetPage(ctx context.Context, req domain.StatsQueryRequest) (domain.StatsPageResponse, error)
}

// TeammatesService construit la page Coéquipiers.
type TeammatesService interface {
	GetPage(ctx context.Context, playerXUID string, req domain.TeammatesQueryRequest) (domain.TeammatesPageResponse, error)
	// CompositionSessions rend les sessions de la composition (joueur principal +
	// coéquipiers désignés) et la plus récente : les MÊMES valeurs que
	// composition_sessions et latest_composition_session de GetPage pour la même
	// composition et la même option composition exacte, sans calculer la page (lot
	// perf L4b, 2026-09-23). Sans coéquipier : les sessions escouade du joueur
	// principal, et une dernière session vide — comme GetPage.
	CompositionSessions(ctx context.Context, playerXUID string, teammates []string, exact bool) ([]domain.CompositionSessionEntry, string, error)
}

// TimeseriesService construit la page Séries temporelles.
type TimeseriesService interface {
	GetPage(ctx context.Context, req domain.TimeseriesQueryRequest) (domain.TimeseriesPageResponse, error)
}

// TrendsService construit la page Tendances.
type TrendsService interface {
	GetPage(ctx context.Context, req domain.TrendsQueryRequest) (domain.TrendsPageResponse, error)
}

// SquadTrendsService construit la vue Escouade de la page Tendances pour la composition
// demandée (xuid du joueur principal fourni par la fabrique).
type SquadTrendsService interface {
	GetSquadTrends(ctx context.Context, playerXUID string, req domain.TrendsQueryRequest) (domain.TrendsPageResponse, error)
}

// ---------------------------------------------------------------------------
// Services globaux (singletons, résolution non liée à un joueur)
// ---------------------------------------------------------------------------

// BootstrapService construit le bootstrap et la liste des joueurs.
type BootstrapService interface {
	Build(ctx context.Context, sess *domain.SessionData) (*domain.BootstrapResponse, error)
	BuildPlayersList(ctx context.Context, sess *domain.SessionData) (*domain.PlayersListResponse, error)
}

// GamertagSearchService cherche des gamertags dans la base partagée.
type GamertagSearchService interface {
	Search(ctx context.Context, query string) ([]domain.GamertagSearchResult, error)
}

// ─── Asset Drawer ────────────────────────────────────────────────────────────

// AssetService construit les réponses de l'Asset Drawer (maps, armes).
type AssetService interface {
	// ListMaps retourne les maps d'un titre avec image_url, filtrées par search.
	ListMaps(ctx context.Context, titleID, search string) ([]canonical.AssetMeta, error)

	// ListWeapons retourne les armes d'un titre avec image_url, filtrées par search.
	ListWeapons(ctx context.Context, titleID, search string) ([]canonical.AssetMeta, error)

	// ListMedals retourne les médailles d'un titre (icône sprite), filtrées par search.
	ListMedals(ctx context.Context, titleID, search string) ([]canonical.AssetMeta, error)
}

// ─── Sprint 54 : Compare, Leaderboard ────────────────────────────────────────

// CompareService construit la page Compare joueur vs joueur.
type CompareService interface {
	GetPage(ctx context.Context, req domain.CompareRequest) (domain.CompareResponse, error)
}

// LeaderboardService construit la page Classement CSR.
type LeaderboardService interface {
	GetPage(ctx context.Context, req domain.LeaderboardRequest) (domain.LeaderboardResponse, error)
	// GetCatalog liste saisons + playlists ayant des snapshots (sélecteurs).
	GetCatalog(ctx context.Context) (domain.LeaderboardCatalog, error)
}

// PlayerStatsProvider fournit les stats d'un joueur distant via Waypoint.
// Implémenté par haloadapter.Provider.
type PlayerStatsProvider interface {
	FetchRemoteStats(ctx context.Context, gamertag, titleSlug string) (*domain.NormalizedPlayerStats, error)
}

// ServiceRecordProvider fournit le service record complet d'un joueur distant
// (stats + temps de jeu + médailles lifetime) en un seul appel Waypoint.
// Implémenté par haloadapter.Provider et décoré par service.CachedStatsProvider.
type ServiceRecordProvider interface {
	FetchServiceRecord(ctx context.Context, gamertag, titleSlug string) (*domain.RemoteServiceRecord, error)
}

// SeasonStatsProvider fournit le nombre de matchs matchmade complétés par un
// joueur sur UNE saison donnée (service record Waypoint filtré par seasonId,
// optionnellement par isRanked). isRanked=nil → total de la saison. Implémenté
// par haloadapter.Provider et décoré (cache) par service.CachedStatsProvider.
type SeasonStatsProvider interface {
	FetchSeasonServiceRecord(ctx context.Context, gamertag, seasonID string, isRanked *bool) (int, error)
}

// PrivacyProvider interroge la privacy d'un compte Halo via Waypoint.
// Implémenté par haloadapter.Provider.
type PrivacyProvider interface {
	GetMatchPrivacy(ctx context.Context, xuid string) (*domain.MatchPrivacyInfo, error)
}

// RecentMatchesProvider fournit les `limit` derniers matchs PvP d'un joueur
// (xuid) fetchés en LIVE depuis l'API Halo, SANS aucune persistance (lecture
// seule, mis en cache mémoire à TTL court). Sert à alimenter les graphes "profil
// de combat" d'une cible NON suivie (dont les matchs ne sont pas en base) et
// l'échantillon récent du Face à face. Les tokens sont lus dans le contexte.
// Implémenté par sync.RecentMatchesFetcher, décoré par
// service.CachedRecentMatchesProvider (cache TTL). (nil, nil) sans auth.
type RecentMatchesProvider interface {
	FetchRecentMatches(ctx context.Context, xuid string, limit int) ([]domain.ExplorerTargetRecentMatch, error)
}
