package replay3d_test

// prep_jobs_test.go — le détail des tâches que l'état d'ensemble sert à la page « Tâches » (en cours, file ordonnée,
// échecs récents, derniers prêts) et ses commandes (passer devant, annuler, réessayer, effacer les échecs).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replay3d"
)

const jobXUID = "2533274800000001"

// modedMatch déclare un match du registre qui porte un mode.
func (h *harness) modedMatch(id string, ended time.Time, mode string) {
	h.match(id, ended)
	h.infoMu.Lock()
	defer h.infoMu.Unlock()
	info := h.infos[id]
	info.ModeLabels = i18n.Text{i18n.Fallback: mode}
	h.infos[id] = info
}

// writeIndex pose, avant l'ouverture de la scène, un index que le service relira.
func writeIndex(t *testing.T, dir string, matches map[string]any) {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"version": 1, "matches": matches})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, replay3d.IndexFileName), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func (h *harness) desktop() domain.Replay3DDesktopState {
	h.t.Helper()
	st, err := h.s.DesktopState(context.Background())
	if err != nil {
		h.t.Fatal(err)
	}
	return st
}

func queueIDs(st domain.Replay3DDesktopState) []string {
	out := make([]string, len(st.Queue))
	for i, q := range st.Queue {
		out[i] = q.Match.MatchID
	}
	return out
}

func jobRef(id string) domain.Replay3DJobRef {
	return domain.Replay3DJobRef{TitleSlug: "halo_infinite", MatchID: id, Quality: domain.Replay3DQualityStandard}
}

// Sans scène ouverte, les listes sont vides (jamais nulles) et les commandes disent « scène non ouverte ».
func TestJobs_SansSceneListesVidesEtCommandesRefusees(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	st := h.desktop()
	if st.Active != nil || st.Queue == nil || st.Failures == nil || st.Recent == nil {
		t.Errorf("listes = %+v", st)
	}
	ctx := context.Background()
	if _, err := h.s.PromoteJob(ctx, jobRef("m00")); !errors.Is(err, domain.ErrReplay3DUnavailable) {
		t.Errorf("PromoteJob : %v", err)
	}
	if _, err := h.s.CancelJob(ctx, jobRef("m00")); !errors.Is(err, domain.ErrReplay3DUnavailable) {
		t.Errorf("CancelJob : %v", err)
	}
	if _, err := h.s.RetryFailed(ctx, nil); !errors.Is(err, domain.ErrReplay3DUnavailable) {
		t.Errorf("RetryFailed : %v", err)
	}
	if _, err := h.s.ClearFailures(ctx); !errors.Is(err, domain.ErrReplay3DUnavailable) {
		t.Errorf("ClearFailures : %v", err)
	}
}

// La préparation en cours porte son match (carte, mode, date), sa qualité, son étape, son pourcentage et son début.
func TestJobs_PreparationEnCours(t *testing.T) {
	h := newHarness(t)
	h.setClock(t0)
	h.modedMatch("m00", t0.Add(-time.Hour), "Slayer")
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding, Progress: 0.25}
	}
	h.start()
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityHigh); err != nil {
		t.Fatal(err)
	}
	eventually(t, "préparation en cours", func() bool {
		a := h.desktop().Active
		return a != nil && a.Step == domain.Replay3DStepBuilding
	})
	h.b.m.setStatus("m00", domain.Replay3DQualityHigh, domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding, Progress: 0.6})
	eventually(t, "60 %", func() bool { return h.desktop().Active.Progress == 0.6 })

	st := h.desktop()
	a := st.Active
	if a.Match.MatchID != "m00" || a.Match.MapName != "Recharge" || a.Match.ModeName != "Slayer" || a.Match.XUID != jobXUID ||
		a.Match.PlayedAt == nil || !a.Match.PlayedAt.Equal(t0.Add(-time.Hour)) {
		t.Errorf("match = %+v", a.Match)
	}
	if a.Quality != domain.Replay3DQualityHigh || !a.StartedAt.Equal(t0) || a.Message != "Génération du rejeu 3D : 60 %" {
		t.Errorf("préparation = %+v", a)
	}
	if st.QueueLength != 1 || len(st.Queue) != 0 {
		t.Errorf("la demande en cours n'est pas dans la file ordonnée : longueur %d, file %v", st.QueueLength, queueIDs(st))
	}
}

