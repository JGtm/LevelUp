package highlights

import (
	"context"
	"testing"
)

func friends(xuids ...string) FriendXUIDs {
	return func(context.Context) map[string]struct{} {
		out := map[string]struct{}{}
		for _, x := range xuids {
			out[x] = struct{}{}
		}
		return out
	}
}

func TestAudience_LeJoueurEtSesAmisSeulement(t *testing.T) {
	a := NewAudience("1001", friends("1002", "1003"))
	ctx := context.Background()
	for _, x := range []string{"1001", "1002", "1003"} {
		if !a.Allows(ctx, x) {
			t.Errorf("%s est le joueur ou un ami : ses temps forts se lisent", x)
		}
	}
	for _, x := range []string{"1004", "", "xuid-inconnu"} {
		if a.Allows(ctx, x) {
			t.Errorf("%q est un inconnu : ses temps forts ne se lisent pas", x)
		}
	}
}

func TestAudience_SansAmiOuSansLecture(t *testing.T) {
	ctx := context.Background()
	if got := NewAudience("1001", nil).Players(ctx); len(got) != 1 {
		t.Errorf("sans liste d'amis : le joueur seul, reçu %v", got)
	}
	if NewAudience("1001", friends()).Allows(ctx, "1002") {
		t.Error("liste d'amis vide : un coéquipier n'est pas lu")
	}
}

func TestAudience_NilNeLitPersonne(t *testing.T) {
	var a *Audience
	if got := a.Players(context.Background()); len(got) != 0 {
		t.Errorf("une audience absente ne lit personne : %v", got)
	}
	if a.Allows(context.Background(), "1001") {
		t.Error("une audience absente ne lit personne")
	}
}

func TestAudience_JoueurSansXUIDEtAmisSeuls(t *testing.T) {
	a := NewAudience("", friends("1002"))
	got := a.Players(context.Background())
	if len(got) != 1 {
		t.Errorf("un profil sans xuid ne se lit pas lui-même : %v", got)
	}
	if _, ok := got["1002"]; !ok {
		t.Errorf("l'ami reste lu : %v", got)
	}
}
