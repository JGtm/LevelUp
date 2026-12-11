package diagportages

import (
	"errors"
	"testing"
)

func TestPortagesDuDocument(t *testing.T) {
	js := []byte(`{"frameIntervalMs":100,"originMs":5000,
	 "flagCarries":[{"spans":[
	   {"state":"carried","xuid":"111","t0":10,"t1":20},
	   {"state":"carried_open","xuid":"111","t0":30,"t1":90},
	   {"state":"dropped","xuid":null,"t0":20,"t1":30}]}],
	 "skullCarries":[{"xuid":"222","t0":0,"t1":5}],
	 "bombCarries":[{"xuid":"abc","t0":0,"t1":5}]}`)
	got, ill, err := PortagesDuDocument(js)
	if err != nil {
		t.Fatal(err)
	}
	if ill != 1 {
		t.Fatalf("illisibles = %d", ill)
	}
	if g := got[111]; len(g) != 1 || g[0] != (Intervalle{6000, 7000}) {
		t.Fatalf("joueur 111 = %+v", g)
	}
	if g := got[222]; len(g) != 1 || g[0] != (Intervalle{5000, 5500}) {
		t.Fatalf("joueur 222 = %+v", g)
	}
}

func TestPortagesDuDocument_SansOrigine(t *testing.T) {
	_, _, err := PortagesDuDocument([]byte(`{"frameIntervalMs":100}`))
	if !errors.Is(err, ErrSansOrigine) {
		t.Fatalf("err = %v", err)
	}
}
