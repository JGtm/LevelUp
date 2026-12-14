package wire

import (
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
)

// Les libellés sont résolus dans la langue de la requête, jamais une clé brute ni du français en dur.
func TestCoachTrackingLabel_ResoluDansLaLangue(t *testing.T) {
	m := domain.CoachMeasureStat{Key: "mvp_share", Kind: domain.CoachTrackingKindMeasure}
	s := domain.CoachMeasureStat{Key: "lowess_soft_negative", Kind: domain.CoachTrackingKindSignal}
	for _, loc := range []i18n.Locale{i18n.Locale("fr"), i18n.Locale("en")} {
		for _, st := range []domain.CoachMeasureStat{m, s} {
			got := coachTrackingLabel(loc, st)
			if got == "" || got == "ascension.measure."+st.Key || got == "coach.tracking.signal."+st.Key {
				t.Errorf("libellé non résolu pour %s/%s : %q", loc, st.Key, got)
			}
		}
	}
	if coachTrackingLabel(i18n.Locale("fr"), m) == coachTrackingLabel(i18n.Locale("en"), m) {
		t.Error("même libellé en fr et en-US")
	}
}
