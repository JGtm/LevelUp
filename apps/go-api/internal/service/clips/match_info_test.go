package clips

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/i18n"
)

// withMatchInfo branche la lecture de la carte, du mode et de la date du match ; calls compte ses appels.
func (e *env) withMatchInfo(info MatchInfo, err error) *atomic.Int32 {
	calls := new(atomic.Int32)
	e.deps.MatchInfo = func(context.Context, string, string) (MatchInfo, error) {
		calls.Add(1)
		return info, err
	}
	e.svc.Bind(context.Background(), &e.wg, e.deps)
	return calls
}

func testMatchInfo() MatchInfo {
	return MatchInfo{
		MapNames:  i18n.Text{"fr": "Détachement", "en": "Detachment"},
		ModeNames: i18n.Text{"fr": "Assassin en équipe", "en": "Slayer"},
		PlayedAt:  time.Date(2026, 12, 2, 20, 30, 0, 0, time.UTC),
	}
}

// La vue d'un clip porte la carte et le mode dans la langue de la requête, la date du match et l'instant du moment sur
// l'horloge du match : la page n'a plus à montrer un identifiant.
func TestState_CarteModeDateEtInstantDuMatch(t *testing.T) {
	e := newEnv(t)
	e.withMatchInfo(testMatchInfo(), nil)
	start := int64(359_000)
	e.moment.StartMatchMs = &start
	e.request(testMatch1, testMoment)

	fr, err := e.svc.State(context.Background())
	if err != nil || len(fr.Jobs) != 1 {
		t.Fatalf("State = %+v, %v", fr, err)
	}
	j := fr.Jobs[0]
	if j.MapName != "Détachement" || j.ModeName != "Assassin en équipe" {
		t.Errorf("carte et mode = %q, %q", j.MapName, j.ModeName)
	}
	if j.PlayedAt == nil || !j.PlayedAt.Equal(testMatchInfo().PlayedAt) {
		t.Errorf("date du match = %v", j.PlayedAt)
	}
	if j.StartMatchMs == nil || *j.StartMatchMs != 359_000 {
		t.Errorf("instant sur l'horloge du match = %v, attendu 359000", j.StartMatchMs)
	}
	if j.StartReplayMs != 100_000 {
		t.Errorf("l'axe du film reste servi : %d", j.StartReplayMs)
	}
	en, _ := e.svc.State(ctxkeys.WithLocale(context.Background(), "en"))
	if en.Jobs[0].MapName != "Detachment" || en.Jobs[0].ModeName != "Slayer" {
		t.Errorf("en anglais : %q, %q", en.Jobs[0].MapName, en.Jobs[0].ModeName)
	}
}

// Un clip demandé avant ces champs (fichier de la file d'une version précédente) les retrouve à la lecture, une fois, et
// les garde au fichier.
func TestState_ClipAncienResoluALaLecture(t *testing.T) {
	e := newEnv(t)
	e.request(testMatch1, testMoment) // ni lecture du match, ni instant du match connus
	if j := e.state().Jobs[0]; j.MapName != "" || j.StartMatchMs != nil {
		t.Fatalf("clip ancien = %+v", j)
	}
	start := int64(359_000)
	e.moment.StartMatchMs = &start
	calls := e.withMatchInfo(testMatchInfo(), nil)
	e.rebind()

	j := e.state().Jobs[0]
	if j.MapName != "Détachement" || j.StartMatchMs == nil || *j.StartMatchMs != 359_000 {
		t.Fatalf("clip ancien résolu à la lecture = %+v", j)
	}
	e.state()
	if n := calls.Load(); n != 1 {
		t.Errorf("le match se lit une fois par processus : %d lectures", n)
	}
	snap, err := e.store.Load(context.Background())
	if err != nil || len(snap.Jobs) != 1 || snap.Jobs[0].MapNames.Empty() || snap.Jobs[0].StartMatchMs == nil {
		t.Errorf("fichier de la file = %+v, %v", snap, err)
	}
}

// Un match que le registre ne sait pas nommer laisse la carte vide (le web écrit une étiquette neutre) : la lecture n'est
// pas refaite à chaque relevé et ne casse rien.
func TestState_MatchIllisibleSansBoucle(t *testing.T) {
	e := newEnv(t)
	calls := e.withMatchInfo(MatchInfo{}, errors.New("registre illisible"))
	e.request(testMatch1, testMoment)
	for range 3 {
		if j := e.state().Jobs[0]; j.MapName != "" || j.ModeName != "" || j.PlayedAt != nil {
			t.Fatalf("clip sans lecture = %+v", j)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("%d lectures du match, attendu 1", n)
	}
}

// Deux clips d'un même match partagent une seule lecture du match.
func TestState_UneLecturePourUnMatch(t *testing.T) {
	e := newEnv(t)
	calls := e.withMatchInfo(testMatchInfo(), nil)
	e.request(testMatch1, "aa01")
	e.request(testMatch1, "aa02")
	for _, j := range e.state().Jobs {
		if j.MapName != "Détachement" {
			t.Errorf("clip %s sans carte : %+v", j.MomentID, j)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("%d lectures du match, attendu 1", n)
	}
}
