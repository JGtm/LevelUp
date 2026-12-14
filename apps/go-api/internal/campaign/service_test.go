package campaign

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// service_test.go — tests unitaires avec fake repo + fake samples.

// ─── Fakes ─────────────────────────────────────────────────────────────────

type fakeRepo struct {
	byID    map[string]ImprovementCampaign
	active  map[string]ImprovementCampaign // key = userID|titleSlug
	updates int
	evals   []Evaluation // évaluations persistées, dans l'ordre
	// recalage (recalibrate_test.go)
	listErr    error
	restartErr map[string]error
	restarts   []string
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		byID:   map[string]ImprovementCampaign{},
		active: map[string]ImprovementCampaign{},
	}
}

func (r *fakeRepo) key(u, t string) string { return u + "|" + t }

func (r *fakeRepo) Insert(_ context.Context, c ImprovementCampaign) error {
	r.byID[c.ID] = c
	if c.Status == StatusActive {
		r.active[r.key(c.UserID, c.TitleSlug)] = c
	}
	return nil
}
func (r *fakeRepo) GetByID(_ context.Context, id string) (ImprovementCampaign, error) {
	if c, ok := r.byID[id]; ok {
		return c, nil
	}
	return ImprovementCampaign{}, ErrNotFound
}
func (r *fakeRepo) GetActive(_ context.Context, userID, titleSlug string) (ImprovementCampaign, error) {
	if c, ok := r.active[r.key(userID, titleSlug)]; ok && c.Status == StatusActive {
		return c, nil
	}
	return ImprovementCampaign{}, ErrNotFound
}
func (r *fakeRepo) ListEnded(_ context.Context, userID, titleSlug string) ([]ImprovementCampaign, error) {
	var out []ImprovementCampaign
	for _, c := range r.byID {
		if c.UserID == userID && c.TitleSlug == titleSlug && c.IsEnded() {
			out = append(out, c)
		}
	}
	return out, nil
}
func (r *fakeRepo) UpdateStatus(_ context.Context, id string, status CampaignStatus, endedAt *time.Time) error {
	c, ok := r.byID[id]
	if !ok {
		return ErrNotFound
	}
	c.Status = status
	c.EndedAt = endedAt
	r.byID[id] = c
	if status == StatusActive {
		r.active[r.key(c.UserID, c.TitleSlug)] = c
	} else {
		delete(r.active, r.key(c.UserID, c.TitleSlug))
	}
	return nil
}
func (r *fakeRepo) UpdateEvaluation(_ context.Context, id string, eval Evaluation) error {
	if _, ok := r.byID[id]; !ok {
		return ErrNotFound
	}
	r.updates++
	r.evals = append(r.evals, eval)
	return nil
}

type fakeSamples struct {
	values []float64
}

func (s *fakeSamples) LoadAxisSamples(_ context.Context, _, _, _, _ string, _, _ time.Time) ([]float64, error) {
	return s.values, nil
}

// ─── Tests ─────────────────────────────────────────────────────────────────

func TestStartCampaign_Success(t *testing.T) {
	repo := newFakeRepo()
	samples := &fakeSamples{values: []float64{1, 2, 3, 4, 5}}
	svc := NewService(repo, samples)

	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	c, err := svc.StartCampaign(context.Background(), StartParams{
		UserID:    "u1",
		TitleSlug: "halo",
		Axis:      "survival",
	}, now)
	if err != nil {
		t.Fatalf("StartCampaign: %v", err)
	}
	if c.ID == "" {
		t.Error("ID empty")
	}
	if c.SnapshotValue != 3 {
		t.Errorf("Snapshot mean: got %.2f, want 3.0", c.SnapshotValue)
	}
	if c.SnapshotSample != 5 {
		t.Errorf("SnapshotSample: got %d, want 5", c.SnapshotSample)
	}
	if c.Status != StatusActive {
		t.Errorf("Status: got %q, want active", c.Status)
	}
	if c.PlaylistGroup != "all" {
		t.Errorf("PlaylistGroup default: got %q, want all", c.PlaylistGroup)
	}
}

// Démarrer un cap alors qu'un autre est actif clôt l'ancien (abandonné) dans la même opération : un seul appel
// suffit à changer de cap, et un seul cap reste ouvert.
func TestStartCampaign_AbandonsActiveCampaign(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, &fakeSamples{values: []float64{50, 52}})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)

	old := startFor(t, svc, "shooting", now)
	fresh := startFor(t, svc, "survival", now.Add(time.Hour))

	got := repo.byID[old.ID]
	if got.Status != StatusAbandoned || got.EndedAt == nil {
		t.Errorf("ancien cap actif = %q (fin %v), attendu abandonné avec une date de fin", got.Status, got.EndedAt)
	}
	open, _ := repo.ListOpen(context.Background(), "u1", "halo")
	if len(open) != 1 || open[0].ID != fresh.ID || open[0].Status != StatusActive {
		t.Errorf("caps ouverts = %+v, attendu le nouveau seul, actif", open)
	}
}

