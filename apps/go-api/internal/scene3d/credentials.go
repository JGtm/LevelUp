package scene3d

// credentials.go : ce que LevelUp prête à la scène pour qu'elle lise l'API Halo elle-même (ADR 0051) : un client
// HTTP dont le transport passe par la garde réseau de LevelUp, et les jetons du joueur de l'appel.
//
// Le fichier n'importe pas la scène : [Host.Register] (étiquette `scene3d`) assemble ces pièces dans la
// configuration de la scène (`HTTPClient`, `Credentials`). Ses tests tournent donc sans l'étiquette.
//
// LA GARDE RÉSEAU. La scène copie le client qu'on lui prête, remplace son `CheckRedirect` et émet par
// `client.Do` : une garde posée dans un `haloapi.Doer` (ADR 0042) ne serait jamais consultée. Elle vit donc dans
// le `Transport` ([NewHTTPClient]), par où passent aussi les redirections suivies.
//
// LE JETON. Chaque lecture se fait pour un joueur, celui que l'appelant pose dans le contexte par [WithPlayer] :
// le joueur du match qu'il enregistre. Le jeton de ce joueur se lit par `tokencache.ResolveFreshPlayerTokens`
// (cache au jeton valide, nouvelle dérivation sinon), et un refus 401 ou 403 de la scène rejoue l'enregistrement
// UNE fois avec un jeton frais du même joueur par `tokencache.RetryWithFreshTokens`. Aucun autre chemin ne
// fournit de jeton : ni la mise en commun (ADR 0038), ni le premier joueur disponible, ni une lecture du magasin
// de jetons (ADR 0023), ni un jeton posé par le contexte pour un autre joueur. Un contexte sans joueur, ou un
// joueur sans jeton, est une erreur typée ([ErrNoPlayer], [ErrNoToken]) rendue avant toute requête.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/auth/tokencache"
	"levelup/go-api/internal/platform/netguard"
)

const (
	// surfaceReseau nomme la sortie de la scène dans le journal de netguard (coupe-circuit démo).
	surfaceReseau = "scene3d.halo_api"
	// delaiLecture borne chaque requête de la scène vers les services Halo.
	delaiLecture = 30 * time.Second
)

var (
	// ErrNoPlayer : l'appel n'a pas de joueur ; l'appelant n'a pas posé [WithPlayer].
	ErrNoPlayer = errors.New("scene3d: aucun joueur pour la lecture de l'API Halo")
	// ErrNoToken : le joueur n'a pas de jeton Halo exploitable.
	ErrNoToken = errors.New("scene3d: aucun jeton Halo pour le joueur")
)

type cleJoueur struct{}

// WithPlayer rend un contexte dont les lectures de la scène se font avec le jeton du joueur xuid.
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

// gardeTransport est le `http.RoundTripper` qui consulte netguard avant toute émission, redirections suivies
// comprises : une sortie refusée (mode démo) rend [netguard.ErrOffline] sans requête.
type gardeTransport struct {
	surface string
	next    http.RoundTripper
}

// RoundTrip refuse la requête quand la garde la refuse, sinon la passe au transport suivant. Un transport
// ferme le corps de la requête même en cas d'erreur.
func (g gardeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := netguard.Check(req.Context(), g.surface); err != nil {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		return nil, err
	}
	return g.next.RoundTrip(req)
}

// NewHTTPClient rend le client HTTP que la scène reçoit : une copie de base (vide : un client au délai de
// lecture) dont le transport passe par la garde réseau. base n'est pas modifié.
func NewHTTPClient(base *http.Client) *http.Client {
	c := &http.Client{Timeout: delaiLecture}
	if base != nil {
		cp := *base
		c = &cp
	}
	next := c.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	c.Transport = gardeTransport{surface: surfaceReseau, next: next}
	return c
}

// jetonsDuJoueur rend les jetons du joueur de l'appel : ceux que le filet d'authentification vient de poser pour
// CE joueur, sinon ceux de tokens (vide : le helper canonique). Des jetons posés pour un autre porteur ne servent pas.
func jetonsDuJoueur(ctx context.Context, tokens TokenFunc) (*domain.HaloTokens, error) {
	xuid := joueurDe(ctx)
	if xuid == "" {
		return nil, ErrNoPlayer
	}
	if tokens == nil {
		tokens = tokencache.ResolveFreshPlayerTokens
	}
	jetons := ctxkeys.HaloTokens(ctx)
	if jetons == nil || ctxkeys.TokensOwnerXUID(ctx) != xuid {
		var err error
		if jetons, err = tokens(ctx, xuid); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrNoToken, err)
		}
	}
	if jetons == nil || jetons.SpartanToken == "" {
		return nil, ErrNoToken
	}
	return jetons, nil
}

// avecFiletAuth exécute fn (un enregistrement qui lit ses jetons par [jetonsDuJoueur]) sous le filet du refus
// d'authentification : le filet relit le joueur du contexte pour re-dériver SON jeton. Sans joueur, fn tourne
// seul et rend [ErrNoPlayer] avant toute requête.
func avecFiletAuth(ctx context.Context, fn func(context.Context) error) error {
	if xuid := joueurDe(ctx); xuid != "" {
		ctx = ctxkeys.WithHaloXUID(ctx, xuid)
	}
	_, err := tokencache.RetryWithFreshTokens(ctx, estRefusAuth, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	})
	return err
}

// estRefusAuth dit si l'erreur de la scène est un refus 401 ou 403 d'un service Halo. La scène ne type pas ce
// refus : elle le range sous le texte « Halo service returned HTTP <code> ». Si ce texte change, le filet ne se
// déclenche plus et l'enregistrement échoue une fois de plus avant qu'un nouvel essai rende un jeton frais :
// `TestEstRefusAuth` tient le texte attendu.
func estRefusAuth(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Halo service returned HTTP 401") || strings.Contains(msg, "Halo service returned HTTP 403")
}
