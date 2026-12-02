package scene3d

// source.go : les lectures de l'API Halo que la scène demande à son hôte (`theater.Source`,
// ADR 0051), faites par la brique `halo-api` (ADR 0042) avec le jeton du joueur de l'appel.
//
// Le fichier n'importe pas la scène : [HaloSource] satisfait son interface par les noms et les
// signatures de ses méthodes, ce que prouve la contrainte de compilation de `source_on.go`
// (étiquette `scene3d`). Ses tests tournent donc sans l'étiquette.
//
// LE JETON. Chaque lecture se fait pour un joueur, celui que l'appelant pose dans le contexte par
// [WithPlayer] : le joueur du match qu'il enregistre. Le jeton de ce joueur se lit par
// `tokencache.ResolveFreshPlayerTokens` (cache au jeton valide, nouvelle dérivation sinon), et un
// refus 401 ou 403 se rejoue UNE fois avec un jeton frais du même joueur par
// `tokencache.RetryWithFreshTokens`. Aucun autre chemin ne fournit de jeton : ni la mise en commun
// (ADR 0038), ni le premier joueur disponible, ni une lecture du magasin de jetons (ADR 0023), ni
// un jeton posé par le contexte pour un autre joueur. Un contexte sans joueur, ou un joueur sans
// jeton, est une erreur typée ([ErrNoPlayer], [ErrNoToken]) rendue avant toute requête.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"golang.org/x/time/rate"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/auth/tokencache"
	"levelup/go-api/internal/platform/netguard"

	"github.com/JGtm/halo-api/infinite"
)

const (
	// surfaceSource nomme la sortie de ces lectures dans le journal de netguard (coupe-circuit démo).
	surfaceSource = "scene3d_source.get"
	// delaiLecture borne chaque requête vers les services Halo.
	delaiLecture = 30 * time.Second
	// debitLectures est le nombre de requêtes par seconde que se partagent les lectures d'une source.
	debitLectures = 3
	// agentUtilisateur est l'identité présentée au Discovery UGC et au stockage blob.
	agentUtilisateur = "LevelUp/1.0 (dashboard stats Halo, usage personnel)"
	// racineFichiersGameCMS précède le chemin d'inventaire d'un fichier GameCMS de progression.
	racineFichiersGameCMS = "progression/file/"
	// nomVariantePreferee est le fichier de variante choisi quand une carte en expose plusieurs.
	nomVariantePreferee = "map.mvar"
)

var (
	// ErrNoPlayer : la lecture n'a pas de joueur ; l'appelant n'a pas posé [WithPlayer].
	ErrNoPlayer = errors.New("scene3d: aucun joueur pour la lecture de l'API Halo")
	// ErrNoToken : le joueur n'a pas de jeton Halo exploitable.
	ErrNoToken = errors.New("scene3d: aucun jeton Halo pour le joueur")
	// ErrInvalidArgument : un identifiant ou un chemin refusé avant toute requête.
	ErrInvalidArgument = errors.New("scene3d: argument de lecture invalide")
	// ErrNoMapVariant : la carte n'expose aucun fichier de variante.
	ErrNoMapVariant = errors.New("scene3d: la carte n'expose aucune variante")
)

type cleJoueur struct{}

// WithPlayer rend un contexte dont les lectures de la source se font avec le jeton du joueur xuid.
// L'appelant y pose le joueur du match qu'il enregistre, jamais celui d'un autre.
func WithPlayer(ctx context.Context, xuid string) context.Context {
	return context.WithValue(ctx, cleJoueur{}, xuid)
}

func joueurDe(ctx context.Context) string {
	v, _ := ctx.Value(cleJoueur{}).(string)
	return v
}

// TokenFunc rend les jetons Halo frais du joueur xuid.
type TokenFunc func(ctx context.Context, xuid string) (*domain.HaloTokens, error)

// SourceConfig est ce que [NewHaloSource] reçoit ; chaque champ vide prend son défaut de production.
type SourceConfig struct {
	// HTTP émet les requêtes (derrière netguard). Vide : un client au délai de lecture.
	HTTP *http.Client
	// Tokens rend le jeton d'un joueur. Vide : `tokencache.ResolveFreshPlayerTokens`.
	Tokens TokenFunc
	// Limiter borne le débit des lectures. Vide : un limiteur propre à la source.
	Limiter infinite.Limiter
}

// HaloSource fait les quatre lectures de l'API Halo de la scène.
type HaloSource struct {
	api    *infinite.Client
	tokens TokenFunc
	id     infinite.Identite
}

