package wire

// replay3d_armures.go — qui porte sa vraie armure dans le rejeu 3D : le joueur suivi (déclaré dans
// db_profiles.json) et les membres de ses escouades (groups.json). Les autres reçoivent une armure basique,
// plus rapide à ouvrir. La liste se relit à chaque demande de la scène : un ami ajouté est habillé à la
// prochaine ouverture d'un match, sans redémarrage.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/groupstore"
)

// habilleVraiment rend la décision de la scène pour un xuid : vrai s'il est un profil déclaré (`declared`) ou
// membre d'un groupe (`groups`, nil : aucun groupe). Un xuid vide n'est jamais habillé. Une lecture en échec est
// journalisée et ne donne pas l'armure : le joueur reçoit une basique, jamais un refus d'ouvrir le match.
func habilleVraiment(declared func(xuid string) (bool, error), groups func() ([]domain.Group, error)) func(string) bool {
	return func(xuid string) bool {
		if xuid == "" {
			return false
		}
		ok, err := declared(xuid)
		if err != nil {
			slog.WarnContext(context.Background(), "rejeu 3D: profils illisibles, armure basique", "err", err)
		} else if ok {
			return true
		}
		if groups == nil {
			return false
		}
		list, err := groups()
		if err != nil {
			slog.WarnContext(context.Background(), "rejeu 3D: escouades illisibles, armure basique", "err", err)
			return false
		}
		for i := range list {
			if list[i].HasMember(xuid) {
				return true
			}
		}
		return false
	}
}

// groupsOf rend la lecture des groupes du magasin, nil sans magasin.
func groupsOf(g *groupstore.GroupStore) func() ([]domain.Group, error) {
	if g == nil {
		return nil
	}
	return g.List
}
