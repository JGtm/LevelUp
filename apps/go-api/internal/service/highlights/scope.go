package highlights

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// scope.go — LES TEMPS FORTS D'UN PÉRIMÈTRE DE MATCHS (onglet « Temps forts » de Médias).
//
// LE PÉRIMÈTRE EST CELUI DE L'EXPLORER, ET SES COLONNES AUSSI. Les matchs viennent de la lecture de l'Explorer
// (port.MatchHistoryService.GetPage, avec les mêmes filtres) : mêmes lignes, mêmes indicateurs dérivés (FDA,
// performance, rang) ; rien n'en est recalculé ici. Les moments viennent des fichiers de temps forts, lus une
// fois par match et par construction.
//
// UNE CONSTRUCTION, PUIS DES PAGES. La construction lit tous les fichiers du périmètre ; elle est gardée par
// joueur suivi (port.HighlightsScopeCache, retirée en fin de synchronisation) sous une clé qui ne porte ni le
// tri ni la page : changer de page ou de tri ne relit rien.

const (
	// scopeMatchCeiling : le plus grand nombre de matchs lus pour un périmètre (les plus récents). Au-delà, la
	// réponse le dit (Summary.Truncated). La lecture de l'Explorer accepte le même plafond de page.
	scopeMatchCeiling = 3000
	// scopeReadWorkers : lectures de fichiers de temps forts menées en parallèle.
	scopeReadWorkers = 8
)

// BrowserDeps regroupe ce dont [Browser] dépend.
type BrowserDeps struct {
	// History donne les matchs du périmètre (lecture de l'Explorer).
	History port.MatchHistoryService
	// Reader lit les fichiers de temps forts ; nil : le titre n'en produit pas.
	Reader port.HighlightsReader
	// Names résout les gamertags des coéquipiers ; nil : moments servis sans gamertag.
	Names port.GamertagResolver
	// Cache garde les lignes d'un périmètre ; nil : chaque requête reconstruit.
	Cache port.HighlightsScopeCache
	// ActiveXUID et ActiveGamertag : le joueur du chemin, dont les moments sont toujours listés.
	ActiveXUID, ActiveGamertag string
	// Rejections donne les moments que le joueur du chemin a écartés (suppression de leur clip, D-12) ; nil : aucun.
	Rejections port.MomentRejections
	// Audience dit quels coéquipiers demandés se listent : ses amis seulement. Nil : le joueur du chemin seul.
	Audience *Audience
}

// Browser implémente port.HighlightsScopeService.
type Browser struct{ deps BrowserDeps }

var _ port.HighlightsScopeService = (*Browser)(nil)

// NewBrowser construit le service d'un joueur.
func NewBrowser(deps BrowserDeps) *Browser {
	if deps.Audience == nil {
		deps.Audience = NewAudience(deps.ActiveXUID, nil)
	}
	return &Browser{deps: deps}
}

// QueryScope rend une page des temps forts du périmètre. Un périmètre sans match ou sans moment rend une page
// vide.
func (b *Browser) QueryScope(ctx context.Context, q domain.HighlightsScopeQuery) (domain.HighlightsScopePage, error) {
	if b.deps.Reader == nil {
		return domain.HighlightsScopePage{}, fmt.Errorf("temps forts d'un périmètre : %w", games.ErrCapabilityNotSupported)
	}
	selected := b.selectedPlayers(ctx, q.TeammateXUIDs)
	variant, err := scopeVariant(i18n.FromContext(ctx), q, selected)
	if err != nil {
		return domain.HighlightsScopePage{}, err
	}
	build := func(ctx context.Context) (domain.HighlightsScopeSet, bool, error) {
		return b.build(ctx, q, selected)
	}
	var set domain.HighlightsScopeSet
	if b.deps.Cache != nil {
		set, err = b.deps.Cache.Load(ctx, variant, build)
	} else {
		set, _, err = build(ctx)
	}
	if err != nil {
		return domain.HighlightsScopePage{}, err
	}
	set = b.withoutRejected(ctx, set)
	sortRecords(set.Records, q.SortField, q.SortDir)
	records, meta := paginateRecords(set.Records, q.Pagination)
	return domain.HighlightsScopePage{Summary: set.Summary, Records: records, Pagination: meta}, nil
}

