package wire

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"levelup/go-api/internal/domain"
)

func TestHabilleVraimentSuiviEtEscouade(t *testing.T) {
	suivis := map[string]bool{"1": true}
	groupes := []domain.Group{{Members: []domain.GroupMember{{XUID: "2"}, {XUID: "3"}}}}
	habille := habilleVraiment(
		func(xuid string) (bool, error) { return suivis[xuid], nil },
		func() ([]domain.Group, error) { return groupes, nil },
		nil,
	)
	for xuid, want := range map[string]bool{"1": true, "2": true, "3": true, "4": false, "": false} {
		if got := habille(xuid); got != want {
			t.Errorf("xuid %q : %v, attendu %v", xuid, got, want)
		}
	}
}

func TestHabilleVraimentRelitACHaqueDemande(t *testing.T) {
	suivis := map[string]bool{}
	var groupes []domain.Group
	habille := habilleVraiment(
		func(xuid string) (bool, error) { return suivis[xuid], nil },
		func() ([]domain.Group, error) { return groupes, nil },
		nil,
	)
	if habille("7") || habille("8") {
		t.Fatal("inconnus habillés")
	}
	suivis["7"] = true
	groupes = []domain.Group{{Members: []domain.GroupMember{{XUID: "8"}}}}
	if !habille("7") || !habille("8") {
		t.Fatal("un ami ajouté doit être habillé à la demande suivante, sans redémarrage")
	}
}

func TestHabilleVraimentUneLectureEnEchecDonneUneBasique(t *testing.T) {
	boom := errors.New("lecture")
	habille := habilleVraiment(
		func(string) (bool, error) { return false, boom },
		func() ([]domain.Group, error) { return nil, boom },
		nil,
	)
	if habille("1") {
		t.Fatal("une lecture en échec ne doit habiller personne")
	}
	// Un groupe lisible suffit quand les profils ne le sont pas.
	habille = habilleVraiment(
		func(string) (bool, error) { return false, boom },
		func() ([]domain.Group, error) {
			return []domain.Group{{Members: []domain.GroupMember{{XUID: "1"}}}}, nil
		},
		nil,
	)
	if !habille("1") {
		t.Fatal("un membre d'escouade lisible doit rester habillé")
	}
}

func TestHabilleVraimentSansEscouade(t *testing.T) {
	habille := habilleVraiment(func(xuid string) (bool, error) { return xuid == "1", nil }, nil, nil)
	if !habille("1") || habille("2") {
		t.Fatal("sans magasin d'escouades, seuls les profils suivis sont habillés")
	}
}

// --- le cercle d'amis ---

type decor struct {
	dbProfiles, friendsFile string
	owners                  []domain.PlayerSummary
	friends                 map[string][]string
	aliases                 map[string]string
	friendReads, aliasReads int
	friendErr               error
}

func nouveauDecor(t *testing.T) *decor {
	t.Helper()
	dir := t.TempDir()
	d := &decor{
		dbProfiles: filepath.Join(dir, "db_profiles.json"), friendsFile: filepath.Join(dir, "player_friends.json"),
		owners:  []domain.PlayerSummary{{XUID: "100", TitleSlug: "t1"}},
		friends: map[string][]string{"100": {"Alice", "Bob"}},
		aliases: map[string]string{"alice": "11", "bob": "12"},
	}
	d.touch(t, d.dbProfiles, "a")
	d.touch(t, d.friendsFile, "a")
	return d
}

