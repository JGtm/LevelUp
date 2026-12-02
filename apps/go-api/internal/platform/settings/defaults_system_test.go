package settings_test

import (
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/platform/settings"
)

var systemLocaleTokyo = config.SystemLocale{Timezone: "Asia/Tokyo", Lang: "en"}

// TestLoad_SystemDefaults_AbsentKeys : fichier muet sur la langue et le fuseau, ou absent : ce
// que le système désigne sert de défaut.
func TestLoad_SystemDefaults_AbsentKeys(t *testing.T) {
	muet := writeSettings(t, map[string]any{"show_records": true})
	absent := filepath.Join(t.TempDir(), "app_settings.json")
	for name, path := range map[string]string{"fichier muet": muet, "fichier absent": absent} {
		t.Run(name, func(t *testing.T) {
			cfg, err := settings.NewStore(path).WithSystemDefaults(systemLocaleTokyo).Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Lang != "en" || cfg.UserTimezone != "Asia/Tokyo" {
				t.Errorf("Lang=%q UserTimezone=%q ; attendu en / Asia/Tokyo", cfg.Lang, cfg.UserTimezone)
			}
		})
	}
}

// TestLoad_SystemDefaults_ExplicitValuesWin : une valeur déjà écrite n'est jamais remplacée, et le
// fichier n'est pas réécrit.
func TestLoad_SystemDefaults_ExplicitValuesWin(t *testing.T) {
	path := writeSettings(t, map[string]any{"lang": "fr", "user_timezone": "Europe/Paris"})
	before, _ := os.ReadFile(path)
	cfg, err := settings.NewStore(path).WithSystemDefaults(systemLocaleTokyo).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Lang != "fr" || cfg.UserTimezone != "Europe/Paris" {
		t.Errorf("Lang=%q UserTimezone=%q ; les valeurs écrites gagnent", cfg.Lang, cfg.UserTimezone)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Error("le chargement ne doit pas réécrire le fichier")
	}
}

// TestLoad_SystemDefaults_ZeroValueKeepsHistoricalDefaults : sans fuseau ni langue du système
// (hors profil desktop, ou langue non prise en charge), les défauts historiques s'appliquent.
func TestLoad_SystemDefaults_ZeroValueKeepsHistoricalDefaults(t *testing.T) {
	path := writeSettings(t, map[string]any{"show_records": true})
	for name, store := range map[string]*settings.Store{
		"sans réglage": settings.NewStore(path),
		"valeur zéro":  settings.NewStore(path).WithSystemDefaults(config.SystemLocale{}),
		"fuseau seul":  settings.NewStore(path).WithSystemDefaults(config.SystemLocale{Timezone: "Asia/Tokyo"}),
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := store.Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Lang != "en" {
				t.Errorf("Lang=%q ; le défaut historique est en", cfg.Lang)
			}
			wantTZ := "Europe/Paris"
			if name == "fuseau seul" {
				wantTZ = "Asia/Tokyo"
			}
			if cfg.UserTimezone != wantTZ {
				t.Errorf("UserTimezone=%q ; attendu %q", cfg.UserTimezone, wantTZ)
			}
		})
	}
}

// TestLoad_SystemDefaults_EmptyKeyIsAbsent : une clé vide vaut absente (règle config.DeclaredString,
// la même que pour la configuration et /bootstrap) : le système sert de défaut, sinon le défaut
// historique, jamais une chaîne vide.
func TestLoad_SystemDefaults_EmptyKeyIsAbsent(t *testing.T) {
	path := writeSettings(t, map[string]any{"lang": "", "user_timezone": ""})
	for name, tc := range map[string]struct {
		store    *settings.Store
		wantLang string
		wantTZ   string
	}{
		"avec le système": {settings.NewStore(path).WithSystemDefaults(systemLocaleTokyo), "en", "Asia/Tokyo"},
		"sans le système": {settings.NewStore(path), "en", "Europe/Paris"},
		"langue inconnue": {settings.NewStore(path).WithSystemDefaults(config.SystemLocale{Timezone: "Asia/Tokyo"}), "en", "Asia/Tokyo"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := tc.store.Load()
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.Lang != tc.wantLang || cfg.UserTimezone != tc.wantTZ {
				t.Errorf("Lang=%q UserTimezone=%q ; attendu %q / %q", cfg.Lang, cfg.UserTimezone, tc.wantLang, tc.wantTZ)
			}
		})
	}
}