// NewHaloSource construit la source. Toute sortie passe par netguard.
func NewHaloSource(cfg SourceConfig) *HaloSource {
	h := cfg.HTTP
	if h == nil {
		h = &http.Client{Timeout: delaiLecture}
	}
	limiteur := cfg.Limiter
	if limiteur == nil {
		limiteur = rate.NewLimiter(rate.Limit(debitLectures), 1)
	}
	tokens := cfg.Tokens
	if tokens == nil {
		tokens = tokencache.ResolveFreshPlayerTokens
	}
	api := infinite.New(netguard.Doer{Surface: surfaceSource, Next: h}, infinite.RetryHaloClient()).WithLimiter(limiteur)
	return &HaloSource{
		api:    api,
		tokens: tokens,
		id: infinite.Identite{
			UserAgent: agentUtilisateur,
			Origin:    infinite.DefaultEndpoints().Hote(infinite.CleWaypointWeb),
		},
	}
}

// MatchStats rend le document complet des statistiques du match, tel que le service l'envoie.
func (s *HaloSource) MatchStats(ctx context.Context, matchID string) ([]byte, error) {
	return s.lire(ctx, "match_stats", []any{"match_id", matchID},
		func(ctx context.Context, auth infinite.Auth) ([]byte, error) {
			return s.api.GetMatchStatsRaw(ctx, auth, matchID)
		})
}

// MapVariant rend le fichier de variante de la version de la carte : le Discovery UGC (jeton Spartan)
// donne le préfixe du stockage blob et les fichiers, puis le stockage blob rend le fichier choisi.
// Seul le Discovery est une lecture authentifiée, sous le filet du refus d'authentification : le blob
// est public et sans jeton, son refus ne dit rien des jetons du joueur et n'est jamais rejoué.
func (s *HaloSource) MapVariant(ctx context.Context, assetID, versionID string) ([]byte, error) {
	attrs := []any{"asset_id", assetID, "version_id", versionID}
	if err := identifiantCarteSur(assetID, versionID); err != nil {
		return nil, s.refuser(ctx, "map_variant", err, attrs)
	}
	type variante struct{ prefixe, fichier string }
	choix, err := lireAvecJeton(ctx, s, "map_variant", attrs, func(ctx context.Context, auth infinite.Auth) (variante, error) {
		carte, err := s.api.FetchCarteUGC(ctx, auth, assetID, versionID, s.id)
		if err != nil {
			return variante{}, err
		}
		fichier, ok := choisirVariante(carte)
		if !ok {
			return variante{}, fmt.Errorf("%w: carte %s", ErrNoMapVariant, assetID)
		}
		return variante{prefixe: carte.Files.Prefix, fichier: fichier}, nil
	})
	if err != nil {
		return nil, err
	}
	octets, err := s.api.TelechargerFichierUGC(ctx, choix.prefixe, choix.fichier, s.id)
	if err != nil {
		return nil, s.refuser(ctx, "map_variant", err, attrs)
	}
	return octets, nil
}

// identifiantCarteSur refuse les identifiants de carte qui ne désignent pas un segment d'URL : l'identifiant
// de la carte, non vide, et la version, facultative, ne sont ni `.` ni `..`, et ne contiennent ni `/`, ni
// `\`, ni `%` (un `%2e%2e` décodé plus loin remonterait d'un dossier).
func identifiantCarteSur(assetID, versionID string) error {
	if strings.TrimSpace(assetID) == "" {
		return fmt.Errorf("%w: identifiant de carte vide", ErrInvalidArgument)
	}
	for _, id := range []string{assetID, versionID} {
		if id == "." || id == ".." || strings.ContainsAny(id, `/\%`) {
			return fmt.Errorf("%w: identifiant de carte illisible", ErrInvalidArgument)
		}
	}
	return nil
}

// Customization rend le document de personnalisation du joueur xuid, tel que le service l'envoie
// (vue publique : lisible pour tout joueur avec le jeton du joueur de l'appel).
func (s *HaloSource) Customization(ctx context.Context, xuid string) ([]byte, error) {
	return s.lire(ctx, "customization", []any{"subject_xuid", xuid},
		func(ctx context.Context, auth infinite.Auth) ([]byte, error) {
			return s.api.GetCustomizationPublicRaw(ctx, auth, xuid)
		})
}

// GameCMSFile rend un fichier de progression de GameCMS désigné par son chemin d'inventaire.
func (s *HaloSource) GameCMSFile(ctx context.Context, inventoryPath string) ([]byte, error) {
	attrs := []any{"path", inventoryPath}
	chemin, err := cheminInventaire(inventoryPath)
	if err != nil {
		return nil, s.refuser(ctx, "gamecms_file", err, attrs)
	}
	url := infinite.URLFichierGameCMS(s.api.Endpoints(), racineFichiersGameCMS+chemin)
	return s.lire(ctx, "gamecms_file", attrs, func(ctx context.Context, auth infinite.Auth) ([]byte, error) {
		return s.api.TelechargerFichierGameCMS(ctx, auth, url)
	})
}

