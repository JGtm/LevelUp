package playerdirectory

import (
	"context"
	"errors"
	"testing"

	"levelup/go-api/internal/domain"
)

// ─── Doubles d'écriture ──────────────────────────────────────────────────────

// fakeCreator : le créateur de profil. Il note le gamertag créé dans `créés`,
// ce qui sert au test d'ORDRE (le watcher n'ouvre sa porte que si le profil y
// figure déjà) — la contrainte que la porte profil du daemon impose réellement.
type fakeCreator struct {
	key      string
	warnings []string
	err      error
	calls    int
	lastReq  domain.CreatePlayerProfileRequest
	created  map[string]bool
}

func newFakeCreator(key string) *fakeCreator {
	return &fakeCreator{key: key, created: map[string]bool{}}
}

func (f *fakeCreator) CreatePlayer(req domain.CreatePlayerProfileRequest) (string, []string, error) {
	f.calls++
	f.lastReq = req
	if f.err != nil {
		return "", nil, f.err
	}
	f.created[req.TitleSlug+"/"+req.Gamertag] = true
	return f.key, f.warnings, nil
}

// fakeWatcher : le daemon. `gate` reproduit la porte « profil suivi » de
// watcher.Daemon.AddPlayer (ADR 0035 D3) : elle refuse tant que le profil
// n'existe pas.
type fakeWatcher struct {
	running bool
	err     error
	gate    func(p domain.PlayerSummary) bool
	calls   int
	last    domain.PlayerSummary
}

func (f *fakeWatcher) IsRunning() bool { return f.running }

func (f *fakeWatcher) AddPlayer(_ context.Context, p domain.PlayerSummary) error {
	f.calls++
	f.last = p
	if f.gate != nil && !f.gate(p) {
		return errors.New("watcher_daemon: joueur sans profil suivi")
	}
	return f.err
}

func onboardRequest() domain.OnboardRequest {
	return domain.OnboardRequest{
		TitleSlug:         testTitle,
		Gamertag:          "Spartan",
		XUID:              "111",
		InitialMaxMatches: 42,
		ActorUsername:     "admin",
	}
}

// ─── Tests ───────────────────────────────────────────────────────────────────

// Le chemin nominal : profil créé, watcher notifié, résultat complet.
func TestOnboard_ProfilCreeEtWatcherNotifie(t *testing.T) {
	creator := newFakeCreator("Spartan")
	creator.warnings = []string{"dossier deja present"}
	watcher := &fakeWatcher{running: true}
	d := newTestDirectory(t, Deps{
		Profiles: &fakeProfiles{},
		FS:       &fakeFS{dbs: map[string]bool{testTitle + "/Spartan": true}},
		Creator:  creator,
		Watcher:  watcher,
	})

	res, err := d.Onboard(context.Background(), onboardRequest())
	if err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if res.PlayerKey != "Spartan" {
		t.Errorf("PlayerKey = %q, attendu \"Spartan\"", res.PlayerKey)
	}
	if !res.WatcherNotified {
		t.Error("WatcherNotified devrait etre vrai quand le daemon tourne")
	}
	if !res.DBCreated {
		t.Error("DBCreated devrait refleter le temoin disque")
	}
	if res.DBPath != testTitle+"/Spartan/stats.duckdb" {
		t.Errorf("DBPath = %q", res.DBPath)
	}
	if len(res.Warnings) != 1 {
		t.Errorf("les warnings du createur doivent remonter, recu %v", res.Warnings)
	}
	if creator.lastReq.InitialMaxMatches != 42 || creator.lastReq.XUID != "111" {
		t.Errorf("la demande n'a pas ete transmise telle quelle : %+v", creator.lastReq)
	}
	if watcher.last.SyncEnabled != true || watcher.last.TitleSlug != testTitle {
		t.Errorf("le joueur passe au watcher est incomplet : %+v", watcher.last)
	}
}

// L'ORDRE est la raison d'être de ce chemin unique : la porte profil du daemon
// lit db_profiles.json, donc notifier avant d'avoir créé le profil se solderait
// par un refus. Ce test échoue si l'ordre s'inverse un jour.
func TestOnboard_ProfilAvantWatcher(t *testing.T) {
	creator := newFakeCreator("Spartan")
	watcher := &fakeWatcher{running: true}
	watcher.gate = func(p domain.PlayerSummary) bool {
		return creator.created[p.TitleSlug+"/"+p.Gamertag]
	}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Watcher: watcher})

	res, err := d.Onboard(context.Background(), onboardRequest())
	if err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if !res.WatcherNotified {
		t.Fatal("la porte profil a refuse : le watcher a ete notifie AVANT la creation du profil")
	}
}

