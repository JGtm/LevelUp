//go:build integration

package sync

// import_matches_test.go — l'import de matchs par identifiant (ImportMatches) sur une base
// partagée migrée en mémoire : un match inconnu entre (registre et participants), un match connu est
// sauté, un match absent chez Halo est compté, et aucune base de joueur n'est écrite ni même créée.

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/sync/knownset"
)

const (
	impMatchNeuf    = "aabbccdd-0000-4000-8000-0000000000a1"
	impMatchConnu   = "aabbccdd-0000-4000-8000-0000000000a2"
	impMatchAbsent  = "aabbccdd-0000-4000-8000-0000000000a3"
	impMatchPanne   = "aabbccdd-0000-4000-8000-0000000000a4"
	impXUIDPoste    = "9999999999999999" // joueur du poste : absent de tous les matchs importés
	impXUIDDuMatch  = "0000000000000000" // Player0 de makeMatchJSON
	impMatchDeLAmi  = "aabbccdd-0000-4000-8000-0000000000a5"
	impMatchChunk   = "aabbccdd-0000-4000-8000-0000000000a6" // chunk d'événements du film en panne (500)
	impLabelDeCause = "panne simulee"
)

// clientImport : le client de test, avec des identifiants que Halo ne sert plus (404) ou sert mal (500).
type clientImport struct {
	*mockHaloClient
	absents map[string]bool
	pannes  map[string]bool
	// chunkPannes : identifiants dont le chunk d'événements du film répond 500.
	chunkPannes map[string]bool
}

func (c *clientImport) GetHighlightEventsChunk(ctx context.Context, matchID string) ([]byte, int, bool, error) {
	if c.chunkPannes[matchID] {
		return nil, 0, false, &HTTPError{StatusCode: 500, URL: "https://halo.test/film/" + matchID, Err: errors.New(impLabelDeCause)}
	}
	return c.mockHaloClient.GetHighlightEventsChunk(ctx, matchID)
}

func (c *clientImport) GetMatchStats(ctx context.Context, matchID string) (map[string]any, error) {
	switch {
	case c.absents[matchID]:
		return nil, &HTTPError{StatusCode: 404, URL: "https://halo.test/" + matchID}
	case c.pannes[matchID]:
		return nil, &HTTPError{StatusCode: 500, URL: "https://halo.test/" + matchID, Err: errors.New(impLabelDeCause)}
	}
	return c.mockHaloClient.GetMatchStats(ctx, matchID)
}

func nouvelEnvImport(t *testing.T, ids ...string) (*SyncEngine, *clientImport) {
	t.Helper()
	stats := map[string]map[string]any{}
	for _, id := range ids {
		stats[id] = makeMatchJSON(id, 4)
	}
	client := &clientImport{
		mockHaloClient: &mockHaloClient{statsBody: stats},
		absents:        map[string]bool{impMatchAbsent: true},
		pannes:         map[string]bool{impMatchPanne: true},
		chunkPannes:    map[string]bool{impMatchChunk: true},
	}
	e := NewImportEngine(&config.AppConfig{RepoRoot: t.TempDir()}, "halo_infinite", client, nil)
	return e, client
}

func TestImportMatches_MatchInconnuEntreAuRegistreSansBaseJoueur(t *testing.T) {
	shared := openBatchPathTestDB(t, migration.TargetShared)
	e, client := nouvelEnvImport(t, impMatchNeuf)

	rep, err := e.importMatches(context.Background(), shared, nil, []string{impMatchNeuf})
	if err != nil {
		t.Fatalf("importMatches: %v", err)
	}
	if len(rep.Imported) != 1 || rep.Imported[0] != impMatchNeuf || len(rep.AlreadyKnown)+len(rep.NotFound)+len(rep.Failed) != 0 {
		t.Fatalf("bilan inattendu: %+v", rep)
	}
	if client.callsGetStats.Load() != 1 {
		t.Fatalf("GetMatchStats appelé %d fois, attendu 1", client.callsGetStats.Load())
	}

	var n int
	if err := shared.QueryRow(`SELECT COUNT(*) FROM match_registry WHERE match_id = ?`, impMatchNeuf).Scan(&n); err != nil || n != 1 {
		t.Fatalf("match_registry: n=%d err=%v, attendu 1", n, err)
	}
	var first string
	if err := shared.QueryRow(`SELECT first_sync_by FROM match_registry WHERE match_id = ?`, impMatchNeuf).Scan(&first); err != nil || first != ImportSource {
		t.Fatalf("first_sync_by = %q (err %v), attendu %q", first, err, ImportSource)
	}
	if err := shared.QueryRow(`SELECT COUNT(*) FROM match_participants WHERE match_id = ?`, impMatchNeuf).Scan(&n); err != nil || n != 4 {
		t.Fatalf("match_participants: n=%d err=%v, attendu 4", n, err)
	}

}