// cheminInventaire valide un chemin d'inventaire et en retire les barres de tête. Il vise un fichier
// sous l'hôte GameCMS : ni requête, ni fragment, ni `%` (un `%2e%2e` décodé plus loin remonterait d'un dossier),
// ni segment `.` ou `..`, ni caractère de contrôle.
func cheminInventaire(brut string) (string, error) {
	chemin := strings.TrimLeft(strings.TrimSpace(brut), "/")
	if chemin == "" {
		return "", fmt.Errorf("%w: chemin GameCMS vide", ErrInvalidArgument)
	}
	if strings.ContainsAny(chemin, `?#\%`) || strings.ContainsFunc(chemin, func(r rune) bool { return r < ' ' || r == 0x7f }) {
		return "", fmt.Errorf("%w: chemin GameCMS illisible", ErrInvalidArgument)
	}
	segments := strings.Split(chemin, "/")
	if slices.Contains(segments, "..") || slices.Contains(segments, ".") {
		return "", fmt.Errorf("%w: chemin GameCMS à segment relatif", ErrInvalidArgument)
	}
	return chemin, nil
}

// choisirVariante rend le fichier de variante de la carte : `map.mvar` s'il y est, sinon le premier
// fichier `.mvar`. Faux quand la carte n'en expose aucun ou n'a pas de préfixe de stockage.
func choisirVariante(carte *infinite.CarteUGC) (string, bool) {
	if carte.Files.Prefix == "" {
		return "", false
	}
	choisi := ""
	for _, p := range carte.Files.FileRelativePaths {
		if !strings.HasSuffix(strings.ToLower(p), ".mvar") {
			continue
		}
		if strings.EqualFold(path.Base(p), nomVariantePreferee) {
			return p, true
		}
		if choisi == "" {
			choisi = p
		}
	}
	return choisi, choisi != ""
}

// lire exécute une lecture pour le joueur du contexte : jeton, filet du refus d'authentification,
// puis journal et enveloppe de l'erreur. op nomme la lecture dans les messages.
func (s *HaloSource) lire(ctx context.Context, op string, attrs []any, fn func(context.Context, infinite.Auth) ([]byte, error)) ([]byte, error) {
	return lireAvecJeton(ctx, s, op, attrs, fn)
}

// lireAvecJeton est [HaloSource.lire] pour un résultat de type T : seule une lecture authentifiée du service
// Halo s'y exécute, jamais un téléchargement public.
func lireAvecJeton[T any](ctx context.Context, s *HaloSource, op string, attrs []any, fn func(context.Context, infinite.Auth) (T, error)) (T, error) {
	var zero T
	xuid := joueurDe(ctx)
	if xuid == "" {
		return zero, s.refuser(ctx, op, ErrNoPlayer, attrs)
	}
	// Le filet relit le joueur dans le contexte (sujet) pour re-dériver SON jeton.
	ctx = ctxkeys.WithHaloXUID(ctx, xuid)
	res, err := tokencache.RetryWithFreshTokens(ctx, infinite.IsAuthError, func(ctx context.Context) (T, error) {
		jetons, err := s.jetonsDe(ctx, xuid)
		if err != nil {
			return zero, err
		}
		return fn(ctx, infinite.Auth{Spartan: jetons.SpartanToken, Clearance: jetons.ClearanceToken})
	})
	if err != nil {
		return zero, s.refuser(ctx, op, err, attrs)
	}
	return res, nil
}

// jetonsDe rend les jetons du joueur xuid : ceux que le filet d'authentification vient de poser pour
// CE joueur, sinon ceux du helper canonique. Des jetons posés pour un autre porteur ne servent pas.
func (s *HaloSource) jetonsDe(ctx context.Context, xuid string) (*domain.HaloTokens, error) {
	jetons := ctxkeys.HaloTokens(ctx)
	if jetons == nil || ctxkeys.TokensOwnerXUID(ctx) != xuid {
		var err error
		if jetons, err = s.tokens(ctx, xuid); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrNoToken, err)
		}
	}
	if jetons == nil || jetons.SpartanToken == "" {
		return nil, ErrNoToken
	}
	return jetons, nil
}

// refuser journalise l'échec d'une lecture (jamais un jeton : la brique masque les siens et on n'en
// nomme aucun) puis le rend enveloppé, la cause restant lisible par errors.Is / errors.As.
func (s *HaloSource) refuser(ctx context.Context, op string, err error, attrs []any) error {
	args := append([]any{"op", op, "err", err}, attrs...)
	if errors.Is(err, context.Canceled) {
		slog.WarnContext(ctx, "scene3d: lecture de l'API Halo interrompue", args...)
	} else {
		slog.ErrorContext(ctx, "scene3d: lecture de l'API Halo échouée", args...)
	}
	return fmt.Errorf("scene3d: %s: %w", op, err)
}
