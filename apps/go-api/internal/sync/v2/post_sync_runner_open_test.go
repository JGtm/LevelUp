package v2

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"levelup/go-api/internal/ctxkeys"
	"levelup/go-api/internal/observability"
	syncpkg "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/playerhold"
)

// TestPostSyncRunner_OuvertureRefuseeNEcritRien — S.1a : base du joueur ou tenue indisponible, le
// post-sync V2 s'arrête net : erreur rendue (le joueur passe en échec), refus compté, et aucun accès
// en écriture à la base partagée n'est demandé (le pipeline ne tourne pas).
func TestPostSyncRunner_OuvertureRefuseeNEcritRien(t *testing.T) {
	refus := errors.New("verrou indisponible")
	ecritures := 0
	runner := NewPostSyncRunner(
		func(context.Context, PlayerProfile) (*syncpkg.SyncEngine, error) { return nil, nil },
		func(context.Context, string) (*sql.DB, *playerhold.Hold, func(), error) {
			return nil, nil, nil, refus
		},
		func(context.Context) (*sql.DB, func(), error) { ecritures++; return nil, func() {}, nil },
		nil,
	)
	avant := observability.LoadCounterT(ctxkeys.TitleSlug(context.Background()), counterPostSyncOpenRefused)
	_, err := runner.RunPostSync(context.Background(), PlayerProfile{PlayerSlug: "p", Gamertag: "Joueur"}, []string{"m1"})
	if !errors.Is(err, refus) {
		t.Fatalf("ouverture refusée : err=%v, attendu l'erreur de l'ouvreur", err)
	}
	if ecritures != 0 {
		t.Fatalf("ouverture refusée : %d accès en écriture à la base partagée, attendu 0", ecritures)
	}
	if got := observability.LoadCounterT(ctxkeys.TitleSlug(context.Background()), counterPostSyncOpenRefused) - avant; got != 1 {
		t.Fatalf("ouverture refusée : compteur +%d, attendu +1", got)
	}
}
