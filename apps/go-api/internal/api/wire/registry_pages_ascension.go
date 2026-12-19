package wire

import (
	"context"
	"sync"
	"time"

	"levelup/go-api/internal/campaign"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/profilerepo"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/ascension"
)

// AscensionService assemble le service du profil par dimensions : pour chaque joueur, les lectures de ses
// bases, les capacités de son titre et, quand ses référentiels existent, le début de la saison courante.
func (r *ServiceRegistry) AscensionService() *ascension.Service {
	return ascension.New(func(ctx context.Context, slug string) (ascension.Scope, error) {
		pdb, err := r.Resolve()(ctx, slug)
		if err != nil {
			return ascension.Scope{}, err
		}
		return r.ascensionScope(pdb), nil
	})
}

// ascensionScope réunit les lectures des bases du joueur et les capacités de son titre : de quoi servir son
// profil par dimensions et mesurer ses caps.
func (r *ServiceRegistry) ascensionScope(pdb *duckdb.PlayerDB) ascension.Scope {
	caps := r.capabilitiesForPDB(pdb)
	sc := ascension.Scope{
		XUID:        pdb.XUID,
		Dims:        profilerepo.New(pdb).WithRadarRange(r.radarRangeFor(pdb)).WithKillSourceClassifier(r.killSourceClassifierFor(pdb)),
		Patterns:    duckdb.NewPatternsRepo(pdb).WithMapGroupRules(r.mapGroupRulesFor(pdb)),
		Has:         caps.Has,
		DamageTaken: games.ProvidesDamageTaken(pdb.TitleSlug),
		KillJournal: games.JournalDesMortsFiable(caps),
		WeaponImage: r.weaponImageByKeyFor(pdb),
	}
	if pdb.Metadata != nil {
		meta := duckdb.NewMetadataRepo(pdb)
		sc.SeasonStart = func(ctx context.Context) (*time.Time, error) {
			season, err := meta.GetCurrentSeason(ctx, pdb.TitleSlug)
			if err != nil || season == nil {
				return nil, err
			}
			return &season.StartDate, nil
		}
	}
	return sc
}

// campaignSamples rend la mesure des caps du joueur : la valeur de la dimension par match, comme sur son
// profil.
func (r *ServiceRegistry) campaignSamples(pdb *duckdb.PlayerDB) campaign.SampleProvider {
	return ascension.NewDimensionSamples(r.ascensionScope(pdb))
}

// CampaignScopeResolver rend le résolveur des dépôts de campagne : le dépôt de la base du joueur et la mesure
// des dimensions.
func (r *ServiceRegistry) CampaignScopeResolver() port.CampaignScopeResolver {
	return func(ctx context.Context, playerSlug string) (port.CampaignScope, error) {
		pdb, err := r.Resolve()(ctx, playerSlug)
		if err != nil {
			return port.CampaignScope{}, err
		}
		sc := duckdb.NewCampaignScope(pdb)
		sc.Samples = r.campaignSamples(pdb)
		return sc, nil
	}
}

// weaponImageByKeyFor rend « clé d'arme -> URL du pictogramme » d'après le référentiel de pictogrammes du
// titre (port.KillSourceIconCatalog), construit à la première demande ; nil quand le titre n'en énumère pas.
func (r *ServiceRegistry) weaponImageByKeyFor(pdb *duckdb.PlayerDB) func(string) string {
	catalog, ok := r.assetURLFor(pdb.TitleSlug).(port.KillSourceIconCatalog)
	if !ok {
		return nil
	}
	var (
		once   sync.Once
		images map[string]string
	)
	return func(key string) string {
		once.Do(func() {
			images = map[string]string{}
			for _, ic := range catalog.KillSourceIconsByKey() {
				images[ic.WeaponKey] = ic.ImageURL
			}
		})
		return images[key]
	}
}
