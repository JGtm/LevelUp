package replay3d_test

// prep_space_test.go — garde d'espace libre, plafond du cache, libération, état de l'application et index.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replay3d"
)

// La garde d'espace libre : un refus est un état rendu à la page, jamais une erreur, et la demande n'entre pas en file.
func TestPlaceInsuffisanteEstUnEtatRendu(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.free.Store(10*gib + gib/2) // il manquerait 0,5 Go après une construction Standard
	h.start()

	st, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard)
	if err != nil {
		t.Fatalf("un refus d'espace n'est pas une erreur : %v", err)
	}
	if st.Standard.State != domain.Replay3DBuildNoSpace || !strings.Contains(st.Standard.Message, "il manque 0,5 Go") {
		t.Fatalf("état = %+v", st.Standard)
	}
	if want := "Place insuffisante pour générer ce rejeu 3D : il manque 0,5 Go sur le disque."; st.Standard.Message != want {
		t.Errorf("message = %q", st.Standard.Message)
	}
	if d, _ := h.s.DesktopState(context.Background()); d.QueueLength != 0 {
		t.Errorf("la demande refusée ne doit pas entrer en file : %d", d.QueueLength)
	}
	if got := h.registered(); len(got) != 0 {
		t.Errorf("rien ne s'enregistre : %v", got)
	}
	// La haute définition demande plus de place : 1,5 Go.
	if hi, _ := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityHigh); !strings.Contains(hi.High.Message, "il manque 1,0 Go") {
		t.Errorf("haute définition : %+v", hi.High)
	}
	// La place libérée, le match se demande de nouveau.
	h.free.Store(freeLarge)
	if st := h.state("m00").Standard; st.State != domain.Replay3DBuildAbsent {
		t.Errorf("après libération : %+v", st)
	}
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}

// La garde se rejoue quand la demande arrive en tête : l'espace a pu baisser pendant l'attente.
func TestPlaceInsuffisanteALArriveeEnTete(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	h.free.Store(5 * gib)
	h.game.Store(false)
	eventually(t, "refus noté", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildNoSpace })
	if got := h.registered(); len(got) != 0 {
		t.Errorf("rien ne s'enregistre : %v", got)
	}
}

func TestPrepareRefusLaQualiteLeMatchEtLaScene(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.infos["sans-rejeu"] = port.Replay3DMatchInfo{Known: true, FullID: "sans-rejeu"}
	h.start()
	ctx := context.Background()
	if _, err := h.s.Prepare(ctx, h.ref("m00"), "ultra"); !errors.Is(err, domain.ErrReplay3DInvalidQuality) {
		t.Errorf("qualité : %v", err)
	}
	if _, err := h.s.Prepare(ctx, h.ref("inconnu"), "standard"); !errors.Is(err, domain.ErrReplay3DUnknownMatch) {
		t.Errorf("match inconnu : %v", err)
	}
	if _, err := h.s.Prepare(ctx, h.ref("sans-rejeu"), "standard"); !errors.Is(err, domain.ErrReplay3DNoReplay) {
		t.Errorf("sans rejeu 2D : %v", err)
	}
	h2 := newHarness(t)
	h2.match("m00", t0)
	h2.b.settings = domain.Replay3DSettings{State: domain.Replay3DStateRefused}
	h2.start()
	if _, err := h2.s.Prepare(ctx, h2.ref("m00"), "standard"); !errors.Is(err, domain.ErrReplay3DUnavailable) {
		t.Errorf("sans scène : %v", err)
	}
	st, err := h2.s.MatchState(ctx, h2.ref("m00"))
	if err != nil || st.Standard.State != domain.Replay3DBuildUnavailable || st.High.State != domain.Replay3DBuildUnavailable {
		t.Errorf("sans scène, l'état est indisponible : %+v (%v)", st, err)
	}
}

// L'annulation retire la demande de la file, appelle la scène et note « annulée ».
func TestAnnulationRetireLaDemande(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.game.Store(true)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})

	st, err := h.s.Cancel(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard)
	if err != nil {
		t.Fatal(err)
	}
	if st.Standard.State != domain.Replay3DBuildAbsent || st.Standard.Message != "Génération annulée." {
		t.Errorf("état = %+v", st.Standard)
	}
	if d, _ := h.s.DesktopState(context.Background()); d.QueueLength != 0 {
		t.Errorf("file = %d", d.QueueLength)
	}
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.cancelled }); !slices.Equal(got, []string{"m00/standard"}) {
		t.Errorf("annulations de la scène = %v", got)
	}
	// Une nouvelle demande efface la mention.
	h.game.Store(false)
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}

