package service

import (
	"context"
	"testing"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
)

// TestResolveBootstrapLocale couvre la règle de langue du bootstrap : la démo force sa langue, un
// compte connu d'une instance à comptes passe avant le réglage d'instance, tout le reste suit
// l'instance.
func TestResolveBootstrapLocale(t *testing.T) {
	cases := []struct {
		name          string
		useAccounts   bool
		demo          bool
		demoLocale    string
		accountLocale string
		instanceLang  string
		want          string
	}{
		{"compte sans langue : instance", true, false, "", "", "fr", "fr"},
		{"compte en, instance fr : en", true, false, "", "en", "fr", "en"},
		{"compte en region : normalisee", true, false, "", "EN-us", "fr", "en"},
		{"compte langue inconnue : instance", true, false, "", "xx", "fr", "fr"},
		{"sans comptes, compte en : instance", false, false, "", "en", "fr", "fr"},
		{"demo sans comptes : langue de demo", false, true, "en", "fr", "fr", "en"},
		{"demo avec comptes : langue de demo", true, true, "en", "fr", "fr", "en"},
		{"demo langue vide : en", true, true, "", "fr", "fr", "en"},
		{"demo langue fr epinglee", false, true, "fr", "", "en", "fr"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveBootstrapLocale(tc.useAccounts, tc.demo, tc.demoLocale, tc.accountLocale, tc.instanceLang)
			if got != tc.want {
				t.Errorf("resolveBootstrapLocale = %q, want %q", got, tc.want)
			}
		})
	}
}

// buildLocale rejoue Build sur une instance dont le réglage de langue vaut `instanceLang` et rend la
// langue servie.
func buildLocale(t *testing.T, cfg *config.AppConfig, lookup fakeBootstrapLookup, sess *domain.SessionData) string {
	t.Helper()
	svc := NewBootstrapService(cfg, &mockBootRepo{}).WithUserLookup(lookup)
	resp, err := svc.Build(context.Background(), sess)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return resp.Locale
}

// TestBuild_Locale_LangueDuCompte : Build lit User.Locale par le lookup de comptes et applique la règle.
func TestBuild_Locale_LangueDuCompte(t *testing.T) {
	alice, bob, ghost := "alice", "bob", "ghost"
	lookup := fakeBootstrapLookup{byName: map[string]*domain.User{
		"alice": {Username: "alice", Locale: "en"},
		"bob":   {Username: "bob"},
	}}
	withAccounts := func() *config.AppConfig {
		cfg := &config.AppConfig{Lang: "fr"}
		cfg.Capabilities.UseAccounts = true
		return cfg
	}

	t.Run("compte en, instance fr : en", func(t *testing.T) {
		if got := buildLocale(t, withAccounts(), lookup, &domain.SessionData{Username: &alice}); got != "en" {
			t.Errorf("Locale = %q, want en", got)
		}
	})
	t.Run("compte sans langue : instance", func(t *testing.T) {
		if got := buildLocale(t, withAccounts(), lookup, &domain.SessionData{Username: &bob}); got != "fr" {
			t.Errorf("Locale = %q, want fr", got)
		}
	})
	t.Run("compte inconnu du lookup : instance", func(t *testing.T) {
		if got := buildLocale(t, withAccounts(), lookup, &domain.SessionData{Username: &ghost}); got != "fr" {
			t.Errorf("Locale = %q, want fr", got)
		}
	})
	t.Run("session anonyme : instance", func(t *testing.T) {
		if got := buildLocale(t, withAccounts(), lookup, &domain.SessionData{}); got != "fr" {
			t.Errorf("Locale = %q, want fr", got)
		}
		if got := buildLocale(t, withAccounts(), lookup, nil); got != "fr" {
			t.Errorf("session nil : Locale = %q, want fr", got)
		}
	})
	t.Run("sans comptes, compte en : instance", func(t *testing.T) {
		cfg := &config.AppConfig{Lang: "fr"}
		if got := buildLocale(t, cfg, lookup, &domain.SessionData{Username: &alice}); got != "fr" {
			t.Errorf("Locale = %q, want fr", got)
		}
	})
	t.Run("demo avec comptes : langue de demo", func(t *testing.T) {
		cfg := withAccounts()
		cfg.DemoMode, cfg.DemoLocale = true, "en"
		if got := buildLocale(t, cfg, lookup, &domain.SessionData{Username: &bob}); got != "en" {
			t.Errorf("Locale = %q, want en", got)
		}
		cfg.DemoLocale = "fr"
		if got := buildLocale(t, cfg, lookup, &domain.SessionData{Username: &alice}); got != "fr" {
			t.Errorf("demo fr epinglee : Locale = %q, want fr", got)
		}
	})
	t.Run("demo sans comptes : langue de demo", func(t *testing.T) {
		cfg := &config.AppConfig{Lang: "fr", DemoMode: true}
		if got := buildLocale(t, cfg, lookup, &domain.SessionData{Username: &alice}); got != "en" {
			t.Errorf("Locale = %q, want en (défaut démo)", got)
		}
	})
}
