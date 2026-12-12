package teammates

import (
	"context"
	"os"
	"strings"
	"testing"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/port"
)

// fakePrecisionRepo simule port.WeaponAccuracyRepository : les lignes par match, le compteur du jeu et les
// totaux de têtes se règlent par champ ; err remplace la lecture par match.
type fakePrecisionRepo struct {
	rows     []port.WeaponAccuracyMatchRow
	counters []domain.MatchShotCounter
	totals   []weaponprecision.WeaponHeadTotal
	err      error
	filters  []port.WeaponAccuracyFilters
}

func (f *fakePrecisionRepo) LoadWeaponAccuracyByMatch(
	_ context.Context, _ string, filters port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyMatchRow, error) {
	f.filters = append(f.filters, filters)
	return f.rows, f.err
}

func (f *fakePrecisionRepo) LoadWeaponHeadTotals(context.Context, string) ([]weaponprecision.WeaponHeadTotal, error) {
	return f.totals, nil
}

func (f *fakePrecisionRepo) LoadMatchShotCounters(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]domain.MatchShotCounter, error) {
	return f.counters, nil
}

func (f *fakePrecisionRepo) LoadWeaponAccuracyAggregated(
	context.Context, string, port.WeaponAccuracyFilters,
) ([]port.WeaponAccuracyRow, error) {
	return nil, games.ErrCapabilityNotSupported
}

func teammateWithXUID(gt, xuid string) domain.TeammateRow {
	x := xuid
	return domain.TeammateRow{Gamertag: gt, XUID: &x}
}

func precisionRow(match, xuid, weapon, label string, shots int64, hits float64) port.WeaponAccuracyMatchRow {
	return port.WeaponAccuracyMatchRow{
		WeaponPrecisionRow: domain.WeaponPrecisionRow{
			MatchID: match, XUID: xuid, WeaponID: weapon, Shots: shots, Hits: hits, Sufficient: true,
		},
		Label: label, Class: "shoulder",
	}
}

func shotCounter(match, xuid string, shots, hits int64) domain.MatchShotCounter {
	return domain.MatchShotCounter{MatchID: match, XUID: xuid, ShotsFired: &shots, ShotsHit: &hits}
}

// Halo 5 : un bloc par joueur dans l'ordre canonique (principal d'abord), « Toutes armes » en tête de la
// liste des armes, puis les armes par volume de tirs de l'escouade ; aucune tête (capacité absente du titre).
func TestBuildSquadPrecision_UnBlocParJoueur(t *testing.T) {
	repo := &fakePrecisionRepo{
		rows: []port.WeaponAccuracyMatchRow{
			precisionRow("m1", "x_main", "br75", "BR75", 150, 40),
			precisionRow("m1", "x_main", "sniper", "Sniper", 10, 8),
			precisionRow("m1", "x_f1", "br75", "BR75", 100, 30),
		},
		counters: []domain.MatchShotCounter{shotCounter("m1", "x_main", 160, 48), shotCounter("m1", "x_f1", 100, 30)},
	}
	svc := &TeammatesService{titleSlug: "halo_5", weaponAccuracyRepo: repo}
	rows := []domain.SquadMatchRow{{MatchID: "m1", MapUI: "Recharge"}, {MatchID: "m1"}}
	got := svc.buildSquadPrecision(context.Background(), rows, "main", "x_main",
		[]domain.TeammateRow{teammateWithXUID("friend1", "x_f1")})
	if got == nil || len(got.Players) != 2 {
		t.Fatalf("deux joueurs attendus, got %+v", got)
	}
	if got.Players[0].Gamertag != "main" || got.Players[1].Gamertag != "friend1" {
		t.Errorf("ordre canonique attendu [main friend1], got %+v", got.Players)
	}
	if got.Players[0].MatchCount != 1 || got.Players[1].MatchCount != 1 {
		t.Errorf("nombre de matchs par joueur : %+v", got.Players)
	}
	if got.Players[0].Block.Total.Shots != 160 || got.Players[1].Block.Total.Shots != 100 {
		t.Errorf("tirs « Toutes armes » = compteur du jeu : %+v / %+v", got.Players[0].Block.Total, got.Players[1].Block.Total)
	}
	if got.Players[0].Block.Total.Head.State != domain.PrecisionHeadUnavailable {
		t.Errorf("Halo 5 : têtes indisponibles, got %v", got.Players[0].Block.Total.Head.State)
	}
	var ids []string
	for _, w := range got.Weapons {
		ids = append(ids, w.WeaponID)
	}
	if strings.Join(ids, ",") != ",br75,sniper" {
		t.Errorf("liste des armes attendue [Toutes, br75, sniper], got %v", ids)
	}
	if want := (weaponprecisionLabel(t)); got.Weapons[0].Label != want {
		t.Errorf("libellé « Toutes armes » = %q, attendu %q", got.Weapons[0].Label, want)
	}
	f := repo.filters[0]
	if len(f.MatchIDs) != 1 || len(f.XUIDs) != 2 || f.Gamertag != "" {
		t.Errorf("filtre : un match dédoublonné, deux xuids, sans gamertag ; got %+v", f)
	}
}

