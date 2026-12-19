package wire

// ascension_journey.go — les sources du parcours Ascension : adaptateurs en lecture seule entre le service du
// parcours (internal/service/ascension) et les bases du joueur, la base sociale partagée et le module Prestige.
// Aucune écriture ; aucune logique de calcul au-delà du rangement des lignes lues.

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/notifications"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/profilerepo"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/prestige"
	"levelup/go-api/internal/service/ascension"
)

const (
	// journeyTierPageSize et journeyTierMaxPages bornent la lecture des notifications de palier.
	journeyTierPageSize = 100
	journeyTierMaxPages = 5
	// journeyActivityTimeout borne la lecture du calendrier d'activité.
	journeyActivityTimeout = 10 * time.Second
)

// NewAscensionJourneyService assemble le service du parcours. `progression` et `profile` sont les services
// de lecture déjà monté ; le module Prestige (`prestigeEnabled` et un bundle) nourrit les objectifs, les arcs
// et le bloc Prestige. `campaigns` nourrit le genre « cap » du journal.
func NewAscensionJourneyService(
	reg *ServiceRegistry, progression port.ProgressionService, campaigns port.CampaignService, prestigeEnabled bool,
) *ascension.JourneyService {
	deps := ascension.JourneyDeps{
		Progression:    progression,
		Activity:       journeyActivity{resolve: reg.Resolve()},
		Rating:         journeyRating{resolve: reg.Resolve()},
		Tiers:          journeyTiers{resolve: reg.Resolve()},
		Milestones:     journeyMilestones{resolve: reg.Resolve()},
		GameChallenges: journeyGameChallenges{resolve: reg.Resolve()},
		Campaigns:      campaigns,
	}
	if bundle := reg.PrestigeBundle(); prestigeEnabled && bundle != nil {
		deps.Objectives = journeyObjectives{bundle: bundle}
		deps.Levels = journeyLevels{resolve: reg.Resolve(), tuning: bundle.tuning}
		deps.Prestige = journeyPrestige{reg: reg, bundle: bundle}
	}
	return ascension.NewJourneyService(deps)
}

// journeyRating lit les notes LUSR datées d'un joueur.
type journeyRating struct{ resolve PlayerResolver }

func (j journeyRating) RatingPoints(ctx context.Context, playerSlug string, since, until time.Time) ([]port.ProfileLUSRPoint, error) {
	pdb, err := j.resolve(ctx, playerSlug)
	if err != nil {
		return nil, fmt.Errorf("journey rating: resolve %q: %w", playerSlug, err)
	}
	return profilerepo.New(pdb).LUSRSeriesPoints(ctx, since, until)
}

// journeyActivity lit les matchs datés d'un joueur, source du calendrier d'activité.
type journeyActivity struct{ resolve PlayerResolver }

func (j journeyActivity) MatchDays(ctx context.Context, playerSlug string, since, until time.Time) ([]port.ProfileMatchTime, error) {
	pdb, err := j.resolve(ctx, playerSlug)
	if err != nil {
		return nil, fmt.Errorf("journey activity: resolve %q: %w", playerSlug, err)
	}
	if pdb == nil || pdb.Player == nil {
		return nil, fmt.Errorf("journey activity: player databases unavailable for %q", playerSlug)
	}
	ctx, cancel := context.WithTimeout(ctx, journeyActivityTimeout)
	defer cancel()
	return profilerepo.New(pdb).MatchDays(ctx, pdb.XUID, since, until)
}

// journeyMilestones rend la valeur actuelle des métriques cumulatives des jalons : celles que le détecteur
// compare aux seuils après chaque synchronisation.
type journeyMilestones struct{ resolve PlayerResolver }

func (j journeyMilestones) MilestoneValues(ctx context.Context, playerSlug string) (map[string]float64, error) {
	pdb, err := j.resolve(ctx, playerSlug)
	if err != nil {
		return nil, fmt.Errorf("journey milestones: resolve %q: %w", playerSlug, err)
	}
	stats, err := loadPlayerStats(ctx, pdb)
	if err != nil {
		return nil, err
	}
	return stats.Metrics, nil
}

// journeyTiers lit les paliers de note gagnés dans les notifications de montée du joueur : c'est la seule
// trace persistée d'un palier gagné.
type journeyTiers struct{ resolve PlayerResolver }