func TestStartCampaign_InvalidAxis(t *testing.T) {
	svc := NewService(newFakeRepo(), &fakeSamples{})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	for _, axis := range []string{"", "combat", "kills_vs_expected", "Shooting"} {
		_, err := svc.StartCampaign(context.Background(), StartParams{UserID: "u1", TitleSlug: "halo", Axis: axis}, now)
		if !errors.Is(err, ErrInvalidAxis) {
			t.Errorf("axis %q: got %v, want ErrInvalidAxis (only the six profile dimensions are caps)", axis, err)
		}
	}
}

func TestStartCampaign_EverySixDimensionIsAccepted(t *testing.T) {
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	for _, axis := range []string{"shooting", "survival", "duels", "teamplay", "objective", "resources"} {
		c, err := NewService(newFakeRepo(), &fakeSamples{values: []float64{50, 52}}).StartCampaign(context.Background(),
			StartParams{UserID: "u1", TitleSlug: "halo", Axis: axis}, now)
		if err != nil || c.Axis != axis || c.AxisKind != AxisKindDimension {
			t.Errorf("axis %q: got %+v, %v", axis, c, err)
		}
	}
}

func TestStartCampaign_PlaylistGroupIsAProfileScope(t *testing.T) {
	svc := NewService(newFakeRepo(), &fakeSamples{values: []float64{50, 52}})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	for _, group := range []string{"all", "ranked", "social"} {
		c, err := svc.StartCampaign(context.Background(), StartParams{UserID: "u1", TitleSlug: "halo", Axis: "duels", PlaylistGroup: group}, now)
		if err != nil || c.PlaylistGroup != group {
			t.Errorf("group %q: got %+v, %v", group, c, err)
		}
	}
	_, err := svc.StartCampaign(context.Background(), StartParams{UserID: "u1", TitleSlug: "halo", Axis: "duels", PlaylistGroup: "btb"}, now)
	if !errors.Is(err, ErrInvalidScope) {
		t.Errorf("group btb: got %v, want ErrInvalidScope", err)
	}
}

func TestTransitions_PauseResumeClose(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, &fakeSamples{values: []float64{50, 52}})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)

	c, err := svc.StartCampaign(context.Background(), StartParams{
		UserID: "u1", TitleSlug: "halo", Axis: "shooting",
	}, now)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := svc.PauseCampaign(context.Background(), c.ID); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if repo.byID[c.ID].Status != StatusPaused {
		t.Errorf("status: got %q, want paused", repo.byID[c.ID].Status)
	}
	if err := svc.ResumeCampaign(context.Background(), c.ID); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if repo.byID[c.ID].Status != StatusActive {
		t.Errorf("status: got %q, want active", repo.byID[c.ID].Status)
	}
	if err := svc.CloseCampaign(context.Background(), c.ID, now.Add(24*time.Hour)); err != nil {
		t.Fatalf("close: %v", err)
	}
	if repo.byID[c.ID].Status != StatusCompleted {
		t.Errorf("status: got %q, want completed", repo.byID[c.ID].Status)
	}
	// Close again → invalid transition
	if err := svc.CloseCampaign(context.Background(), c.ID, now); !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("re-close: got %v, want ErrInvalidStatus", err)
	}
}

func TestEvaluate_NoData_NoOp(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, &fakeSamples{values: nil})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)

	// Un cap dont le départ n'est pas mesuré (recalé sur une fenêtre vide) s'évalue sans échantillon.
	c := ImprovementCampaign{ID: "c1", UserID: "u1", TitleSlug: "halo", Axis: "shooting", AxisKind: AxisKindDimension,
		StartedAt: now, Status: StatusActive, PlaylistGroup: "all"}
	_ = repo.Insert(context.Background(), c)
	if err := svc.Evaluate(context.Background(), c, now.Add(time.Hour)); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if repo.updates != 1 {
		t.Errorf("UpdateEvaluation called %d times, want 1", repo.updates)
	}
}

func TestEvaluate_InactiveCampaign_NoUpdate(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, &fakeSamples{values: []float64{1, 2, 3, 4, 5}})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)

	c, _ := svc.StartCampaign(context.Background(), StartParams{
		UserID: "u1", TitleSlug: "halo", Axis: "shooting",
	}, now)
	_ = svc.PauseCampaign(context.Background(), c.ID)
	updated := repo.byID[c.ID]
	if err := svc.Evaluate(context.Background(), updated, now); err != nil {
		t.Fatalf("Evaluate inactive: %v", err)
	}
	if repo.updates != 0 {
		t.Errorf("paused campaign: UpdateEvaluation called %d times, want 0", repo.updates)
	}
}

