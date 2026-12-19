package wire

// replay3d_armures.go — l'assemblage de la règle « qui porte sa vraie armure » du rejeu 3D (service/replay3d) : les
// fermetures de lecture des profils, de la liste d'amis, des escouades, des alias locaux d'un titre et l'empreinte
// des fichiers dont dépend le cercle d'amis. La règle elle-même vit dans le service.

import (
	"context"
	"fmt"
	"os"
	"strings"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/friendstore"
	"levelup/go-api/internal/platform/groupstore"
	"levelup/go-api/internal/service/replay3d"
)

// newArmorRule assemble la règle sur la configuration, la liste d'amis, le magasin d'escouades (nil : aucune) et la
// conversion locale gamertag -> xuid d'un titre.
func newArmorRule(
	cfg *config.AppConfig, groups *groupstore.GroupStore,
	alias func(ctx context.Context, titleSlug string, gamertags []string) (map[string]string, error),
) *replay3d.ArmorRule {
	friendsPath := cfg.RuntimePaths().PlayerFriendsPath()
	return replay3d.NewArmorRule(replay3d.ArmorSources{
		Declared:    cfg.HasDeclaredProfile,
		Players:     func() ([]domain.PlayerSummary, error) { return cfg.LoadPlayers() },
		Friends:     friendstore.NewFriendStore(friendsPath).Get,
		Groups:      groupsOf(groups),
		Resolve:     alias,
		Fingerprint: filesFingerprint(cfg.DBProfilesPath, friendsPath),
	})
}

// groupsOf rend la lecture des groupes du magasin, nil sans magasin.
func groupsOf(g *groupstore.GroupStore) func() ([]domain.Group, error) {
	if g == nil {
		return nil
	}
	return g.List
}

// filesFingerprint rend l'empreinte (date et taille) des fichiers : elle change quand l'un d'eux change ; un fichier
// absent compte pour une empreinte vide.
func filesFingerprint(paths ...string) func() string {
	return func() string {
		var b strings.Builder
		for _, p := range paths {
			if info, err := os.Stat(p); err == nil {
				fmt.Fprintf(&b, "%d:%d;", info.ModTime().UnixNano(), info.Size())
			} else {
				b.WriteString("-;")
			}
		}
		return b.String()
	}
}

// XUIDsByGamertags rend les xuid connus localement (alias de la base partagée du titre, ouverte en lecture) des
// gamertags donnés, indexés par le gamertag en minuscules. Aucun appel réseau : un gamertag jamais croisé est absent.
func (r *ServiceRegistry) XUIDsByGamertags(ctx context.Context, titleSlug string, gamertags []string) (map[string]string, error) {
	shared, release, err := r.titleBases().ReadShared(ctx, titleSlug)
	if err != nil {
		return nil, err
	}
	defer release()
	return duckdb.NewXuidAliasRepo(shared).XUIDsByGamertags(ctx, gamertags)
}