func (j journeyTiers) TierGains(ctx context.Context, playerSlug string, since time.Time) ([]port.JourneyTierGain, error) {
	pdb, err := j.resolve(ctx, playerSlug)
	if err != nil {
		return nil, fmt.Errorf("journey tiers: resolve %q: %w", playerSlug, err)
	}
	items, err := journeyNotificationsSince(ctx, duckdb.NewNotificationsRepo(pdb), notifications.CategorySkillTier, since)
	if err != nil {
		return nil, err
	}
	var out []port.JourneyTierGain
	for _, n := range items {
		if gain, ok := tierGainOf(ctx, n); ok {
			out = append(out, gain)
		}
	}
	return out, nil
}

// tierGainOf lit les paramètres d'une notification de montée. Une notification dont les paramètres sont
// illisibles n'entre pas au parcours, après un avertissement.
func tierGainOf(ctx context.Context, n notifications.Notification) (port.JourneyTierGain, bool) {
	var p struct {
		PlaylistGroup string `json:"playlist_group"`
		RatingType    string `json:"rating_type"`
		Tier          string `json:"tier"`
		SubTier       int    `json:"sub_tier"`
	}
	if len(n.Params) == 0 || json.Unmarshal(n.Params, &p) != nil || p.Tier == "" {
		slog.WarnContext(ctx, "journey tiers: skill_tier notification unreadable", "notification_id", n.ID)
		return port.JourneyTierGain{}, false
	}
	return port.JourneyTierGain{
		ID: strconv.FormatInt(n.ID, 10), At: n.CreatedAt, RatingType: p.RatingType,
		Tier: p.Tier, SubTier: p.SubTier, PlaylistGroup: p.PlaylistGroup,
	}, true
}

// journeyObjectives lit les objectifs et arcs terminés du joueur dans sa base ; les libellés sortent du
// service Prestige dans la langue de la requête.
type journeyObjectives struct{ bundle *PrestigeBundle }

func (j journeyObjectives) FinishedObjectives(
	ctx context.Context, playerSlug, titleSlug string, since time.Time,
) ([]port.JourneyObjective, []port.JourneyArc, error) {
	svc, err := j.bundle.ServiceForPlayer(ctx, playerSlug)
	if err != nil {
		return nil, nil, err
	}
	terminal := []prestige.ChallengeStatus{prestige.StatusCompleted, prestige.StatusExpired, prestige.StatusAbandoned}
	list, err := svc.ListChallenges(ctx, playerSlug, titleSlug, terminal)
	if err != nil {
		return nil, nil, fmt.Errorf("journey objectives: list challenges: %w", err)
	}
	objs := make([]port.JourneyObjective, 0, len(list))
	for _, c := range list {
		at, status := finishOf(c)
		if at == nil || at.Before(since) {
			continue
		}
		o := port.JourneyObjective{
			ID: c.ID, Label: c.Label, Status: status, At: *at, ArcID: c.ArcID, Tier: string(c.Tier),
		}
		if status == port.JourneyObjectiveCompleted {
			o.Points = prestige.PPForCompletion(j.bundle.tuning, c.Tier, false, c.DataTier)
			o.Target = c.Target
			o.Direction = prestige.MetricDirection(c.Metric)
		}
		objs = append(objs, o)
	}
	arcList, err := svc.ListArcs(ctx, playerSlug, titleSlug)
	if err != nil {
		return objs, nil, fmt.Errorf("journey objectives: list arcs: %w", err)
	}
	arcs := make([]port.JourneyArc, 0, len(arcList))
	for _, a := range arcList {
		if a.CompletedAt == nil || a.CompletedAt.Before(since) {
			continue
		}
		arcs = append(arcs, port.JourneyArc{
			ID: a.ID, Title: a.Title, CompletedAt: *a.CompletedAt, BonusPoints: a.CompletionBonusPP,
		})
	}
	return objs, arcs, nil
}

// finishOf rend la date et le statut de fin d'un objectif terminé ; nil quand la date n'est pas posée.
func finishOf(c prestige.Challenge) (*time.Time, string) {
	switch c.Status {
	case prestige.StatusCompleted:
		return c.CompletedAt, port.JourneyObjectiveCompleted
	case prestige.StatusExpired:
		return c.ExpiredAt, port.JourneyObjectiveExpired
	case prestige.StatusAbandoned:
		return c.AbandonedAt, port.JourneyObjectiveAbandoned
	}
	return nil, ""
}