func TestEvaluateActive_NoActiveCampaign_NoError(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, &fakeSamples{})
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	if err := svc.EvaluateActive(context.Background(), "no-such-user", "halo", now); err != nil {
		t.Errorf("EvaluateActive no campaign: %v", err)
	}
}

func TestMean_Helper(t *testing.T) {
	if mean(nil) != 0 {
		t.Errorf("mean(nil) = %.2f, want 0", mean(nil))
	}
	if got := mean([]float64{1, 2, 3, 4, 5}); got != 3 {
		t.Errorf("mean([1..5]) = %.2f, want 3", got)
	}
}

func TestImprovementCampaign_FinalValueAndDelta(t *testing.T) {
	raw := 1.2
	lowess := 1.5
	// LOWESS prioritaire sur raw.
	c := ImprovementCampaign{SnapshotValue: 1.0, SnapshotSample: 10, CurrentValueRaw: &raw, CurrentValueLOWESS: &lowess}
	if fv := c.FinalValue(); fv == nil || *fv != 1.5 {
		t.Errorf("FinalValue (lowess prioritaire): got %v, want 1.5", fv)
	}
	if d := c.Delta(); d == nil || *d != 0.5 {
		t.Errorf("Delta: got %v, want 0.5", d)
	}
	// Sans LOWESS → repli sur raw.
	c2 := ImprovementCampaign{SnapshotValue: 2.0, SnapshotSample: 10, CurrentValueRaw: &raw}
	if fv := c2.FinalValue(); fv == nil || *fv != 1.2 {
		t.Errorf("FinalValue (repli raw): got %v, want 1.2", fv)
	}
	if d := c2.Delta(); d == nil || *d != -0.8 {
		t.Errorf("Delta (repli raw): got %v, want -0.8", d)
	}
	// Jamais évaluée → nil.
	c3 := ImprovementCampaign{SnapshotValue: 1.0, SnapshotSample: 10}
	if c3.FinalValue() != nil {
		t.Errorf("FinalValue (non évaluée): want nil, got %v", c3.FinalValue())
	}
	if c3.Delta() != nil {
		t.Errorf("Delta (non évaluée): want nil, got %v", c3.Delta())
	}
}

func TestService_ListEnded_FiltersAndScopes(t *testing.T) {
	repo := newFakeRepo()
	ended := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	repo.byID["done"] = ImprovementCampaign{ID: "done", UserID: "u1", TitleSlug: "halo", Status: StatusCompleted, EndedAt: &ended}
	repo.byID["quit"] = ImprovementCampaign{ID: "quit", UserID: "u1", TitleSlug: "halo", Status: StatusAbandoned, EndedAt: &ended}
	repo.byID["live"] = ImprovementCampaign{ID: "live", UserID: "u1", TitleSlug: "halo", Status: StatusActive}
	repo.byID["other"] = ImprovementCampaign{ID: "other", UserID: "u1", TitleSlug: "halo_5", Status: StatusCompleted, EndedAt: &ended}

	got, err := NewService(repo, &fakeSamples{}).ListEnded(context.Background(), "u1", "halo")
	if err != nil {
		t.Fatalf("ListEnded: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("attendu 2 closes (scope halo), obtenu %d: %+v", len(got), got)
	}
	for _, c := range got {
		if !c.IsEnded() || c.TitleSlug != "halo" {
			t.Errorf("campagne inattendue dans l'historique: %+v", c)
		}
	}
}

// Silence unused: sql import is only for the test fakeRepo's Evaluation param.
var _ = sql.NullFloat64{}

// Un cap ne démarre pas sur une dimension sans mesure pour ce joueur (aucun match mesuré dans la fenêtre de
// départ, sur ce périmètre) : le point de départ ne serait pas un niveau, et rien ne s'évaluerait ensuite. Le cap
// ouvert n'est pas touché.
func TestStartCampaign_DimensionSansMesureRefusee(t *testing.T) {
	repo := newFakeRepo()
	now := time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC)
	open := startFor(t, NewService(repo, &fakeSamples{values: []float64{50, 52}}), "shooting", now)

	_, err := NewService(repo, &fakeSamples{}).StartCampaign(context.Background(),
		StartParams{UserID: "u1", TitleSlug: "halo", Axis: "resources"}, now.Add(time.Hour))
	if !errors.Is(err, ErrNoMeasure) {
		t.Fatalf("got %v, want ErrNoMeasure", err)
	}
	if got := repo.byID[open.ID]; got.Status != StatusActive || got.EndedAt != nil {
		t.Errorf("le cap ouvert a été touché par un démarrage refusé : %+v", got)
	}
	if len(repo.byID) != 1 {
		t.Errorf("%d campagnes, attendu 1 (aucune ligne écrite par le démarrage refusé)", len(repo.byID))
	}
}
