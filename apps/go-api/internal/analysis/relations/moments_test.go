package relations

import "testing"

func TestDayMoment(t *testing.T) {
	const (
		dimanche = 0
		lundi    = 1
		samedi   = 6
	)
	cases := []struct {
		name       string
		dow, hour  int
		wantDay    int
		wantMoment int
	}{
		{"lundi 2 h compte dans dimanche, nuit", lundi, 2, dimanche, MomentNight},
		{"dimanche 23 h reste dimanche, soir", dimanche, 23, dimanche, MomentEvening},
		{"lundi 6 h est lundi, matin", lundi, 6, lundi, MomentMorning},
		{"dimanche 0 h passe au samedi, nuit", dimanche, 0, samedi, MomentNight},
		{"lundi 5 h 59 est encore la nuit", lundi, 5, dimanche, MomentNight},
		{"lundi 11 h est le dernier matin", lundi, 11, lundi, MomentMorning},
		{"lundi 12 h ouvre l'après-midi", lundi, 12, lundi, MomentAfternoon},
		{"lundi 17 h ferme l'après-midi", lundi, 17, lundi, MomentAfternoon},
		{"lundi 18 h ouvre le soir", lundi, 18, lundi, MomentEvening},
		{"samedi 3 h compte dans vendredi, nuit", samedi, 3, 5, MomentNight},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			day, moment, ok := DayMoment(c.dow, c.hour)
			if !ok || day != c.wantDay || moment != c.wantMoment {
				t.Fatalf("DayMoment(%d, %d) = (%d, %d, %v), attendu (%d, %d, true)",
					c.dow, c.hour, day, moment, ok, c.wantDay, c.wantMoment)
			}
		})
	}
}

func TestDayMoment_HorsPlage(t *testing.T) {
	for _, in := range [][2]int{{-1, 10}, {7, 10}, {1, -1}, {1, 24}} {
		if _, _, ok := DayMoment(in[0], in[1]); ok {
			t.Fatalf("DayMoment(%d, %d) devrait refuser une valeur hors plage", in[0], in[1])
		}
	}
}

// Les 168 combinaisons (jour, heure) tombent chacune dans un moment valide, et
// chaque (jour, moment) reçoit exactement 6 heures : le découpage est une partition.
func TestDayMoment_Partition(t *testing.T) {
	count := map[[2]int]int{}
	for dow := 0; dow < 7; dow++ {
		for hour := 0; hour < 24; hour++ {
			day, moment, ok := DayMoment(dow, hour)
			if !ok || moment < 0 || moment >= MomentCount {
				t.Fatalf("DayMoment(%d, %d) invalide", dow, hour)
			}
			count[[2]int{day, moment}]++
		}
	}
	if len(count) != 7*MomentCount {
		t.Fatalf("%d (jour, moment) servis, attendu %d", len(count), 7*MomentCount)
	}
	for k, n := range count {
		if n != 6 {
			t.Fatalf("(jour %d, moment %d) : %d heures, attendu 6", k[0], k[1], n)
		}
	}
}
