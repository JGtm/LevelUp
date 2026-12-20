package teammates

import (
	"context"
	"errors"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/squadagg"
)

// chargerMembre lit l'historique canonique d'UN membre de l'escouade : sa base personnelle
// d'abord (LoadFor), puis, quand il n'en a pas (games.ErrCapabilityNotSupported : non suivi, ou
// suivi sans base encore) et que son xuid est connu, la seule base partagée (LoadSharedFor) :
// ses lignes y portent les mêmes chiffres, sans note de performance, session ni rang.
//
// sansBase est la cause du repli (l'erreur de LoadFor) quand les lignes viennent de la base
// partagée seule, nil quand elles viennent de sa base personnelle : l'appelant qui signale les
// données incomplètes (teammates_data_issues.go) la lit, les autres l'ignorent. err est une
// vraie panne, ou l'absence de base quand aucun xuid n'est connu ou que la base partagée n'est
// pas câblée : dans ce cas l'erreur d'origine de LoadFor est rendue telle quelle.
//
// Le xuid est celui déjà résolu par la page (TeammateRow.XUID) : jamais une résolution par nom ici.
func chargerMembre(
	ctx context.Context, loader squadagg.SquadV2Loader, slug, gamertag, xuid string,
) (rows []canonical.PlayerMatchRow, sansBase, err error) {
	rows, err = loader.LoadFor(ctx, slug, gamertag, port.PlayerMatchFilters{})
	if err == nil {
		return rows, nil, nil
	}
	if xuid == "" || !errors.Is(err, games.ErrCapabilityNotSupported) {
		return nil, nil, err
	}
	partage, perr := loader.LoadSharedFor(ctx, slug, xuid, gamertag, port.PlayerMatchFilters{})
	if perr != nil {
		if errors.Is(perr, games.ErrCapabilityNotSupported) {
			return nil, nil, err
		}
		return nil, nil, perr
	}
	return partage, err, nil
}

// chargerMembre lit un membre par le chargeur de la requête, avec le xuid que la page a résolu.
func (s *TeammatesService) chargerMembre(
	ctx context.Context, gamertag string,
) (rows []canonical.PlayerMatchRow, sansBase, err error) {
	return chargerMembre(ctx, s.squadLoader, s.titleSlug, gamertag, s.xuidsMembres[gamertag])
}

// xuidsDesMembres : gamertag -> xuid des coéquipiers dont la page connaît le xuid.
func xuidsDesMembres(teammates []domain.TeammateRow) map[string]string {
	out := make(map[string]string, len(teammates))
	for _, t := range teammates {
		if t.XUID != nil && *t.XUID != "" {
			out[t.Gamertag] = *t.XUID
		}
	}
	return out
}
