//go:build integration

package weaponprecision

// backfill_integration_test.go — le rattrapage sur une base partagée migrée par le chemin réel (DuckDB) et des
// artefacts de rejeu rangés dans un dossier temporaire : révision égale = rien ; révision différente = passe puis
// révision rangée ; reprise par révision de projection ; échec partiel = révision non rangée ; artefact illisible =
// traité comme absent ; attente d'une partie en cours.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"

	"levelup/go-api/internal/analysis/weaponprecision"
	titlePkg "levelup/go-api/internal/domain/title"
	halomigrations "levelup/go-api/internal/games/halo_infinite/migrations"
	"levelup/go-api/internal/migration"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const (
	matchA    = "e1e1e1e1-0000-4000-8000-000000000001"
	matchB    = "e2e2e2e2-0000-4000-8000-000000000002"
	matchC    = "e3e3e3e3-0000-4000-8000-000000000003"
	matchSans = "e4e4e4e4-0000-4000-8000-000000000004"
	armeBR    = "0x9D6AAED242C9679F"
)

// fixture : la base, l'accès (compte les ouvertures d'écriture) et la racine des artefacts.
type fixture struct {
	db      *sql.DB
	pr      *titlePkg.PathResolver
	writes  atomic.Int32
	acc     Access
	options Options
}