// journeyPrestige lit le total de points, le niveau et les événements de points d'un joueur, et le total des
// amis suivis.
type journeyPrestige struct {
	reg    *ServiceRegistry
	bundle *PrestigeBundle
}

func (j journeyPrestige) PrestigeState(ctx context.Context, playerSlug, titleSlug string, since time.Time) (port.JourneyPrestigeState, error) {
	svc, err := j.bundle.ServiceForPlayer(ctx, playerSlug)
	if err != nil {
		return port.JourneyPrestigeState{}, err
	}
	up, err := svc.GetUserPrestige(ctx, playerSlug, titleSlug)
	if err != nil {
		return port.JourneyPrestigeState{}, fmt.Errorf("journey prestige: totals: %w", err)
	}
	events, err := j.bundle.socialRepo.ListEvents(ctx, playerSlug, titleSlug, since)
	if err != nil {
		return port.JourneyPrestigeState{}, fmt.Errorf("journey prestige: events: %w", err)
	}
	state := port.JourneyPrestigeState{Points: up.TotalPP, Events: events, Levels: prestige.LevelThresholds(j.bundle.tuning, i18n.FromContext(ctx))}
	if up.Level != nil {
		state.Level = *up.Level
	}
	return state, nil
}

// FriendsPoints rend le total de points des amis du joueur qui sont des profils suivis ; un ami sans profil
// suivi n'a pas de points Prestige.
func (j journeyPrestige) FriendsPoints(ctx context.Context, playerSlug, titleSlug string) ([]domain.AscensionJourneyFriend, error) {
	if j.reg.friendStore == nil || j.reg.cfg == nil {
		return nil, nil
	}
	pdb, err := j.reg.resolve(ctx, playerSlug)
	if err != nil || pdb == nil || pdb.XUID == "" {
		return nil, fmt.Errorf("journey friends: resolve %q: %w", playerSlug, err)
	}
	gamertags, err := j.reg.friendStore.Get(pdb.XUID)
	if err != nil {
		return nil, fmt.Errorf("journey friends: friend list: %w", err)
	}
	players, err := j.reg.cfg.LoadPlayers(titleSlug)
	if err != nil {
		return nil, fmt.Errorf("journey friends: players: %w", err)
	}
	slugByGamertag := trackedSlugsByGamertag(players, playerSlug)
	var slugs []string
	gamertagBySlug := map[string]string{}
	for _, gt := range gamertags {
		if slug, ok := slugByGamertag[strings.ToLower(gt)]; ok {
			slugs = append(slugs, slug)
			gamertagBySlug[slug] = gt
		}
	}
	board, err := j.bundle.socialRepo.GetLeaderboard(ctx, slugs, titleSlug, time.Time{})
	if err != nil {
		return nil, fmt.Errorf("journey friends: totals: %w", err)
	}
	out := make([]domain.AscensionJourneyFriend, 0, len(board))
	for _, e := range board {
		out = append(out, domain.AscensionJourneyFriend{Gamertag: gamertagBySlug[e.UserID], Points: e.TotalPP})
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Points > out[b].Points })
	return out, nil
}

// trackedSlugsByGamertag indexe, par gamertag en minuscules, les profils suivis hors le joueur lui-même et
// hors les profils réservés à la gestion des jetons.
func trackedSlugsByGamertag(players []domain.PlayerSummary, selfSlug string) map[string]string {
	out := make(map[string]string, len(players))
	for _, p := range players {
		if p.AuthOnly || p.PlayerSlug == "" || p.PlayerSlug == selfSlug || p.Gamertag == "" {
			continue
		}
		out[strings.ToLower(p.Gamertag)] = p.PlayerSlug
	}
	return out
}

// journeyGameChallenges lit les défis officiels du jeu terminés dans les captures de la base du joueur.
type journeyGameChallenges struct{ resolve PlayerResolver }

func (j journeyGameChallenges) FinishedGameChallenges(ctx context.Context, playerSlug string, since time.Time) ([]port.JourneyGameChallenge, error) {
	pdb, err := j.resolve(ctx, playerSlug)
	if err != nil {
		return nil, fmt.Errorf("journey game challenges: resolve %q: %w", playerSlug, err)
	}
	return duckdb.NewChallengeSnapshotsRepo(pdb).FinishedChallenges(ctx, since)
}