// L'annulation de la demande en cours : la scène l'arrête, l'issue est « annulée », la file suit.
func TestAnnulationDeLaDemandeEnCours(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding}
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "en construction", func() bool { return h.state("m00").Standard.Step == domain.Replay3DStepBuilding })

	if _, err := h.s.Cancel(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "annulée", func() bool {
		st := h.state("m00").Standard
		return st.State == domain.Replay3DBuildAbsent && st.Message == "Génération annulée."
	})
	if d, _ := h.s.DesktopState(context.Background()); d.QueueLength != 0 {
		t.Errorf("plus aucune demande en cours : %d", d.QueueLength)
	}
}

// Une demande que l'arrêt interrompt reste au fichier : le service suivant, sur le même dossier, la reprend.
func TestReprisApresArret(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.match("m01", t0.Add(-time.Hour))
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding}
	}
	h.s.Start(context.Background())
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00", "m01"})
	eventually(t, "m00 en construction", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildBuilding })
	h.s.Close(context.Background())

	// Même dossier, nouveau service, scène neuve : tout reprend, le plus récent d'abord.
	h2 := &harness{t: t, b: newBench(), dir: h.dir, stateDir: h.stateDir, infos: h.infos}
	h2.b.dataDir = h.dir
	h2.b.settings = actif("/jeu")
	h2.free.Store(freeLarge)
	h2.cap.Store(20 * gib)
	h2.s = h2.service()
	h2.start()
	prepared := func() []string { return h2.b.m.snapshot(func(m *sceneModel) []string { return m.prepared }) }
	eventually(t, "reprise des deux matchs", func() bool { return len(prepared()) == 2 })
	if got := prepared(); !slices.Equal(got, []string{"m00/standard", "m01/standard"}) {
		t.Errorf("ordre de reprise = %v", got)
	}
	// m00 était enregistré avant l'arrêt : l'index le sait, la scène ne le reçoit pas deux fois ; m01 ne l'était pas.
	if got := h2.registered(); !slices.Equal(got, []string{"m01@2533274800000001"}) {
		t.Errorf("enregistrements après reprise = %v", got)
	}
}

// Le plafond retire les cartes ouvertes il y a le plus longtemps, jamais celle du rejeu ouvert ni une bibliothèque.
func TestPlafondRetireLesCartesLesPlusAnciennes(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(gib)
	h.match("m00", t0)
	h.b.m.usage = domain.Replay3DUsage{
		Libraries: 3 * gib,
		Maps: []domain.Replay3DMapUsage{
			{MapKey: "ouverte-hier", Bytes: gib, MatchIDs: []string{"vieux"}},
			{MapKey: "recente", Bytes: gib, MatchIDs: []string{"m00"}},
			{MapKey: "ancienne", Bytes: gib, MatchIDs: []string{"jamais-ouvert"}},
		},
	}
	h.start()
	// Le joueur ouvre le rejeu de m00 : sa carte est celle du rejeu ouvert.
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "deux cartes retirées", func() bool {
		return len(h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })) == 2
	})
	got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })
	slices.Sort(got)
	if !slices.Equal(got, []string{"ancienne", "ouverte-hier"}) {
		t.Errorf("cartes retirées = %v : la carte du rejeu ouvert reste", got)
	}
	if st, _ := h.s.DesktopState(context.Background()); st.LibrariesBytes != 3*gib {
		t.Errorf("les bibliothèques ne se retirent jamais : %+v", st)
	}
}

// La libération retire les cartes les plus anciennes jusqu'à retrouver la place d'une construction.
func TestPurgeJusquALaPlaceRetrouvee(t *testing.T) {
	h := newHarness(t)
	h.free.Store(10 * gib) // une construction Standard demande 10 Go de garde + 1 Go
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{
		{MapKey: "a", Bytes: gib, MatchIDs: []string{"ma"}},
		{MapKey: "b", Bytes: gib, MatchIDs: []string{"mb"}},
		{MapKey: "c", Bytes: gib, MatchIDs: []string{"mc"}},
	}}
	h.b.m.onRemove = func(freed int64) { h.free.Add(freed) }
	h.start()

	res, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps }); !slices.Equal(got, []string{"a"}) {
		t.Errorf("une carte suffit : %v", got)
	}
	if res.Message != "1,0 Go libérés." {
		t.Errorf("message = %q", res.Message)
	}
}

