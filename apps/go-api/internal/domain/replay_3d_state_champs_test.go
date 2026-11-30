package domain

// replay_3d_state_champs_test.go — règle 18 : un champ que LevelUp sert a un lecteur de production. Les listes
// ci-dessous sont les champs que le web lit (`features/_shared/replay3d/desktop.ts`, `features/match-replay/scene3d/`,
// `features/settings/`) ; ajouter un champ servi demande d'abord son lecteur, puis sa ligne ici.

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func jsonKeysOf(t *testing.T, v any) []string {
	t.Helper()
	typ := reflect.TypeOf(v)
	var keys []string
	for i := range typ.NumField() {
		f := typ.Field(i)
		if f.Anonymous {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		keys = append(keys, name)
	}
	slices.Sort(keys)
	return keys
}

func TestReplay3DState_ChampsServisAvecLecteur(t *testing.T) {
	for _, tc := range []struct {
		nom  string
		v    any
		lits []string
	}{
		{"état d'un match à une qualité", Replay3DQualityState{},
			[]string{"message", "position", "progress", "retryable", "state", "step", "waiting_for_game"}},
		{"état des bibliothèques", Replay3DLibrariesState{}, []string{"message", "state"}},
		{"carte construite", Replay3DMapEntry{}, []string{"map_key"}},
		{"état d'ensemble", Replay3DDesktopState{},
			[]string{"cap_bytes", "free_bytes", "libraries", "libraries_bytes", "maps", "maps_bytes", "over_cap_bytes", "queue_length"}},
		{"réponse de la libération", Replay3DPurgeResult{}, []string{"message"}},
	} {
		t.Run(tc.nom, func(t *testing.T) {
			if got := jsonKeysOf(t, tc.v); !slices.Equal(got, tc.lits) {
				t.Errorf("champs servis = %v, champs lus par le web = %v", got, tc.lits)
			}
		})
	}
}
