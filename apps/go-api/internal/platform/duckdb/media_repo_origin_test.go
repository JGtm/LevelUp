//go:build integration

package duckdb

import (
	"context"
	"testing"

	"levelup/go-api/internal/domain"
)

// L'origine d'un média (clip généré depuis le rejeu 3D) est lue avec la galerie : le web en tire le symbole de pellicule.
// Un fichier déposé par l'utilisateur n'a pas d'origine.
func TestMediaRepo_LoadMediaFiles_ServiLOrigineDUnClip(t *testing.T) {
	pdb := newTestPlayerDBForMediaScenario(t)
	ctx := context.Background()
	if _, err := pdb.SharedSocial.Exec(ctx,
		`INSERT INTO media_files (id, player_slug, file_path, file_name, file_stem, file_ext, kind, capture_end_utc, origin, clip_moment_id, clip_xuid)
			VALUES ('med-clip', ?, '/LevelUp clips/clip.mp4', 'clip.mp4', 'clip', '.mp4', 'video', '2025-01-10 14:45:00+00', ?, 'aabbccdd00112233', '2533274800000001')`,
		mediaTestPlayerSlug, domain.MediaOriginReplay3DClip); err != nil {
		t.Fatalf("insert clip: %v", err)
	}
	rows, err := NewMediaRepo(pdb).LoadMediaFiles(ctx, domain.MediaFilters{}, 100, 0)
	if err != nil {
		t.Fatalf("LoadMediaFiles: %v", err)
	}
	var clips, others int
	for _, r := range rows {
		switch {
		case r.FilePath == "/LevelUp clips/clip.mp4":
			if r.Origin == nil || *r.Origin != domain.MediaOriginReplay3DClip {
				t.Errorf("origine du clip = %v, attendu %q", r.Origin, domain.MediaOriginReplay3DClip)
			}
			clips++
		case r.Origin != nil:
			t.Errorf("%s : un fichier déposé par l'utilisateur n'a pas d'origine, reçu %q", r.FilePath, *r.Origin)
		default:
			others++
		}
	}
	if clips != 1 || others == 0 {
		t.Errorf("clips = %d, autres médias = %d", clips, others)
	}
}
