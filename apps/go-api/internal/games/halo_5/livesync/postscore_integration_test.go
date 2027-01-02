//go:build integration

package livesync

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"

	"levelup/go-api/internal/config"
	halo5 "levelup/go-api/internal/games/halo_5"
	"levelup/go-api/internal/platform/dblease"
	syncpkg "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/playerhold"

	h5api "github.com/JGtm/halo-api/halo5"
)

// postScoreFixture : un joueur Halo 5 dans un dépôt temporaire, sa base partagée amorcée avec des matchs
// classés, et le hook post-score du runner câblé comme en production.
type postScoreFixture struct {
	cfg       *config.AppConfig
	postScore func(ctx context.Context, src halo5.CaptureSource, inserted []string) error
	player    string
}

const (
	psGamertag = "JGtm"
	psXUID     = "xuid1"
)

func newPostScoreFixture(t *testing.T, matchIDs ...string) postScoreFixture {
	t.Helper()
	cfg := &config.AppConfig{RepoRoot: t.TempDir()}
	cfg.AppSettingsPath = filepath.Join(cfg.RepoRoot, "app_settings.json")
	if err := os.WriteFile(cfg.AppSettingsPath, []byte(`{"session_team_change_mode":"group","session_gap_minutes":45}`), 0o600); err != nil {
		t.Fatal(err)
	}
	pr := cfg.PathResolver()
	shared, err := syncpkg.OpenSharedDB(pr.SharedDBPath(halo5.TitleSlug))
	if err != nil {
		t.Fatalf("OpenSharedDB: %v", err)
	}
	for _, id := range matchIDs {
		if _, err := shared.SQLDb().Exec(`INSERT INTO match_registry (match_id, is_ranked, start_time, start_time_utc)
			VALUES (?, TRUE, '2026-06-23 06:48:00', '2026-06-23 06:48:00+00')`, id); err != nil {
			t.Fatalf("seed registry %s: %v", id, err)
		}
	}
	if err := shared.Close(); err != nil {
		t.Fatalf("close shared: %v", err)
	}
	r := newHalo5Runner(cfg, psGamertag, psXUID)
	return postScoreFixture{cfg: cfg, postScore: r.deps.PostScore, player: pr.PlayerDBPath(halo5.TitleSlug, psGamertag)}
}

// source de test : seul GetMatchCarnage est appelé par le post-score.
type carnageOnly struct {
	halo5.CaptureSource
	onCarnage func(matchID string)
}

func (c carnageOnly) GetMatchCarnage(_ context.Context, matchID, _ string) (*h5api.H5CarnageResponse, error) {
	if c.onCarnage != nil {
		c.onCarnage(matchID)
	}
	return carnageForOwner(psGamertag, &h5api.H5Csr{DesignationId: 5, Tier: 0, Csr: 1700}), nil
}

// Le verrou du joueur tenu par un autre écrivain : l'enrichissement et le LUSR attendent, puis le
// post-score s'arrête sur le contexte avec une cause de verrou, sans rien écrire.
func TestPostScore_EnrichissementAttendLeVerrouDuJoueur(t *testing.T) {
	f := newPostScoreFixture(t)
	held, err := dblease.AcquireWriter(nil, f.player, dblease.KindPlayer, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	err = f.postScore(ctx, carnageOnly{}, nil)
	held.Release()
	if !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("verrou du joueur tenu ailleurs : err = %v, attendu une cause %v", err, dblease.ErrDBLocked)
	}
}

// Un rejeu complet des notes a rendu le verrou entre deux segments mais garde son tour : le LUSR du post-score attend
// la fin du rejeu, dont il verrait sinon le filigrane remis à zéro.
func TestPostScore_LUSRAttendLeTourDUnRejeuComplet(t *testing.T) {
	f := newPostScoreFixture(t)
	rejeu, err := playerhold.Acquire(context.Background(), f.player, "rejeu")
	if err != nil {
		t.Fatal(err)
	}
	rejeu.Yield(context.Background(), "segment")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	err = f.postScore(ctx, carnageOnly{}, nil)
	rejeu.Release()
	if !errors.Is(err, dblease.ErrDBLocked) {
		t.Fatalf("rejeu en cours : err = %v, attendu une cause %v", err, dblease.ErrDBLocked)
	}
	if err := f.postScore(context.Background(), carnageOnly{}, nil); err != nil {
		t.Fatalf("rejeu terminé : %v", err)
	}
}

