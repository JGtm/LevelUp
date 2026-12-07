package highlights

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

type fakeRejections struct {
	keys  map[string]struct{}
	err   error
	voter string
}

func (f *fakeRejections) RejectedMoments(_ context.Context, voter string) (map[string]struct{}, error) {
	f.voter = voter
	return f.keys, f.err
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