// TestLoad_AutoSyncDefault : la synchronisation automatique est active par défaut sous la capacité
// (clé absente ou fichier absent) ; une valeur écrite, true ou false, gagne et le fichier n'est pas réécrit.
func TestLoad_AutoSyncDefault(t *testing.T) {
	muet := writeSettings(t, map[string]any{"show_records": true})
	absent := filepath.Join(t.TempDir(), "app_settings.json")
	for name, path := range map[string]string{"fichier muet": muet, "fichier absent": absent} {
		t.Run(name, func(t *testing.T) {
			cfg, err := settings.NewStore(path).WithAutoSyncDefault(true).Load()
			if err != nil || !cfg.SpnkrAutoSyncEnabled {
				t.Fatalf("clé absente sous la capacité : actif attendu (err=%v)", err)
			}
			cfg, err = settings.NewStore(path).Load()
			if err != nil || cfg.SpnkrAutoSyncEnabled {
				t.Fatalf("sans la capacité : coupé attendu (err=%v)", err)
			}
		})
	}
	coupe := writeSettings(t, map[string]any{"spnkr_auto_sync_enabled": false})
	before, _ := os.ReadFile(coupe)
	cfg, err := settings.NewStore(coupe).WithAutoSyncDefault(true).Load()
	if err != nil || cfg.SpnkrAutoSyncEnabled {
		t.Fatalf("valeur écrite false : elle gagne (err=%v)", err)
	}
	if after, _ := os.ReadFile(coupe); string(after) != string(before) {
		t.Error("le chargement ne doit pas réécrire le fichier")
	}
}

// TestLoad_ArchiveFilmsDefault : « archiver les films » vaut oui par défaut, sauf sous un profil
// qui ne le veut pas (site hébergé : WithArchiveFilmsDefault(false)). Une valeur écrite gagne dans
// les deux sens, le fichier n'est pas réécrit, et sans archive la rétention reste illimitée.
func TestLoad_ArchiveFilmsDefault(t *testing.T) {
	muet := writeSettings(t, map[string]any{"show_records": true})
	absent := filepath.Join(t.TempDir(), "app_settings.json")
	for name, path := range map[string]string{"fichier muet": muet, "fichier absent": absent} {
		t.Run(name, func(t *testing.T) {
			cfg, err := settings.NewStore(path).Load()
			if err != nil || !cfg.ArchiveFilms {
				t.Fatalf("sans profil : archive attendue (err=%v)", err)
			}
			cfg, err = settings.NewStore(path).WithArchiveFilmsDefault(true).Load()
			if err != nil || !cfg.ArchiveFilms {
				t.Fatalf("profil qui archive : archive attendue (err=%v)", err)
			}
			cfg, err = settings.NewStore(path).WithArchiveFilmsDefault(false).Load()
			if err != nil || cfg.ArchiveFilms {
				t.Fatalf("profil qui n'archive pas : pas d'archive attendue (err=%v)", err)
			}
		})
	}
	garde := writeSettings(t, map[string]any{"archive_films": true})
	before, _ := os.ReadFile(garde)
	cfg, err := settings.NewStore(garde).WithArchiveFilmsDefault(false).Load()
	if err != nil || !cfg.ArchiveFilms {
		t.Fatalf("valeur écrite true : elle gagne (err=%v)", err)
	}
	if after, _ := os.ReadFile(garde); string(after) != string(before) {
		t.Error("le chargement ne doit pas réécrire le fichier")
	}
	coupe := writeSettings(t, map[string]any{"archive_films": false})
	cfg, err = settings.NewStore(coupe).WithArchiveFilmsDefault(true).Load()
	if err != nil || cfg.ArchiveFilms {
		t.Fatalf("valeur écrite false : elle gagne (err=%v)", err)
	}
	// Défaut coupé et rétention finie déjà écrite : la rétention est repliée sur illimitée.
	fini := writeSettings(t, map[string]any{"replay_retention_months": 6})
	cfg, err = settings.NewStore(fini).WithArchiveFilmsDefault(false).Load()
	if err != nil || cfg.ArchiveFilms || cfg.ReplayRetentionMonths != 0 {
		t.Fatalf("défaut coupé + rétention finie : archive=%v rétention=%d (err=%v), attendu coupé et 0",
			cfg.ArchiveFilms, cfg.ReplayRetentionMonths, err)
	}
}

// TestLoad_PresenceWatchDefault : le suivi de présence est actif par défaut sous la capacité (clé absente
// ou fichier absent), coupé sans elle ; une valeur écrite false gagne et le fichier n'est pas réécrit.
func TestLoad_PresenceWatchDefault(t *testing.T) {
	muet := writeSettings(t, map[string]any{"show_records": true})
	absent := filepath.Join(t.TempDir(), "app_settings.json")
	for name, path := range map[string]string{"fichier muet": muet, "fichier absent": absent} {
		t.Run(name, func(t *testing.T) {
			cfg, err := settings.NewStore(path).WithPresenceWatchDefault(true).Load()
			if err != nil || !cfg.WatcherPresenceEnabled {
				t.Fatalf("clé absente sous la capacité : actif attendu (err=%v)", err)
			}
			cfg, err = settings.NewStore(path).Load()
			if err != nil || cfg.WatcherPresenceEnabled {
				t.Fatalf("sans la capacité : coupé attendu (err=%v)", err)
			}
		})
	}
	coupe := writeSettings(t, map[string]any{"watcher_presence_enabled": false})
	before, _ := os.ReadFile(coupe)
	cfg, err := settings.NewStore(coupe).WithPresenceWatchDefault(true).Load()
	if err != nil || cfg.WatcherPresenceEnabled {
		t.Fatalf("valeur écrite false : elle gagne (err=%v)", err)
	}
	if after, _ := os.ReadFile(coupe); string(after) != string(before) {
		t.Error("le chargement ne doit pas réécrire le fichier")
	}
}
