// Package weaponprecisionload charge, pour un périmètre de matchs, ce que le calcul de
// analysis/weaponprecision lit : les lignes par (match, joueur, arme), le compteur du jeu et l'ensemble des
// armes à tête. C'est l'unique appelant des lectures LoadWeaponAccuracy* du port : les six pages qui servent
// le bloc « Précision » (match, Sessions, Synthèse, Escouade, Séries, Tendances) passent toutes par ici.
//
// Le paquet est importé par `service` et par `service/teammates`, qui ne peut pas importer son parent.
// Le chargement est best-effort : tout échec se journalise puis donne un résultat nul, que l'appelant sert
// comme « pas de bloc ».
package weaponprecisionload

import (
	"context"
	"errors"
	"log/slog"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// Scope décrit ce qu'une page charge : le titre, le filtre (matchs et joueur par gamertag ou par xuids) et
// le nom de l'appelant, qui préfixe les journaux.
type Scope struct {
	Slug   string
	Filter port.WeaponAccuracyFilters
	Caller string
}

// Data est la précision chargée d'un périmètre. Un joueur se lit par Input ; les fonctions Block, Series et
// TrendsRows posent les libellés de la langue de la requête.
type Data struct {
	rows           []domain.WeaponPrecisionRow
	counters       []domain.MatchShotCounter
	capable        map[string]bool
	headsAvailable bool
	labels         map[string]string
	filterXUIDs    []string
}

// HeadsAvailable dit si le titre sert la part des têtes (capacité de titre `weapon_head_hits`).
func HeadsAvailable(slug string) bool {
	d := titlePkg.DefaultRegistry().Get(slug)
	return d != nil && d.HasCapability(titlePkg.CapWeaponHeadHits)
}

// Load charge le périmètre. Retourne nil, sans erreur, quand le dépôt manque, que le périmètre est vide, que
// le titre n'a aucune source de précision par arme (capability absente, Debug) ou que la lecture échoue
// (anomalie, Warn). Une panne du compteur du jeu ou des totaux de têtes se journalise et dégrade : sans
// compteur, « Toutes armes » est la somme des armes de chaque match ; sans totaux, la tête est indisponible.
func Load(ctx context.Context, repo port.WeaponAccuracyRepository, sc Scope) *Data {
	if repo == nil || sc.Filter.Validate() != nil {
		return nil
	}
	rows, err := repo.LoadWeaponAccuracyByMatch(ctx, sc.Slug, sc.Filter)
	if err != nil {
		logLoadFailure(ctx, sc, "weapon accuracy", err)
		return nil
	}
	d := &Data{filterXUIDs: sc.Filter.XUIDs, labels: map[string]string{}}
	d.addRows(rows)
	counters, err := repo.LoadMatchShotCounters(ctx, sc.Slug, sc.Filter)
	if err != nil {
		logLoadFailure(ctx, sc, "shot counters", err)
	}
	d.counters = counters
	d.headsAvailable = HeadsAvailable(sc.Slug)
	if d.headsAvailable {
		totals, err := repo.LoadWeaponHeadTotals(ctx, sc.Slug)
		if err != nil {
			logLoadFailure(ctx, sc, "weapon head totals", err)
			d.headsAvailable = false
		}
		d.capable = weaponprecision.HeadCapableWeapons(totals)
	}
	return d
}

// logLoadFailure : une capability absente est légitime (Debug) ; toute autre erreur est une anomalie (Warn).
func logLoadFailure(ctx context.Context, sc Scope, what string, err error) {
	if errors.Is(err, games.ErrCapabilityNotSupported) {
		slog.DebugContext(ctx, sc.Caller+": "+what+" capability absente", "title", sc.Slug)
		return
	}
	slog.WarnContext(ctx, sc.Caller+": "+what+" query failed (best-effort, fallback nil)",
		"title", sc.Slug, "match_count", len(sc.Filter.MatchIDs), "err", err)
}

// addRows range les lignes du dépôt et retient le libellé des armes servables : un libellé résolu et une
// classe à précision pertinente (grenade, mêlée, capacités et véhicules sont écartés).
func (d *Data) addRows(rows []port.WeaponAccuracyMatchRow) {
	d.rows = make([]domain.WeaponPrecisionRow, 0, len(rows))
	for _, r := range rows {
		d.rows = append(d.rows, r.WeaponPrecisionRow)
		if r.Label != "" && domain.WeaponClassHasAccuracy(r.Class) {
			d.labels[r.WeaponID] = r.Label
		}
	}
}

// Input retourne l'entrée du calcul pour un joueur et un périmètre de matchs. Un xuid vide désigne le joueur
// principal du chargement (PrimaryXUID).
func (d *Data) Input(xuid string, matches []weaponprecision.ScopeMatch) weaponprecision.Input {
	if xuid == "" {
		xuid = d.PrimaryXUID()
	}
	return weaponprecision.Input{
		XUID:           xuid,
		Matches:        matches,
		Rows:           d.rows,
		Counters:       d.counters,
		HeadCapable:    d.capable,
		HeadsAvailable: d.headsAvailable,
		Label: func(id string) (string, bool) {
			l, ok := d.labels[id]
			return l, ok
		},
	}
}

// PrimaryXUID retourne le xuid du joueur d'un chargement par gamertag : le seul xuid demandé, à défaut celui
// qui porte le plus de compteurs puis de lignes (un gamertag peut désigner plusieurs xuids d'alias).
func (d *Data) PrimaryXUID() string {
	if len(d.filterXUIDs) == 1 {
		return d.filterXUIDs[0]
	}
	count := map[string]int{}
	for _, c := range d.counters {
		count[c.XUID] += 2
	}
	for _, r := range d.rows {
		count[r.XUID]++
	}
	best, bestN := "", 0
	for x, n := range count {
		if n > bestN || (n == bestN && x < best) {
			best, bestN = x, n
		}
	}
	return best
}

// AllWeaponsLabel retourne le libellé « Toutes armes » dans la langue de la requête.
func AllWeaponsLabel(ctx context.Context) string {
	return i18n.Msg(i18n.FromContext(ctx), "precision.all_weapons", nil)
}
