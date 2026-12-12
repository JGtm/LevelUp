package weaponprecisionload

import (
	"context"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
)

// fakeRepo simule port.WeaponAccuracyRepository ; chaque lecture a sa propre erreur.
type fakeRepo struct {
	rows        []port.WeaponAccuracyMatchRow
	counters    []domain.MatchShotCounter
	totals      []weaponprecision.WeaponHeadTotal
	rowsErr     error
	countersErr error
	totalsErr   error
}

func (f *fakeRepo) LoadWeaponAccuracyByMatch(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyMatchRow, error) {
	return f.rows, f.rowsErr
}

func (f *fakeRepo) LoadWeaponHeadTotals(context.Context, string) ([]weaponprecision.WeaponHeadTotal, error) {
	return f.totals, f.totalsErr
}

func (f *fakeRepo) LoadMatchShotCounters(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]domain.MatchShotCounter, error) {
	return f.counters, f.countersErr
}

func (f *fakeRepo) LoadWeaponAccuracyAggregated(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyRow, error) {
	return nil, games.ErrCapabilityNotSupported
}

func row(match, xuid, weapon, label, class string, shots int64, hits float64, head *int64) port.WeaponAccuracyMatchRow {
	return port.WeaponAccuracyMatchRow{
		WeaponPrecisionRow: domain.WeaponPrecisionRow{
			MatchID: match, XUID: xuid, WeaponID: weapon, Shots: shots, Hits: hits, HeadHits: head, Sufficient: true,
		},
		Label: label, Class: class,
	}
}

func scope() Scope {
	return Scope{
		Slug:   "halo_infinite",
		Filter: port.WeaponAccuracyFilters{MatchIDs: []string{"m1"}, Gamertag: "GT"},
		Caller: "test",
	}
}

func matches() []weaponprecision.ScopeMatch {
	return []weaponprecision.ScopeMatch{{ID: "m1", MapLabel: "Recharge", Start: time.Now()}}
}

func TestLoad_GardesEtErreurs(t *testing.T) {
	ctx := context.Background()
	if Load(ctx, nil, scope()) != nil {
		t.Error("dépôt nul : nil attendu")
	}
	bad := scope()
	bad.Filter.MatchIDs = nil
	if Load(ctx, &fakeRepo{}, bad) != nil {
		t.Error("filtre invalide : nil attendu")
	}
	for _, err := range []error{games.ErrCapabilityNotSupported, errors.New("panne")} {
		if Load(ctx, &fakeRepo{rowsErr: err}, scope()) != nil {
			t.Errorf("lecture en échec (%v) : nil attendu", err)
		}
	}
}

// Une panne du compteur du jeu ou des totaux de têtes dégrade sans perdre le bloc.
func TestLoad_DegradeSansPerdreLeBloc(t *testing.T) {
	ctx := context.Background()
	head := int64(10)
	repo := &fakeRepo{
		rows:        []port.WeaponAccuracyMatchRow{row("m1", "x1", "0xBR75", "BR75", domain.FragClassShoulder, 100, 40, &head)},
		countersErr: errors.New("compteur illisible"),
		totalsErr:   errors.New("totaux illisibles"),
	}
	d := Load(ctx, repo, scope())
	if d == nil {
		t.Fatal("le bloc doit survivre aux pannes du compteur et des totaux")
	}
	b := d.Block(ctx, "", matches(), 0)
	if b.HeadCapable || b.Total.Head.State != domain.PrecisionHeadUnavailable {
		t.Errorf("totaux illisibles : têtes indisponibles attendues, got %+v", b.Total.Head)
	}
	if b.Total.Shots != 100 {
		t.Errorf("sans compteur : somme des armes ; got %+v", b.Total)
	}
}

// Les classes sans « tir au but » et les lignes sans libellé ne deviennent pas des armes du bloc.
func TestLoad_ClasseSansPrecisionEcartee(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepo{rows: []port.WeaponAccuracyMatchRow{
		row("m1", "x1", "0xBR75", "BR75", domain.FragClassShoulder, 100, 40, nil),
		row("m1", "x1", "0xGRENADE", "Grenade", domain.FragClassGrenade, 5, 0, nil),
		row("m1", "x1", "0xINCONNUE", "", domain.FragClassShoulder, 10, 5, nil),
	}}
	d := Load(ctx, repo, scope())
	b := d.Block(ctx, "x1", matches(), 0)
	if len(b.Weapons) != 1 || b.Weapons[0].WeaponID != "0xBR75" {
		t.Errorf("une seule arme attendue : %+v", b.Weapons)
	}
}

func TestPrimaryXUID(t *testing.T) {
	d := &Data{filterXUIDs: []string{"seul"}}
	if d.PrimaryXUID() != "seul" {
		t.Errorf("un seul xuid demandé : %q", d.PrimaryXUID())
	}
	d = &Data{
		rows:     []domain.WeaponPrecisionRow{{XUID: "a"}, {XUID: "b"}, {XUID: "b"}},
		counters: []domain.MatchShotCounter{{XUID: "a"}},
	}
	if d.PrimaryXUID() != "b" && d.PrimaryXUID() != "a" {
		t.Errorf("xuid le plus chargé : %q", d.PrimaryXUID())
	}
	if got := d.PrimaryXUID(); got != "a" {
		t.Errorf("a : 2 (compteur) + 1 ligne = 3 contre b : 2 lignes ; got %q", got)
	}
}

func TestLoadBlock_PerimetreVide(t *testing.T) {
	if LoadBlock(context.Background(), &fakeRepo{}, scope(), nil, 0) != nil {
		t.Error("périmètre vide : nil attendu")
	}
}
