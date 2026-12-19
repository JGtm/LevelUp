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
	rowsErr     error
	countersErr error
}

func (f *fakeRepo) LoadWeaponAccuracyByMatch(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyMatchRow, error) {
	return f.rows, f.rowsErr
}

func (f *fakeRepo) LoadMatchShotCounters(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]domain.MatchShotCounter, error) {
	return f.counters, f.countersErr
}

func row(match, xuid, weapon, label, class string, shots int64, hits float64, head *int64) port.WeaponAccuracyMatchRow {
	return port.WeaponAccuracyMatchRow{
		WeaponPrecisionRow: domain.WeaponPrecisionRow{
			MatchID: match, XUID: xuid, WeaponID: weapon, Shots: shots, Hits: hits, Zones: zonesFromHead(head, hits), Sufficient: true,
		},
		Label: label, Class: class,
	}
}

// zonesFromHead range les touches à la tête d'une ligne de test en zones : tête, le reste au torse.
func zonesFromHead(head *int64, hits float64) *domain.WeaponZoneHits {
	if head == nil {
		return nil
	}
	return &domain.WeaponZoneHits{Head: float64(*head), Chest: hits - float64(*head)}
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

// Une panne du compteur du jeu dégrade sans perdre le bloc.
func TestLoad_DegradeSansPerdreLeBloc(t *testing.T) {
	ctx := context.Background()
	head := int64(10)
	repo := &fakeRepo{
		rows:        []port.WeaponAccuracyMatchRow{row("m1", "x1", "0xBR75", "BR75", domain.FragClassShoulder, 100, 40, &head)},
		countersErr: errors.New("compteur illisible"),
	}
	d := Load(ctx, repo, scope())
	if d == nil {
		t.Fatal("le bloc doit survivre à la panne du compteur")
	}
	b := d.Block(ctx, "", matches(), BlockOptions{})
	if !b.ZonesCapable || b.Total.Head.State != domain.PrecisionHeadKnown {
		t.Errorf("la panne du compteur ne touche pas les têtes : têtes connues attendues, got %+v", b.Total.Head)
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
	b := d.Block(ctx, "x1", matches(), BlockOptions{})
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
	if LoadBlock(context.Background(), &fakeRepo{}, scope(), nil, BlockOptions{}) != nil {
		t.Error("périmètre vide : nil attendu")
	}
}

// Sur une base presque vide (un match, une tête), toute arme aux zones connues affiche sa part des têtes, y
// compris le Needler.
func TestLoad_BasePresqueVide_ArmePeuJoueeATete(t *testing.T) {
	ctx := context.Background()
	head, none := int64(1), int64(0)
	repo := &fakeRepo{
		rows: []port.WeaponAccuracyMatchRow{
			row("m1", "x1", "hinf_vestige_carbine", "Vestige", domain.FragClassShoulder, 10, 5, &head),
			row("m1", "x1", "hinf_needler", "Needler", domain.FragClassShoulder, 10, 5, &none),
		},
	}
	b := Load(ctx, repo, scope()).Block(ctx, "x1", matches(), BlockOptions{})
	got := map[string]domain.PrecisionHeadState{}
	for _, w := range b.Weapons {
		got[w.WeaponID] = w.Head.State
	}
	if got["hinf_vestige_carbine"] != domain.PrecisionHeadKnown {
		t.Errorf("arme peu jouée, absente de la liste sans tête : %v, attendu known", got["hinf_vestige_carbine"])
	}
	if got["hinf_needler"] != domain.PrecisionHeadKnown {
		t.Errorf("arme de l'ancienne liste sans tête : %v, attendu known", got["hinf_needler"])
	}
	if b.Total.Head.State != domain.PrecisionHeadKnown {
		t.Errorf("total : %+v, attendu known", b.Total.Head)
	}
}

// Un titre sans zones (Halo 5) n'a pas de carte « Zones touchées » : le service rend nil, d'où l'absence d'une
// branche « unavailable » dans le calcul.
func TestTrendsZones_TitreSansZones(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepo{rows: []port.WeaponAccuracyMatchRow{row("m1", "x1", "0xBR75", "BR75", domain.FragClassShoulder, 100, 40, nil)}}
	sc := scope()
	sc.Slug = "halo_5"
	d := Load(ctx, repo, sc)
	if d == nil {
		t.Skip("Halo 5 sans précision par arme dans ce registre de test")
	}
	if z := d.TrendsZones(ctx, "x1", matches(), "", weaponprecision.TrendsOptions{Now: time.Now()}); z != nil {
		t.Errorf("titre sans zones : carte absente attendue, got %+v", z)
	}
}

// Classe et rôle de la ligne du dépôt arrivent sur la ligne d'arme du bloc, pas sur « Toutes armes ».
func TestLoad_ClasseEtRoleJusquAuBloc(t *testing.T) {
	ctx := context.Background()
	r := row("m1", "x1", "0xBR75", "BR75", domain.FragClassShoulder, 100, 40, nil)
	r.Role = "precision"
	d := Load(ctx, &fakeRepo{rows: []port.WeaponAccuracyMatchRow{r}}, scope())
	b := d.Block(ctx, "x1", matches(), BlockOptions{})
	if len(b.Weapons) != 1 || b.Weapons[0].WeaponClass != domain.FragClassShoulder || b.Weapons[0].WeaponRole != "precision" {
		t.Fatalf("classe et rôle attendus sur l'arme : %+v", b.Weapons)
	}
	if b.Total.WeaponClass != "" || b.Total.WeaponRole != "" {
		t.Errorf("« Toutes armes » sans classe ni rôle : %+v", b.Total)
	}
}
