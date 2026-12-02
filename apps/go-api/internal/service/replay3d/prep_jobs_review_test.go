package replay3d_test

// prep_jobs_review_test.go — les libellés par langue, la préparation automatique en cours, les totaux, l'annulation sans
// effet, le jeton d'un réessai et l'attente du film des tâches de préparation du rejeu 3D.

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/service/replay3d"
)

// ctxIn est le contexte d'une requête dans la langue donnée.
func ctxIn(lang string) context.Context {
	return i18n.WithContext(context.Background(), i18n.Parse(lang))
}

// labelledMatch déclare un match du registre dont la carte et le mode ont un libellé par langue.
func (h *harness) labelledMatch(id string, ended time.Time) {
	h.match(id, ended)
	h.infoMu.Lock()
	defer h.infoMu.Unlock()
	info := h.infos[id]
	info.MapLabels = i18n.Text{i18n.Parse("en"): "Bazaar", i18n.Parse("fr"): "Bazar"}
	info.ModeLabels = i18n.Text{i18n.Parse("en"): "Slayer", i18n.Parse("fr"): "Assassin"}
	h.infos[id] = info
}

// La carte et le mode se servent dans la langue de la requête, jamais le nom brut du registre : en file (lu une fois,
// gardé dans toutes les langues) comme à l'index (derniers prêts).
func TestJobs_CarteEtModeDansLaLangueDeLaRequete(t *testing.T) {
	h := newHarness(t)
	h.labelledMatch("file", t0)
	h.labelledMatch("pret", t0)
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", jobXUID, []string{"file"})
	if _, err := h.s.Prepare(context.Background(), h.ref("pret"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "rejeu prêt à l'index", func() bool { return len(h.desktop().Recent) == 1 })

	for _, tc := range []struct{ lang, mapName, mode string }{{"en", "Bazaar", "Slayer"}, {"fr", "Bazar", "Assassin"}, {"en", "Bazaar", "Slayer"}} {
		st, err := h.s.DesktopState(ctxIn(tc.lang))
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Queue) != 1 || len(st.Recent) != 1 {
			t.Fatalf("file %v, prêts %v", st.Queue, st.Recent)
		}
		for _, m := range []domain.Replay3DJobMatch{st.Queue[0].Match, st.Recent[0].Match} {
			if m.MapName != tc.mapName || m.ModeName != tc.mode {
				t.Errorf("%s : %s carte %q mode %q, attendus %q et %q", tc.lang, m.MatchID, m.MapName, m.ModeName, tc.mapName, tc.mode)
			}
		}
	}
}

// Une préparation automatique en cours (file de la synchronisation, sans demande du joueur) montre sa carte, son mode et
// sa date, comme une demande du joueur.
func TestJobs_PreparationAutomatiqueEnCoursNommee(t *testing.T) {
	h := newHarness(t)
	h.labelledMatch("m00", t0.Add(-time.Hour))
	// La boucle tient la demande après avoir lu le registre et avant le film : aucun relevé n'a vu le match en file.
	entered, release := h.blockFilm("m00")
	h.start()
	defer release()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", jobXUID, []string{"m00"})
	<-entered

	a := h.desktop().Active
	if a == nil {
		t.Fatal("aucune préparation en cours")
	}
	if a.Match.MapName != "Bazar" || a.Match.ModeName != "Assassin" || a.Match.PlayedAt == nil || !a.Match.PlayedAt.Equal(t0.Add(-time.Hour)) {
		t.Errorf("match en cours = %+v", a.Match)
	}
}

// Les compteurs portent sur tout l'index ; les listes restent bornées.
func TestJobs_TotauxDeLIndexAuDelaDesListes(t *testing.T) {
	h := newHarness(t)
	matches := map[string]any{}
	for i := range replay3d.RecentFailuresMax + 10 {
		matches[fmt.Sprintf("f%03d", i)] = failedEntry(jobXUID, "build_failed", true, t0.Add(time.Duration(i)*time.Minute))
	}
	for i := range replay3d.RecentReadyMax + 5 {
		matches[fmt.Sprintf("r%03d", i)] = map[string]any{
			"title_slug": "halo_infinite", "registered": true,
			"standard": map[string]any{"state": "ready", "at": t0.Add(time.Duration(i) * time.Minute)},
		}
	}
	writeIndex(t, h.stateDir, matches)
	for i := range replay3d.RecentReadyMax + 5 {
		h.sceneHolds(fmt.Sprintf("r%03d", i))
	}
	h.start()

	st := h.desktop()
	if st.FailuresTotal != replay3d.RecentFailuresMax+10 || st.ReadyTotal != replay3d.RecentReadyMax+5 {
		t.Errorf("totaux = %d échecs, %d prêts", st.FailuresTotal, st.ReadyTotal)
	}
	if len(st.Failures) != replay3d.RecentFailuresMax || len(st.Recent) != replay3d.RecentReadyMax {
		t.Errorf("listes = %d échecs, %d prêts", len(st.Failures), len(st.Recent))
	}
}

