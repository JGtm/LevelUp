package notifications

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/platform/dblease"
)

const digestRoute = "/t/halo_infinite/players/p/ascension/parcours"

// emitSeq numérote les émissions de test : deux émissions identiques ne sont qu'une nouveauté (DedupStaged),
// donc chaque émission d'un test porte son numéro.
var emitSeq atomic.Int64

func emitCat(t *testing.T, svc *Service, c Category) {
	t.Helper()
	if err := svc.Emit(context.Background(), EmitInput{
		Category: c, TitleKey: "notif." + string(c) + ".title", Source: "post_sync",
		Params: map[string]any{"n": emitSeq.Add(1)},
	}); err != nil {
		t.Fatalf("Emit(%s): %v", c, err)
	}
}

func readSet(r *fakeRepo) map[int64]bool {
	m := map[int64]bool{}
	for _, id := range r.read {
		m[id] = true
	}
	for _, n := range r.inserted {
		if n.ReadAt != nil {
			m[n.ID] = true
		}
	}
	return m
}

// readCount : lignes lues, qu'elles aient été insérées lues ou marquées après coup.
func readCount(r *fakeRepo) int { return len(readSet(r)) }

// unreadCats : categories des lignes inserees et non marquees lues, dans l'ordre d'insertion.
func unreadCats(r *fakeRepo) []Category {
	read := readSet(r)
	var out []Category
	for _, n := range r.inserted {
		if !read[n.ID] {
			out = append(out, n.Category)
		}
	}
	return out
}

func TestSyncScope_DeuxEvenementsDeuxNotifications(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPersonalRecord)
	emitCat(t, svc, CategoryCareerRank)
	if len(repo.inserted) != 0 {
		t.Fatalf("rien ne doit partir avant la fin de la synchronisation, %d inseree(s)", len(repo.inserted))
	}
	svc.EndSync(ctx)
	if len(repo.inserted) != 2 {
		t.Fatalf("inserted=%d, attendu 2 (aucune ligne de synthese)", len(repo.inserted))
	}
	if readCount(repo) != 0 {
		t.Errorf("aucune ligne ne doit etre rangee comme lue, obtenu %d", readCount(repo))
	}
}

func TestSyncScope_SeptEvenementsTroisPlusSynthese(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for _, c := range []Category{
		CategoryMatchSynced, CategoryComebackWelcome, CategoryPersonalRecord, CategoryCitationTier,
		CategoryPrestigeLevelGained, CategoryRivalEncounter, CategoryArcCompleted,
	} {
		emitCat(t, svc, c)
	}
	svc.EndSync(ctx)

	if len(repo.inserted) != 8 {
		t.Fatalf("inserted=%d, attendu 8 (3 + synthese + 4 rangees)", len(repo.inserted))
	}
	got := unreadCats(repo)
	if len(got) != 4 {
		t.Fatalf("non lues = %v, attendu 3 evenements + la synthese", got)
	}
	// Le plus important est insere en dernier : il apparait en tete de liste.
	want := []Category{CategorySyncDigest, CategoryPersonalRecord, CategoryArcCompleted, CategoryPrestigeLevelGained}
	for i, c := range want {
		if got[i] != c {
			t.Fatalf("ordre d'insertion des non lues = %v, attendu %v", got, want)
		}
	}
	var digest *Notification
	for _, n := range repo.inserted {
		if n.Category == CategorySyncDigest {
			digest = n
		}
	}
	if digest.TargetRoute != digestRoute {
		t.Errorf("la synthese doit ouvrir le Parcours, route=%q", digest.TargetRoute)
	}
	if c, _ := jsonNumberField(digest.Params, "count"); c != 4 {
		t.Errorf("count de la synthese = %d, attendu 4", c)
	}
	if digest.TitleKey != "notif.sync_digest.title" {
		t.Errorf("TitleKey = %q", digest.TitleKey)
	}
	if digest.Severity != SeverityInfo {
		t.Errorf("la synthese est une info (hors badge), obtenu %q", digest.Severity)
	}
	if readCount(repo) != 4 {
		t.Errorf("4 evenements doivent etre ranges comme lus, obtenu %d", readCount(repo))
	}
}

func TestSyncScope_UneSeuleAutreNouveauteUtiliseLeSingulier(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for _, c := range []Category{CategoryPrestigeLevelGained, CategoryArcCompleted, CategoryPersonalRecord, CategoryMatchSynced} {
		emitCat(t, svc, c)
	}
	svc.EndSync(ctx)
	for _, n := range repo.inserted {
		if n.Category == CategorySyncDigest {
			if n.TitleKey != "notif.sync_digest.title_one" {
				t.Errorf("TitleKey = %q, attendu la forme au singulier", n.TitleKey)
			}
			return
		}
	}
	t.Fatal("synthese absente")
}

