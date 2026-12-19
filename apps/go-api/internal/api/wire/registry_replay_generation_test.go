package wire

import (
	"context"
	"errors"
	"strings"
	"testing"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/platform/auth"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/sharedprovider"
	"levelup/go-api/internal/port"
)

type fakeGenQueueWire struct {
	got []domain.ReplayGenerationDemand
}

func (q *fakeGenQueueWire) Enqueue(d domain.ReplayGenerationDemand) (domain.ReplayGenerationStatus, bool, error) {
	q.got = append(q.got, d)
	return domain.ReplayGenerationStatus{State: domain.ReplayGenerationQueued, Position: 1}, true, nil
}

func (q *fakeGenQueueWire) DemandStatus(string, string) (domain.ReplayGenerationStatus, bool) {
	return domain.ReplayGenerationStatus{}, false
}

type fakeGenProbeWire struct{}

func (fakeGenProbeWire) ProbeReplayMatch(context.Context, string, string) (port.ReplayMatchProbeResult, error) {
	return port.ReplayMatchProbeResult{FullID: "0a0a0a0a-1-2-3-4", Known: true, FilmArchived: true}, nil
}

// La fabrique lie le service au profil du CHEMIN : la demande porte le xuid et le pseudo de ce profil, résolu par la
// fabrique du registre (la casse du slug n'est jamais supposée), et aucun autre.
func TestReplayGeneration_FabriqueLieLaDemandeAuProfilDuChemin(t *testing.T) {
	var resolved []string
	queue := &fakeGenQueueWire{}
	pdb := &duckdb.PlayerDB{XUID: "xuid-profil-de-la-page", Gamertag: "UnPseudo"}
	r := &ServiceRegistry{
		resolve: func(_ context.Context, slug string) (*duckdb.PlayerDB, error) {
			resolved = append(resolved, slug)
			return pdb, nil
		},
		hiCapabilities: games.CapabilityMap{games.CapFilmReplayArtifact: games.CapSupported},
	}
	if _, err := r.ReplayGeneration(context.Background(), "UnPseudo"); err != nil {
		t.Fatal(err)
	}
	if len(resolved) != 1 || resolved[0] != "UnPseudo" {
		t.Fatalf("slug résolu = %v, attendu le slug du chemin tel quel", resolved)
	}
	svc := r.replayGenerationFor(pdb, "UnPseudo", queue, fakeGenProbeWire{})
	if _, created, err := svc.RequestGeneration(context.Background(), "halo_infinite", "0a0a0a0a"); err != nil || !created {
		t.Fatalf("RequestGeneration: created=%v err=%v", created, err)
	}
	if len(queue.got) != 1 {
		t.Fatalf("demandes = %d", len(queue.got))
	}
	d := queue.got[0]
	if d.XUID != "xuid-profil-de-la-page" || d.Gamertag != "UnPseudo" || d.PlayerSlug != "UnPseudo" || d.MatchID != "0a0a0a0a-1-2-3-4" {
		t.Fatalf("demande = %+v", d)
	}
}

func TestReplayGeneration_FabriqueRendLErreurDeResolution(t *testing.T) {
	boom := errors.New("profil inconnu")
	r := &ServiceRegistry{resolve: func(context.Context, string) (*duckdb.PlayerDB, error) { return nil, boom }}
	if _, err := r.ReplayGeneration(context.Background(), "x"); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
}

type fakeAuthStoreWire struct {
	users map[string]*auth.UserTokens
	err   error
}

func (s fakeAuthStoreWire) Load(xuid string) (*auth.UserTokens, error) {
	if s.err != nil {
		return nil, s.err
	}
	u, ok := s.users[xuid]
	if !ok {
		return nil, auth.ErrUserTokensNotFound
	}
	return u, nil
}
func (fakeAuthStoreWire) UpdateOAuthRefreshToken(string, string) error { return nil }
func (fakeAuthStoreWire) ClearReauthRequired(string) error             { return nil }

