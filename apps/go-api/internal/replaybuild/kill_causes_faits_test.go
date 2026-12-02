package replaybuild

// kill_causes_faits_test.go — les causes des frags d'un rejeu déjà généré, calculées depuis ses faits rangés
// (CausesDepuisLesFaits) : sans film, sans toucher l'artefact.

import (
	"context"
	"errors"
	"os"
	"testing"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const carteDesCauses = "Recharge"

// constructeurDesCauses : un constructeur à catalogue d'une carte, posé sur un dossier de travail, avec la
// source de causes donnée.
func constructeurDesCauses(t *testing.T, src KillCauseSource) (*Builder, decfilm.MapQuantEntry) {
	t.Helper()
	entry := decfilm.MapQuantEntry{Module: "carte_du_test"}
	cat := &decfilm.MapQuantCatalog{Maps: map[string]decfilm.MapQuantEntry{decfilm.NormalizeMapName(carteDesCauses): entry}}
	b := &Builder{repoRoot: t.TempDir(), titleSlug: title.DefaultSlug, catalog: cat}
	if src != nil {
		b = b.WithKillCauses(src)
	}
	return b, entry
}

// poserFaitsEtArtefact range des faits frais et un artefact valide pour le match.
func poserFaitsEtArtefact(t *testing.T, b *Builder, entry decfilm.MapQuantEntry, matchID string) {
	t.Helper()
	f, _ := faitsFraisSousGardes(t, entry, replay.Options{MapQuant: &entry})
	f.Kills = &decfilm.Result{}
	b.ecrireLesFaits(context.Background(), matchID, f)
	pr := title.NewPathResolver(b.repoRoot)
	if _, _, err := replayartifact.Write(context.Background(), pr.ReplayArtifactPath(b.titleSlug, matchID), artefactValidePourFaits(t)); err != nil {
		t.Fatal(err)
	}
}

func TestCausesDepuisLesFaits_RangeLeFichierSansToucherL_artefact(t *testing.T) {
	src := &sourceDeCauses{causes: causesTemoin()}
	b, entry := constructeurDesCauses(t, src)
	poserFaitsEtArtefact(t, b, entry, "0000a001")
	pr := title.NewPathResolver(b.repoRoot)
	avant, err := os.ReadFile(pr.ReplayArtifactPath(b.titleSlug, "0000a001"))
	if err != nil {
		t.Fatal(err)
	}

	n, err := b.CausesDepuisLesFaits(context.Background(), "0000a001", []string{carteDesCauses})
	if err != nil || n != 2 {
		t.Fatalf("CausesDepuisLesFaits = (%d, %v), attendu (2, nil)", n, err)
	}
	if src.appels != 1 || src.res == nil || src.doc.MatchID != "0000a001" {
		t.Errorf("la source n'a pas reçu le résultat killsource des faits et l'artefact : appels=%d res=%v doc=%q", src.appels, src.res, src.doc.MatchID)
	}
	causes, err := replayartifact.ReadKillCauses(pr.KillCausesPath(b.titleSlug, "0000a001"))
	if err != nil || len(causes) != 2 {
		t.Fatalf("causes rangées = %v, %v", causes, err)
	}
	apres, _ := os.ReadFile(pr.ReplayArtifactPath(b.titleSlug, "0000a001"))
	if string(avant) != string(apres) {
		t.Error("l'artefact a été modifié")
	}
	// Un second appel trouve le fichier et ne recalcule rien.
	if n, err := b.CausesDepuisLesFaits(context.Background(), "0000a001", []string{carteDesCauses}); err != nil || n != 0 || src.appels != 1 {
		t.Errorf("second appel = (%d, %v), appels=%d", n, err, src.appels)
	}
}

func TestCausesDepuisLesFaits_Refus(t *testing.T) {
	ctx := context.Background()
	t.Run("sans source", func(t *testing.T) {
		b, _ := constructeurDesCauses(t, nil)
		if _, err := b.CausesDepuisLesFaits(ctx, "0000a001", []string{carteDesCauses}); !errors.Is(err, ErrCausesSansSource) {
			t.Errorf("erreur = %v", err)
		}
	})
	t.Run("faits absents", func(t *testing.T) {
		b, _ := constructeurDesCauses(t, &sourceDeCauses{causes: causesTemoin()})
		if _, err := b.CausesDepuisLesFaits(ctx, "0000a001", []string{carteDesCauses}); !errors.Is(err, ErrCausesSansFaits) {
			t.Errorf("erreur = %v", err)
		}
	})
	t.Run("carte hors catalogue", func(t *testing.T) {
		b, _ := constructeurDesCauses(t, &sourceDeCauses{causes: causesTemoin()})
		if _, err := b.CausesDepuisLesFaits(ctx, "0000a001", []string{"Inconnue"}); !errors.Is(err, ErrMapNotInCatalog) {
			t.Errorf("erreur = %v", err)
		}
	})
	t.Run("cuisson sans écriture", func(t *testing.T) {
		src := &sourceDeCauses{causes: causesTemoin()}
		b, entry := constructeurDesCauses(t, src)
		poserFaitsEtArtefact(t, b, entry, "0000a001")
		b = b.SansEcritureDesFaits()
		if n, err := b.CausesDepuisLesFaits(ctx, "0000a001", []string{carteDesCauses}); err != nil || n != 0 || src.appels != 0 {
			t.Errorf("= (%d, %v), appels=%d", n, err, src.appels)
		}
	})
	t.Run("aucune cause ne range rien", func(t *testing.T) {
		b, entry := constructeurDesCauses(t, &sourceDeCauses{})
		poserFaitsEtArtefact(t, b, entry, "0000a001")
		if n, err := b.CausesDepuisLesFaits(ctx, "0000a001", []string{carteDesCauses}); err != nil || n != 0 {
			t.Errorf("= (%d, %v)", n, err)
		}
		if _, err := os.Stat(title.NewPathResolver(b.repoRoot).KillCausesPath(b.titleSlug, "0000a001")); err == nil {
			t.Error("un fichier vide a été rangé")
		}
	})
}
