//go:build integration

package ops

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/domain/title"
)

// TestSnapshotSchema_VersionDUnAutreSchema_integration : une version dont le manifest porte
// une autre empreinte de schéma shared que celle du binaire (cut antérieur à une migration,
// ou manifest sans empreinte) est refusée à la lecture, et le producteur refait un cut au
// passage suivant même si aucun match n'a changé ; la nouvelle version se lit.
func TestSnapshotSchema_VersionDUnAutreSchema_integration(t *testing.T) {
	ctx := context.Background()
	paths := title.NewPathResolver(t.TempDir(), nil)
	slug := title.DefaultSlug

	shared := seedFidelityShared(t)
	player := seedPlayerDB(t, []string{"m1"}, []string{"m2"})
	opts := SnapshotOptions{
		TitleSlug:    slug,
		Paths:        paths,
		Shared:       fakeSharedOpener{db: shared},
		PlayerOpener: fakePlayerOpener{byGT: map[string]*sql.DB{"Solo": player}},
		Players:      []string{"Solo"},
		Now:          time.Date(2026, 6, 25, 9, 0, 0, 0, time.UTC),
	}
	res, err := ProduceSnapshot(ctx, opts)
	if err != nil || !res.Produced {
		t.Fatalf("produce v1: res=%+v err=%v", res, err)
	}

	m, err := readManifest(paths, slug, res.Version)
	if err != nil {
		t.Fatalf("readManifest: %v", err)
	}
	if m.SharedSchema == "" || m.SharedSchema != sharedSchemaFingerprint(slug) {
		t.Fatalf("empreinte du cut = %q, attendu celle du binaire %q", m.SharedSchema, sharedSchemaFingerprint(slug))
	}

	for _, ancienne := range []string{"", "empreinte-d-un-autre-binaire"} {
		m.SharedSchema = ancienne
		if err := writeManifest(paths.SnapshotVersionDir(slug, res.Version), m); err != nil {
			t.Fatalf("writeManifest: %v", err)
		}
		if _, err := OpenSnapshotShared(ctx, paths, slug); !errors.Is(err, ErrSnapshotStale) {
			t.Fatalf("empreinte %q : err = %v, attendu ErrSnapshotStale", ancienne, err)
		}
	}

	res2, err := ProduceSnapshot(ctx, opts)
	if err != nil {
		t.Fatalf("produce après changement de schéma: %v", err)
	}
	if !res2.Produced || res2.Version != res.Version+1 {
		t.Fatalf("2e cut = %+v, attendu une nouvelle version (schéma changé, matchs identiques)", res2)
	}
	q, err := OpenSnapshotShared(ctx, paths, slug)
	if err != nil {
		t.Fatalf("lecture de la nouvelle version: %v", err)
	}
	defer q.Close()
	if q.Version != res2.Version {
		t.Fatalf("version lue = %d, attendu %d", q.Version, res2.Version)
	}

	res3, err := ProduceSnapshot(ctx, opts)
	if err != nil || res3.Produced || res3.NoopReason != "unchanged" {
		t.Fatalf("3e cut = %+v err=%v, attendu no-op unchanged", res3, err)
	}
}
