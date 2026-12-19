package ascension

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"levelup/go-api/internal/campaign"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/sync/skill"
)

// journeyRatingMarkKinds : les genres posés en repère sur la courbe de note.
var journeyRatingMarkKinds = []string{domain.JourneyKindRecord, domain.JourneyKindArc, domain.JourneyKindTier}

// capEvents rend les événements des caps clos ou abandonnés depuis `since`. Une lecture qui échoue retire le
// genre, après un avertissement.
func (s *JourneyService) capEvents(
	ctx context.Context, playerSlug, titleSlug string, since time.Time, loc i18n.Locale,
) []domain.AscensionJourneyEvent {
	if s.d.Campaigns == nil {
		return nil
	}
	ended, err := s.d.Campaigns.Ended(ctx, playerSlug, titleSlug)
	if err != nil {
		slog.WarnContext(ctx, "ascension journey: ended campaigns unavailable", "player", playerSlug, "err", err)
		return nil
	}
	return journeyCapEvents(ended, since, loc)
}

// journeyCapEvents rend un événement par cap clos (réussi ou abandonné) dont la fin tombe depuis `since`. Le
// détail dit le niveau de l'axe au départ puis à la clôture quand les deux sont mesurés, sinon que le résultat
// n'est pas mesuré, puis la durée en jours.
func journeyCapEvents(list []campaign.ImprovementCampaign, since time.Time, loc i18n.Locale) []domain.AscensionJourneyEvent {
	out := make([]domain.AscensionJourneyEvent, 0, len(list))
	for i := range list {
		c := &list[i]
		if c.EndedAt == nil || c.EndedAt.IsZero() || c.EndedAt.Before(since) {
			continue
		}
		axis := capAxisLabel(c, loc)
		result := i18n.Msg(loc, "ascension.journey.cap.unmeasured", nil)
		if final := c.FinalValue(); final != nil && c.StartMeasured() {
			result = i18n.Msg(loc, "ascension.journey.cap.result", i18n.Params{
				"start": formatJourneyNumber(c.SnapshotValue, loc),
				"final": formatJourneyNumber(*final, loc),
			})
		}
		label := i18n.Msg(loc, "ascension.journey.cap.completed", i18n.Params{"axis": axis})
		if c.Status == campaign.StatusAbandoned {
			label = i18n.Msg(loc, "ascension.journey.cap.abandoned", i18n.Params{"axis": axis})
		}
		days := int(c.EndedAt.Sub(c.StartedAt).Hours() / 24)
		out = append(out, domain.AscensionJourneyEvent{
			ID:     c.ID,
			Kind:   domain.JourneyKindCap,
			Date:   *c.EndedAt,
			Label:  label,
			Detail: joinJourneyDetail(result, i18n.Msg(loc, "ascension.journey.cap.duration", i18n.Params{"days": strconv.Itoa(days)})),
		})
	}
	return out
}

// Axes d'un cap clos d'une ancienne version : les six du radar abandonné et les huit composantes de la note.
var (
	legacyRadarAxes = wordSet("combat survival support score objective impact")
	legacyLUSRAxes  = map[string]bool{
		skill.MetricKeyKillsVsExpected: true, skill.MetricKeyDeathsVsExpected: true, skill.MetricKeyWinFactor: true,
		skill.MetricKeyDamageEfficiency: true, skill.MetricKeyAccuracyDelta: true, skill.MetricKeyMedalExploit: true,
		skill.MetricKeyOffensiveConv: true, skill.MetricKeyDefensiveResist: true,
	}
)

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

// capAxisLabel rend le libellé de l'axe d'un cap clos : celui du Profil pour une dimension ; pour un cap d'une
// ancienne version (seul l'historique les relit), son ancien libellé, à défaut sa clé.
func capAxisLabel(c *campaign.ImprovementCampaign, loc i18n.Locale) string {
	switch {
	case !c.IsLegacy():
		return dimensionLabel(c.Axis, loc)
	case c.AxisKind == campaign.AxisKindRadar && legacyRadarAxes[c.Axis]:
		return i18n.Msg(loc, "ascension.progress.axis."+c.Axis, nil)
	case c.AxisKind == campaign.AxisKindLUSRComponent && legacyLUSRAxes[c.Axis]:
		return i18n.Msg(loc, "ascension.component."+c.Axis, nil)
	}
	return c.Axis
}