// Le joueur du poste n'a pas joué le match : la règle qui fait l'historique d'un joueur (ses lignes de
// participant dans la base partagée) ne le range pas parmi ses matchs ; un participant du match, si.
func TestImportMatches_LeMatchNEntrePasDansLHistoriqueDUnAutreJoueur(t *testing.T) {
	shared := openBatchPathTestDB(t, migration.TargetShared)
	e, _ := nouvelEnvImport(t, impMatchNeuf)
	if _, err := e.importMatches(context.Background(), shared, nil, []string{impMatchNeuf}); err != nil {
		t.Fatalf("importMatches: %v", err)
	}

	poste, err := knownset.Load(context.Background(), nil, shared, impXUIDPoste)
	if err != nil {
		t.Fatalf("knownset.Load poste: %v", err)
	}
	if len(poste.Known) != 0 {
		t.Fatalf("le joueur du poste connaît %v, attendu aucun match", poste.Known)
	}
	var n int
	if err := shared.QueryRow(`SELECT COUNT(*) FROM match_participants WHERE xuid || '' = ?`, impXUIDPoste).Scan(&n); err != nil || n != 0 {
		t.Fatalf("participants du joueur du poste: n=%d err=%v, attendu 0", n, err)
	}
	joueur, err := knownset.Load(context.Background(), nil, shared, impXUIDDuMatch)
	if err != nil {
		t.Fatalf("knownset.Load participant: %v", err)
	}
	if !joueur.Known[impMatchNeuf] {
		t.Fatalf("un participant du match ne le connaît pas : %v", joueur.Known)
	}
}

func TestImportMatches_MatchDejaConnuSauteSansRequete(t *testing.T) {
	shared := openBatchPathTestDB(t, migration.TargetShared)
	e, client := nouvelEnvImport(t, impMatchConnu)
	if rep, err := e.importMatches(context.Background(), shared, nil, []string{impMatchConnu}); err != nil || len(rep.Imported) != 1 {
		t.Fatalf("première passe: rep=%+v err=%v", rep, err)
	}
	appels := client.callsGetStats.Load()

	rep, err := e.importMatches(context.Background(), shared, nil, []string{impMatchConnu})
	if err != nil {
		t.Fatalf("seconde passe: %v", err)
	}
	if len(rep.AlreadyKnown) != 1 || len(rep.Imported) != 0 {
		t.Fatalf("bilan inattendu: %+v", rep)
	}
	if client.callsGetStats.Load() != appels {
		t.Fatalf("un match connu a coûté une requête Halo")
	}
	var n int
	if err := shared.QueryRow(`SELECT COUNT(*) FROM match_registry WHERE match_id = ?`, impMatchConnu).Scan(&n); err != nil || n != 1 {
		t.Fatalf("match_registry: n=%d err=%v, attendu 1 (pas de doublon)", n, err)
	}
}

