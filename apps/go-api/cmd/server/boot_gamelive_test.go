package main

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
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
	got, err := hostPlayerTargets(dir, players, pcOnly)(context.Background())
	if err != nil {
		t.Fatal(err)
	}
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
	got, err := hostPlayerTargets(dir, players, pcOnly)(context.Background())
	if err != nil || len(got) != 1 || got[0].XUID != "5000" {
		t.Fatalf("cibles = %+v err = %v, attendu le xuid 5000", got, err)
	}
}

// Jeton à reconnecter, ou aucune identité connectée : rien à vérifier, sans erreur. Une lecture en échec remonte.
func TestHostPlayerTargets_AucunJoueurOuLectureEnEchec(t *testing.T) {
	mort := signedIn("1000")
	mort.Token.ReauthRequired = true
	players := fakePlayers{players: []domain.PlayerSummary{summary("1000", "A", "titre_pc")}}
	got, err := hostPlayerTargets(fakeDirectory{ids: []domain.IdentityRecord{mort}}, players, pcOnly)(context.Background())
	if err != nil || len(got) != 0 {
		t.Fatalf("jeton à reconnecter : cibles = %+v err = %v, aucune attendue", got, err)
	}
	if _, err := hostPlayerTargets(fakeDirectory{err: errors.New("illisible")}, players, pcOnly)(context.Background()); err == nil {
		t.Fatal("annuaire illisible : l'erreur doit remonter")
	}
	if _, err := hostPlayerTargets(fakeDirectory{}, fakePlayers{err: errors.New("illisible")}, pcOnly)(context.Background()); err == nil {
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