// Daemon arrêté : pas de notification, pas d'erreur — `initPlayers` reprendra le
// joueur au prochain démarrage.
func TestOnboard_DaemonArrete(t *testing.T) {
	creator := newFakeCreator("Spartan")
	watcher := &fakeWatcher{running: false}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Watcher: watcher})

	res, err := d.Onboard(context.Background(), onboardRequest())
	if err != nil {
		t.Fatalf("un daemon arrete n'est pas une erreur de mise en place : %v", err)
	}
	if res.WatcherNotified {
		t.Error("WatcherNotified devrait etre faux")
	}
	if watcher.calls != 0 {
		t.Errorf("AddPlayer ne doit pas etre appele, %d appels", watcher.calls)
	}
	if creator.calls != 1 {
		t.Errorf("le profil doit etre cree quand meme, %d appels", creator.calls)
	}
}

// Notification en échec : le profil reste la vérité, l'erreur n'est pas propagée.
func TestOnboard_EchecNotificationNonPropage(t *testing.T) {
	creator := newFakeCreator("Spartan")
	watcher := &fakeWatcher{running: true, err: errors.New("poller indisponible")}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Watcher: watcher})

	res, err := d.Onboard(context.Background(), onboardRequest())
	if err != nil {
		t.Fatalf("un echec de notification ne doit pas faire echouer Onboard : %v", err)
	}
	if res.WatcherNotified {
		t.Error("WatcherNotified devrait etre faux apres un echec d'AddPlayer")
	}
	if res.PlayerKey != "Spartan" {
		t.Errorf("le profil cree doit etre rendu, PlayerKey = %q", res.PlayerKey)
	}
}

// Création en échec : erreur propagée, watcher jamais appelé.
func TestOnboard_CreationEchoue(t *testing.T) {
	creator := newFakeCreator("Spartan")
	creator.err = errors.New("disque plein")
	watcher := &fakeWatcher{running: true}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Watcher: watcher})

	if _, err := d.Onboard(context.Background(), onboardRequest()); err == nil {
		t.Fatal("erreur attendue")
	}
	if watcher.calls != 0 {
		t.Errorf("AddPlayer ne doit pas etre appele sans profil, %d appels", watcher.calls)
	}
}

// Pas de watcher dans ce process (CLI) : le profil suffit.
func TestOnboard_SansWatcher(t *testing.T) {
	creator := newFakeCreator("Spartan")
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator})

	res, err := d.Onboard(context.Background(), onboardRequest())
	if err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if res.WatcherNotified {
		t.Error("sans watcher, WatcherNotified doit etre faux")
	}
}

// Profil manuel (aucune identité Xbox) : le watcher suit PAR xuid, il n'y a donc
// rien à suivre — cas normal, pas une panne, donc pas d'appel du tout.
func TestOnboard_SansXUIDPasDeSuiviLive(t *testing.T) {
	creator := newFakeCreator("Spartan")
	watcher := &fakeWatcher{running: true}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Watcher: watcher})

	req := onboardRequest()
	req.XUID = ""
	res, err := d.Onboard(context.Background(), req)
	if err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if res.WatcherNotified || watcher.calls != 0 {
		t.Errorf("aucun suivi live sans xuid (notifie=%v, appels=%d)", res.WatcherNotified, watcher.calls)
	}
}

// Titre absent de la demande : normalisé sur le titre par défaut AVANT d'écrire
// le profil — un titre vide serait lu « tous les titres » par le chargeur.
func TestOnboard_TitreVideNormalise(t *testing.T) {
	creator := newFakeCreator("Spartan")
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator})

	req := onboardRequest()
	req.TitleSlug = ""
	if _, err := d.Onboard(context.Background(), req); err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if creator.lastReq.TitleSlug != testTitle {
		t.Errorf("titre normalise attendu %q, recu %q", testTitle, creator.lastReq.TitleSlug)
	}
}