func TestPurgeCibleEtRefusPendantUneConstruction(t *testing.T) {
	h := newHarness(t)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "a", Bytes: gib, MatchIDs: []string{"ma"}}}}
	h.start()
	ctx := context.Background()

	res, err := h.s.Purge(ctx, domain.Replay3DPurgeRequest{MapKey: "a"})
	if err != nil || res.Message != "1,0 Go libérés." {
		t.Fatalf("carte : %+v, %v", res, err)
	}
	if _, err := h.s.Purge(ctx, domain.Replay3DPurgeRequest{MatchID: "ma"}); err != nil {
		t.Fatalf("match : %v", err)
	}
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedIDs }); !slices.Equal(got, []string{"ma"}) {
		t.Errorf("match retiré : %v", got)
	}
	h.b.m.mu.Lock()
	h.b.m.removeErr = domain.ErrReplay3DBuilding
	h.b.m.mu.Unlock()
	if _, err := h.s.Purge(ctx, domain.Replay3DPurgeRequest{MapKey: "a"}); !errors.Is(err, domain.ErrReplay3DBuilding) {
		t.Errorf("pendant une construction : %v", err)
	}
	if _, err := newHarness(t).s.Purge(ctx, domain.Replay3DPurgeRequest{}); !errors.Is(err, domain.ErrReplay3DUnavailable) {
		t.Errorf("sans scène : %v", err)
	}
}

// L'état d'ensemble : la file, la place, le plafond, l'espace libre et les bibliothèques.
func TestEtatDeLApplication(t *testing.T) {
	h := newHarness(t)
	h.free.Store(50 * gib)
	h.b.m.usage = domain.Replay3DUsage{Libraries: 3 * gib, Maps: []domain.Replay3DMapUsage{
		{MapKey: "a", Bytes: 2 * gib, MatchIDs: []string{"ma"}}, {MapKey: "b", Bytes: gib, MatchIDs: []string{"mb"}},
	}}
	h.b.m.libraries = domain.Replay3DBuildStatus{State: domain.Replay3DBuildBuilding, Progress: 0.42}
	h.start()
	st, err := h.s.DesktopState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.MapsBytes != 3*gib || st.LibrariesBytes != 3*gib || st.CapBytes != 20*gib ||
		st.FreeBytes != 50*gib || len(st.Maps) != 2 {
		t.Errorf("état = %+v", st)
	}
	if st.Libraries.State != domain.Replay3DLibrariesBuilding || st.Libraries.Message != "Préparation des éléments communs : 42 %" {
		t.Errorf("bibliothèques = %+v", st.Libraries)
	}
	// Sans scène : le plafond et l'espace du dossier par défaut se lisent, rien d'autre.
	off := newHarness(t)
	off.b.settings = domain.Replay3DSettings{}
	off.free.Store(7 * gib)
	off.start()
	st, _ = off.s.DesktopState(context.Background())
	if st.CapBytes != 20*gib || st.FreeBytes != 7*gib || st.Libraries.State != domain.Replay3DBuildUnavailable {
		t.Errorf("sans scène : %+v", st)
	}
}

// Ouvrir un rejeu prêt note la dernière ouverture : l'index la garde dans son fichier, que le service relit.
func TestIndexGardeLesMatchsEnregistresEtLaDerniereOuverture(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	h.s.Close(context.Background())

	raw, err := os.ReadFile(filepath.Join(h.stateDir, replay3d.IndexFileName))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"m00"`, `"registered":true`, `"last_opened"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("l'index ne porte pas %s : %s", want, raw)
		}
	}
}