func (d *decor) touch(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	// Une date distincte même sur un système de fichiers à grain grossier.
	future := time.Now().Add(time.Duration(len(content)) * time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
}

func (d *decor) cercle() *cercleAmis {
	return &cercleAmis{
		files:   []string{d.dbProfiles, d.friendsFile},
		players: func() ([]domain.PlayerSummary, error) { return d.owners, nil },
		friends: func(xuid string) ([]string, error) {
			d.friendReads++
			return d.friends[xuid], d.friendErr
		},
		resolve: func(_ context.Context, _ string, gts []string) (map[string]string, error) {
			d.aliasReads++
			out := map[string]string{}
			for _, g := range gts {
				if x, ok := d.aliases[strings.ToLower(g)]; ok {
					out[strings.ToLower(g)] = x
				}
			}
			return out, nil
		},
		now: time.Now,
	}
}

func TestCercleAmisUnAmiDUnProfilDeclareEstHabille(t *testing.T) {
	d := nouveauDecor(t)
	habille := habilleVraiment(func(string) (bool, error) { return false, nil }, nil, d.cercle().estAmi)
	if !habille("11") || !habille("12") {
		t.Fatal("les amis d'un profil déclaré doivent être habillés")
	}
	if habille("99") {
		t.Fatal("un inconnu ne doit pas être habillé")
	}
}

func TestCercleAmisGamertagIntrouvableDonneUneBasique(t *testing.T) {
	d := nouveauDecor(t)
	d.friends["100"] = []string{"Fantome"}
	if habilleVraiment(func(string) (bool, error) { return false, nil }, nil, d.cercle().estAmi)("11") {
		t.Fatal("un xuid hors des amis résolus ne doit pas être habillé")
	}
}

func TestCercleAmisCasseDifferente(t *testing.T) {
	d := nouveauDecor(t)
	d.friends["100"] = []string{"ALICE"}
	d.aliases = map[string]string{"alice": "11"}
	if !habilleVraiment(func(string) (bool, error) { return false, nil }, nil, d.cercle().estAmi)("11") {
		t.Fatal("la casse du gamertag ne doit pas compter")
	}
}

func TestCercleAmisReconstruitApresModificationDuFichier(t *testing.T) {
	d := nouveauDecor(t)
	c := d.cercle()
	habille := habilleVraiment(func(string) (bool, error) { return false, nil }, nil, c.estAmi)
	if habille("13") {
		t.Fatal("13 n'est pas encore ami")
	}
	d.friends["100"] = append(d.friends["100"], "Carol")
	d.aliases["carol"] = "13"
	d.touch(t, d.friendsFile, "ab")
	if !habille("13") {
		t.Fatal("l'ami ajouté doit être habillé après la modification du fichier d'amis")
	}
	d.owners = append(d.owners, domain.PlayerSummary{XUID: "200", TitleSlug: "t1"})
	d.friends["200"] = []string{"Dave"}
	d.aliases["dave"] = "14"
	d.touch(t, d.dbProfiles, "abc")
	if !habille("14") {
		t.Fatal("l'ami d'un profil ajouté doit être habillé après la modification de db_profiles.json")
	}
}

func TestCercleAmisPasDeRelectureSansChangement(t *testing.T) {
	d := nouveauDecor(t)
	habille := habilleVraiment(func(string) (bool, error) { return false, nil }, nil, d.cercle().estAmi)
	for i := 0; i < 5; i++ {
		habille("11")
		habille("99")
	}
	if d.friendReads != 1 || d.aliasReads != 1 {
		t.Fatalf("lectures : amis %d, alias %d ; attendu 1 et 1", d.friendReads, d.aliasReads)
	}
}

func TestCercleAmisEchecDeLectureJournaliseUneFoisPuisBasique(t *testing.T) {
	d := nouveauDecor(t)
	d.friendErr = errors.New("illisible")
	c := d.cercle()
	habille := habilleVraiment(func(string) (bool, error) { return false, nil }, nil, c.estAmi)
	for i := 0; i < 4; i++ {
		if habille("11") {
			t.Fatal("une lecture en échec ne doit habiller personne")
		}
	}
	if d.friendReads != 1 {
		t.Fatalf("l'échec ne doit être relu qu'après le délai de reprise : %d lectures", d.friendReads)
	}
	// Après le délai de reprise, la lecture est retentée et, rétablie, habille l'ami.
	d.friendErr = nil
	c.now = func() time.Time { return time.Now().Add(2 * delaiRepriseAmis) }
	if !habille("11") {
		t.Fatal("la lecture rétablie doit habiller l'ami")
	}
}
