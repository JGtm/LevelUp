package watcher

import "testing"

func TestUniquePlayers_UnSeulParJoueurLePlusActif(t *testing.T) {
	in := []PlayerPresenceStatus{
		{Gamertag: "Zed", XUID: "3", State: "Idle"},
		{Gamertag: "Bob", XUID: "2", State: "Idle", TitleSlug: "halo_infinite", LastEventAt: "2026-12-03T10:00:00Z"},
		{Gamertag: "Bob", XUID: "2", State: "Idle", TitleSlug: "halo_5", LastEventAt: "2026-12-03T11:00:00Z"},
		{Gamertag: "alice", XUID: "1", State: "Cooling", TitleSlug: "halo_infinite"},
		{Gamertag: "alice", XUID: "1", State: "Syncing", TitleSlug: "halo_5"},
		{Gamertag: "alice", XUID: "1", State: "Watching", TitleSlug: "halo_infinite"},
	}
	got := UniquePlayers(in)
	if len(got) != 3 {
		t.Fatalf("3 joueurs attendus, %d rendus : %+v", len(got), got)
	}
	want := []struct{ xuid, state, titre string }{
		{"1", "Syncing", "halo_5"},
		{"2", "Idle", "halo_5"}, // à activité égale, le dernier événement le plus récent
		{"3", "Idle", ""},
	}
	for i, w := range want {
		if got[i].XUID != w.xuid || got[i].State != w.state || got[i].TitleSlug != w.titre {
			t.Errorf("rang %d = %+v, attendu %+v", i, got[i], w)
		}
	}
	if len(in) != 6 || in[0].Gamertag != "Zed" {
		t.Error("la liste reçue a été modifiée")
	}
}

func TestUniquePlayers_SansXUIDParGamertag(t *testing.T) {
	got := UniquePlayers([]PlayerPresenceStatus{
		{Gamertag: "Bob", State: "Idle"}, {Gamertag: "bob", State: "Watching"}, {Gamertag: "Cy", State: "Idle"},
	})
	if len(got) != 2 || got[0].State != "Watching" {
		t.Errorf("fusion par gamertag attendue : %+v", got)
	}
}

func TestUniquePlayers_Vide(t *testing.T) {
	if got := UniquePlayers(nil); got == nil || len(got) != 0 {
		t.Errorf("une liste vide non nil est attendue (le JSON rend [] et non null) : %#v", got)
	}
}