func TestSyncScope_ExemptionsPartentToutDeSuite(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for _, c := range syncExemptCategories {
		if c == CategorySyncDigest {
			continue
		}
		emitCat(t, svc, c)
	}
	if len(repo.inserted) != len(syncExemptCategories)-1 {
		t.Fatalf("les exemptions doivent etre inserees sans attendre : %d / %d", len(repo.inserted), len(syncExemptCategories)-1)
	}
	for i := 0; i < 5; i++ {
		emitCat(t, svc, CategoryPersonalRecord)
	}
	svc.EndSync(ctx)
	// 5 records : 3 + synthese(2) ; les exemptions ne comptent pas dans le plafond.
	unread := 0
	for _, c := range unreadCats(repo) {
		if c == CategoryPersonalRecord {
			unread++
		}
	}
	if unread != 3 {
		t.Errorf("records non lus = %d, attendu 3 (les exemptions n'ont pas consomme de place)", unread)
	}
}

func TestSyncScope_DeuxSynchronisationsSuccessivesSontIndependantes(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	for round := 0; round < 2; round++ {
		svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
		for i := 0; i < 3; i++ {
			emitCat(t, svc, CategoryPersonalRecord)
		}
		svc.EndSync(ctx)
	}
	if len(repo.inserted) != 6 {
		t.Fatalf("inserted=%d, attendu 6 : le plafond ne se cumule pas d'une synchronisation a l'autre", len(repo.inserted))
	}
	if readCount(repo) != 0 {
		t.Errorf("aucune ligne rangee attendue, obtenu %d", readCount(repo))
	}
}

func TestSyncScope_ImbricationFlushALaDerniereFermeture(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: "/autre"})
	emitCat(t, svc, CategoryPersonalRecord)
	svc.EndSync(ctx)
	if len(repo.inserted) != 0 {
		t.Fatal("la fermeture interne ne doit rien ecrire")
	}
	svc.EndSync(ctx)
	if len(repo.inserted) != 1 {
		t.Fatalf("inserted=%d apres la derniere fermeture, attendu 1", len(repo.inserted))
	}
	svc.EndSync(ctx) // fermeture en trop : sans effet
}

func TestSyncScope_CategorieDesactiveeNeConsommePasDePlace(t *testing.T) {
	repo := newFakeRepo()
	repo.enabledByCat[CategoryPrestigeLevelGained] = false
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPrestigeLevelGained)
	emitCat(t, svc, CategoryPersonalRecord)
	emitCat(t, svc, CategoryCareerRank)
	emitCat(t, svc, CategoryMatchSynced)
	svc.EndSync(ctx)
	if len(repo.inserted) != 3 || readCount(repo) != 0 {
		t.Fatalf("inserted=%d read=%d, attendu 3 et 0 (pas de synthese)", len(repo.inserted), readCount(repo))
	}
}

func TestSyncScope_RelaisExterneSeulementPourLesLignesAffichees(t *testing.T) {
	repo := newFakeRepo()
	fw := &countingForwarder{}
	svc := NewService(repo, WithExternalForwarder(fw))
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for i := 0; i < 7; i++ {
		emitCat(t, svc, CategoryPersonalRecord)
	}
	svc.EndSync(ctx)
	if fw.calls != 3 {
		t.Fatalf("relais externes = %d, attendu 3 (ni les lignes rangees ni la synthese)", fw.calls)
	}
}

func TestSyncScope_SansPortéeEmissionImmediate(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	for i := 0; i < 5; i++ {
		emitCat(t, svc, CategoryPersonalRecord)
	}
	if len(repo.inserted) != 5 {
		t.Fatalf("hors synchronisation le plafond ne s'applique pas : %d", len(repo.inserted))
	}
}

func TestSyncScope_PorteePerimeeNeRetientPlus(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPersonalRecord)
	svc.scopeMu.Lock()
	svc.scope.opened = time.Now().Add(-2 * syncScopeMaxAge)
	svc.scopeMu.Unlock()
	emitCat(t, svc, CategoryCareerRank) // portee perimee : emission immediate
	if len(repo.inserted) != 1 {
		t.Fatalf("inserted=%d, attendu 1 (emission immediate)", len(repo.inserted))
	}
	// Une nouvelle ouverture vide d'abord la portee perimee : rien n'est perdu.
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	if len(repo.inserted) != 2 {
		t.Fatalf("inserted=%d, attendu 2 (portee perimee videe)", len(repo.inserted))
	}
	svc.EndSync(ctx)
}