// Le réseau se fait hors du verrou du joueur ; l'écriture des ratings attend ce verrou quand un autre
// écrivain le tient, puis s'écrit une fois rendu.
func TestPostScore_RatingsSEcriventSousLeVerrouEtLeReseauHorsVerrou(t *testing.T) {
	f := newPostScoreFixture(t, "m1")
	var held *dblease.LeasedWriter
	var libreAuReseau atomic.Bool
	var ecritsPendantLaTenue atomic.Int64
	done := make(chan struct{})

	src := carnageOnly{onCarnage: func(string) {
		// Pendant l'appel réseau, le verrou du joueur doit être libre.
		w, err := dblease.AcquireWriter(nil, f.player, dblease.KindPlayer, 0)
		if err != nil {
			return
		}
		w.Release()
		libreAuReseau.Store(true)
		// Un autre écrivain le prend ensuite ; il le rend après 300 ms.
		held, err = dblease.AcquireWriter(nil, f.player, dblease.KindPlayer, time.Second)
		if err != nil {
			t.Errorf("prise du verrou par le test : %v", err)
			return
		}
		go func() {
			defer close(done)
			time.Sleep(300 * time.Millisecond)
			handle, err := syncpkg.OpenPlayerDB(f.player)
			if err != nil {
				t.Errorf("OpenPlayerDB : %v", err)
			} else {
				var n int
				if err := handle.SQLDb().QueryRow(`SELECT count(*) FROM match_skill_rank WHERE rating_type = 'CSR'`).Scan(&n); err != nil {
					t.Errorf("count CSR : %v", err)
				}
				ecritsPendantLaTenue.Store(int64(n))
				_ = handle.Close()
			}
			held.Release()
		}()
	}}

	if err := f.postScore(context.Background(), src, []string{"m1"}); err != nil {
		t.Fatalf("PostScore : %v", err)
	}
	<-done
	if !libreAuReseau.Load() {
		t.Error("le verrou du joueur était tenu pendant l'appel réseau")
	}
	if n := ecritsPendantLaTenue.Load(); n != 0 {
		t.Errorf("%d rating(s) écrits pendant que le verrou est tenu ailleurs, attendu 0", n)
	}
	handle, err := syncpkg.OpenPlayerDB(f.player)
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	var n int
	if err := handle.SQLDb().QueryRow(`SELECT count(*) FROM match_skill_rank WHERE rating_type = 'CSR' AND match_id = 'm1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("%d ligne(s) CSR écrites après la libération, attendu 1", n)
	}
	w, err := dblease.AcquireWriter(nil, f.player, dblease.KindPlayer, 0)
	if err != nil {
		t.Fatalf("verrou resté tenu après le post-score : %v", err)
	}
	w.Release()
}

// Entre deux rafales du LUSR, le verrou du joueur est rendu puis repris : un tiers qui prend le verrou du
// joueur pendant la cession puis demande l'écrivain partagé doit l'obtenir sans attendre, et la reprise
// doit aboutir (le verrou du joueur ne se reprend jamais en tenant la base partagée).
func TestPostScore_CessionEntreRafalesNeTientPasLaBasePartagee(t *testing.T) {
	f := newPostScoreFixture(t)
	pr := f.cfg.PathResolver()
	sharedPath := pr.SharedDBPath(halo5.TitleSlug)
	var cessions, tiersServis atomic.Int32
	ps := postScore{
		cfg: f.cfg, sharedPath: sharedPath, playerPath: f.player, metadataPath: pr.MetadataDBPath(halo5.TitleSlug),
		gamertag: psGamertag, xuid: psXUID,
		lusr: func(ctx context.Context, _ *sql.DB, shared *syncpkg.SharedAccess, between func(context.Context) error) error {
			for burst := 0; burst < 3; burst++ {
				if burst > 0 {
					// Un tiers prend le verrou du joueur, puis demande la base partagée.
					fini := make(chan struct{})
					go func() {
						defer close(fini)
						w, err := dblease.AcquireWriter(nil, f.player, dblease.KindPlayer, 5*time.Second)
						if err != nil {
							return
						}
						defer w.Release()
						sctx, cancel := context.WithTimeout(ctx, 8*time.Second)
						defer cancel()
						db, release, err := syncpkg.AcquireSharedWriterStandalone(sctx, nil, sharedPath)
						if err != nil || db == nil {
							return
						}
						release()
						tiersServis.Add(1)
					}()
					time.Sleep(100 * time.Millisecond) // le tiers est en file derrière le verrou tenu
					debut := time.Now()
					if err := between(ctx); err != nil {
						<-fini
						return err
					}
					cessions.Add(1)
					<-fini
					if d := time.Since(debut); d > 3*time.Second {
						t.Errorf("cession de %v : le tiers a attendu l'expiration du verrou", d)
					}
				}
				db, release, err := shared.Write(ctx, "lusr")
				if err != nil || db == nil {
					return err
				}
				release()
			}
			return nil
		},
	}
	if err := ps.run(context.Background(), carnageOnly{}, nil); err != nil {
		t.Fatalf("post-score : %v", err)
	}
	if cessions.Load() != 2 || tiersServis.Load() != 2 {
		t.Errorf("cessions=%d tiers servis=%d, attendu 2 et 2 (reprise du verrou du joueur sans interblocage)",
			cessions.Load(), tiersServis.Load())
	}
}