// Sans créateur câblé, Onboard refuse franchement : rendre un succès sans profil
// serait reproduire l'état exact du 2026-07-23.
func TestOnboard_SansCreateur(t *testing.T) {
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}})

	_, err := d.Onboard(context.Background(), onboardRequest())
	if !errors.Is(err, ErrOnboardNoCreator) {
		t.Fatalf("ErrOnboardNoCreator attendue, recu %v", err)
	}
}

// Gamertag vide : refus avant toute écriture.
func TestOnboard_GamertagVide(t *testing.T) {
	creator := newFakeCreator("Spartan")
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator})

	req := onboardRequest()
	req.Gamertag = "   "
	_, err := d.Onboard(context.Background(), req)
	if !errors.Is(err, ErrOnboardInvalidGamertag) {
		t.Fatalf("ErrOnboardInvalidGamertag attendue, recu %v", err)
	}
	if creator.calls != 0 {
		t.Errorf("aucune ecriture ne doit avoir lieu, %d appels", creator.calls)
	}
}

// TestOnboard_XUIDChangeOnlyForAdmin : seul un admin peut changer le xuid d'un profil
// existant ; le droit est transmis au créateur, jamais présumé.
func TestOnboard_XUIDChangeOnlyForAdmin(t *testing.T) {
	for _, admin := range []bool{false, true} {
		creator := newFakeCreator("Spartan")
		d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator})
		req := onboardRequest()
		req.ActorIsAdmin = admin
		if _, err := d.Onboard(context.Background(), req); err != nil {
			t.Fatalf("Onboard: %v", err)
		}
		if creator.lastReq.AllowXUIDChange != admin {
			t.Fatalf("admin=%v : AllowXUIDChange=%v", admin, creator.lastReq.AllowXUIDChange)
		}
	}
}

// fakeSeeder : le rejeu des jetons en attente. Il note si le profil existait déjà
// et si le watcher avait déjà été notifié au moment du rejeu.
type fakeSeeder struct {
	xuids         []string
	creator       *fakeCreator
	watcher       *fakeWatcher
	profileExists bool
	watcherCalled bool
	// seeds : des jetons en attente ont été écrits (le rappel d'écriture a lancé le cycle).
	seeds bool
}

func (f *fakeSeeder) SeedCredentials(_ context.Context, xuid string) bool {
	f.xuids = append(f.xuids, xuid)
	f.profileExists = len(f.creator.created) > 0
	f.watcherCalled = f.watcher != nil && f.watcher.calls > 0
	return f.seeds
}

// Les jetons d'une connexion antérieure au profil sont rejoués APRÈS la création du
// profil et AVANT le suivi live (le watcher les lit).
func TestOnboard_RejoueLesJetonsEnAttenteEntreProfilEtWatcher(t *testing.T) {
	creator := newFakeCreator("Spartan")
	watcher := &fakeWatcher{running: true}
	seeder := &fakeSeeder{creator: creator, watcher: watcher}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Watcher: watcher, Credentials: seeder})

	if _, err := d.Onboard(context.Background(), onboardRequest()); err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if len(seeder.xuids) != 1 || seeder.xuids[0] != "111" {
		t.Fatalf("rejeu attendu pour le xuid 111, reçu %v", seeder.xuids)
	}
	if !seeder.profileExists {
		t.Error("les jetons doivent être rejoués APRÈS la création du profil")
	}
	if seeder.watcherCalled {
		t.Error("les jetons doivent être rejoués AVANT la notification du watcher")
	}
}

// Création échouée : aucun jeton n'est écrit pour un profil qui n'existe pas.
func TestOnboard_CreationEchoueeNeRejouePas(t *testing.T) {
	creator := newFakeCreator("Spartan")
	creator.err = errors.New("boom")
	seeder := &fakeSeeder{creator: creator}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Credentials: seeder})

	if _, err := d.Onboard(context.Background(), onboardRequest()); err == nil {
		t.Fatal("la création échouée doit remonter")
	}
	if len(seeder.xuids) != 0 {
		t.Errorf("aucun rejeu sans profil créé, reçu %v", seeder.xuids)
	}
}

// Profil manuel sans xuid : rien à rejouer (le magasin est indexé par xuid).
func TestOnboard_SansXUIDNeRejouePas(t *testing.T) {
	creator := newFakeCreator("Spartan")
	seeder := &fakeSeeder{creator: creator}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Credentials: seeder})

	req := onboardRequest()
	req.XUID = ""
	if _, err := d.Onboard(context.Background(), req); err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if len(seeder.xuids) != 0 {
		t.Errorf("aucun rejeu sans xuid, reçu %v", seeder.xuids)
	}
}