func TestSyncScope_CopieLesParametresALaMiseEnFile(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	p := map[string]any{"count": 2}
	_ = svc.Emit(ctx, EmitInput{Category: CategoryPersonalRecord, TitleKey: "k", Source: "s", Params: p})
	p["count"] = 99
	svc.EndSync(ctx)
	if c, _ := jsonNumberField(repo.inserted[0].Params, "count"); c != 2 {
		t.Errorf("count=%d, la file doit garder une copie", c)
	}
}

func TestOpenSyncScope(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	end := OpenSyncScope(ctx, svc, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPersonalRecord)
	end(ctx)
	end(ctx) // idempotent
	if len(repo.inserted) != 1 {
		t.Fatalf("inserted=%d", len(repo.inserted))
	}
	// Un emetteur sans portee : aucune erreur, fonction de fermeture inoffensive.
	OpenSyncScope(ctx, NoopEmitter{}, SyncScopeInfo{})(ctx)
	OpenSyncScope(ctx, nil, SyncScopeInfo{})(ctx)
}

func TestSyncScope_ConcurrenceSansPerte(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	var n atomic.Int32
	done := make(chan struct{})
	for i := 0; i < 20; i++ {
		go func() {
			_ = svc.Emit(ctx, EmitInput{Category: CategoryPersonalRecord, TitleKey: "k", Source: "s", Params: map[string]any{"n": emitSeq.Add(1)}})
			n.Add(1)
			done <- struct{}{}
		}()
	}
	for i := 0; i < 20; i++ {
		<-done
	}
	svc.EndSync(ctx)
	if len(repo.inserted) != 3+1+17 {
		t.Fatalf("inserted=%d, attendu 21 (3 + synthese + 17 rangees)", len(repo.inserted))
	}
}

// --- Lot retenu après un échec d'écriture ---

func TestSyncScope_EchecDEcritureRetientLeLotEtLeRejoue(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()

	repo.insertErr = errors.New("écriture transitoire")
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPersonalRecord)
	emitCat(t, svc, CategoryCareerRank)
	svc.EndSync(ctx)
	if len(repo.inserted) != 0 {
		t.Fatalf("rien ne doit être écrit pendant la panne, inserted=%d", len(repo.inserted))
	}

	repo.insertErr = nil
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPrestigeLevelGained)
	emitCat(t, svc, CategoryMatchSynced)
	svc.EndSync(ctx)
	// 4 nouveautés sur l'ensemble : plafond appliqué au lot fusionné = 3 + synthèse de 1.
	got := unreadCats(repo)
	if len(got) != 4 || readCount(repo) != 1 {
		t.Fatalf("non lues=%v lues=%d, attendu 3 nouveautés + synthèse et 1 rangée", got, readCount(repo))
	}
	for _, n := range repo.inserted {
		if n.Category == CategoryMatchSynced && !readSet(repo)[n.ID] {
			t.Error("match_synced (la moins importante) doit être rangée")
		}
	}
}

func TestSyncScope_BailSatureRetientLeLot(t *testing.T) {
	repo := newFakeRepo()
	busy := func() (*dblease.LeasedWriter, error) { return nil, dblease.ErrDBLocked }
	svc := NewService(repo, WithWriterAcquirer(busy))
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPersonalRecord)
	svc.EndSync(ctx)
	if len(repo.inserted) != 0 {
		t.Fatal("bail saturé : rien d'écrit")
	}
	svc.acquireWriter = nil // le bail se libère
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	svc.EndSync(ctx) // une portée vide rejoue aussi le lot retenu
	if len(repo.inserted) != 1 {
		t.Fatalf("inserted=%d, le lot retenu doit partir à la fermeture suivante", len(repo.inserted))
	}
}

func TestSyncScope_LotRetenuBorneEnTaille(t *testing.T) {
	repo := newFakeRepo()
	repo.insertErr = errors.New("panne")
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for i := 0; i < maxRetainedEmits+50; i++ {
		emitCat(t, svc, CategoryPersonalRecord)
	}
	svc.EndSync(ctx)
	svc.scopeMu.Lock()
	n := len(svc.carry)
	svc.scopeMu.Unlock()
	if n != maxRetainedEmits {
		t.Fatalf("lot retenu = %d, attendu la borne %d", n, maxRetainedEmits)
	}
}

func TestSyncScope_LotRetenuBorneEnAge(t *testing.T) {
	repo := newFakeRepo()
	repo.insertErr = errors.New("panne")
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryPersonalRecord)
	svc.EndSync(ctx)
	svc.scopeMu.Lock()
	for i := range svc.carry {
		svc.carry[i].At = time.Now().Add(-2 * maxRetainedAge)
	}
	svc.scopeMu.Unlock()
	repo.insertErr = nil
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitCat(t, svc, CategoryCareerRank)
	svc.EndSync(ctx)
	if len(repo.inserted) != 1 || repo.inserted[0].Category != CategoryCareerRank {
		t.Fatalf("la nouveauté trop ancienne doit être abandonnée : %v", repo.inserted)
	}
}

