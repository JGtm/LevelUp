package importstore

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
)

// lecteurTenu : un fournisseur dont chaque lecture de la base partagée signale son ouverture puis attend d'être
// libérée, pour tenir la phase de lecture et de calcul d'une étape ouverte.
type lecteurTenu struct {
	sharedprovider.Provider
	ouverte chan struct{}
	liberer chan struct{}
}

func (p *lecteurTenu) Get(ctx context.Context) (*sql.DB, func(), error) {
	db, release, err := p.Provider.Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	p.ouverte <- struct{}{}
	<-p.liberer
	return db, release, nil
}

func nouveauLecteurTenu(t *testing.T) *lecteurTenu {
	t.Helper()
	return &lecteurTenu{
		Provider: sharedprovider.FromInMemoryDB(sharedMemoryDB(t), ""),
		ouverte:  make(chan struct{}, 1), liberer: make(chan struct{}, 1),
	}
}

func attendreOuverture(t *testing.T, p *lecteurTenu) {
	t.Helper()
	select {
	case <-p.ouverte:
	case <-time.After(5 * time.Second):
		t.Fatal("la lecture de la base partagée ne s'ouvre pas")
	}
}

// Pendant la lecture de l'historique et le calcul des notes, le verrou du joueur est rendu : un autre demandeur
// l'obtient tout de suite ; le calcul le reprend pour sa rafale d'écriture.
func TestPostImportSession_NotesLeVerrouEstRenduPendantLeCalcul(t *testing.T) {
	prov := nouveauLecteurTenu(t)
	session := openPostImportSession(t, prov)
	path := session.(*postImportSession).paths.Player

	fini := make(chan error, 1)
	go func() { _, err := session.ComputePerfScores(context.Background(), "x", false); fini <- err }()
	attendreOuverture(t, prov)

	w, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 0)
	if err != nil {
		t.Fatalf("verrou du joueur tenu pendant le calcul des notes : %v", err)
	}
	w.Release()

	prov.liberer <- struct{}{}
	select {
	case err := <-fini:
		if err != nil {
			t.Fatalf("ComputePerfScores : %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("le calcul des notes ne se termine pas")
	}
}

// Un verrou pris ailleurs pendant le calcul fait refuser la reprise : le calcul s'arrête sur une cause de verrou,
// sans écrire.
func TestPostImportSession_NotesRepriseRefusee(t *testing.T) {
	prov := nouveauLecteurTenu(t)
	session := openPostImportSession(t, prov)
	path := session.(*postImportSession).paths.Player

	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	fini := make(chan error, 1)
	go func() { _, err := session.ComputePerfScores(ctx, "x", false); fini <- err }()
	attendreOuverture(t, prov)

	autre, err := dblease.AcquireWriter(nil, path, dblease.KindPlayer, 0)
	if err != nil {
		t.Fatalf("prise par un autre écrivain : %v", err)
	}
	defer autre.Release()
	prov.liberer <- struct{}{}

	select {
	case err := <-fini:
		if !errors.Is(err, dblease.ErrDBLocked) {
			t.Fatalf("err = %v, attendu une cause %v", err, dblease.ErrDBLocked)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("le calcul des notes ne se termine pas")
	}
}

// Les règles des citations se lisent dans la metadata sous le verrou du joueur, puis la metadata est rendue
// avant que le verrou du joueur le soit : pendant la lecture de la base partagée et le calcul, ni l'un ni l'autre
// n'est tenu. Ordre de prise du code : joueur, puis metadata ; jamais la metadata sans le joueur.
func TestPostImportSession_CitationsLaMetadataNEstJamaisTenueSansLeJoueur(t *testing.T) {
	prov := nouveauLecteurTenu(t)
	session := openPostImportSession(t, prov)
	paths := session.(*postImportSession).paths

	meta, err := sql.Open("duckdb", paths.Metadata)
	if err != nil {
		t.Fatalf("open metadata : %v", err)
	}
	for _, q := range []string{
		`CREATE TABLE citation_mappings (citation_name_norm VARCHAR, mapping_type VARCHAR, medal_id BIGINT, medal_ids VARCHAR,
			stat_name VARCHAR, award_name VARCHAR, custom_function VARCHAR, composite_children VARCHAR, tier_targets VARCHAR, enabled BOOLEAN)`,
		`INSERT INTO citation_mappings (citation_name_norm, mapping_type, medal_id, enabled) VALUES ('c1', 'medal', 1, TRUE)`,
	} {
		if _, err := meta.Exec(q); err != nil {
			t.Fatalf("%s : %v", q, err)
		}
	}
	_ = meta.Close()

	fini := make(chan error, 1)
	go func() { fini <- session.BackfillCitations(context.Background(), "x", []string{"m1"}) }()
	attendreOuverture(t, prov) // première lecture de la base partagée : le lot a lu ses règles

	for kind, path := range map[dblease.Kind]string{dblease.KindMetadata: paths.Metadata, dblease.KindPlayer: paths.Player} {
		w, err := dblease.AcquireWriter(nil, path, kind, 0)
		if err != nil {
			t.Fatalf("verrou %s tenu pendant la lecture de la base partagée : %v", kind, err)
		}
		w.Release()
	}
	prov.liberer <- struct{}{}
	select {
	case <-fini:
	case <-time.After(10 * time.Second):
		t.Fatal("les citations ne se terminent pas")
	}
}