// withoutRejected retire du périmètre les moments que le joueur a écartés. Le filtre passe APRÈS le cache : écarter un
// moment ne rebâtit pas le périmètre. Une lecture en échec est tracée et laisse le périmètre entier (le moment reste listé,
// il ne disparaît jamais par erreur).
func (b *Browser) withoutRejected(ctx context.Context, set domain.HighlightsScopeSet) domain.HighlightsScopeSet {
	if b.deps.Rejections == nil {
		return set
	}
	rejected, err := b.deps.Rejections.RejectedMoments(ctx, b.deps.ActiveGamertag)
	if err != nil {
		slog.WarnContext(ctx, "temps forts : moments écartés illisibles, aucun retiré", "err", err)
		return set
	}
	if len(rejected) == 0 {
		return set
	}
	kept := make([]domain.HighlightsScopeRecord, 0, len(set.Records))
	matches := map[string]struct{}{}
	for _, r := range set.Records {
		key := domain.MomentVoteKey(title.FilmShortMatchID(r.Match.MatchID), r.Moment.ID, r.Moment.XUID)
		if _, gone := rejected[key]; gone {
			continue
		}
		kept = append(kept, r)
		matches[r.Match.MatchID] = struct{}{}
	}
	set.Records = kept
	set.Summary.TotalMoments = len(kept)
	set.Summary.MatchesWithMoments = len(matches)
	return set
}

// selectedPlayers rend l'ensemble des joueurs dont on liste les moments : le joueur actif et ceux des coéquipiers
// demandés que l'audience lit (ses amis ; sans doublon ni xuid vide). Un coéquipier de la composition qui n'est pas un
// ami n'est pas listé.
func (b *Browser) selectedPlayers(ctx context.Context, teammates []string) map[string]struct{} {
	out := map[string]struct{}{}
	if b.deps.ActiveXUID != "" {
		out[b.deps.ActiveXUID] = struct{}{}
	}
	audience := b.deps.Audience.Players(ctx)
	dropped := 0
	for _, x := range teammates {
		if x = strings.TrimSpace(x); x == "" {
			continue
		}
		if _, ok := audience[x]; ok {
			out[x] = struct{}{}
		} else {
			dropped++
		}
	}
	if dropped > 0 {
		slog.DebugContext(ctx, "temps forts : coéquipiers de la composition hors amis non listés", "count", dropped)
	}
	return out
}

// scopeVariant est la clé de cache d'un périmètre : la langue (les libellés des lignes en dépendent), le
// périmètre de matchs et les joueurs choisis. Ni le tri ni la page n'y entrent.
func scopeVariant(loc i18n.Locale, q domain.HighlightsScopeQuery, selected map[string]struct{}) (string, error) {
	xuids := make([]string, 0, len(selected))
	for x := range selected {
		xuids = append(xuids, x)
	}
	sort.Strings(xuids)
	raw, err := json.Marshal(struct {
		Filters domain.FilterContextInput
		Solo    []string
		Squad   []string
		Players []string
	}{q.Filters, q.PickedSoloSessionLabels, q.PickedSquadSessionLabels, xuids})
	if err != nil {
		return "", fmt.Errorf("clé de la liste des temps forts : %w", err)
	}
	sum := sha256.Sum256(raw)
	return "highlights:" + string(loc) + ":" + hex.EncodeToString(sum[:]), nil
}

