package wire

// replay3d.go — l'assemblage de la scène du rejeu 3D : le service qui l'ouvre selon le réglage, avec l'adaptateur
// `internal/scene3d` (source des lectures Halo, règle d'origine de LevelUp, révision de build), puis son
// ouverture au démarrage et sa fermeture à l'arrêt, appelées par cmd/server.

import (
	"context"
	"fmt"
	"net/http"

	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/friendstore"
	"levelup/go-api/internal/platform/groupstore"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/scene3d"
	"levelup/go-api/internal/service/replay3d"
)

// *scene3d.Host est la scène que le service ouvre : la contrainte se vérifie dans les deux builds.
var _ port.Scene3D = (*scene3d.Host)(nil)

// scene3d.HostPresent est la consultation de présence d'un dossier des fichiers 3D.
var (
	_ port.Scene3DPresence     = scene3d.HostPresent
	_ port.Scene3DPeerPresence = scene3d.OtherHostPresent
)

// scene3d.ReadFormat et scene3d.RaiseFormat sont le tampon de format du dossier des fichiers 3D.
var (
	_ port.Scene3DFormatRead  = scene3d.ReadFormat
	_ port.Scene3DFormatRaise = scene3d.RaiseFormat
)

// scene3d.Shared tient les dernières ouvertures communes du dossier des fichiers 3D.
var _ port.Scene3DShared = scene3d.Shared{}

// NewReplay3DService assemble le service de la scène 3D. Sous un profil sans la capacité
// `UseGameInstall` (tout sauf le bureau), il n'ouvre jamais rien. La scène habille de leur vraie armure les profils
// déclarés, leurs amis (liste d'amis, convertie en xuid par `alias`, lecture locale) et les membres d'escouade ;
// les autres reçoivent une armure basique.
func NewReplay3DService(
	cfg *config.AppConfig, store *settings_platform.Store, groups *groupstore.GroupStore,
	alias func(ctx context.Context, titleSlug string, gamertags []string) (map[string]string, error),
) *replay3d.Service {
	amis := newCercleAmis(cfg.DBProfilesPath, cfg.RuntimePaths().PlayerFriendsPath(),
		func() ([]domain.PlayerSummary, error) { return cfg.LoadPlayers() },
		friendstore.NewFriendStore(cfg.RuntimePaths().PlayerFriendsPath()), alias)
	return replay3d.New(replay3d.Config{
		Open:    sceneOpener(middleware.OriginAllowed(cfg.CORSOrigins), habilleVraiment(cfg.HasDeclaredProfile, groupsOf(groups), amis.estAmi)),
		Capable: cfg.Capabilities.UseGameInstall,
		Settings: func() (domain.Replay3DSettings, error) {
			s, err := store.Load()
			if err != nil {
				return domain.Replay3DSettings{}, fmt.Errorf("lecture des réglages: %w", err)
			}
			return s.Replay3D, nil
		},
		DataDir: func() string { return cfg.PathResolver().Replay3DRoot() },
		Folder: replay3d.FolderConfig{
			StateDir:     func() string { return cfg.PathResolver().Replay3DStateDir() },
			DefaultDir:   func() string { return cfg.PathResolver().Roots().DefaultReplay3DRoot() },
			Presence:     scene3d.HostPresent,
			PeerPresence: scene3d.OtherHostPresent,
			Shared:       scene3d.Shared{},
			Format:       scene3d.CompiledFormat(),
			ReadFormat:   scene3d.ReadFormat,
			RaiseFormat:  scene3d.RaiseFormat,
		},
	})
}

// sceneOpener rend l'ouverture d'un hôte de la scène : la règle d'origine de LevelUp pour les requêtes mutatrices ;
// `dresses` dit qui porte sa vraie armure ([habilleVraiment]) ;
// le réseau (client gardé par netguard) et les jetons du joueur de l'appel sont ceux que `scene3d` prête à la scène.
func sceneOpener(allow func(*http.Request) bool, dresses func(xuid string) bool) port.Scene3DOpener {
	return func(ctx context.Context, at port.Scene3DPlacement) (port.Scene3D, error) {
		h, err := scene3d.Open(ctx, scene3d.Config{
			DataDir:          at.DataDir,
			GameRoot:         at.GameRoot,
			AllowOrigin:      allow,
			DressesRealArmor: dresses,
		})
		if err != nil {
			return nil, err
		}
		return h, nil
	}
}

// WithReplay3D attache le service de la scène 3D : cmd/server l'ouvre au démarrage et le ferme à l'arrêt.
func (r *ServiceRegistry) WithReplay3D(svc *replay3d.Service) *ServiceRegistry {
	r.replay3D = svc
	return r
}

// Replay3D rend le service de la scène 3D (nil tant qu'il n'est pas attaché).
func (r *ServiceRegistry) Replay3D() *replay3d.Service { return r.replay3D }

// OpenReplay3D ouvre la scène 3D selon le réglage enregistré, quand le profil l'offre et que le rejeu 3D est
// actif. Un échec est journalisé par le service et laisse le rejeu 2D intact.
func (r *ServiceRegistry) OpenReplay3D(ctx context.Context) {
	if r == nil || r.replay3D == nil {
		return
	}
	r.connectReplay3DSync()
	r.replay3D.Start(ctx)
}

// CloseReplay3D ferme la scène 3D : ses requêtes en cours finissent (dans la limite de son délai), sa file de
// constructions s'arrête, et elle ne se rouvre plus. À appeler avant la fin propre du serveur.
func (r *ServiceRegistry) CloseReplay3D(ctx context.Context) {
	if r == nil || r.replay3D == nil {
		return
	}
	disconnectReplay3DSync()
	r.replay3D.Close(ctx)
}

// replay3DSourceFor rend la lecture de la scène 3D pour un titre, consommée par les services de listes (repère
// « rejeu 3D » et filtre « Avec rejeu 3D »). La scène est lue à chaque requête : elle s'ouvre et se ferme avec le
// réglage. Sans service attaché, ou sans scène ouverte, la lecture est vide.
func (r *ServiceRegistry) replay3DSourceFor(titleSlug string) port.Replay3DAvailabilitySource {
	return func() port.Replay3DAvailability {
		if r.replay3D == nil {
			return port.Replay3DAvailability{}
		}
		return r.replay3D.Availability(titleSlug)
	}
}
