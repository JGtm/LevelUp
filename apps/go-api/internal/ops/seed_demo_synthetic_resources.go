package ops

// seed_demo_synthetic_resources.go : les lectures du profil par dimensions qui ne viennent pas du tableau
// des scores. Les statistiques d'objectif (famille de mode lue des colonnes renseignées) nourrissent la
// dimension Objectif ; les prises de socle par niveau d'arme (table dérivée du film, au grain match et
// joueur) nourrissent la dimension Ressources. Écriture directe sur la base partagée démo, FRAÎCHE et
// non partagée, en INSERT pur, comme le reste du générateur synthétique.

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"levelup/go-api/internal/domain"
)

// Valeurs du corpus : nom de mode (synthModes) -> famille d'objectif écrite.
const (
	synthModeCTF         = "Capture the Flag"
	synthModeStrongholds = "Strongholds"
	synthModeKOTH        = "King of the Hill"
	synthModeOddball     = "Oddball"
	synthModeControl     = "Total Control"
)

// synthDecodePass : passe de décodage unique des lignes dérivées du film du corpus.
const synthDecodePass = "demo-pass-1"

// insertMatchObjectiveStats écrit une ligne d'objectif par participant d'un match à objectifs. Les valeurs
// sont déterministes (rang du match et du joueur) et varient d'un joueur à l'autre pour que les parts
// d'équipe se départagent.
func insertMatchObjectiveStats(ctx context.Context, db *sql.DB, m synthMatch, parts []synthParticipant) error {
	for i, p := range parts {
		a := (m.idx + i*2) % 4 // 0..3 : actions « de prise »
		b := (m.idx*3 + i) % 3 // 0..2 : actions de défense
		t := 40.0 + float64((m.idx+i*5)%9)*12
		var q string
		var args []any
		switch m.mode.en {
		case synthModeCTF:
			q = `INSERT INTO match_objective_stats (match_id, xuid, flag_captures, flag_capture_assists, flag_grabs,
				flag_secures, flag_steals, flag_returns, flag_carriers_killed, flag_returners_killed) VALUES (?,?,?,?,?,?,?,?,?,?)`
			args = []any{m.matchID, p.xuid, a, b, a + 1, b, a % 2, b, b, a % 2}
		case synthModeStrongholds, synthModeControl:
			q = `INSERT INTO match_objective_stats (match_id, xuid, zone_captures, zone_secures, zone_offensive_kills,
				zone_defensive_kills, time_in_zones_seconds) VALUES (?,?,?,?,?,?,?)`
			args = []any{m.matchID, p.xuid, a + 1, b + 1, a, b, t}
		case synthModeKOTH:
			q = `INSERT INTO match_objective_stats (match_id, xuid, zone_captures, zone_secures, zone_offensive_kills,
				zone_defensive_kills, zone_scoring_ticks, time_in_zones_seconds) VALUES (?,?,?,?,?,?,?,?)`
			args = []any{m.matchID, p.xuid, a, b, a, b, 20 + a*10 + b*5, t}
		case synthModeOddball:
			q = `INSERT INTO match_objective_stats (match_id, xuid, skull_grabs, skull_carriers_killed,
				skull_scoring_ticks, time_as_skull_carrier_seconds) VALUES (?,?,?,?,?,?)`
			args = []any{m.matchID, p.xuid, a + 1, b, 15 + a*8, t}
		default:
			return nil // Massacre : pas d'objectif
		}
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			return err
		}
	}
	return nil
}

// synthPowerFamilies : armes de puissance prises, tournant d'un match à l'autre.
var synthPowerFamilies = []string{"sniper", "rocket", "heavy"}

// insertMatchPowerPickups écrit les prises de socle d'armes de puissance : 0 à 3 par joueur, un joueur sans
// prise n'a pas de ligne (la mesure est alors absente pour lui, comme sur un film réel).
func insertMatchPowerPickups(ctx context.Context, db *sql.DB, m synthMatch, parts []synthParticipant) error {
	for i, p := range parts {
		n := (m.idx*2 + i*3) % 4
		if n == 0 {
			continue
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO match_pad_pickups_by_tier
			(match_id, decode_pass, xuid, tier, weapon_family, pickups, pads_confirmed, pads_total, random_starts)
			VALUES (?,?,?,?,?,?,?,?,FALSE)`,
			m.matchID, synthDecodePass, p.xuid, domain.PadTierPower,
			synthPowerFamilies[(m.idx+i)%len(synthPowerFamilies)], n, 4, 4); err != nil {
			return err
		}
	}
	return nil
}

// synthGameChallenge : un défi officiel du jeu terminé par le joueur principal, avec son titre dans chaque
// langue de la démo.
type synthGameChallenge struct {
	path, fr, en string
	xp           int
	daysBefore   int
}

// synthGameChallenges : six défis terminés sur plus de cinq semaines (le parcours les range par semaine).
var synthGameChallenges = []synthGameChallenge{
	{"demo/challenge/frags-slayer", "Abattre vingt adversaires en Massacre", "Defeat twenty opponents in Slayer", 500, 3},
	{"demo/challenge/medailles", "Gagner trois médailles de précision", "Earn three precision medals", 300, 9},
	{"demo/challenge/victoires", "Remporter cinq parties classées", "Win five ranked matches", 800, 16},
	{"demo/challenge/assistances", "Obtenir quinze assistances", "Get fifteen assists", 400, 23},
	{"demo/challenge/objectifs", "Capturer deux drapeaux", "Capture two flags", 600, 30},
	{"demo/challenge/vehicules", "Détruire un véhicule", "Destroy a vehicle", 350, 37},
}

// insertPlayerGameChallenges écrit, pour le joueur principal, une capture « active » puis une capture
// « terminée » de chaque défi, dans les deux langues (la table est append-only, la première capture terminée
// date le défi).
func insertPlayerGameChallenges(ctx context.Context, db *sql.DB, xuid string) error {
	for i, c := range synthGameChallenges {
		done := synthAnchor.Add(-time.Duration(c.daysBefore) * 24 * time.Hour)
		for _, snap := range []struct {
			at     time.Time
			status string
		}{{done.Add(-48 * time.Hour), "Active"}, {done, "Completed"}} {
			for _, l := range []struct{ locale, title string }{{"fr", c.fr}, {"en", c.en}} {
				if _, err := db.ExecContext(ctx, `
					INSERT INTO challenge_snapshots (snapshot_at, xuid, challenge_path, status, xp_reward, title, locale, state_hash)
					VALUES (?,?,?,?,?,?,?,?)`,
					snap.at, xuid, c.path, snap.status, c.xp, l.title, l.locale,
					fmt.Sprintf("demo-%d-%s-%s", i, snap.status, l.locale)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
