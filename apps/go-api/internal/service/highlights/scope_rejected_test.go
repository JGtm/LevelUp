package highlights

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

type fakeRejections struct {
	keys    map[string]struct{}
	windows []domain.RejectedWindow
	err     error
	voter   string
}

func (f *fakeRejections) RejectedMoments(_ context.Context, voter string) (domain.RejectedMoments, error) {
	f.voter = voter
	return domain.RejectedMoments{Exact: f.keys, Windows: f.windows}, f.err
}

// Un moment écarté (clip supprimé) n'est plus listé ; les autres moments, les autres joueurs et le résumé suivent.
func TestScope_MomentEcarteNEstPlusListe(t *testing.T) {
	b, _, _, _ := scopeEnv()
	rej := &fakeRejections{keys: map[string]struct{}{domain.MomentVoteKey(title.FilmShortMatchID("M3"), "a3", "1001"): {}}}
	b.deps.Rejections = rej
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3b", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v", ids(page), want)
	}
	if rej.voter != "Alpha" {
		t.Errorf("les rejets se lisent pour le joueur du chemin : %q", rej.voter)
	}
	if s := page.Summary; s.TotalMoments != 2 || s.MatchesWithMoments != 2 {
		t.Errorf("résumé = %+v", s)
	}
}

// Le rejet d'un moment ne change pas le périmètre bâti : le cache de lecture reste valable.
func TestScope_RejetApresLeCache(t *testing.T) {
	b, _, _, _ := scopeEnv()
	cache := &countingCache{}
	b.deps.Cache = cache
	rej := &fakeRejections{keys: map[string]struct{}{}}
	b.deps.Rejections = rej
	if _, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{}); err != nil {
		t.Fatal(err)
	}
	rej.keys[domain.MomentVoteKey(title.FilmShortMatchID("M3"), "a3", "1001")] = struct{}{}
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3b", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v", ids(page), want)
	}
	if cache.builds != 1 {
		t.Errorf("le périmètre doit rester construit une seule fois : %d constructions", cache.builds)
	}
}

// Une lecture des rejets en échec ne retire rien : un moment ne disparaît jamais par erreur.
func TestScope_RejetsIllisiblesRienNEstRetire(t *testing.T) {
	b, _, _, _ := scopeEnv()
	b.deps.Rejections = &fakeRejections{err: errors.New("base occupée")}
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3", "a3b", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v", ids(page), want)
	}
}

// anchored pose l'image d'ancrage de chaque moment du joueur 1001 du match M3 (a3 puis a3b) : sur l'axe du rejeu, a3 tombe
// à 7 590 ms et a3b à 30 690 ms (pas de 33 ms).
func anchored(reader *fakeReader) {
	a, b := 230, 930
	ms := reader.files["M3"].Players[0].Moments
	ms[0].AnchorFrame, ms[1].AnchorFrame = &a, &b
}

// Un rejet rangé avec sa fenêtre écarte le moment dont l'acte d'ancrage y tombe, même sous une autre identité (révision du
// détecteur qui a déplacé l'ancre) ; les autres moments restent.
func TestScope_RejetParFenetre_AncreDeplaceeDansLaFenetre(t *testing.T) {
	b, _, reader, _ := scopeEnv()
	anchored(reader)
	b.deps.Rejections = &fakeRejections{
		keys:    map[string]struct{}{domain.MomentVoteKey(title.FilmShortMatchID("M3"), "ancienne-identite", "1001"): {}},
		windows: []domain.RejectedWindow{{ShortMatchID: title.FilmShortMatchID("M3"), XUID: "1001", StartMs: 6_000, EndMs: 8_000}},
	}
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3b", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v", ids(page), want)
	}
}

// Une ancre hors de la fenêtre du moment rejeté : le moment revient dans la liste.
func TestScope_RejetParFenetre_AncreHorsDeLaFenetre(t *testing.T) {
	b, _, reader, _ := scopeEnv()
	anchored(reader)
	b.deps.Rejections = &fakeRejections{
		keys:    map[string]struct{}{domain.MomentVoteKey(title.FilmShortMatchID("M3"), "ancienne-identite", "1001"): {}},
		windows: []domain.RejectedWindow{{ShortMatchID: title.FilmShortMatchID("M3"), XUID: "1001", StartMs: 1_000, EndMs: 2_000}},
	}
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3", "a3b", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v", ids(page), want)
	}
}

// Un rejet rangé sans fenêtre garde la règle d'avant : l'identité exacte seule. Une autre identité dont l'ancre serait au
// même endroit n'est pas écartée.
func TestScope_RejetSansFenetre_IdentiteExacteSeule(t *testing.T) {
	b, _, reader, _ := scopeEnv()
	anchored(reader)
	b.deps.Rejections = &fakeRejections{
		keys: map[string]struct{}{domain.MomentVoteKey(title.FilmShortMatchID("M3"), "ancienne-identite", "1001"): {}},
	}
	page, err := b.QueryScope(context.Background(), domain.HighlightsScopeQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a3", "a3b", "a1"}; !equal(ids(page), want) {
		t.Fatalf("moments = %v, attendu %v", ids(page), want)
	}
}
