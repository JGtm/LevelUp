package replaybuild

// kill_causes_test.go — le rangement des causes des frags (kill_causes.go) : un fichier a cote du rejeu, jamais
// dans l'artefact, ecrit sous les memes conditions que les faits, et un appel du port par cuisson.

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// sourceDeCauses : une source de causes qui compte ses appels et rend ce qu'on lui donne.
type sourceDeCauses struct {
	causes []replaydoc.KillCause
	appels int
	res    *decfilm.Result
	doc    replay.ReplayDocument
}

func (s *sourceDeCauses) KillCauses(res *decfilm.Result, doc replay.ReplayDocument) []replaydoc.KillCause {
	s.appels++
	s.res, s.doc = res, doc
	return s.causes
}

func causesTemoin() []replaydoc.KillCause {
	return []replaydoc.KillCause{
		{FeedMs: 1200, Killer: "2533274800000001", Victim: "2533274800000002", Class: "weapon", Category: "Headshot"},
		{FeedMs: 4800, Killer: "2533274800000002", Class: "melee"},
	}
}

func TestRangerLesCauses_EcritUnFichierAPartEtAppelleLePortUneFois(t *testing.T) {
	root := t.TempDir()
	src := &sourceDeCauses{causes: causesTemoin()}
	b := (&Builder{repoRoot: root, titleSlug: title.DefaultSlug}).WithKillCauses(src)
	res := &decfilm.Result{}
	pr := title.NewPathResolver(root)

	b.rangerLesCauses(context.Background(), "0000a001", artefactValidePourFaits(t), res, replay.ReplayDocument{MatchID: "0000a001"})

	if src.appels != 1 {
		t.Errorf("le port est appele %d fois, attendu 1", src.appels)
	}
	if src.res != res || src.doc.MatchID != "0000a001" {
		t.Errorf("le port n'a pas recu le resultat killsource et le document de la cuisson : %v / %q", src.res, src.doc.MatchID)
	}
	chemin := pr.KillCausesPath(title.DefaultSlug, "0000a001")
	if !strings.Contains(chemin, string(os.PathSeparator)+title.SousDossierCausesDesFrags+string(os.PathSeparator)) {
		t.Errorf("le fichier n'est pas dans son sous-dossier : %s", chemin)
	}
	lues, err := replayartifact.ReadKillCauses(chemin)
	if err != nil {
		t.Fatalf("lecture des causes : %v", err)
	}
	if !reflect.DeepEqual(lues, causesTemoin()) {
		t.Errorf("causes relues = %+v, attendu %+v", lues, causesTemoin())
	}
	// L'artefact n'est pas touche : la cuisson ne l'ecrit pas ici, et le fichier des causes n'en est pas un.
	if _, err := os.Stat(pr.ReplayArtifactPath(title.DefaultSlug, "0000a001")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("l'artefact existe apres un rangement de causes seul (err %v)", err)
	}
	// Forme courte et forme complete designent le meme fichier.
	if pr.KillCausesPath(title.DefaultSlug, "0000a001-aaaa-bbbb-cccc-dddddddddddd") != chemin {
		t.Error("le match complet et sa forme courte ne donnent pas le meme chemin")
	}
}

func TestRangerLesCauses_RienSansSourceNiSansEcriture(t *testing.T) {
	for _, tc := range []struct {
		nom  string
		pose func(*Builder, *sourceDeCauses) *Builder
	}{
		{"sans_source", func(b *Builder, _ *sourceDeCauses) *Builder { return b }},
		{"cuisson_sans_ecriture", func(b *Builder, s *sourceDeCauses) *Builder { return b.WithKillCauses(s).SansEcritureDesFaits() }},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			root := t.TempDir()
			src := &sourceDeCauses{causes: causesTemoin()}
			b := tc.pose(&Builder{repoRoot: root, titleSlug: title.DefaultSlug}, src)
			b.rangerLesCauses(context.Background(), "0000a001", artefactValidePourFaits(t), nil, replay.ReplayDocument{})
			if src.appels != 0 {
				t.Errorf("le port est appele %d fois, attendu 0", src.appels)
			}
			if _, err := os.Stat(title.NewPathResolver(root).KillCausesPath(title.DefaultSlug, "0000a001")); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("un fichier de causes existe (err %v)", err)
			}
		})
	}
}