// La présence d'un jeton est une lecture du magasin pour CE xuid : refresh token non vide et sans reconnexion requise.
func TestReplayTokenPresence(t *testing.T) {
	r := &ServiceRegistry{authStore: fakeAuthStoreWire{users: map[string]*auth.UserTokens{
		"avec":  {OAuthRefreshToken: "rt"},
		"vide":  {OAuthRefreshToken: "  "},
		"mort":  {OAuthRefreshToken: "rt-revoque", ReauthRequired: true},
		"autre": {OAuthRefreshToken: "rt-autre"},
	}}}
	for xuid, want := range map[string]bool{"avec": true, "vide": false, "mort": false, "absent": false, "": false} {
		if got := r.replayTokenPresence(xuid); got != want {
			t.Errorf("replayTokenPresence(%q) = %v, attendu %v", xuid, got, want)
		}
	}
	if (&ServiceRegistry{}).replayTokenPresence("avec") {
		t.Error("sans magasin, aucun jeton")
	}
	if (&ServiceRegistry{authStore: fakeAuthStoreWire{err: errors.New("illisible")}}).replayTokenPresence("avec") {
		t.Error("un magasin illisible se lit « pas de jeton »")
	}
}

// La revalidation d'une demande résout le profil de la demande (son slug, jamais un autre) et rend l'erreur de
// résolution enveloppée : la file clôt alors la demande en échec réessayable.
func TestReplayGeneration_RevalidationResoutLeProfilDeLaDemande(t *testing.T) {
	boom := errors.New("profil retiré")
	var resolved []string
	r := &ServiceRegistry{resolve: func(_ context.Context, slug string) (*duckdb.PlayerDB, error) {
		resolved = append(resolved, slug)
		return nil, boom
	}}
	_, err := r.revalidateReplayDemand(context.Background(), domain.ReplayGenerationDemand{
		TitleSlug: "halo_infinite", MatchID: "0a0a0a0a-1-2-3-4", PlayerSlug: "UnPseudo", XUID: "x",
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, attendu l'erreur de résolution", err)
	}
	if len(resolved) != 1 || resolved[0] != "UnPseudo" {
		t.Fatalf("slug résolu = %v, attendu celui de la demande", resolved)
	}
}

type fakeAnalysisProbesWire struct {
	out map[string]domain.AnalysisProbe
	err error
}

func (f fakeAnalysisProbesWire) LoadAnalysisProbes(context.Context, []string) (map[string]domain.AnalysisProbe, error) {
	return f.out, f.err
}

// Une lecture de l'indicateur « film absent » qui échoue se dit « lecture de l'indicateur ... », garde sa cause
// (errors.Is : une base occupée reste reconnaissable) et ne rend jamais un film absent.
func TestReadFilmAbsent_EchecDeLecture_LibelleEtCause(t *testing.T) {
	occupee := sharedprovider.ErrSwapTimeout
	absent, err := readFilmAbsent(context.Background(), fakeAnalysisProbesWire{err: occupee}, "m1")
	if err == nil || !errors.Is(err, occupee) {
		t.Fatalf("err = %v, attendu une erreur qui enveloppe la cause", err)
	}
	if !strings.HasPrefix(err.Error(), "lecture de l'indicateur de film absent du match: ") {
		t.Errorf("libellé = %q", err.Error())
	}
	if absent {
		t.Error("une lecture ratée ne doit jamais rendre un film absent")
	}
}

func TestReadFilmAbsent_LitLIndicateurDuMatch(t *testing.T) {
	probes := fakeAnalysisProbesWire{out: map[string]domain.AnalysisProbe{"m1": {FilmAbsent: true}, "m2": {}}}
	for id, want := range map[string]bool{"m1": true, "m2": false, "inconnu": false} {
		got, err := readFilmAbsent(context.Background(), probes, id)
		if err != nil || got != want {
			t.Errorf("readFilmAbsent(%q) = %v, %v ; attendu %v, nil", id, got, err, want)
		}
	}
}