// weaponprecisionLabel donne le libellé « Toutes armes » du catalogue pour la langue par défaut.
func weaponprecisionLabel(t *testing.T) string {
	t.Helper()
	return i18n.Msg(i18n.Default, "precision.all_weapons", nil)
}

func TestBuildSquadPrecision_DepotAbsent(t *testing.T) {
	svc := &TeammatesService{titleSlug: "halo_5"}
	got := svc.buildSquadPrecision(context.Background(),
		[]domain.SquadMatchRow{{MatchID: "m1"}}, "main", "x_main",
		[]domain.TeammateRow{teammateWithXUID("friend1", "x_f1")})
	if got != nil {
		t.Errorf("dépôt nul : attendu nil, got %+v", got)
	}
}

// Titre sans source de précision par arme : bloc omis, sans erreur remontée.
func TestBuildSquadPrecision_CapabiliteAbsente(t *testing.T) {
	svc := &TeammatesService{
		titleSlug:          "halo_infinite",
		weaponAccuracyRepo: &fakePrecisionRepo{err: games.ErrCapabilityNotSupported},
	}
	got := svc.buildSquadPrecision(context.Background(),
		[]domain.SquadMatchRow{{MatchID: "m1"}}, "main", "x_main",
		[]domain.TeammateRow{teammateWithXUID("friend1", "x_f1")})
	if got != nil {
		t.Errorf("capacité absente : attendu nil, got %+v", got)
	}
}

// Halo Infinite : la part des têtes se sert pour une arme à tête, sur le joueur qui l'a.
func TestBuildSquadPrecision_TetesHaloInfinite(t *testing.T) {
	head := int64(30)
	r := precisionRow("m1", "x_main", "0xBR75", "BR75", 100, 50)
	r.HeadHits = &head
	repo := &fakePrecisionRepo{
		rows:     []port.WeaponAccuracyMatchRow{r},
		counters: []domain.MatchShotCounter{shotCounter("m1", "x_main", 110, 55)},
		totals:   []weaponprecision.WeaponHeadTotal{{WeaponID: "0xBR75", Hits: 1000, HeadHits: 400}},
	}
	svc := &TeammatesService{titleSlug: "halo_infinite", weaponAccuracyRepo: repo}
	got := svc.buildSquadPrecision(context.Background(),
		[]domain.SquadMatchRow{{MatchID: "m1"}}, "main", "x_main",
		[]domain.TeammateRow{teammateWithXUID("friend1", "x_f1")})
	if got == nil || len(got.Players[0].Block.Weapons) != 1 {
		t.Fatalf("une arme attendue, got %+v", got)
	}
	l := got.Players[0].Block.Weapons[0]
	if l.Head.State != domain.PrecisionHeadKnown || l.Head.HeadHits != 30 {
		t.Errorf("têtes connues attendues : %+v", l.Head)
	}
}

// TestSquadScopeCentralized est le garde-rail de la factorisation resolveSquadScope
// (règle CLAUDE.md ≤2 copies) : la dérivation du périmètre par-arme (matchs partagés +
// xuids alignés sur les gamertags ordonnés via xuidByPlayer) ne doit exister qu'UNE fois,
// dans resolveSquadScope. buildSquadWeaponKills / buildSquadKillMechanics /
// buildSquadPrecision passent tous par le helper. Le littéral distinctif ci-dessous
// n'existe QUE dans le scope par-arme (buildSquadFirstBlood a sa propre dérivation
// partielle, sans slice xuids) → toute réintroduction inline le fait réapparaître.
func TestSquadScopeCentralized(t *testing.T) {
	const sentinel = "xuids = append(xuids, xuidByPlayer[p])"
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("lecture du répertoire package: %v", err)
	}
	count := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("lecture %s: %v", name, err)
		}
		count += strings.Count(string(data), sentinel)
	}
	if count != 1 {
		t.Errorf("dérivation du scope squad par-arme dupliquée : littéral %q trouvé %d fois "+
			"(attendu 1, uniquement dans resolveSquadScope). Passer par resolveSquadScope.", sentinel, count)
	}
}