// La limite d'historique de la demande part dans la requête de création du profil (même écriture que
// le profil, donc avant SeedCredentials et le premier cycle de synchronisation) ; sans limite, la
// requête n'en porte pas.
func TestOnboard_RelaieLaLimiteDHistorique(t *testing.T) {
	creator := newFakeCreator("Joueur")
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, FS: &fakeFS{}, Creator: creator})

	limit := &domain.HistoryLimit{Kind: domain.HistoryLimitLast, Matches: 40}
	req := onboardRequest()
	req.HistoryLimit = limit
	if _, err := d.Onboard(context.Background(), req); err != nil {
		t.Fatalf("Onboard: %v", err)
	}
	if got := creator.lastReq.HistoryLimit; got == nil || *got != *limit {
		t.Fatalf("limite transmise = %+v, want %+v", got, limit)
	}

	if _, err := d.Onboard(context.Background(), onboardRequest()); err != nil {
		t.Fatalf("Onboard sans limite: %v", err)
	}
	if creator.lastReq.HistoryLimit != nil {
		t.Fatalf("limite transmise sans demande : %+v", creator.lastReq.HistoryLimit)
	}
}

// fakeCycle : le lanceur du cycle de synchronisation.
type fakeCycle struct {
	calls         int
	profileExists func() bool
	existedAtCall []bool
}

func (f *fakeCycle) RelaunchCycle(context.Context) {
	f.calls++
	if f.profileExists != nil {
		f.existedAtCall = append(f.existedAtCall, f.profileExists())
	}
}

// Deux jeux choisis au premier lancement : la première création écrit les jetons en attente et son rappel lance
// le cycle ; la seconde n'a plus rien à écrire, elle relance donc le cycle elle-même, sinon le cycle lancé par la
// première (qui a pu lister les profils avant la seconde création) ne verrait jamais le second profil.
func TestOnboard_SecondeCreationRelanceLeCycle(t *testing.T) {
	creator := newFakeCreator("Spartan")
	seeder := &fakeSeeder{creator: creator, seeds: true}
	cycle := &fakeCycle{profileExists: func() bool { return len(creator.created) > 0 }}
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Credentials: seeder, Cycle: cycle})

	req := onboardRequest()
	if _, err := d.Onboard(context.Background(), req); err != nil {
		t.Fatalf("première création : %v", err)
	}
	if cycle.calls != 0 {
		t.Fatalf("première création : %d relance(s) du cycle, attendu 0 (le rappel d'écriture des jetons l'a déjà lancé)", cycle.calls)
	}

	seeder.seeds = false // les jetons ont été écrits à la première création : rien en attente
	req.TitleSlug = "titre_b"
	if _, err := d.Onboard(context.Background(), req); err != nil {
		t.Fatalf("seconde création : %v", err)
	}
	if cycle.calls != 1 {
		t.Fatalf("seconde création : %d relance(s) du cycle, attendu 1", cycle.calls)
	}
	if !cycle.existedAtCall[0] {
		t.Error("le cycle doit être relancé APRÈS la création du profil (sinon il ne le verrait pas)")
	}
}

// Rien à relancer sans profil créé, ni sans identité Xbox (pas de jeton possible), ni sans lanceur câblé (CLI).
func TestOnboard_PasDeRelanceSansProfilNiXUIDNiLanceur(t *testing.T) {
	creator := newFakeCreator("Spartan")
	cycle := &fakeCycle{}

	creator.err = errors.New("boom")
	d := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator, Cycle: cycle})
	if _, err := d.Onboard(context.Background(), onboardRequest()); err == nil {
		t.Fatal("la création échouée doit remonter")
	}
	creator.err = nil

	req := onboardRequest()
	req.XUID = ""
	if _, err := d.Onboard(context.Background(), req); err != nil {
		t.Fatalf("profil sans xuid : %v", err)
	}
	if cycle.calls != 0 {
		t.Fatalf("%d relance(s) du cycle sans profil créé ou sans xuid, attendu 0", cycle.calls)
	}

	sans := newTestDirectory(t, Deps{Profiles: &fakeProfiles{}, Creator: creator})
	if _, err := sans.Onboard(context.Background(), onboardRequest()); err != nil {
		t.Fatalf("sans lanceur : %v", err)
	}
}