func TestImportMatches_AbsentChezHaloCompteEtLImportContinue(t *testing.T) {
	shared := openBatchPathTestDB(t, migration.TargetShared)
	e, _ := nouvelEnvImport(t, impMatchNeuf, impMatchDeLAmi)

	ids := []string{impMatchAbsent, impMatchNeuf, impMatchPanne, impMatchDeLAmi}
	rep, err := e.importMatches(context.Background(), shared, nil, ids)
	if err != nil {
		t.Fatalf("importMatches: %v", err)
	}
	if len(rep.NotFound) != 1 || rep.NotFound[0] != impMatchAbsent {
		t.Fatalf("NotFound = %v, attendu [%s]", rep.NotFound, impMatchAbsent)
	}
	if len(rep.Failed) != 1 || rep.Failed[0].MatchID != impMatchPanne {
		t.Fatalf("Failed = %+v, attendu [%s]", rep.Failed, impMatchPanne)
	}
	if len(rep.Imported) != 2 || rep.Imported[0] != impMatchNeuf || rep.Imported[1] != impMatchDeLAmi {
		t.Fatalf("Imported = %v, attendu les deux matchs servis, dans l'ordre", rep.Imported)
	}
	var n int
	if err := shared.QueryRow(`SELECT COUNT(*) FROM match_registry WHERE match_id IN (?, ?)`, impMatchAbsent, impMatchPanne).Scan(&n); err != nil || n != 0 {
		t.Fatalf("un match en échec est au registre: n=%d err=%v", n, err)
	}
}

func TestImportMatches_RefuseUnMoteurDeSynchronisation(t *testing.T) {
	e := &SyncEngine{gamertag: "Joueur", xuid: "1"}
	if _, err := e.ImportMatches(context.Background(), []string{impMatchNeuf}); err == nil {
		t.Fatal("un moteur de synchronisation a pu lancer un import")
	}
}

// La garde `sharedOnly` : même avec une VRAIE base de joueur à portée, l'import n'y écrit aucune ligne.
func TestImportMatches_GardeSharedOnlyNEcritAucuneLigneJoueur(t *testing.T) {
	shared := openBatchPathTestDB(t, migration.TargetShared)
	player := openBatchPathTestDB(t, migration.TargetPlayer)
	e, _ := nouvelEnvImport(t, impMatchNeuf)

	rep, err := e.importMatches(context.Background(), shared, player, []string{impMatchNeuf})
	if err != nil || len(rep.Imported) != 1 {
		t.Fatalf("importMatches: rep=%+v err=%v", rep, err)
	}
	for _, table := range []string{"player_match_enrichment", "personal_score_awards", "match_skill_rank"} {
		var n int
		if err := player.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("base joueur, %s : %d ligne(s) (err %v), attendu 0", table, n, err)
		}
	}
}

// Un chunk d'événements du film en panne passagère (500) n'est PAS une absence : le match n'entre pas au
// registre et se range « à retenter » ; une nouvelle passe le reprend. Les autres matchs entrent.
func TestImportMatches_ChunkDeFilmEnPanneRangeLeMatchARetenter(t *testing.T) {
	shared := openBatchPathTestDB(t, migration.TargetShared)
	e, client := nouvelEnvImport(t, impMatchChunk, impMatchNeuf)

	rep, err := e.importMatches(context.Background(), shared, nil, []string{impMatchChunk, impMatchNeuf})
	if err != nil {
		t.Fatalf("importMatches: %v", err)
	}
	if len(rep.ARetenter) != 1 || rep.ARetenter[0].MatchID != impMatchChunk {
		t.Fatalf("ARetenter = %+v, attendu [%s]", rep.ARetenter, impMatchChunk)
	}
	if len(rep.Imported) != 1 || rep.Imported[0] != impMatchNeuf || len(rep.Failed) != 0 {
		t.Fatalf("bilan inattendu: %+v", rep)
	}
	var n int
	if err := shared.QueryRow(`SELECT COUNT(*) FROM match_registry WHERE match_id = ?`, impMatchChunk).Scan(&n); err != nil || n != 0 {
		t.Fatalf("le match à retenter est au registre: n=%d err=%v", n, err)
	}

	client.chunkPannes = map[string]bool{} // le service revient : la nouvelle passe le prend
	rep, err = e.importMatches(context.Background(), shared, nil, []string{impMatchChunk})
	if err != nil || len(rep.Imported) != 1 || len(rep.ARetenter) != 0 {
		t.Fatalf("nouvelle passe: rep=%+v err=%v", rep, err)
	}
}