// La file se sert dans son ordre de traitement, avec la raison de l'attente et la carte lue au registre.
func TestJobs_FileOrdonneeEtAttentes(t *testing.T) {
	h := newHarness(t)
	for i, id := range []string{"ancien", "recent", "milieu"} {
		h.modedMatch(id, t0.Add(time.Duration([]int{0, 2, 1}[i])*time.Hour), "Arena")
	}
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", jobXUID, []string{"ancien", "recent", "milieu"})
	eventually(t, "file ordonnée par date", func() bool {
		return slices.Equal(queueIDs(h.desktop()), []string{"recent", "milieu", "ancien"})
	})
	st := h.desktop()
	for i, q := range st.Queue {
		if q.Position != i+1 || q.Requested || q.WaitingFor != domain.Replay3DWaitGame || q.Match.MapName != "Recharge" || q.Match.ModeName != "Arena" {
			t.Errorf("ligne %d = %+v", i, q)
		}
	}
	if st.Queue[0].Match.PlayedAt == nil || !st.Queue[0].Match.PlayedAt.Equal(t0.Add(2*time.Hour)) {
		t.Errorf("date du match = %v", st.Queue[0].Match.PlayedAt)
	}
}

// La carte et le mode se lisent au registre par petits groupes, une seule fois par match.
func TestJobs_LectureDuRegistreBorneEtUneSeuleFois(t *testing.T) {
	h := newHarness(t)
	all := ids(8)
	for _, id := range all {
		h.match(id, t0)
	}
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", jobXUID, all)
	eventually(t, "la boucle a daté les matchs", func() bool {
		for _, id := range all {
			if h.infoCount(id) == 0 {
				return false
			}
		}
		return true
	})
	before := map[string]int{}
	for _, id := range all {
		before[id] = h.infoCount(id)
	}

	first := h.desktop()
	named := 0
	for _, q := range first.Queue {
		if q.Match.MapName != "" {
			named++
		}
	}
	if named == 0 || named > 8 {
		t.Fatalf("première lecture : %d lignes nommées", named)
	}
	reads := 0
	for _, id := range all {
		reads += h.infoCount(id) - before[id]
	}
	if reads > 5 {
		t.Errorf("%d lectures du registre pour un relevé, borne de 5", reads)
	}
	for range 3 {
		h.desktop()
	}
	for _, q := range h.desktop().Queue {
		if q.Match.MapName != "Recharge" {
			t.Errorf("%s sans carte après plusieurs relevés", q.Match.MatchID)
		}
	}
	for _, id := range all {
		if got := h.infoCount(id) - before[id]; got > 1 {
			t.Errorf("%s lu %d fois pour la page", id, got)
		}
	}
}

// Une demande qui attend le film porte l'heure de sa prochaine tentative.
func TestJobs_AttenteDuFilm(t *testing.T) {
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
	q := h.desktop().Queue[0]
	if q.NextAttemptAt == nil || !q.NextAttemptAt.Equal(t0.Add(replay3d.DefaultFilmRetryEvery)) {
		t.Errorf("prochaine tentative = %v, attendu %v", q.NextAttemptAt, t0.Add(replay3d.DefaultFilmRetryEvery))
	}
}