func nouvelleFixture(t *testing.T) *fixture {
	t.Helper()
	db, err := sql.Open("duckdb", filepath.Join(t.TempDir(), "shared.duckdb"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	migration.SetTitleStepsProvider(halomigrations.StepsFor)
	if err := migration.RunForDB(db, migration.TargetShared); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	f := &fixture{db: db, pr: titlePkg.NewPathResolver(t.TempDir())}
	f.acc = Access{
		Read: func(context.Context) (*sql.DB, func(), error) { return db, func() {}, nil },
		Write: func(context.Context) (*sql.DB, func(), error) {
			f.writes.Add(1)
			return db, func() {}, nil
		},
	}
	f.options = Options{
		TitleSlug:    titlePkg.DefaultSlug,
		Zones:        true,
		ArtifactPath: func(id string) string { return f.pr.ReplayArtifactPath(titlePkg.DefaultSlug, id) },
	}
	return f
}

func (f *fixture) registre(t *testing.T, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if _, err := f.db.Exec(`INSERT INTO match_registry
			(match_id, start_time, start_time_utc, backfill_completed, map_name, pair_name, duration_seconds)
			VALUES (?, TIMESTAMP '2026-01-01 10:00:00', TIMESTAMP '2026-01-01 10:00:00', 0, 'Recharge', 'Team Slayer:Arena on Recharge', 600)`, id); err != nil {
			t.Fatalf("registre: %v", err)
		}
	}
}

// artefact range un document avec un bilan de 30 tirs et 12,5 touches au BR et deux touches a la tete.
func (f *fixture) artefact(t *testing.T, id string, doc replay.ReplayDocument) {
	t.Helper()
	f.ecrire(t, id, doc)
}

func (f *fixture) ecrire(t *testing.T, id string, doc any) {
	t.Helper()
	path := f.options.ArtifactPath(id)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	blob, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := replayartifact.Write(context.Background(), path, blob); err != nil {
		t.Fatal(err)
	}
}

// docAvecZones : un document au schema des zones, avec un bilan de 30 tirs et 12,5 touches au BR rangees par zone.
func docAvecZones(id string) replay.ReplayDocument {
	return docDeSchema(id, 156)
}

func docDeSchema(id string, schema int) replay.ReplayDocument {
	return replay.ReplayDocument{
		SchemaVersion: schema, MatchID: id, FrameIntervalMS: 100, FrameCount: 100,
		ShotStats: []replay.ShotStat{{XUID: "111", Sufficient: true, Weapons: []replay.WeaponStat{
			{Weapon: armeBR, Shots: 30, Hits: 12.5,
				Zones:       map[string]float64{"head": 4, "chest": 3.5, "leftArm": 2, "rightLeg": 1},
				ZoneUnknown: 2},
		}}},
	}
}

func (f *fixture) passes(t *testing.T, id string) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT COUNT(DISTINCT decode_pass) FROM match_weapon_accuracy WHERE match_id = ?`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *fixture) revisionRangee(t *testing.T) string {
	t.Helper()
	var v sql.NullString
	err := f.db.QueryRow(`SELECT value FROM sync_meta WHERE key = ?`, weaponprecision.SyncMetaKey).Scan(&v)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	return v.String
}

func TestApplyRevision_RevisionEgale_NeFaitRien(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA)
	f.artefact(t, matchA, docAvecZones(matchA))
	if err := persist.NewKickoffPersister(f.db).StoreRevision(context.Background(), weaponprecision.SyncMetaKey, weaponprecision.ProjectionRev); err != nil {
		t.Fatal(err)
	}
	applied, rep, err := ApplyRevision(context.Background(), f.acc, f.options)
	if err != nil || applied || rep.Matches != 0 {
		t.Fatalf("applied=%v rep=%+v err=%v, attendu rien", applied, rep, err)
	}
	if f.writes.Load() != 0 || f.passes(t, matchA) != 0 {
		t.Errorf("écritures=%d passes=%d : rien ne devait être écrit", f.writes.Load(), f.passes(t, matchA))
	}
}

func TestApplyRevision_RevisionDifferente_PasseEnsuiteRevisionRangee(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA, matchB, matchSans)
	f.artefact(t, matchA, docAvecZones(matchA))
	f.artefact(t, matchB, docAvecZones(matchB))
	ctx := context.Background()

	applied, rep, err := ApplyRevision(ctx, f.acc, f.options)
	if err != nil || !applied || rep.Written != 2 || rep.NoArtifact != 1 {
		t.Fatalf("applied=%v rep=%+v err=%v", applied, rep, err)
	}
	if got := f.revisionRangee(t); got != weaponprecision.ProjectionRev {
		t.Errorf("révision rangée %q, attendu %q", got, weaponprecision.ProjectionRev)
	}
	var tete, sansZone sql.NullFloat64
	var rev string
	if err := f.db.QueryRow(`SELECT zone_head, zone_unknown, projection_rev FROM match_weapon_accuracy_latest WHERE match_id = ?`, matchA).
		Scan(&tete, &sansZone, &rev); err != nil {
		t.Fatal(err)
	}
	if !tete.Valid || tete.Float64 != 4 || !sansZone.Valid || sansZone.Float64 != 2 || rev != weaponprecision.ProjectionRev {
		t.Errorf("zone tete=%v sans zone=%v rev=%q, attendu 4, 2 et la révision courante", tete, sansZone, rev)
	}
	var sommeZones, touches float64
	if err := f.db.QueryRow(`SELECT zone_head + zone_chest + zone_pelvis + zone_left_arm + zone_right_arm + zone_left_leg + zone_right_leg + zone_unknown, hits
		FROM match_weapon_accuracy_latest WHERE match_id = ?`, matchA).Scan(&sommeZones, &touches); err != nil || sommeZones != touches {
		t.Errorf("somme des zones %v, touches %v (err=%v)", sommeZones, touches, err)
	}

	// Une seconde passe est à jour : ni appliquée, ni nouvelle passe.
	if applied, _, err := ApplyRevision(ctx, f.acc, f.options); err != nil || applied {
		t.Fatalf("seconde application : applied=%v err=%v", applied, err)
	}
	if f.passes(t, matchA) != 1 {
		t.Errorf("%d passes, attendu 1", f.passes(t, matchA))
	}
}

// Un titre sans `film.weapon_hit_zones` (Options.Zones faux) est rattrape sans zone : les huit colonnes restent NULL.
func TestBackfill_TitreSansCapabilityDeZones_LaisseLesZonesNULL(t *testing.T) {
	f := nouvelleFixture(t)
	f.options.Zones = false
	f.registre(t, matchA)
	f.artefact(t, matchA, docAvecZones(matchA))
	if _, rep, err := ApplyRevision(context.Background(), f.acc, f.options); err != nil || rep.Written != 1 {
		t.Fatalf("rep=%+v err=%v", rep, err)
	}
	var tete sql.NullFloat64
	if err := f.db.QueryRow(`SELECT zone_head FROM match_weapon_accuracy_latest WHERE match_id = ?`, matchA).Scan(&tete); err != nil {
		t.Fatal(err)
	}
	if tete.Valid {
		t.Errorf("zone tete = %v, attendu NULL sans la capability", tete.Float64)
	}
}

// Un rejeu d'un schema sans zone, dont le match n'a AUCUNE ligne (la table naît vide), est projete quand meme, sans
// zone (colonnes NULL) : il garde un bilan par arme. Un rejeu a zones du meme parc ecrit ses zones. L'ancien schema
// ne retient pas la revision.
func TestApplyRevision_SchemaSansZoneSansLigne_ProjeteSansZone(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA, matchB)
	f.artefact(t, matchA, docDeSchema(matchA, 155))
	f.artefact(t, matchB, docAvecZones(matchB))
	ctx := context.Background()
	applied, rep, err := ApplyRevision(ctx, f.acc, f.options)
	if err != nil || !applied || rep.OldSchema != 0 || rep.Written != 2 {
		t.Fatalf("applied=%v rep=%+v err=%v, attendu 2 ecrits et aucun schema ancien saute", applied, rep, err)
	}
	if f.passes(t, matchA) != 1 {
		t.Fatalf("%d passes pour le rejeu d'un schema sans zone, attendu 1 (bilan par arme sans zone)", f.passes(t, matchA))
	}
	var tete, sansZone sql.NullFloat64
	var tirs float64
	if err := f.db.QueryRow(`SELECT zone_head, zone_unknown, shots FROM match_weapon_accuracy_latest WHERE match_id = ?`, matchA).
		Scan(&tete, &sansZone, &tirs); err != nil {
		t.Fatal(err)
	}
	if tete.Valid || sansZone.Valid || tirs != 30 {
		t.Errorf("zone tete=%v sans zone=%v tirs=%v, attendu NULL, NULL et 30", tete, sansZone, tirs)
	}
	if err := f.db.QueryRow(`SELECT zone_head FROM match_weapon_accuracy_latest WHERE match_id = ?`, matchB).Scan(&tete); err != nil || !tete.Valid {
		t.Errorf("le rejeu a zones doit ecrire ses zones : %v err=%v", tete, err)
	}
	if got := f.revisionRangee(t); got != weaponprecision.ProjectionRev {
		t.Errorf("révision rangée %q, attendu %q", got, weaponprecision.ProjectionRev)
	}
}

// Un rejeu d'un schema sans zone dont le match a DEJA des lignes n'ecrit rien, meme avec Force (ses lignes en place
// se lisent deja « zones inconnues », et un ancien schema ne doit pas ecraser des zones) : il est compte.
func TestBackfill_SchemaSansZoneAvecLignes_SauteMemeAvecForce(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA)
	f.artefact(t, matchA, docAvecZones(matchA))
	ctx := context.Background()
	if rep, err := Backfill(ctx, f.acc, f.options); err != nil || rep.Written != 1 {
		t.Fatalf("premiere passe : %+v err=%v", rep, err)
	}
	f.artefact(t, matchA, docDeSchema(matchA, 155))
	o := f.options
	o.Force = true
	rep, err := Backfill(ctx, f.acc, o)
	if err != nil || rep.OldSchema != 1 || rep.Written != 0 || f.passes(t, matchA) != 1 {
		t.Fatalf("rep=%+v err=%v passes=%d, attendu 1 schema ancien saute et aucune passe de plus", rep, err, f.passes(t, matchA))
	}
}

func TestBackfill_ReprendSansRefaireLesMatchsDejaALaRevision(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA, matchB, matchC)
	for _, id := range []string{matchA, matchB, matchC} {
		f.artefact(t, id, docAvecZones(id))
	}
	ctx := context.Background()
	o := f.options
	o.Limit = 1 // une passe interrompue : un seul match traité
	if rep, err := Backfill(ctx, f.acc, o); err != nil || rep.Written != 1 {
		t.Fatalf("passe interrompue : %+v err=%v", rep, err)
	}
	rep, err := Backfill(ctx, f.acc, f.options)
	if err != nil || rep.Current != 1 || rep.Written != 2 {
		t.Fatalf("reprise : %+v err=%v, attendu 1 saute et 2 écrits", rep, err)
	}
	for _, id := range []string{matchA, matchB, matchC} {
		if f.passes(t, id) != 1 {
			t.Errorf("%s : %d passes, attendu 1 (aucune passe empilée)", id, f.passes(t, id))
		}
	}
}

func TestApplyRevision_EchecPartiel_LaRevisionNEstPasRangee(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA, matchB)
	f.artefact(t, matchA, docAvecZones(matchA))
	mauvais := docAvecZones(matchB)
	mauvais.ShotStats[0].Weapons[0].Shots = -5 // refusé par le persister (compte négatif)
	f.artefact(t, matchB, mauvais)

	applied, rep, err := ApplyRevision(context.Background(), f.acc, f.options)
	if !errors.Is(err, ErrPartial) || applied || rep.Failed != 1 || rep.Written != 1 || rep.FailedExample != matchB {
		t.Fatalf("applied=%v rep=%+v err=%v", applied, rep, err)
	}
	if got := f.revisionRangee(t); got != "" {
		t.Errorf("révision rangée %q malgré l'échec partiel", got)
	}
	if f.passes(t, matchA) != 1 {
		t.Error("le match sain doit être écrit malgré l'échec d'un autre")
	}
}

func TestApplyRevision_ArtefactIllisible_RetientLaRevisionEtSeuleLaReprendreLeRetard(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA, matchB)
	f.artefact(t, matchA, docAvecZones(matchA))
	f.ecrire(t, matchB, "pas un document") // JSON valide, forme illisible pour le document
	ctx := context.Background()

	applied, rep, err := ApplyRevision(ctx, f.acc, f.options)
	if !errors.Is(err, ErrUnreadable) || applied || rep.Unreadable != 1 || rep.Written != 1 {
		t.Fatalf("applied=%v rep=%+v err=%v, attendu ErrUnreadable, un illisible et un écrit", applied, rep, err)
	}
	if got := f.revisionRangee(t); got != "" {
		t.Errorf("révision rangée %q malgré un artefact illisible : ses têtes resteraient NULL pour toujours", got)
	}

	// L'artefact est réparé : le passage suivant ne relit que le match en retard, puis range la révision.
	f.artefact(t, matchB, docAvecZones(matchB))
	applied, rep, err = ApplyRevision(ctx, f.acc, f.options)
	if err != nil || !applied || rep.Current != 1 || rep.Written != 1 || rep.Unreadable != 0 {
		t.Fatalf("passage suivant : applied=%v rep=%+v err=%v, attendu 1 à jour et 1 écrit", applied, rep, err)
	}
	if got := f.revisionRangee(t); got != weaponprecision.ProjectionRev {
		t.Errorf("révision rangée %q, attendu %q", got, weaponprecision.ProjectionRev)
	}
	if f.passes(t, matchA) != 1 {
		t.Errorf("%d passes du match déjà traité, attendu 1", f.passes(t, matchA))
	}
}

func TestApplyRevision_ArtefactAbsent_NeRetientPasLaRevision(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA, matchSans)
	f.artefact(t, matchA, docAvecZones(matchA))
	applied, rep, err := ApplyRevision(context.Background(), f.acc, f.options)
	if err != nil || !applied || rep.NoArtifact != 1 {
		t.Fatalf("applied=%v rep=%+v err=%v", applied, rep, err)
	}
	if got := f.revisionRangee(t); got != weaponprecision.ProjectionRev {
		t.Errorf("un match sans artefact ne doit pas retenir la révision : %q", got)
	}
}

func TestBackfill_AttendLaFinDeLaPartie(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA)
	f.artefact(t, matchA, docAvecZones(matchA))
	var sondages atomic.Int32
	o := f.options
	o.PollEvery = 5 * time.Millisecond
	o.HeavyAllowed = func() bool { return sondages.Add(1) > 3 } // partie en cours aux trois premiers sondages

	// Annulé pendant la partie : rien de lu ni d'écrit.
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Millisecond)
	defer cancel()
	stop := o
	stop.HeavyAllowed = func() bool { return false }
	if rep, err := Backfill(ctx, f.acc, stop); !errors.Is(err, context.DeadlineExceeded) || rep.Written != 0 {
		t.Fatalf("pendant la partie : %+v err=%v", rep, err)
	}
	if f.passes(t, matchA) != 0 {
		t.Fatal("une passe a été écrite pendant la partie")
	}

	// La partie finit : la passe se fait.
	rep, err := Backfill(context.Background(), f.acc, o)
	if err != nil || rep.Written != 1 || sondages.Load() < 4 {
		t.Fatalf("après la partie : %+v err=%v sondages=%d", rep, err, sondages.Load())
	}
}

func TestBackfill_AttendLaFinDeLaPartieAvantDEcrire(t *testing.T) {
	f := nouvelleFixture(t)
	f.registre(t, matchA)
	f.artefact(t, matchA, docAvecZones(matchA))
	var sondages atomic.Int32
	o := f.options
	o.PollEvery = 5 * time.Millisecond
	// Permis pour la lecture de l'artefact (premier sondage), puis une partie commence : l'écriture doit attendre.
	o.HeavyAllowed = func() bool { return sondages.Add(1) == 1 }
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	if rep, err := Backfill(ctx, f.acc, o); !errors.Is(err, context.DeadlineExceeded) || rep.Written != 0 {
		t.Fatalf("partie en cours avant l'écriture : %+v err=%v", rep, err)
	}
	if f.writes.Load() != 0 || f.passes(t, matchA) != 0 {
		t.Errorf("écritures=%d passes=%d : le segment d'écriture ne doit pas s'ouvrir pendant une partie", f.writes.Load(), f.passes(t, matchA))
	}
}