// Un fichier de file illisible laisse une file vide et la scène ouverte.
func TestFichierDeFileIllisible(t *testing.T) {
	h := newHarness(t)
	if err := os.WriteFile(filepath.Join(h.stateDir, replay3d.QueueFileName), []byte("pas du json"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.start()
	if st, _ := h.s.DesktopState(context.Background()); st.Libraries.State == domain.Replay3DBuildUnavailable || st.QueueLength != 0 {
		t.Errorf("état = %+v", st)
	}
}

// Un match que l'index tient pour enregistré et que la scène ne connaît plus (dossier vidé à la main) s'enregistre une
// fois de nouveau avant sa construction.
func TestMatchOublieParLaSceneSEnregistreDeNouveau(t *testing.T) {
	h := newHarness(t)
	h.match("m00", t0)
	var calls atomic.Int32
	h.b.m.prepare = func(string, string) domain.Replay3DBuildStatus {
		if calls.Add(1) == 1 {
			return domain.Replay3DBuildStatus{State: domain.Replay3DBuildAbsent, Error: "match not registered"}
		}
		return domain.Replay3DBuildStatus{State: domain.Replay3DBuildReady}
	}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if got := h.registered(); len(got) != 2 {
		t.Errorf("enregistrements = %v, attendu deux", got)
	}
}

// La carte qu'une construction vient de produire compte comme ouverte à cet instant : l'éviction qu'elle déclenche
// retire une autre carte, même si la clé de la carte construite vient la première.
func TestPlafondNeRetireJamaisLaCarteQuiVientDEtreConstruite(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(gib)
	h.match("m00", t0)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{
		{MapKey: "a-construite", Bytes: gib, MatchIDs: []string{"m00"}},
		{MapKey: "z-autre", Bytes: gib, MatchIDs: []string{"autre"}},
	}}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "carte retirée", func() bool {
		return len(h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })) == 1
	})
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps }); !slices.Equal(got, []string{"z-autre"}) {
		t.Errorf("cartes retirées = %v", got)
	}
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
}

// Quand le plafond ne se tient qu'en retirant la carte qui vient d'être construite, rien n'est effacé : le match est
// prêt (la carte reste utilisable) et le dépassement se lit dans l'état d'ensemble du bureau.
func TestPlafondInsoutenableGardeLaCarteEtLeMatchPret(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(gib)
	h.match("m00", t0)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{
		{MapKey: "grande", Bytes: 3 * gib, MatchIDs: []string{"m00"}},
	}}
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps }); len(got) != 0 {
		t.Errorf("la carte construite a été effacée : %v", got)
	}
	d, err := h.s.DesktopState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if d.MapsBytes != 3*gib || d.CapBytes != gib || d.OverCapBytes != 2*gib {
		t.Errorf("état du bureau = %+v : le dépassement de 2 Go doit s'y lire", d)
	}
}

// La construction suivante retire d'abord les autres cartes, ici la carte devenue la plus ancienne.
func TestPlafondDepasseLaConstructionSuivanteRetireLAncienne(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(gib)
	h.match("m00", t0)
	h.match("m01", t0.Add(-time.Hour))
	premiere := domain.Replay3DMapUsage{MapKey: "premiere", Bytes: 3 * gib, MatchIDs: []string{"m00"}}
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{premiere}}
	h.setClock(t0.Add(time.Hour))
	h.start()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m00"})
	// Sans lire l'état du match : le lire reviendrait à ouvrir son rejeu, ce qui protège sa carte.
	eventually(t, "première construite", func() bool {
		return len(h.b.m.snapshot(func(m *sceneModel) []string { return m.prepared })) == 1
	})
	// Le tri du plafond se fait à la fin de la construction : la demande rangée à l'index le dit achevée. L'état
	// d'ensemble le lit sans ouvrir le rejeu.
	eventually(t, "première rangée à l'index", func() bool { return h.desktop().ReadyTotal == 1 })
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps }); len(got) != 0 {
		t.Fatalf("avant la seconde construction, rien n'est retiré : %v", got)
	}

	h.setClock(t0.Add(2 * time.Hour))
	h.b.m.mu.Lock()
	h.b.m.usage.Maps = append(h.b.m.usage.Maps, domain.Replay3DMapUsage{MapKey: "seconde", Bytes: gib, MatchIDs: []string{"m01"}})
	h.b.m.mu.Unlock()
	h.s.EnqueueAuto(context.Background(), "halo_infinite", "2533274800000001", []string{"m01"})
	eventually(t, "carte retirée", func() bool {
		return len(h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })) == 1
	})
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps }); !slices.Equal(got, []string{"premiere"}) {
		t.Errorf("cartes retirées = %v : la seconde, qui vient d'être construite, reste", got)
	}
}

// Le plafond compte le dépôt de textures que les calques partagent : trois cartes d'un Go et 2 Go de textures
// dépassent un plafond de 3 Go, deux cartes partent (le dépôt, lui, ne se retire pas par carte).
func TestPlafondCompteLeDepotDeTextures(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(3 * gib)
	h.match("m00", t0)
	h.b.m.usage = domain.Replay3DUsage{
		Textures: 2 * gib,
		Maps: []domain.Replay3DMapUsage{
			{MapKey: "ouverte-hier", Bytes: gib, MatchIDs: []string{"vieux"}},
			{MapKey: "recente", Bytes: gib, MatchIDs: []string{"m00"}},
			{MapKey: "ancienne", Bytes: gib, MatchIDs: []string{"jamais-ouvert"}},
		},
	}
	h.start()
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "deux cartes retirées", func() bool {
		return len(h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })) == 2
	})
	got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps })
	slices.Sort(got)
	if !slices.Equal(got, []string{"ancienne", "ouverte-hier"}) {
		t.Errorf("cartes retirées = %v : la carte du rejeu ouvert reste", got)
	}
}