func TestRangerLesCauses_PuitsQuiRefuseNEcritRien(t *testing.T) {
	root := t.TempDir()
	src := &sourceDeCauses{causes: causesTemoin()}
	b := (&Builder{repoRoot: root, titleSlug: title.DefaultSlug}).WithKillCauses(src)
	b.rangerLesCauses(context.Background(), "0000a001", []byte("pas un artefact"), nil, replay.ReplayDocument{})
	if src.appels != 0 {
		t.Errorf("le port est appele %d fois pour un artefact que le puits refuse, attendu 0", src.appels)
	}
	if _, err := os.Stat(title.NewPathResolver(root).KillCausesPath(title.DefaultSlug, "0000a001")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("un fichier de causes existe (err %v)", err)
	}
}

func TestRangerLesCauses_UnResultatVideRetireLeFichierEnPlace(t *testing.T) {
	root := t.TempDir()
	src := &sourceDeCauses{causes: causesTemoin()}
	b := (&Builder{repoRoot: root, titleSlug: title.DefaultSlug}).WithKillCauses(src)
	chemin := title.NewPathResolver(root).KillCausesPath(title.DefaultSlug, "0000a001")
	b.rangerLesCauses(context.Background(), "0000a001", artefactValidePourFaits(t), nil, replay.ReplayDocument{})
	if _, err := os.Stat(chemin); err != nil {
		t.Fatalf("le fichier n'a pas ete ecrit : %v", err)
	}
	src.causes = nil
	b.rangerLesCauses(context.Background(), "0000a001", artefactValidePourFaits(t), nil, replay.ReplayDocument{})
	if _, err := os.Stat(chemin); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("le fichier d'une cuisson precedente reste en place (err %v)", err)
	}
}

// TestLesCausesNeSontCalculeesQuUneFoisParCuisson : l'appel du port est unique dans le code de production, il n'est
// fait que par `causesDe` (que `rangerLesCauses` et `CausesDepuisLesFaits` appellent), et `BuildBytes` n'appelle que celle-ci, une fois, avec le resultat killsource que la
// cuisson tient deja (`src.kills`) : aucun decodage ne se declenche pour les causes, sur l'un ou l'autre chemin.
func TestLesCausesNeSontCalculeesQuUneFoisParCuisson(t *testing.T) {
	appels := 0
	for _, chemin := range fichiersDeProductionDuPaquet(t) {
		blob, err := os.ReadFile(chemin) //nolint:gosec // chemin du paquet courant
		if err != nil {
			t.Fatalf("%s : %v", chemin, err)
		}
		for _, ligne := range strings.Split(string(blob), "\n") {
			nue := strings.TrimSpace(ligne)
			if !strings.HasPrefix(nue, "//") && strings.Contains(nue, ".KillCauses(") {
				appels++
			}
		}
	}
	if appels != 1 {
		t.Errorf("%d appel(s) du port des causes dans le paquet, attendu 1 (causesDe)", appels)
	}
	corps := corpsDeFonction(t, "BuildBytes")
	if n := strings.Count(corps, "b.rangerLesCauses(ctx, matchID, built.Blob, src.kills, cuit.doc)"); n != 1 {
		t.Errorf("BuildBytes appelle rangerLesCauses %d fois avec (src.kills, cuit.doc), attendu 1", n)
	}
	if strings.Contains(corps, "decfilm.Decode") || strings.Contains(corps, "decodeKillSource") {
		t.Error("BuildBytes decode le film : les causes ne doivent lire que le resultat deja tenu")
	}
}
