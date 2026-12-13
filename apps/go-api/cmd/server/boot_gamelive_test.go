package main

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/observability"
	syncpkg "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/gamelive"
)

type fakeDirectory struct {
	ids []domain.IdentityRecord
	err error
}

func (f fakeDirectory) List(context.Context) (domain.AdminIdentitiesResponse, error) {
	return domain.AdminIdentitiesResponse{Identities: f.ids}, f.err
}

type fakePlayers struct {
	players []domain.PlayerSummary
	err     error
}

func (f fakePlayers) LoadPlayers(...string) ([]domain.PlayerSummary, error) { return f.players, f.err }

func signedIn(xuid string) domain.IdentityRecord {
	return domain.IdentityRecord{XUID: xuid, Token: &domain.TokenRef{HasRefreshToken: true}}
}

func summary(xuid, gt, slug string) domain.PlayerSummary {
	return domain.PlayerSummary{XUID: xuid, Gamertag: gt, TitleSlug: slug, SyncEnabled: true}
}

func pcOnly(slug string) bool { return slug == "titre_pc" }

// Le joueur du poste : l'identité connectée (jeton vivant) qui a un profil suivi sur un titre à client PC.
// Un ami suivi sans jeton, un profil en pause, un profil auth_only et un titre sans client PC sont écartés.
func TestHostPlayerTargets_JoueurConnecteSurTitreAClientPC(t *testing.T) {
	enPause := summary("2000", "Pause", "titre_pc")
	enPause.SyncEnabled = false
	dir := fakeDirectory{ids: []domain.IdentityRecord{
		{XUID: "1000"}, // ami suivi : aucun jeton propre
		signedIn("3000"),
		signedIn("2000"), // profil en pause
		signedIn("4000"), // profil sur un titre sans client PC seulement
	}}
	players := fakePlayers{players: []domain.PlayerSummary{
		summary("1000", "Ami", "titre_pc"),
		summary("3000", "Poste", "titre_pc"),
		summary("3000", "Poste", "titre_console"),
		enPause,
		summary("4000", "Console", "titre_console"),
	}}
	sel, err := hostPlayerTargets(dir, players, pcOnly, nil)(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := sel.Targets
	if len(got) != 1 || got[0].XUID != "3000" || got[0].Gamertag != "Poste" || got[0].TitleSlug != "titre_pc" {
		t.Fatalf("cibles = %+v, attendu le seul couple du joueur du poste", got)
	}
}

// Deux comptes connectés : le premier par xuid, de façon stable.
func TestHostPlayerTargets_PlusieursComptesPremierParXuid(t *testing.T) {
	dir := fakeDirectory{ids: []domain.IdentityRecord{signedIn("9000"), signedIn("5000")}}
	players := fakePlayers{players: []domain.PlayerSummary{
		summary("9000", "Neuf", "titre_pc"), summary("5000", "Cinq", "titre_pc"),
	}}
	sel, err := hostPlayerTargets(dir, players, pcOnly, nil)(context.Background())
	got := sel.Targets
	if err != nil || len(got) != 1 || got[0].XUID != "5000" {
		t.Fatalf("cibles = %+v err = %v, attendu le xuid 5000", got, err)
	}
}

// Jeton à reconnecter, ou aucune identité connectée : rien à vérifier, sans erreur. Une lecture en échec remonte.
func TestHostPlayerTargets_AucunJoueurOuLectureEnEchec(t *testing.T) {
	mort := signedIn("1000")
	mort.Token.ReauthRequired = true
	players := fakePlayers{players: []domain.PlayerSummary{summary("1000", "A", "titre_pc")}}
	sel, err := hostPlayerTargets(fakeDirectory{ids: []domain.IdentityRecord{mort}}, players, pcOnly, nil)(context.Background())
	got := sel.Targets
	if err != nil || len(got) != 0 {
		t.Fatalf("jeton à reconnecter : cibles = %+v err = %v, aucune attendue", got, err)
	}
	if _, err := hostPlayerTargets(fakeDirectory{err: errors.New("illisible")}, players, pcOnly, nil)(context.Background()); err == nil {
		t.Fatal("annuaire illisible : l'erreur doit remonter")
	}
	if _, err := hostPlayerTargets(fakeDirectory{}, fakePlayers{err: errors.New("illisible")}, pcOnly, nil)(context.Background()); err == nil {
		t.Fatal("profils illisibles : l'erreur doit remonter")
	}
}

// Profil de déploiement sans la capacité de détection du jeu (hébergé, démo, développement) : aucune boucle,
// aucune tâche déclarée, et rien n'est lu de l'état de démarrage.
func TestLaunchGameLiveCheck_SansCapaciteRienNeSeLance(t *testing.T) {
	st := &bootState{cfg: &config.AppConfig{}}
	launchGameLiveCheck(st) // panique si la fonction touche au planificateur ou au pool, nil ici
	if st.boot != nil {
		t.Fatal("aucun état de tâches ne doit apparaître")
	}
}

// La tâche est déclarée au seul profil desktop.
func TestTaskGameLiveCheck_DesktopSeulement(t *testing.T) {
	for _, p := range []config.Deployment{config.DeploymentHosted, config.DeploymentDev, config.DeploymentDemo} {
		if policyOf(taskGameLiveCheck, p) != taskCut {
			t.Errorf("profil %s : la vérification rapide doit être coupée", p)
		}
	}
	if policyOf(taskGameLiveCheck, config.DeploymentDesktop) != taskKeep {
		t.Error("profil desktop : la vérification rapide doit tourner")
	}
}

type fakeCycles struct{ inFlight bool }

func (f *fakeCycles) CycleEnVol(string, string) bool { return f.inFlight }

type recordingHistory struct{ calls int }

func (h *recordingHistory) FetchRecentMatchIDs(context.Context, string, int) ([]string, error) {
	h.calls++
	return []string{"m1"}, nil
}

type noSync struct{}

func (noSync) RunSync(context.Context, string, string, []string) error { return nil }

type jeuLance struct{}

func (jeuLance) Running() bool { return true }

// Sans suivi de présence la porte est un NopSyncGate qui ne voit rien : la boucle doit quand même voir un
// cycle d'auto-sync en vol sur le joueur du poste, sauter son tour sans appel à l'API, puis reprendre.
func TestGameLiveGate_CycleAutoSyncEnVolSauteLeTour(t *testing.T) {
	cycles := &fakeCycles{inFlight: true}
	hist := &recordingHistory{}
	target := gamelive.Target{XUID: "3000", Gamertag: "Poste", TitleSlug: "titre_pc"}
	loop := &gamelive.Loop{
		Game: jeuLance{},
		Targets: func(context.Context) (gamelive.Selection, error) {
			return gamelive.Selection{Targets: []gamelive.Target{target}}, nil
		},
		History: hist,
		Syncer:  noSync{},
		Gate:    newGameLiveGate(syncpkg.NopSyncGate{}, cycles),
	}
	skipped := observability.LoadCounter(gamelive.MetricSkippedBusy)
	loop.Turn(context.Background())
	if hist.calls != 0 {
		t.Fatalf("cycle en vol : %d appel(s) à l'API, aucun attendu", hist.calls)
	}
	if got := observability.LoadCounter(gamelive.MetricSkippedBusy) - skipped; got != 1 {
		t.Fatalf("tour sauté compté %d fois, attendu 1", got)
	}
	cycles.inFlight = false
	loop.Turn(context.Background())
	if hist.calls != 1 {
		t.Fatalf("cycle fini : le tour doit passer, %d appel(s)", hist.calls)
	}
}

// Plusieurs comptes connectés et suivi de présence actif : celui que la présence dit en jeu l'emporte sur le
// premier par xuid ; plusieurs comptes en jeu, le premier par xuid parmi eux.
func TestHostPlayerTargets_PresenceDitQuiJoue(t *testing.T) {
	dir := fakeDirectory{ids: []domain.IdentityRecord{signedIn("9000"), signedIn("5000"), signedIn("7000")}}
	players := fakePlayers{players: []domain.PlayerSummary{
		summary("9000", "Neuf", "titre_pc"), summary("5000", "Cinq", "titre_pc"), summary("7000", "Sept", "titre_pc"),
	}}
	for _, tc := range []struct {
		nom    string
		enJeu  map[string]bool
		attend string
	}{
		{"un seul en jeu", map[string]bool{"9000": true}, "9000"},
		{"deux en jeu : le premier par xuid", map[string]bool{"9000": true, "7000": true}, "7000"},
		{"personne en jeu : le premier par xuid", map[string]bool{}, "5000"},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			presence := func(xuid string) bool { return tc.enJeu[xuid] }
			sel, err := hostPlayerTargets(dir, players, pcOnly, presence)(context.Background())
			got := sel.Targets
			if err != nil || len(got) != 1 || got[0].XUID != tc.attend {
				t.Fatalf("cibles = %+v err = %v, attendu le xuid %s", got, err, tc.attend)
			}
			if sel.Provisional != (len(tc.enJeu) == 0) {
				t.Fatalf("provisoire = %v : seul le repli sans compte en jeu l'est", sel.Provisional)
			}
		})
	}
}

// Sans suivi de présence, ou avec un seul compte, le repli n'a rien à attendre : le choix n'est pas provisoire.
func TestHostPlayerTargets_RepliNonProvisoireSansRienAAttendre(t *testing.T) {
	dir := fakeDirectory{ids: []domain.IdentityRecord{signedIn("9000"), signedIn("5000")}}
	players := fakePlayers{players: []domain.PlayerSummary{summary("9000", "Neuf", "titre_pc"), summary("5000", "Cinq", "titre_pc")}}
	sel, err := hostPlayerTargets(dir, players, pcOnly, nil)(context.Background())
	if err != nil || sel.Provisional {
		t.Fatalf("sans suivi de présence : provisoire = %v err = %v", sel.Provisional, err)
	}
	seul := fakePlayers{players: []domain.PlayerSummary{summary("5000", "Cinq", "titre_pc")}}
	sel, err = hostPlayerTargets(dir, seul, pcOnly, func(string) bool { return false })(context.Background())
	if err != nil || sel.Provisional {
		t.Fatalf("un seul compte suivi : provisoire = %v err = %v", sel.Provisional, err)
	}
}