// build construit toutes les lignes du périmètre : les matchs de l'Explorer, leurs fichiers de temps forts,
// les moments des joueurs choisis, les gamertags. `degraded` : un fichier n'a pas pu être lu ou un nom n'a pas
// pu être résolu ; le résultat est servi mais pas gardé.
func (b *Browser) build(ctx context.Context, q domain.HighlightsScopeQuery, selected map[string]struct{}) (domain.HighlightsScopeSet, bool, error) {
	page, err := b.deps.History.GetPage(ctx, domain.MatchHistoryQueryRequest{
		Filters:                  q.Filters,
		PickedSoloSessionLabels:  q.PickedSoloSessionLabels,
		PickedSquadSessionLabels: q.PickedSquadSessionLabels,
		Pagination:               domain.PaginationRequest{Page: 1, PageSize: scopeMatchCeiling},
		SortField:                domain.HighlightsSortStartTime,
		SortDir:                  domain.HighlightsSortDesc,
	})
	if err != nil {
		return domain.HighlightsScopeSet{}, false, fmt.Errorf("matchs du périmètre des temps forts : %w", err)
	}
	matches := page.Table.Items
	summary := domain.HighlightsScopeSummary{
		Truncated: page.Summary.TotalMatchesScoped > len(matches),
	}
	files, err := b.readFiles(ctx, matches)
	if err != nil {
		return domain.HighlightsScopeSet{}, false, err
	}
	loc := i18n.FromContext(ctx)
	var records []domain.HighlightsScopeRecord
	degraded := false
	for i, f := range files {
		switch {
		case f.missing:
			summary.MatchesAwaitingHighlights++
		case f.err != nil:
			degraded = true
		default:
			got := b.recordsOf(loc, matches[i], f.file, selected)
			if len(got) > 0 {
				summary.MatchesWithMoments++
			}
			records = append(records, got...)
		}
	}
	summary.TotalMoments = len(records)
	if b.nameRecords(ctx, records) {
		degraded = true
	}
	return domain.HighlightsScopeSet{Records: records, Summary: summary}, degraded, nil
}

// recordsOf rend les lignes d'un match : ses moments des joueurs choisis, dans l'ordre du rejeu.
func (b *Browser) recordsOf(loc i18n.Locale, match domain.MatchHistoryRow, file port.MatchHighlights,
	selected map[string]struct{}) []domain.HighlightsScopeRecord {
	var moments []domain.HighlightMoment
	for _, p := range file.Players {
		if _, ok := selected[p.XUID]; !ok {
			continue
		}
		tag := ""
		if p.XUID == b.deps.ActiveXUID {
			tag = b.deps.ActiveGamertag
		}
		for _, m := range p.Moments {
			moments = append(moments, momentOf(loc, file, p.XUID, tag, m))
		}
	}
	sortMoments(moments)
	out := make([]domain.HighlightsScopeRecord, len(moments))
	for i, m := range moments {
		out[i] = domain.HighlightsScopeRecord{Match: match, Moment: m}
	}
	return out
}

// nameRecords donne leur gamertag aux moments des coéquipiers : un appel de l'annuaire par match où un
// coéquipier est nommé pour la première fois, jamais un par ligne. Rend vrai quand une résolution échoue.
func (b *Browser) nameRecords(ctx context.Context, records []domain.HighlightsScopeRecord) bool {
	if b.deps.Names == nil {
		return false
	}
	firstMatch := map[string]string{}
	for _, r := range records {
		if r.Moment.Gamertag == "" {
			if _, seen := firstMatch[r.Moment.XUID]; !seen {
				firstMatch[r.Moment.XUID] = r.Match.MatchID
			}
		}
	}
	byMatch := map[string][]string{}
	for xuid, matchID := range firstMatch {
		byMatch[matchID] = append(byMatch[matchID], xuid)
	}
	names, failed := map[string]string{}, false
	for matchID, xuids := range byMatch {
		got, err := b.deps.Names.ResolveGamertags(ctx, matchID, xuids)
		if err != nil {
			slog.WarnContext(ctx, "temps forts : gamertags non résolus", "match_id", matchID, "err", err)
			failed = true
			continue
		}
		for x, g := range got {
			names[x] = g
		}
	}
	for i := range records {
		if records[i].Moment.Gamertag == "" {
			records[i].Moment.Gamertag = names[records[i].Moment.XUID]
		}
	}
	return failed
}