// --- Doublons après un lot retenu ---

func emitWithKey(t *testing.T, svc *Service, c Category, key string) {
	t.Helper()
	if err := svc.Emit(context.Background(), EmitInput{
		Category: c, TitleKey: "notif." + string(c) + ".title", Source: "post_sync",
		Params: map[string]any{"dedup_key": key},
	}); err != nil {
		t.Fatalf("Emit(%s): %v", c, err)
	}
}

func TestSyncScope_LotRetenuNeDoublonnePasUneAlerteRecalculee(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()

	repo.insertErr = errors.New("écriture transitoire")
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitWithKey(t, svc, CategoryRecordNearMiss, "kda|30d")
	svc.EndSync(ctx)

	repo.insertErr = nil
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	emitWithKey(t, svc, CategoryRecordNearMiss, "kda|30d") // la dédup du coach ne la voit pas : base vide
	emitWithKey(t, svc, CategoryRecordNearMiss, "wins|30d")
	svc.EndSync(ctx)
	if len(repo.inserted) != 2 {
		t.Fatalf("inserted=%d, attendu 2 (l'alerte retenue puis recalculée n'est écrite qu'une fois)", len(repo.inserted))
	}
}

func TestSyncScope_DoublonSansCleDeDedupSurIdentiteComplete(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for _, rank := range []int{5, 5, 6} {
		if err := svc.Emit(ctx, EmitInput{
			Category: CategoryCareerRank, TitleKey: "k", Source: "s", Params: map[string]any{"rank": rank},
		}); err != nil {
			t.Fatal(err)
		}
	}
	svc.EndSync(ctx)
	if len(repo.inserted) != 2 {
		t.Fatalf("inserted=%d, attendu 2 (deux émissions identiques ne font qu'une)", len(repo.inserted))
	}
}

// --- Synthèse et nouveautés rangées ---

func TestSyncScope_NouveauteRangeeEstInsereeDejaLueEnUneEcriture(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for _, c := range []Category{CategoryPrestigeLevelGained, CategoryArcCompleted, CategoryPersonalRecord, CategoryMatchSynced} {
		emitCat(t, svc, c)
	}
	svc.EndSync(ctx)
	if len(repo.read) != 0 {
		t.Errorf("aucune seconde écriture MarkRead attendue, obtenu %v", repo.read)
	}
	var rangee *Notification
	for _, n := range repo.inserted {
		if n.Category == CategoryMatchSynced {
			rangee = n
		}
	}
	if rangee == nil || rangee.ReadAt == nil {
		t.Fatalf("la nouveauté rangée doit être insérée avec ReadAt renseigné : %+v", rangee)
	}
}

func TestSyncScope_SansNouveauteRangeeEcriteAucuneSynthese(t *testing.T) {
	repo := newFakeRepo()
	repo.failIf = func(n *Notification) bool { return n.ReadAt != nil } // toutes les insertions rangées échouent
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for _, c := range []Category{CategoryPrestigeLevelGained, CategoryArcCompleted, CategoryPersonalRecord, CategoryMatchSynced} {
		emitCat(t, svc, c)
	}
	svc.EndSync(ctx)
	for _, n := range repo.inserted {
		if n.Category == CategorySyncDigest {
			t.Fatalf("aucune synthèse attendue quand aucune nouveauté rangée n'est écrite : %s", n.Params)
		}
	}
}

func TestSyncScope_SyntheseCompteLesRangeesReellementEcrites(t *testing.T) {
	repo := newFakeRepo()
	fails := 1
	repo.failIf = func(n *Notification) bool {
		if n.ReadAt != nil && fails > 0 {
			fails--
			return true
		}
		return false
	}
	svc := NewService(repo)
	ctx := context.Background()
	svc.BeginSync(ctx, SyncScopeInfo{DigestRoute: digestRoute})
	for _, c := range []Category{
		CategoryPrestigeLevelGained, CategoryArcCompleted, CategoryPersonalRecord, CategoryMatchSynced, CategoryRivalEncounter,
	} {
		emitCat(t, svc, c)
	}
	svc.EndSync(ctx)
	for _, n := range repo.inserted {
		if n.Category == CategorySyncDigest {
			if c, _ := jsonNumberField(n.Params, "count"); c != 1 {
				t.Fatalf("count=%d, attendu 1 (2 rangées, 1 écrite)", c)
			}
			return
		}
	}
	t.Fatal("synthèse attendue")
}
