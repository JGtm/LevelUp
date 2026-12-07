package shellstate

import (
	"slices"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/i18n"
)

var now = time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)

func msg(loc i18n.Locale, key string, p i18n.Params) string { return i18n.Msg(loc, key, p) }

// La ligne d'état dit ce qui compte le plus pour le joueur : une reconnexion attendue passe avant une synchronisation en
// cours, qui passe avant l'âge de la dernière synchronisation.
func TestCompose_LigneDEtatParPriorite(t *testing.T) {
	loc := i18n.Default
	cases := []struct {
		name  string
		facts Facts
		want  string
	}{
		{"reconnexion d'abord", Facts{ReauthNeeded: true, SyncRunning: true, LastSyncAt: now.Add(-time.Hour)},
			msg(loc, "shell_state.status.reauth", nil)},
		{"synchronisation en cours", Facts{SyncRunning: true, LastSyncAt: now.Add(-time.Hour)},
			msg(loc, "shell_state.status.syncing", nil)},
		{"jamais synchronisé", Facts{}, msg(loc, "shell_state.status.never", nil)},
		{"à l'instant", Facts{LastSyncAt: now.Add(-40 * time.Second)}, msg(loc, "shell_state.status.just_now", nil)},
		{"horloge en avance : à l'instant", Facts{LastSyncAt: now.Add(time.Minute)}, msg(loc, "shell_state.status.just_now", nil)},
		{"minutes", Facts{LastSyncAt: now.Add(-12*time.Minute - 30*time.Second)},
			msg(loc, "shell_state.status.minutes", i18n.Params{ParamN: 12})},
		{"heures", Facts{LastSyncAt: now.Add(-3*time.Hour - 59*time.Minute)},
			msg(loc, "shell_state.status.hours", i18n.Params{ParamN: 3})},
		{"jours", Facts{LastSyncAt: now.Add(-50 * time.Hour)}, msg(loc, "shell_state.status.days", i18n.Params{ParamN: 2})},
	}
	for _, c := range cases {
		if got := Compose(loc, now, c.facts).Status; got != c.want {
			t.Errorf("%s : %q, attendu %q", c.name, got, c.want)
		}
	}
}

// Le travail en cours n'apparaît que quand il y en a ; le pourcentage du clip est borné et arrondi vers le bas.
func TestCompose_TravailEnCours(t *testing.T) {
	loc := i18n.Default
	if got := Compose(loc, now, Facts{}).Work; got == nil || len(got) != 0 {
		t.Fatalf("sans travail : %#v, attendu une liste vide (jamais nulle : l'événement porte [])", got)
	}
	got := Compose(loc, now, Facts{ClipRendering: true, ClipProgress: 0.459, Replay3DPending: 2}).Work
	want := []string{
		msg(loc, "shell_state.work.clip", i18n.Params{ParamPercent: 45}),
		msg(loc, "shell_state.work.replay3d", i18n.Params{ParamN: 2}),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("travail = %#v, attendu %#v", got, want)
	}
	if got := Compose(loc, now, Facts{ClipRendering: true, ClipProgress: 1.7}).Work[0]; got != msg(loc, "shell_state.work.clip", i18n.Params{ParamPercent: 100}) {
		t.Errorf("avancement au-delà de 1 : %q", got)
	}
	if got := Compose(loc, now, Facts{ClipRendering: true, ClipProgress: -0.2}).Work[0]; got != msg(loc, "shell_state.work.clip", i18n.Params{ParamPercent: 0}) {
		t.Errorf("avancement négatif : %q", got)
	}
}

// L'alerte ne se lève que quand une action du joueur est attendue ; la page n'est occupée que par un rendu de clip.
func TestCompose_AlerteEtPageOccupee(t *testing.T) {
	loc := i18n.Default
	st := Compose(loc, now, Facts{SyncRunning: true, Replay3DPending: 3})
	if st.Alert || st.PageBusy {
		t.Fatalf("synchronisation et file 3D : ni alerte ni page occupée, obtenu %+v", st)
	}
	if !Compose(loc, now, Facts{ReauthNeeded: true}).Alert {
		t.Error("reconnexion nécessaire : alerte attendue")
	}
	if !Compose(loc, now, Facts{ClipRendering: true}).PageBusy {
		t.Error("rendu de clip : page occupée attendue (la page porte le moteur de rendu)")
	}
}

// Chaque langue de l'application a ses textes : aucune ligne ne retombe sur la clé brute.
func TestCompose_ChaqueLangueASesTextes(t *testing.T) {
	facts := []Facts{{ReauthNeeded: true}, {SyncRunning: true}, {}, {LastSyncAt: now}, {LastSyncAt: now.Add(-5 * time.Minute)},
		{LastSyncAt: now.Add(-5 * time.Hour)}, {LastSyncAt: now.Add(-72 * time.Hour)}, {ClipRendering: true, Replay3DPending: 1}}
	for _, loc := range i18n.Locales() {
		for _, f := range facts {
			st := Compose(loc, now, f)
			for _, text := range append([]string{st.Status}, st.Work...) {
				if text == "" || strings.HasPrefix(text, "shell_state.") {
					t.Errorf("%s : texte manquant %q pour %+v", loc, text, f)
				}
			}
		}
	}
}

// Deux états se comparent par leur contenu, liste du travail comprise : la boucle n'écrit qu'un changement.
func TestState_Equal(t *testing.T) {
	a := State{Status: "x", Work: []string{"a"}, Alert: true}
	if !a.Equal(State{Status: "x", Work: []string{"a"}, Alert: true}) {
		t.Error("deux états identiques diffèrent")
	}
	for _, b := range []State{{Status: "y", Work: []string{"a"}, Alert: true}, {Status: "x", Work: []string{"b"}, Alert: true},
		{Status: "x", Work: []string{"a"}}, {Status: "x", Work: []string{"a"}, Alert: true, PageBusy: true}} {
		if a.Equal(b) {
			t.Errorf("%+v et %+v ne devraient pas être égaux", a, b)
		}
	}
}