// L'état d'ensemble sert la place du dépôt de textures, la compte dans le dépassement du plafond, et ne retire
// aucune carte pour un dépôt que leur retrait ne rendrait pas.
func TestEtatDeLApplicationServiLeDepotDeTextures(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(3 * gib)
	h.b.m.usage = domain.Replay3DUsage{Textures: 2 * gib, Maps: []domain.Replay3DMapUsage{
		{MapKey: "a", Bytes: 2 * gib, MatchIDs: []string{"ma"}},
	}}
	h.start()
	st, err := h.s.DesktopState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.TexturesBytes != 2*gib || st.MapsBytes != 2*gib || st.OverCapBytes != gib {
		t.Errorf("état = textures %d, cartes %d, dépassement %d", st.TexturesBytes, st.MapsBytes, st.OverCapBytes)
	}
}

// Un dépôt de textures qui tient seul le plafond ne vide pas les cartes pour rien : leur retrait ne le rend pas.
func TestPlafondTenuParLesTexturesSeulesNeRetireAucuneCarte(t *testing.T) {
	h := newHarness(t)
	h.cap.Store(gib)
	h.match("m00", t0)
	h.b.m.usage = domain.Replay3DUsage{
		Textures: 2 * gib,
		Maps: []domain.Replay3DMapUsage{
			{MapKey: "ancienne", Bytes: gib, MatchIDs: []string{"jamais-ouvert"}},
			{MapKey: "recente", Bytes: gib, MatchIDs: []string{"m00"}},
		},
	}
	h.start()
	if _, err := h.s.Prepare(context.Background(), h.ref("m00"), domain.Replay3DQualityStandard); err != nil {
		t.Fatal(err)
	}
	eventually(t, "prêt", func() bool { return h.state("m00").Standard.State == domain.Replay3DBuildReady })
	if got := h.b.m.snapshot(func(m *sceneModel) []string { return m.removedMaps }); len(got) != 0 {
		t.Errorf("cartes retirées pour rien : %v", got)
	}
}

// La libération qui ne rend pas la place le dit : toutes les cartes partent, le disque reste trop plein (une autre
// cause que les fichiers 3D), et le résultat porte `satisfied` faux avec ce qu'il manque encore.
func TestPurgeDitQuandLaPlaceNEstPasRendue(t *testing.T) {
	h := newHarness(t)
	h.free.Store(2 * gib) // une construction Standard demande 10 Go de garde + 1 Go
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{
		{MapKey: "a", Bytes: gib, MatchIDs: []string{"ma"}},
		{MapKey: "b", Bytes: gib, MatchIDs: []string{"mb"}},
	}}
	h.b.m.onRemove = func(freed int64) { h.free.Add(freed) }
	h.start()

	res, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if res.Satisfied {
		t.Errorf("la place d'une construction n'est pas retrouvée : %+v", res)
	}
	if want := "2,0 Go libérés, mais la place reste insuffisante : il manque encore 7,0 Go sur le disque. Le disque est plein pour une autre raison que les fichiers 3D : libérez de la place ailleurs."; res.Message != want {
		t.Errorf("message = %q", res.Message)
	}
}

// Une libération qui retrouve la place le dit aussi (`satisfied`), sans le texte d'insuffisance.
func TestPurgeRetrouveLaPlaceEstSatisfaite(t *testing.T) {
	h := newHarness(t)
	h.free.Store(10 * gib)
	h.b.m.usage = domain.Replay3DUsage{Maps: []domain.Replay3DMapUsage{{MapKey: "a", Bytes: gib, MatchIDs: []string{"ma"}}}}
	h.b.m.onRemove = func(freed int64) { h.free.Add(freed) }
	h.start()
	res, err := h.s.Purge(context.Background(), domain.Replay3DPurgeRequest{})
	if err != nil || !res.Satisfied || res.Message != "1,0 Go libérés." {
		t.Errorf("résultat = %+v, %v", res, err)
	}
}
