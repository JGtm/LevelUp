package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/domain"
)

func ptr[T any](v T) *T { return &v }

func TestReplay3D_DefautSansLaCle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app_settings.json")
	if err := os.WriteFile(path, []byte(`{"lang":"fr"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := NewStore(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Replay3DSettings{State: domain.Replay3DStateNotAsked, CacheCap: domain.Replay3DDefaultCapBytes}
	if cfg.Replay3D != want {
		t.Errorf("replay_3d = %+v, attendu %+v", cfg.Replay3D, want)
	}
}

// Le plafond par défaut du réglage est celui des règles pures du cache : une seule valeur de 20 Go.
func TestReplay3D_PlafondParDefautEgalCeluiDuCache(t *testing.T) {
	if domain.Replay3DDefaultCapBytes != replay3dcache.DefaultCapBytes {
		t.Errorf("plafond par défaut du réglage = %d, du cache = %d", domain.Replay3DDefaultCapBytes, replay3dcache.DefaultCapBytes)
	}
}

func TestReplay3D_ObjetPartielGardeLesDefauts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app_settings.json")
	if err := os.WriteFile(path, []byte(`{"replay_3d":{"etat":"refuse"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := NewStore(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Replay3D.State != domain.Replay3DStateRefused || cfg.Replay3D.CacheCap != domain.Replay3DDefaultCapBytes {
		t.Errorf("replay_3d = %+v : l'état est lu, le plafond garde son défaut", cfg.Replay3D)
	}
}

func TestReplay3D_LectureReplieLesValeursHorsBornes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app_settings.json")
	if err := os.WriteFile(path, []byte(`{"replay_3d":{"etat":"peut-etre","plafond_cache":12}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := NewStore(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Replay3D.State != domain.Replay3DStateNotAsked || cfg.Replay3D.CacheCap != domain.Replay3DDefaultCapBytes {
		t.Errorf("replay_3d = %+v : état et plafond repliés sur les défauts", cfg.Replay3D)
	}
}

func TestReplay3D_PatchPersisteSansToucherAuxAutresCles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app_settings.json")
	if err := os.WriteFile(path, []byte(`{"lang":"fr","cle_inconnue":42}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewStore(path)
	req := domain.UpdateSettingsRequest{Replay3D: &domain.Replay3DUpdate{
		State: ptr(domain.Replay3DStateActive), Deploy: ptr(`C:\jeu\deploy`), Dir: ptr(`D:\3d`),
	}}
	if _, err := s.Update(func(cfg *AppSettings) error { Apply(cfg, &req); return nil }); err != nil {
		t.Fatal(err)
	}
	got, err := NewStore(path).Load()
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Replay3DSettings{
		State: domain.Replay3DStateActive, Deploy: `C:\jeu\deploy`, Dir: `D:\3d`, CacheCap: domain.Replay3DDefaultCapBytes,
	}
	if got.Replay3D != want {
		t.Errorf("replay_3d relu = %+v, attendu %+v", got.Replay3D, want)
	}
	raw, _ := os.ReadFile(path)
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if string(m["cle_inconnue"]) != "42" {
		t.Errorf("clé inconnue perdue : %s", raw)
	}
}

func TestCheckReplay3D(t *testing.T) {
	cfg := func(r domain.Replay3DSettings) *AppSettings { return &AppSettings{Replay3D: r} }
	if err := CheckReplay3D(cfg(domain.Replay3DSettings{State: "n'importe quoi"}), nil); err != nil {
		t.Errorf("sans écriture rien n'est jugé : %v", err)
	}
	if err := CheckReplay3D(cfg(domain.Replay3DSettings{State: "n'importe quoi"}), &domain.Replay3DUpdate{State: ptr("n'importe quoi")}); !errors.Is(err, ErrReplay3DState) {
		t.Errorf("état inconnu : %v", err)
	}
	if err := CheckReplay3D(cfg(domain.Replay3DSettings{CacheCap: 5}), &domain.Replay3DUpdate{CacheCap: ptr(int64(5))}); !errors.Is(err, ErrReplay3DCap) {
		t.Errorf("plafond trop bas : %v", err)
	}
	if err := CheckReplay3D(cfg(domain.Replay3DSettings{State: "actif", CacheCap: domain.Replay3DMinCapBytes}),
		&domain.Replay3DUpdate{State: ptr("actif"), CacheCap: ptr(domain.Replay3DMinCapBytes)}); err != nil {
		t.Errorf("valeurs admises refusées : %v", err)
	}
}