// Une issue range à l'index le début, la fin et la durée de la préparation, le joueur et le match.
func TestJobs_IssueRangeDebutFinDuree(t *testing.T) {
	h := newHarness(t)
	h.setClock(t0)
	h.modedMatch("m00", t0.Add(-time.Hour), "CTF")
	h.chunkHook = func(string) { h.setClock(t0.Add(90 * time.Second)) }
	h.start()
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "rejeu prêt dans la liste", func() bool { return len(h.desktop().Recent) == 1 })
	d := h.desktop().Recent[0]
	if d.Match.MatchID != "m00" || d.Match.ModeName != "CTF" || d.DurationMS != 90_000 || !d.FinishedAt.Equal(t0.Add(90*time.Second)) {
		t.Errorf("prêt = %+v", d)
	}

	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	var ix struct {
		Matches map[string]struct {
			MapNames map[string]string `json:"map_names"`
			Standard struct {
				XUID       string    `json:"xuid"`
				At         time.Time `json:"at"`
				StartedAt  time.Time `json:"started_at"`
				DurationMS int64     `json:"duration_ms"`
			} `json:"standard"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(raw, &ix); err != nil {
		t.Fatal(err)
	}
	m := ix.Matches["m00"]
	if m.Standard.XUID != jobXUID || m.MapNames[string(i18n.Fallback)] != "Recharge" || !m.Standard.StartedAt.Equal(t0) ||
		!m.Standard.At.Equal(t0.Add(90*time.Second)) || m.Standard.DurationMS != 90_000 {
		t.Errorf("index = %+v", m)
	}
}

// Les listes sont bornées, les plus récentes d'abord ; un index d'avant la mesure se relit sans erreur.
func TestJobs_ListesBorneesEtIndexAncien(t *testing.T) {
	h := newHarness(t)
	matches := map[string]any{}
	for i := range replay3d.RecentFailuresMax + 10 {
		matches[fmt.Sprintf("f%03d", i)] = map[string]any{
			"title_slug": "halo_infinite", "registered": true,
			"standard": map[string]any{"state": "failed", "reason": "build_failed", "retryable": true, "at": t0.Add(time.Duration(i) * time.Minute)},
		}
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
	if len(st.Failures) != replay3d.RecentFailuresMax || len(st.Recent) != replay3d.RecentReadyMax {
		t.Fatalf("échecs = %d, prêts = %d", len(st.Failures), len(st.Recent))
	}
	if want := fmt.Sprintf("f%03d", replay3d.RecentFailuresMax+9); st.Failures[0].Match.MatchID != want {
		t.Errorf("le plus récent d'abord : %s, attendu %s", st.Failures[0].Match.MatchID, want)
	}
	if st.Recent[0].Match.MatchID != fmt.Sprintf("r%03d", replay3d.RecentReadyMax+4) || st.Recent[0].DurationMS != 0 {
		t.Errorf("prêt le plus récent = %+v", st.Recent[0])
	}
	f := st.Failures[0]
	if f.Message != "La génération du rejeu 3D a échoué." || f.Retryable || !f.FailedAt.Equal(t0.Add(time.Duration(replay3d.RecentFailuresMax+9)*time.Minute)) {
		t.Errorf("échec = %+v (sans joueur connu, il ne se réessaie pas d'ici)", f)
	}
}

// Une demande qui passe devant prend la tête, devant celles du joueur déjà là ; une demande absente de la file est refusée.
func TestJobs_PasserDevant(t *testing.T) {
	h := newHarness(t)
	for _, id := range []string{"x", "m00", "m01", "m02"} {
		h.match(id, t0)
	}
	entered, release := h.blockFilm("x")
	h.game.Store(true)
	h.start()
	defer release()
	ctx := context.Background()
	if _, err := h.s.Prepare(ctx, h.ref("x"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	<-entered // la boucle est tenue : la file ne bouge plus
	h.s.EnqueueAuto(ctx, "halo_infinite", jobXUID, []string{"m00", "m01", "m02"})

	if _, err := h.s.PromoteJob(ctx, jobRef("m02")); err != nil {
		t.Fatal(err)
	}
	st, err := h.s.PromoteJob(ctx, jobRef("m01"))
	if err != nil {
		t.Fatal(err)
	}
	if got := queueIDs(st); !slices.Equal(got, []string{"m01", "m02", "m00"}) {
		t.Fatalf("file = %v", got)
	}
	if !st.Queue[0].Requested || !st.Queue[1].Requested || st.Queue[2].Requested || st.Queue[2].WaitingFor != domain.Replay3DWaitGame {
		t.Errorf("file = %+v", st.Queue)
	}

	h.chunkHook = nil
	release()
	eventually(t, "trois enregistrements", func() bool { return len(h.registered()) == 3 })
	want := []string{"x@" + jobXUID, "m01@" + jobXUID, "m02@" + jobXUID}
	if got := h.registered(); !slices.Equal(got, want) {
		t.Errorf("ordre de traitement = %v, attendu %v (m00 attend la fin de la partie)", got, want)
	}

	if _, err := h.s.PromoteJob(ctx, jobRef("inconnu")); !errors.Is(err, domain.ErrReplay3DJobNotFound) {
		t.Errorf("demande absente : %v", err)
	}
	bad := jobRef("m00")
	bad.Quality = "ultra"
	if _, err := h.s.PromoteJob(ctx, bad); !errors.Is(err, domain.ErrReplay3DInvalidQuality) {
		t.Errorf("qualité inconnue : %v", err)
	}
}

// Passer devant une demande qui attend le film la remet à tenter tout de suite.
func TestJobs_PasserDevantLeveLAttenteDuFilm(t *testing.T) {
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
	h.chunkErr = nil
	if _, err := h.s.PromoteJob(context.Background(), jobRef("m00")); err != nil {
		t.Fatal(err)
	}
	eventually(t, "prêt sans attendre le délai de reprise", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}

// Retirer une demande de la file la sort de la file et la note annulée.
func TestJobs_Annuler(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0.Add(-time.Hour))
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", jobXUID, []string{"m00", "m01"})

	st, err := h.s.CancelJob(context.Background(), jobRef("m00"))
	if err != nil {
		t.Fatal(err)
	}
	if got := queueIDs(st); !slices.Equal(got, []string{"m01"}) || st.Queue[0].Position != 1 {
		t.Errorf("file = %v", got)
	}
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.cancelled }); !slices.Equal(got, []string{"m00/standard"}) {
		t.Errorf("annulations de la scène = %v", got)
	}
	if len(st.Failures) != 0 {
		t.Errorf("une annulation n'est pas un échec : %+v", st.Failures)
	}
	if _, err := h.s.CancelJob(context.Background(), domain.Replay3DJobRef{TitleSlug: "halo_infinite", MatchID: "m00", Quality: "ultra"}); !errors.Is(err, domain.ErrReplay3DInvalidQuality) {
		t.Errorf("qualité inconnue : %v", err)
	}
}

func failedEntry(xuid, reason string, retryable bool, at time.Time) map[string]any {
	return map[string]any{
		"title_slug": "halo_infinite", "registered": false,
		"standard": map[string]any{"state": "failed", "reason": reason, "retryable": retryable, "at": at, "xuid": xuid},
	}
}

// « Tout réessayer » remet en file les échecs réessayables dont le joueur est connu, et seulement eux.
func TestJobs_ToutReessayer(t *testing.T) {
	h := newHarness(t)
	for _, id := range []string{"a", "b", "carte", "sansjoueur"} {
		h.match(id, t0)
	}
	writeIndex(t, h.stateDir, map[string]any{
		"a":          failedEntry(jobXUID, "build_failed", true, t0),
		"b":          failedEntry(jobXUID, "film_missing", true, t0.Add(time.Minute)),
		"carte":      failedEntry(jobXUID, "map_unknown", false, t0.Add(2*time.Minute)),
		"sansjoueur": failedEntry("", "build_failed", true, t0.Add(3*time.Minute)),
	})
	h.start()
	if st := h.desktop(); len(st.Failures) != 4 {
		t.Fatalf("échecs = %d", len(st.Failures))
	}

	if _, err := h.s.RetryFailed(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	eventually(t, "a et b prêts", func() bool {
		return h.state("a").Standard.State == domain.Replay3DBuildReady && h.state("b").Standard.State == domain.Replay3DBuildReady
	})
	got := h.registered()
	slices.Sort(got)
	if !slices.Equal(got, []string{"a@" + jobXUID, "b@" + jobXUID}) {
		t.Errorf("enregistrements = %v : ni la carte inconnue ni l'échec sans joueur ne se relancent", got)
	}
	after := h.desktop()
	if len(after.Failures) != 2 {
		t.Errorf("restent la carte inconnue et l'échec sans joueur : %+v", after.Failures)
	}
}

// « Réessayer » un seul échec ; un échec absent, ou qui ne se réessaie pas, est refusé.
func TestJobs_ReessayerUnEchec(t *testing.T) {
	h := newHarness(t)
	for _, id := range []string{"a", "b", "carte"} {
		h.match(id, t0)
	}
	writeIndex(t, h.stateDir, map[string]any{
		"a":     failedEntry(jobXUID, "build_failed", true, t0),
		"b":     failedEntry(jobXUID, "build_failed", true, t0.Add(time.Minute)),
		"carte": failedEntry(jobXUID, "map_unknown", false, t0.Add(2*time.Minute)),
	})
	h.start()
	ctx := context.Background()

	ref := jobRef("a")
	if _, err := h.s.RetryFailed(ctx, &ref); err != nil {
		t.Fatal(err)
	}
	eventually(t, "a prêt", func() bool { return h.state("a").Standard.State == domain.Replay3DBuildReady })
	if st := h.state("b").Standard; st.State != domain.Replay3DBuildFailed {
		t.Errorf("b ne devait pas bouger : %+v", st)
	}
	for _, id := range []string{"carte", "inconnu"} {
		r := jobRef(id)
		if _, err := h.s.RetryFailed(ctx, &r); !errors.Is(err, domain.ErrReplay3DJobNotFound) {
			t.Errorf("%s : %v", id, err)
		}
	}
	bad := jobRef("b")
	bad.Quality = "ultra"
	if _, err := h.s.RetryFailed(ctx, &bad); !errors.Is(err, domain.ErrReplay3DInvalidQuality) {
		t.Errorf("qualité inconnue : %v", err)
	}
}

// « Effacer la liste » remet les échecs à « absent » sans toucher aux rejeux prêts, et l'index l'enregistre.
func TestJobs_EffacerLesEchecs(t *testing.T) {
	h := newHarness(t)
	h.match("a", t0)
	h.match("pret", t0)
	writeIndex(t, h.stateDir, map[string]any{
		"a": failedEntry(jobXUID, "build_failed", true, t0),
		"pret": map[string]any{
			"title_slug": "halo_infinite", "registered": true,
			"standard": map[string]any{"state": "ready", "at": t0},
		},
	})
	h.sceneHolds("pret")
	h.start()
	if len(h.desktop().Failures) != 1 {
		t.Fatal("un échec attendu au départ")
	}

	st, err := h.s.ClearFailures(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Failures) != 0 || len(st.Recent) != 1 {
		t.Errorf("échecs = %+v, prêts = %+v", st.Failures, st.Recent)
	}
	if got := h.state("a").Standard.State; got != domain.Replay3DBuildAbsent {
		t.Errorf("a = %s, attendu absent", got)
	}
	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	if json.Valid(raw) && containsFailed(raw) {
		t.Errorf("l'index porte encore l'échec : %s", raw)
	}
}

func containsFailed(raw []byte) bool {
	var ix struct {
		Matches map[string]struct {
			Standard struct {
				State string `json:"state"`
			} `json:"standard"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(raw, &ix); err != nil {
		return true
	}
	for _, m := range ix.Matches {
		if m.Standard.State == "failed" {
			return true
		}
	}
	return false
}

var _ port.Replay3DControl = (*replay3d.Service)(nil)
