// Package handlers_test — setup_test.go : tests SetupHandler.
package handlers_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"levelup/go-api/internal/api/handlers"
	"levelup/go-api/internal/api/middleware"
	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/platform/jobs"
	session_platform "levelup/go-api/internal/platform/session"
	settings_platform "levelup/go-api/internal/platform/settings"
	"levelup/go-api/internal/platform/userstore"
)

// mockDirectory implémente port.PlayerDirectory pour les tests du SetupHandler.
// Seul Onboard porte un comportement : le handler ne consomme que lui (ADR 0035
// D4) — les trois méthodes de lecture sont là pour satisfaire le port.
type mockDirectory struct {
	playerKey string
	warnings  []string
	err       error
	lastReq   domain.OnboardRequest // capture la dernière demande reçue
}

func (m *mockDirectory) Onboard(_ context.Context, req domain.OnboardRequest) (domain.OnboardResult, error) {
	m.lastReq = req
	if m.err != nil {
		return domain.OnboardResult{}, m.err
	}
	return domain.OnboardResult{PlayerKey: m.playerKey, Warnings: m.warnings}, nil
}

func (m *mockDirectory) List(context.Context) (domain.AdminIdentitiesResponse, error) {
	return domain.AdminIdentitiesResponse{}, nil
}

func (m *mockDirectory) Get(context.Context, string) (domain.IdentityRecord, error) {
	return domain.IdentityRecord{}, nil
}

func (m *mockDirectory) Purge(context.Context, string, domain.PurgeOptions) (domain.PurgeReport, error) {
	return domain.PurgeReport{}, nil
}

func newSetupRouter(t *testing.T, provisionEnabled bool, directory *mockDirectory) *chi.Mux {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.AppConfig{
		RepoRoot:        dir,
		DBProfilesPath:  filepath.Join(dir, "db_profiles.json"),
		SessionDir:      filepath.Join(dir, "sessions"),
		AppSettingsPath: filepath.Join(dir, "app_settings.json"),
	}
	sessionStore := session_platform.NewStore(filepath.Join(dir, "sessions"), time.Hour, "test-secret-32-bytesXXXXXXXXXX")
	settingsStore := settings_platform.NewStore(cfg.AppSettingsPath)
	jobStore := jobs.NewStore(filepath.Join(dir, "jobs.json"))

	// Pré-configurer can_self_provision
	appCfg, _ := settingsStore.Load()
	appCfg.CanSelfProvision = provisionEnabled
	_ = settingsStore.Save(appCfg)

	h := handlers.NewSetupHandler(cfg, sessionStore, settingsStore, jobStore).WithDirectory(directory)

	r := chi.NewRouter()
	r.Use(middleware.WithSession(sessionStore, middleware.SecureCookiePolicy{}))
	h.Mount(r)
	return r
}

// TestSetupHandler_CreatePlayer_InstanceLocked : instance fermée → 403, même si
// can_self_provision=true (le verrou est cumulatif).
func TestSetupHandler_CreatePlayer_InstanceLocked(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.AppConfig{
		RepoRoot:        dir,
		DBProfilesPath:  filepath.Join(dir, "db_profiles.json"),
		SessionDir:      filepath.Join(dir, "sessions"),
		AppSettingsPath: filepath.Join(dir, "app_settings.json"),
		InstanceLocked:  true, // verrou forcé (env)
	}
	sessionStore := session_platform.NewStore(filepath.Join(dir, "sessions"), time.Hour, "test-secret-32-bytesXXXXXXXXXX")
	settingsStore := settings_platform.NewStore(cfg.AppSettingsPath)
	jobStore := jobs.NewStore(filepath.Join(dir, "jobs.json"))
	appCfg, _ := settingsStore.Load()
	appCfg.CanSelfProvision = true // provisioning activé mais instance verrouillée
	_ = settingsStore.Save(appCfg)

	h := handlers.NewSetupHandler(cfg, sessionStore, settingsStore, jobStore).
		WithDirectory(&mockDirectory{playerKey: "x"}).
		WithInstanceLock(func() bool { return true }) // résolveur injecté (ADR 0035 D5)
	r := chi.NewRouter()
	r.Use(middleware.WithSession(sessionStore, middleware.SecureCookiePolicy{}))
	h.Mount(r)

	body := `{"gamertag": "TestPlayer", "profile_mode": "manual"}`
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when instance locked, got %d: %s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("instance_locked")) {
		t.Errorf("expected code instance_locked, body: %s", w.Body.String())
	}
}