// Annuler une demande qui n'est ni en file ni en cours ne touche pas à l'état final de l'index.
func TestJobs_AnnulerSansRienAAnnulerNEcraseRien(t *testing.T) {
	h := newHarness(t)
	h.match("pret", t0)
	h.match("echec", t0)
	writeIndex(t, h.stateDir, map[string]any{
		"pret": map[string]any{
			"title_slug": "halo_infinite", "registered": true,
			"standard": map[string]any{"state": "ready", "at": t0},
		},
		"echec": failedEntry(jobXUID, "build_failed", true, t0),
	})
	h.sceneHolds("pret")
	h.b.m.setStatus("pret", domain.Replay3DQualityStandard, domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady, Progress: 1})
	h.start()
	ctx := context.Background()

	for _, id := range []string{"pret", "echec"} {
		if _, err := h.s.CancelJob(ctx, jobRef(id)); err != nil {
			t.Fatal(err)
		}
		if _, err := h.s.Cancel(ctx, h.ref(id), domain.Replay3DQualityStandard); err != nil {
			t.Fatal(err)
		}
	}
	st := h.desktop()
	if len(st.Recent) != 1 || st.Recent[0].Match.MatchID != "pret" || len(st.Failures) != 1 || st.Failures[0].Match.MatchID != "echec" {
		t.Errorf("prêts %+v, échecs %+v : l'état final n'a pas à bouger", st.Recent, st.Failures)
	}
	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("cancelled")) {
		t.Errorf("l'index porte une annulation : %s", raw)
	}
}

// Un réessai sert le jeton du joueur de CET échec, pas celui d'un autre échec du même match.
func TestJobs_ReessaiAvecLeJetonDeLEchec(t *testing.T) {
	h := newHarness(t)
	for _, id := range []string{"x", "m00"} {
		h.match(id, t0)
	}
	const autre = "2533274800000099"
	writeIndex(t, h.stateDir, map[string]any{
		"m00": map[string]any{
			"title_slug": "halo_infinite", "registered": true,
			"standard": map[string]any{"state": "failed", "reason": "build_failed", "retryable": true, "at": t0, "xuid": jobXUID},
			"high":     map[string]any{"state": "failed", "reason": "build_failed", "retryable": true, "at": t0, "xuid": autre},
		},
	})
	entered, release := h.blockFilm("x")
	h.start()
	defer release()
	ctx := context.Background()
	if _, err := h.s.Prepare(ctx, h.ref("x"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	<-entered

	st, err := h.s.RetryFailed(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, q := range st.Queue {
		got[q.Quality] = q.Match.XUID
	}
	if got[domain.Replay3DQualityStandard] != jobXUID || got[domain.Replay3DQualityHigh] != autre {
		t.Errorf("joueurs des réessais = %v, attendus %s (standard) et %s (high)", got, jobXUID, autre)
	}
}

// Passée l'heure de la prochaine tentative, la demande n'est plus dite « en attente du film ».
func TestJobs_AttenteDuFilmPasseeNEstPlusAffichee(t *testing.T) {
	h := newHarness(t)
	h.setClock(t0)
	h.match("m00", t0)
	h.chunkErr = domain.ErrReplay3DFilmMissing
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", jobXUID, []string{"m00"})
	eventually(t, "attente du film", func() bool {
		q := h.desktop().Queue
		return len(q) == 1 && q[0].WaitingFor == domain.Replay3DWaitFilm
	})

	h.game.Store(true)                // la demande due ne repart pas pendant une partie
	time.Sleep(30 * time.Millisecond) // une relève commencée avant la partie finit sur l'ancienne heure
	h.setClock(t0.Add(2 * replay3d.DefaultFilmRetryEvery))
	q := h.desktop().Queue[0]
	if q.WaitingFor != domain.Replay3DWaitGame || q.NextAttemptAt != nil {
		t.Errorf("attente = %q, tentative %v : l'heure de reprise est passée", q.WaitingFor, q.NextAttemptAt)
	}
}
