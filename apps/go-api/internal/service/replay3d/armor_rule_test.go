package replay3d

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

type armorDecor struct {
	declared    map[string]bool
	players     []domain.PlayerSummary
	friends     map[string][]string
	aliases     map[string]string
	groups      []domain.Group
	print       string
	now         time.Time
	friendErr   error
	friendReads int
	aliasReads  int
}

func newArmorDecor() *armorDecor {
	return &armorDecor{
		declared: map[string]bool{"100": true},
		players:  []domain.PlayerSummary{{XUID: "100", TitleSlug: "t1"}},
		friends:  map[string][]string{"100": {"Alice", "Bob"}},
		aliases:  map[string]string{"alice": "11", "bob": "12"},
		print:    "v1",
		now:      time.Unix(1000, 0),
	}
}

func (d *armorDecor) rule() *ArmorRule {
	return NewArmorRule(ArmorSources{
		Declared: func(x string) (bool, error) { return d.declared[x], nil },
		Players:  func() ([]domain.PlayerSummary, error) { return d.players, nil },
		Friends: func(x string) ([]string, error) {
			d.friendReads++
			return d.friends[x], d.friendErr
		},
		Groups: func() ([]domain.Group, error) { return d.groups, nil },
		Resolve: func(_ context.Context, _ string, gts []string) (map[string]string, error) {
			d.aliasReads++
			out := map[string]string{}
			for _, g := range gts {
				if x, ok := d.aliases[strings.ToLower(g)]; ok {
					out[strings.ToLower(g)] = x
				}
			}
			return out, nil
		},
		Fingerprint: func() string { return d.print },
		Now:         func() time.Time { return d.now },
	})
}

func TestArmorRuleProfilDeclareEtEscouade(t *testing.T) {
	d := newArmorDecor()
	d.groups = []domain.Group{{Members: []domain.GroupMember{{XUID: "2"}}}}
	r := d.rule()
	for xuid, want := range map[string]bool{"100": true, "2": true, "99": false, "": false} {
		if got := r.Dresses(xuid); got != want {
			t.Errorf("xuid %q : %v, attendu %v", xuid, got, want)
		}
	}
}

func TestArmorRuleUneLectureDeProfilsEnEchecDonneUneBasique(t *testing.T) {
	boom := errors.New("lecture")
	r := NewArmorRule(ArmorSources{Declared: func(string) (bool, error) { return false, boom }})
	if r.Dresses("1") {
		t.Fatal("une lecture en échec ne doit habiller personne")
	}
	r = NewArmorRule(ArmorSources{
		Declared: func(string) (bool, error) { return false, boom },
		Groups: func() ([]domain.Group, error) {
			return []domain.Group{{Members: []domain.GroupMember{{XUID: "1"}}}}, nil
		},
	})
	if !r.Dresses("1") {
		t.Fatal("un membre d'escouade lisible doit rester habillé")
	}
}

func TestArmorRuleUnAmiDUnProfilDeclareEstHabille(t *testing.T) {
	d := newArmorDecor()
	r := d.rule()
	if !r.Dresses("11") || !r.Dresses("12") {
		t.Fatal("les amis d'un profil déclaré doivent être habillés")
	}
	if r.Dresses("99") {
		t.Fatal("un inconnu ne doit pas être habillé")
	}
}

func TestArmorRuleGamertagIntrouvableDonneUneBasique(t *testing.T) {
	d := newArmorDecor()
	d.friends["100"] = []string{"Fantome"}
	if d.rule().Dresses("11") {
		t.Fatal("un xuid hors des amis résolus ne doit pas être habillé")
	}
}

func TestArmorRuleCasseDifferente(t *testing.T) {
	d := newArmorDecor()
	d.friends["100"] = []string{"ALICE"}
	if !d.rule().Dresses("11") {
		t.Fatal("la casse du gamertag ne doit pas compter")
	}
}

func TestArmorRuleReconstruitQuandLEmpreinteChange(t *testing.T) {
	d := newArmorDecor()
	r := d.rule()
	if r.Dresses("13") {
		t.Fatal("13 n'est pas encore ami")
	}
	d.friends["100"] = append(d.friends["100"], "Carol")
	d.aliases["carol"] = "13"
	d.print = "v2"
	if !r.Dresses("13") {
		t.Fatal("l'ami ajouté doit être habillé après le changement de fichier")
	}
}

func TestArmorRulePasDeRelectureSansChangement(t *testing.T) {
	d := newArmorDecor()
	r := d.rule()
	for i := 0; i < 5; i++ {
		r.Dresses("11")
		r.Dresses("99")
	}
	// Tout était résolu : même après le délai de reprise, rien n'est relu.
	d.now = d.now.Add(3 * DelaiRepriseAmis)
	r.Dresses("11")
	if d.friendReads != 1 || d.aliasReads != 1 {
		t.Fatalf("lectures : amis %d, alias %d ; attendu 1 et 1", d.friendReads, d.aliasReads)
	}
}

func TestArmorRuleUnAliasAbsentPuisCroiseHabilleApresLeDelai(t *testing.T) {
	d := newArmorDecor()
	delete(d.aliases, "bob")
	r := d.rule()
	if r.Dresses("12") {
		t.Fatal("un ami sans alias local reste en basique")
	}
	d.aliases["bob"] = "12" // l'ami est croisé entre-temps
	d.now = d.now.Add(DelaiRepriseAmis / 2)
	if r.Dresses("12") {
		t.Fatal("avant le délai de reprise, aucune relecture")
	}
	d.now = d.now.Add(DelaiRepriseAmis)
	if !r.Dresses("12") {
		t.Fatal("après le délai, l'ami croisé doit être habillé sans changement de fichier")
	}
	reads := d.aliasReads
	d.now = d.now.Add(3 * DelaiRepriseAmis)
	r.Dresses("12")
	if d.aliasReads != reads {
		t.Fatal("tout est résolu : plus aucune relecture d'alias")
	}
}

func TestArmorRuleEchecDeLectureRetenteApresLeDelai(t *testing.T) {
	d := newArmorDecor()
	d.friendErr = errors.New("illisible")
	r := d.rule()
	for i := 0; i < 4; i++ {
		if r.Dresses("11") {
			t.Fatal("une lecture en échec ne doit habiller personne")
		}
	}
	if d.friendReads != 1 {
		t.Fatalf("pas de relecture avant le délai : %d lectures", d.friendReads)
	}
	d.friendErr = nil
	d.now = d.now.Add(2 * DelaiRepriseAmis)
	if !r.Dresses("11") {
		t.Fatal("la lecture rétablie doit habiller l'ami")
	}
}