func TestSetupHandler_CreatePlayer_ProvisionDisabled(t *testing.T) {
	svc := &mockDirectory{playerKey: "test-player"}
	r := newSetupRouter(t, false, svc)

	body := `{"gamertag": "TestPlayer", "profile_mode": "manual"}`
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when provisioning disabled, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSetupHandler_CreatePlayer_InvalidBody(t *testing.T) {
	svc := &mockDirectory{playerKey: "test-player"}
	r := newSetupRouter(t, true, svc)

	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte("{bad")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestSetupHandler_CreatePlayer_EmptyGamertag(t *testing.T) {
	svc := &mockDirectory{playerKey: "test-player"}
	r := newSetupRouter(t, true, svc)

	body := `{"gamertag": "", "profile_mode": "manual"}`
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty gamertag, got %d: %s", w.Code, w.Body.String())
	}
}

// Onboarding multi-titre : le title_slug du body prime sur le titre du contexte
// et initial_max_matches est propagé à l'annuaire.
func TestSetupHandler_CreatePlayer_PrefersBodyTitleSlug(t *testing.T) {
	svc := &mockDirectory{playerKey: "TestPlayer"}
	r := newSetupRouter(t, true, svc)

	body := `{"gamertag":"TestPlayer","profile_mode":"manual","title_slug":"halo_5","initial_max_matches":42}`
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if svc.lastReq.TitleSlug != "halo_5" {
		t.Fatalf("title_slug du body devrait primer, reçu %q", svc.lastReq.TitleSlug)
	}
	if svc.lastReq.InitialMaxMatches != 42 {
		t.Fatalf("initial_max_matches devrait être propagé, reçu %d", svc.lastReq.InitialMaxMatches)
	}
}

// POST /setup/players passe par l'annuaire (ADR 0035 D4) : le contrat de réponse
// est inchangé — la clé de profil et les warnings viennent d'Onboard.
func TestSetupHandler_CreatePlayer_ViaAnnuaire(t *testing.T) {
	svc := &mockDirectory{playerKey: "TestPlayer", warnings: []string{"Dossier joueur non cree"}}
	r := newSetupRouter(t, true, svc)

	body := `{"gamertag":"TestPlayer","profile_mode":"manual","xuid":"123"}`
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("201 attendu, reçu %d : %s", w.Code, w.Body.String())
	}
	if svc.lastReq.Gamertag != "TestPlayer" || svc.lastReq.XUID != "123" {
		t.Errorf("la demande transmise à l'annuaire est incomplète : %+v", svc.lastReq)
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Dossier joueur non cree")) {
		t.Errorf("les warnings d'Onboard doivent être rendus : %s", w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte(`"player_slug":"TestPlayer"`)) {
		t.Errorf("la clé de profil rendue par Onboard doit être dans la réponse : %s", w.Body.String())
	}
}

// Annuaire non câblé : 503 typé, jamais un 201 qui ferait croire à un profil créé.
func TestSetupHandler_CreatePlayer_SansAnnuaire(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.AppConfig{
		RepoRoot:        dir,
		DBProfilesPath:  filepath.Join(dir, "db_profiles.json"),
		SessionDir:      filepath.Join(dir, "sessions"),
		AppSettingsPath: filepath.Join(dir, "app_settings.json"),
	}
	sessionStore := session_platform.NewStore(filepath.Join(dir, "sessions"), time.Hour, "test-secret-32-bytesXXXXXXXXXX")
	settingsStore := settings_platform.NewStore(cfg.AppSettingsPath)
	jobStore := jobs.NewStore(filepath.Join(dir, "jobs.json"))
	appCfg, _ := settingsStore.Load()
	appCfg.CanSelfProvision = true
	_ = settingsStore.Save(appCfg)

	h := handlers.NewSetupHandler(cfg, sessionStore, settingsStore, jobStore)
	r := chi.NewRouter()
	r.Use(middleware.WithSession(sessionStore, middleware.SecureCookiePolicy{}))
	h.Mount(r)

	body := `{"gamertag":"TestPlayer","profile_mode":"manual"}`
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("503 attendu sans annuaire, reçu %d : %s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("directory_unavailable")) {
		t.Errorf("code directory_unavailable attendu : %s", w.Body.String())
	}
}

func TestSetupHandler_CreatePlayer_XboxModeNoIdentity(t *testing.T) {
	svc := &mockDirectory{playerKey: "test-player"}
	r := newSetupRouter(t, true, svc)

	body := `{"gamertag": "TestPlayer", "profile_mode": "xbox"}`
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// xbox mode sans identité Halo liée → 409
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for xbox mode without identity, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSetupHandler_SmokeTest_Accepted(t *testing.T) {
	svc := &mockDirectory{}
	r := newSetupRouter(t, true, svc)

	req := httptest.NewRequest(http.MethodPost, "/setup/smoke-test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", w.Code, w.Body.String())
	}

	// Attendre la fin du goroutine SmokeTest (écriture jobs.json) avant cleanup Windows.
	time.Sleep(100 * time.Millisecond)
}

// ─── Droit de provisioning sur instance verrouillée (D3, 2026-09-15) ─────────
//
// Un invité arrivé par lien d'invitation doit pouvoir créer SON profil une fois,
// sur une instance pourtant fermée. Le droit est porté par le COMPTE
// (users.json), pas par la session : il survit à une déconnexion entre le login
// SSO et le Setup.

// lockedSetupRig monte un SetupHandler sur instance verrouillée, avec le user
// store câblé. Retourne le routeur, le store et le session store.
func lockedSetupRig(t *testing.T, svc *mockDirectory) (*chi.Mux, *userstore.Store, *session_platform.Store, *config.AppConfig) {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.AppConfig{
		RepoRoot:        dir,
		DBProfilesPath:  filepath.Join(dir, "db_profiles.json"),
		SessionDir:      filepath.Join(dir, "sessions"),
		AppSettingsPath: filepath.Join(dir, "app_settings.json"),
		InstanceLocked:  true,
	}
	sessionStore := session_platform.NewStore(filepath.Join(dir, "sessions"), time.Hour, "test-secret-32-bytesXXXXXXXXXX")
	settingsStore := settings_platform.NewStore(cfg.AppSettingsPath)
	jobStore := jobs.NewStore(filepath.Join(dir, "jobs.json"))
	appCfg, _ := settingsStore.Load()
	appCfg.CanSelfProvision = true
	_ = settingsStore.Save(appCfg)

	users := userstore.NewStore(filepath.Join(dir, "users.json"))
	h := handlers.NewSetupHandler(cfg, sessionStore, settingsStore, jobStore).
		WithDirectory(svc).
		WithInstanceLock(func() bool { return true }). // verrou env (cfg.InstanceLocked) resolu au cablage par authz.InstanceLocked
		WithProvisionGrant(users, users)

	r := chi.NewRouter()
	r.Use(middleware.WithSession(sessionStore, middleware.SecureCookiePolicy{}))
	h.Mount(r)
	return r, users, sessionStore, cfg
}

// guestSession crée un compte Xbox lié (avec ou sans droit) et sa session.
func guestSession(t *testing.T, users *userstore.Store, sessions *session_platform.Store,
	gamertag, xuid, grant string,
) *http.Cookie {
	t.Helper()
	user, err := users.CreateFromXbox(gamertag, xuid)
	if err != nil {
		t.Fatalf("CreateFromXbox: %v", err)
	}
	if grant != "" {
		if err := users.SetProvisionGrant(user.Username, grant); err != nil {
			t.Fatalf("SetProvisionGrant: %v", err)
		}
	}
	sess := sessions.New()
	sess.LinkedHaloIdentity = &domain.HaloIdentity{XUID: xuid, Gamertag: gamertag}
	username := user.Username
	sess.Username = &username
	if err := sessions.Save(sess); err != nil {
		t.Fatalf("save session: %v", err)
	}
	return &http.Cookie{Name: session_platform.CookieName, Value: sessions.SignCookie(sess.SessionID)}
}

func postCreatePlayer(t *testing.T, r *chi.Mux, cookie *http.Cookie, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Verrouillé + droit + aucun profil → 201, puis le droit est vidé : un second
// appel retombe sur le 403 instance_locked.
func TestSetupHandler_LockedWithGrant_CreatesOnceThenRefuses(t *testing.T) {
	svc := &mockDirectory{playerKey: "Guest"}
	r, users, sessions, _ := lockedSetupRig(t, svc)
	cookie := guestSession(t, users, sessions, "Guest", "guest-x", "INVITE1")

	body := `{"gamertag": "Guest", "profile_mode": "xbox", "xuid": "guest-x"}`
	if w := postCreatePlayer(t, r, cookie, body); w.Code != http.StatusCreated {
		t.Fatalf("1er appel = %d, want 201 (corps = %s)", w.Code, w.Body.String())
	}
	user, err := users.GetByXUID("guest-x")
	if err != nil {
		t.Fatalf("GetByXUID: %v", err)
	}
	if user.ProvisionGrant != "" {
		t.Errorf("provision_grant = %q après usage, want vide (droit non rejouable)", user.ProvisionGrant)
	}

	w := postCreatePlayer(t, r, cookie, body)
	if w.Code != http.StatusForbidden {
		t.Fatalf("2e appel = %d, want 403 (corps = %s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("instance_locked")) {
		t.Errorf("2e appel : code attendu instance_locked, corps = %s", w.Body.String())
	}
}

// Verrouillé + compte SANS droit → 403 instance_locked (le ratchet d'origine).
func TestSetupHandler_LockedWithoutGrant_Refused(t *testing.T) {
	svc := &mockDirectory{playerKey: "Guest"}
	r, users, sessions, _ := lockedSetupRig(t, svc)
	cookie := guestSession(t, users, sessions, "Guest", "guest-x", "")

	w := postCreatePlayer(t, r, cookie, `{"gamertag": "Guest", "profile_mode": "xbox", "xuid": "guest-x"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("= %d, want 403 (corps = %s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("instance_locked")) {
		t.Errorf("code attendu instance_locked, corps = %s", w.Body.String())
	}
}

// Verrouillé + droit MAIS le compte a déjà un profil → 403 : le droit vaut pour
// le PREMIER profil, pas pour un second.
func TestSetupHandler_LockedWithGrant_ExistingProfileRefused(t *testing.T) {
	svc := &mockDirectory{playerKey: "Guest"}
	r, users, sessions, cfg := lockedSetupRig(t, svc)
	cookie := guestSession(t, users, sessions, "Guest", "guest-x", "INVITE1")

	profiles := `{"version":"3.0","admin":"Guest","profiles":{"halo_infinite":{"Guest":` +
		`{"db_path":"data/x.duckdb","xuid":"guest-x","waypoint_player":"Guest"}}}}`
	if err := os.WriteFile(cfg.DBProfilesPath, []byte(profiles), 0o600); err != nil {
		t.Fatalf("écriture db_profiles: %v", err)
	}

	w := postCreatePlayer(t, r, cookie, `{"gamertag": "Guest", "profile_mode": "xbox", "xuid": "guest-x"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("= %d, want 403 (corps = %s)", w.Code, w.Body.String())
	}
}

// Verrouillé + droit MAIS gamertag d'autrui → 409 : le droit ne dispense pas du
// contrôle « xuid = identité liée », qui reste la vraie barrière.
func TestSetupHandler_LockedWithGrant_ForeignGamertagRefused(t *testing.T) {
	svc := &mockDirectory{playerKey: "Other"}
	r, users, sessions, _ := lockedSetupRig(t, svc)
	cookie := guestSession(t, users, sessions, "Guest", "guest-x", "INVITE1")

	w := postCreatePlayer(t, r, cookie, `{"gamertag": "Autrui", "profile_mode": "xbox", "xuid": "autrui-x"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("= %d, want 409 identity_mismatch (corps = %s)", w.Code, w.Body.String())
	}
}

// Constat P0 de revue (2026-09-16) : le droit de provisioning ne doit pas
// permettre de contourner le bloc d'identité en changeant profile_mode. Un
// invité qui envoie "azure_manual" avec un gamertag/xuid étrangers reçoit 409 et
// AUCUN profil n'est créé.
func TestSetupHandler_LockedWithGrant_NonXboxModeCannotSpoofIdentity(t *testing.T) {
	svc := &mockDirectory{playerKey: "Other"}
	r, users, sessions, _ := lockedSetupRig(t, svc)
	cookie := guestSession(t, users, sessions, "Guest", "guest-x", "INVITE1")

	w := postCreatePlayer(t, r, cookie, `{"gamertag": "Autrui", "profile_mode": "azure_manual", "xuid": "autrui-x"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("= %d, want 409 identity_mismatch (corps = %s)", w.Code, w.Body.String())
	}
	if svc.lastReq.Gamertag != "" {
		t.Fatalf("CreatePlayer appelé avec %+v : aucun profil ne doit être créé", svc.lastReq)
	}
	user, err := users.GetByXUID("guest-x")
	if err != nil {
		t.Fatalf("GetByXUID: %v", err)
	}
	if user.ProvisionGrant == "" {
		t.Errorf("le droit a été consommé alors que la création a été refusée")
	}
}

// Sur le chemin du droit, un xuid absent du corps est celui du porteur et le
// mode est forcé à xbox : le profil créé porte le xuid du compte (sinon la garde
// « déjà un profil » ne le retrouverait jamais et le droit serait rejouable).
func TestSetupHandler_LockedWithGrant_PinsIdentityToHolder(t *testing.T) {
	svc := &mockDirectory{playerKey: "Guest"}
	r, users, sessions, _ := lockedSetupRig(t, svc)
	cookie := guestSession(t, users, sessions, "Guest", "guest-x", "INVITE1")

	w := postCreatePlayer(t, r, cookie, `{"gamertag": "guest", "profile_mode": "azure_manual"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("= %d, want 201 (corps = %s)", w.Code, w.Body.String())
	}
	if svc.lastReq.XUID != "guest-x" || svc.lastReq.Gamertag != "guest" {
		t.Fatalf("demande transmise a l annuaire = %+v, want xuid guest-x (epingle au porteur) et gamertag guest", svc.lastReq)
	}
}

func postSetupPlayers(t *testing.T, r *chi.Mux, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/setup/players", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// history_limit valide : rangé sous sa forme canonique et relayé à l'annuaire avec la création.
func TestSetupHandler_CreatePlayer_HistoryLimitRelayee(t *testing.T) {
	svc := &mockDirectory{playerKey: "TestPlayer"}
	r := newSetupRouter(t, true, svc)

	w := postSetupPlayers(t, r, `{"gamertag":"TestPlayer","profile_mode":"manual","history_limit":{"kind":"last","matches":150}}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	got := svc.lastReq.HistoryLimit
	if got == nil || got.Kind != domain.HistoryLimitLast || got.Matches != 150 {
		t.Fatalf("limite relayée = %+v, want last/150", got)
	}
}

// Absence du champ : comportement inchangé, aucune limite relayée.
func TestSetupHandler_CreatePlayer_SansHistoryLimit(t *testing.T) {
	svc := &mockDirectory{playerKey: "TestPlayer"}
	r := newSetupRouter(t, true, svc)

	w := postSetupPlayers(t, r, `{"gamertag":"TestPlayer","profile_mode":"manual"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if svc.lastReq.HistoryLimit != nil {
		t.Fatalf("limite relayée = %+v, want nil", svc.lastReq.HistoryLimit)
	}
}

// Limite refusée par la validation du PATCH …/history-limit : 400 clair et aucune création.
func TestSetupHandler_CreatePlayer_HistoryLimitInvalide(t *testing.T) {
	for name, limit := range map[string]string{
		"genre inconnu":        `{"kind":"nope"}`,
		"last sans nombre":     `{"kind":"last"}`,
		"last hors bornes":     `{"kind":"last","matches":999999}`,
		"since mal formee":     `{"kind":"since","since":"hier"}`,
		"all avec un nombre":   `{"kind":"all","matches":5}`,
		"since dans le futur":  `{"kind":"since","since":"2999-01-01"}`,
		"last avec une date":   `{"kind":"last","matches":5,"since":"2026-01-01"}`,
		"since avec un nombre": `{"kind":"since","since":"2026-01-01","matches":5}`,
	} {
		t.Run(name, func(t *testing.T) {
			svc := &mockDirectory{playerKey: "TestPlayer"}
			r := newSetupRouter(t, true, svc)

			w := postSetupPlayers(t, r, `{"gamertag":"TestPlayer","profile_mode":"manual","history_limit":`+limit+`}`)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
			}
			if !bytes.Contains(w.Body.Bytes(), []byte("history_limit_invalid")) {
				t.Errorf("code history_limit_invalid attendu, body: %s", w.Body.String())
			}
			if svc.lastReq.Gamertag != "" {
				t.Errorf("Onboard appelé malgré le refus : %+v", svc.lastReq)
			}
		})
	}
}

// Suivre un coéquipier (keep_current_player) crée son profil sans changer le joueur courant de la
// session ; sans ce champ, le joueur créé devient le joueur courant (première mise en place).
func TestSetupHandler_CreatePlayer_KeepCurrentPlayer(t *testing.T) {
	for _, tc := range []struct{ name, extra, want string }{
		{"coéquipier à suivre", `,"keep_current_player":true`, "Owner"},
		{"première mise en place", "", "Friend"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, users, sessions, _ := lockedSetupRig(t, &mockDirectory{playerKey: "Friend"})
			cookie := guestSession(t, users, sessions, "Friend", "friend-x", "INVITE1")
			id := sessions.UnsignCookie(cookie.Value)
			sess := sessions.Load(context.Background(), id)
			owner := "Owner"
			sess.CurrentPlayerSlug = &owner
			if err := sessions.Save(sess); err != nil {
				t.Fatalf("save session: %v", err)
			}
			w := postCreatePlayer(t, r, cookie, `{"gamertag":"Friend","xuid":"friend-x"`+tc.extra+`}`)
			if w.Code != http.StatusCreated {
				t.Fatalf("201 attendu, reçu %d : %s", w.Code, w.Body.String())
			}
			got := sessions.Load(context.Background(), id)
			if got == nil || got.CurrentPlayerSlug == nil || *got.CurrentPlayerSlug != tc.want {
				t.Fatalf("joueur courant = %+v, attendu %q", got, tc.want)
			}
		})
	}
}

// authRig monte un SetupHandler au mode d'authentification donné, avec auto-provisioning
// coupé et instance verrouillée : seule la qualité d'administrateur peut ouvrir la création.
func authRig(t *testing.T, authMode string, svc *mockDirectory) (*chi.Mux, *userstore.Store, *session_platform.Store) {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.AppConfig{
		RepoRoot:        dir,
		DBProfilesPath:  filepath.Join(dir, "db_profiles.json"),
		SessionDir:      filepath.Join(dir, "sessions"),
		AppSettingsPath: filepath.Join(dir, "app_settings.json"),
		AuthMode:        authMode,
		InstanceLocked:  true,
	}
	sessionStore := session_platform.NewStore(filepath.Join(dir, "sessions"), time.Hour, "test-secret-32-bytesXXXXXXXXXX")
	settingsStore := settings_platform.NewStore(cfg.AppSettingsPath)
	jobStore := jobs.NewStore(filepath.Join(dir, "jobs.json"))
	appCfg, _ := settingsStore.Load()
	appCfg.CanSelfProvision = false
	_ = settingsStore.Save(appCfg)

	users := userstore.NewStore(filepath.Join(dir, "users.json"))
	h := handlers.NewSetupHandler(cfg, sessionStore, settingsStore, jobStore).
		WithDirectory(svc).
		WithInstanceLock(func() bool { return true }).
		WithProvisionGrant(users, users)
	r := chi.NewRouter()
	r.Use(middleware.WithSession(sessionStore, middleware.SecureCookiePolicy{}))
	h.Mount(r)
	return r, users, sessionStore
}

// Authentification coupée (none, desktop) : l'unique utilisateur administre d'office, comme
// /bootstrap le publie (is_admin) ; la création passe malgré can_self_provision=false et le
// verrou, pour un xuid quelconque (pas d'épinglage à une identité liée).
func TestSetupHandler_CreatePlayer_AuthCoupee_AdminLocal(t *testing.T) {
	for _, mode := range []string{"none", "desktop"} {
		t.Run(mode, func(t *testing.T) {
			svc := &mockDirectory{playerKey: "Ami"}
			r, _, _ := authRig(t, mode, svc)
			w := postCreatePlayer(t, r, nil, `{"gamertag": "Ami", "profile_mode": "manual", "xuid": "xuid-quelconque"}`)
			if w.Code != http.StatusCreated {
				t.Fatalf("= %d, want 201 (corps = %s)", w.Code, w.Body.String())
			}
			if svc.lastReq.XUID != "xuid-quelconque" || !svc.lastReq.ActorIsAdmin {
				t.Errorf("demande d'annuaire = %+v, want xuid-quelconque et ActorIsAdmin", svc.lastReq)
			}
		})
	}
}

// Authentification active : un non-admin reste refusé (403), un admin passe.
func TestSetupHandler_CreatePlayer_AuthActive_RoleDecide(t *testing.T) {
	svc := &mockDirectory{playerKey: "Ami"}
	r, users, sessions := authRig(t, "password", svc)

	cookie := guestSession(t, users, sessions, "Guest", "guest-x", "")
	w := postCreatePlayer(t, r, cookie, `{"gamertag": "Ami", "profile_mode": "manual", "xuid": "autre"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("non-admin = %d, want 403 (corps = %s)", w.Code, w.Body.String())
	}

	adminCookie := guestSession(t, users, sessions, "Boss", "boss-x", "")
	boss, err := users.GetByXUID("boss-x")
	if err != nil {
		t.Fatalf("GetByXUID: %v", err)
	}
	if err := users.SetRole(boss.Username, domain.RoleAdmin); err != nil {
		t.Fatalf("SetRole: %v", err)
	}
	w = postCreatePlayer(t, r, adminCookie, `{"gamertag": "Ami", "profile_mode": "manual", "xuid": "autre"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("admin = %d, want 201 (corps = %s)", w.Code, w.Body.String())
	}
}
