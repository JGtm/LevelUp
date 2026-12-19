package main

// cmd_ascension_validity.go — `levelup ascension-validity` : LE GARDE-FOU DE VALIDITÉ DES MESURES NOUVELLES du
// profil par dimensions (`analysis/playerdims`, `CheckValidity`) calculé sur une COPIE de la base partagée.
//
// Pour chaque mesure « gardée » du catalogue, la commande lit les valeurs par match de TOUS les joueurs humains des
// matchs de la période, applique les deux épreuves (corrélation des moyennes pairs/impairs entre joueurs, signe
// constant de l'écart victoires/défaites) et imprime un rapport chiffré, plus la ligne de verdict à consigner dans
// `playerdims/validity.go` quand la mesure est gardée. Rien n'est écrit : ni base, ni fichier.
//
// ELLE LIT UNE COPIE : `--base` est ouverte en lecture seule et refusée si elle désigne la base partagée du
// titre de la configuration. Ne jamais lui donner la base d'un serveur vivant.
//
// Usage :
//
//	levelup ascension-validity --base <shared copie> [--title slug] [--months 12] [--measures cle[,cle]]
//	    [--players xuid[,xuid]] [--batch 400]

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/duckdb/profilerepo"
	"levelup/go-api/internal/port"
)

// famillesDeValidite dit quelle lecture de famille produit chaque mesure gardée du catalogue.
var famillesDeValidite = map[string]port.DimFamily{
	playerdims.MeasureOutnumberedDeathShare: port.DimFamilyOutnumbered,
	playerdims.MeasureLostDuelShield:        port.DimFamilyUsage,
	playerdims.MeasureIsolatedKillShare:     port.DimFamilyUsage,
}

type optionsValidite struct {
	base, titre, mesures, joueurs string
	mois, lot                     int
}

// lecteurValidite : ce que la commande lit ; le dépôt du profil le fournit.
type lecteurValidite interface {
	ValidityParticipants(ctx context.Context, since, until time.Time) ([]profilerepo.ValidityParticipant, error)
	Observations(ctx context.Context, family port.DimFamily, read port.DimRead) ([]playerdims.Observation, error)
}

func runAscensionValidity(cfg *config.AppConfig, args []string) error {
	var o optionsValidite
	fs := flag.NewFlagSet("ascension-validity", flag.ContinueOnError)
	fs.StringVar(&o.base, "base", "", "COPIE de la base partagée (lecture seule)")
	fs.StringVar(&o.titre, "title", titlePkg.DefaultSlug, "slug du titre")
	fs.StringVar(&o.mesures, "measures", "", "mesures à examiner, séparées par des virgules ; défaut : toutes les mesures gardées")
	fs.StringVar(&o.joueurs, "players", "", "restreint la population à ces xuid, séparés par des virgules ; défaut : tous les joueurs humains")
	fs.IntVar(&o.mois, "months", playerdims.MaxLookbackMonths, "période lue, en mois avant aujourd'hui")
	fs.IntVar(&o.lot, "batch", 400, "nombre de matchs par lecture")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if o.base == "" {
		return errors.New("usage : levelup ascension-validity --base <copie> [--title slug] [--months N] [--measures cle[,cle]] [--players xuid[,xuid]] [--batch N]")
	}
	if err := refuserLaBaseVivante(cfg, o); err != nil {
		return err
	}
	handle, err := duckdb.OpenReadOnly(o.base)
	if err != nil {
		return fmt.Errorf("ouverture de la copie %s : %w", o.base, err)
	}
	defer handle.Close()
	repo := profilerepo.New(&duckdb.PlayerDB{
		Shared: handle, SharedReader: duckdb.LegacySharedReader(handle), TitleSlug: o.titre,
	})
	ctx, arreter := contexteDArret()
	defer arreter()
	return examinerValidite(ctx, os.Stdout, repo, o, time.Now().UTC())
}

// refuserLaBaseVivante refuse la base partagée du titre de la configuration : la commande ne travaille que sur une copie.
func refuserLaBaseVivante(cfg *config.AppConfig, o optionsValidite) error {
	vivante := cfg.PathResolver().SharedDBPath(o.titre)
	a, errA := os.Stat(o.base)
	b, errB := os.Stat(vivante)
	if errA != nil {
		return fmt.Errorf("copie introuvable (%s) : %w", o.base, errA)
	}
	if errB == nil && os.SameFile(a, b) {
		return fmt.Errorf("%s est la base partagée du serveur : travailler sur une copie", o.base)
	}
	return nil
}

// examinerValidite lit, calcule et imprime le rapport de chaque mesure demandée.
func examinerValidite(ctx context.Context, w io.Writer, repo lecteurValidite, o optionsValidite, now time.Time) error {
	out := &sortieRapport{w: w}
	keys, err := mesuresAExaminer(o.mesures)
	if err != nil {
		return err
	}
	participants, err := repo.ValidityParticipants(ctx, now.AddDate(0, -o.mois, 0), now)
	if err != nil {
		return err
	}
	restreint := ensembleDeXUID(o.joueurs)
	index := map[[2]string]profilerepo.ValidityParticipant{}
	seen := map[string]bool{}
	var ids []string
	for _, p := range participants {
		if len(restreint) > 0 && !restreint[p.XUID] {
			continue
		}
		index[[2]string{p.MatchID, p.XUID}] = p
		if !seen[p.MatchID] {
			seen[p.MatchID] = true
			ids = append(ids, p.MatchID)
		}
	}
	sort.Strings(ids)
	out.printf("population : %d participants, %d matchs, période de %d mois\n", len(index), len(ids), o.mois)
	samples, indisponibles := collecterEchantillons(ctx, repo, keys, ids, index, max(o.lot, 1))
	for _, key := range keys {
		switch {
		case indisponibles[key] != nil:
			out.printf("\n%s\n  non mesurable : lecture impossible (%v)\n", key, indisponibles[key])
		case len(samples[key]) == 0:
			out.printf("\n%s\n  non mesurable : aucune valeur sur la période (rattrapage du résumé d'usage à faire ?)\n", key)
		default:
			imprimerRapport(out, playerdims.CheckValidity(key, samples[key]), samples[key], now)
		}
	}
	return out.err
}

// imprimerCouverture dit sur combien de matchs et de joueurs la mesure a une valeur.
func imprimerCouverture(out *sortieRapport, samples []playerdims.ValiditySample) {
	matchs, joueurs := map[string]bool{}, map[string]bool{}
	for _, s := range samples {
		matchs[s.MatchID], joueurs[s.XUID] = true, true
	}
	out.printf("  couverture             : %d matchs, %d joueurs\n", len(matchs), len(joueurs))
}

// collecterEchantillons lit chaque famille nécessaire par lots de matchs et range les valeurs par mesure. Une famille
// illisible (colonne absente d'une copie non migrée) rend ses mesures « non mesurables » : elle n'arrête pas les autres.
func collecterEchantillons(
	ctx context.Context, repo lecteurValidite, keys, ids []string,
	index map[[2]string]profilerepo.ValidityParticipant, lot int,
) (map[string][]playerdims.ValiditySample, map[string]error) {
	wanted := map[string]bool{}
	families := map[port.DimFamily]bool{}
	for _, k := range keys {
		wanted[k] = true
		families[famillesDeValidite[k]] = true
	}
	out := map[string][]playerdims.ValiditySample{}
	indisponibles := map[string]error{}
	for family := range families {
		for from := 0; from < len(ids); from += lot {
			obs, err := repo.Observations(ctx, family, port.DimRead{MatchIDs: ids[from:min(from+lot, len(ids))]})
			if err != nil {
				for _, k := range keys {
					if famillesDeValidite[k] == family {
						indisponibles[k] = fmt.Errorf("famille %s : %w", family, err)
						delete(out, k)
					}
				}
				break
			}
			for _, ob := range obs {
				p, ok := index[[2]string{ob.MatchID, ob.XUID}]
				if !ok || !wanted[ob.Key] {
					continue
				}
				out[ob.Key] = append(out[ob.Key], playerdims.ValiditySample{
					XUID: ob.XUID, MatchID: ob.MatchID, StartedAt: p.StartedAt, Value: ob.Value, Outcome: p.Outcome,
				})
			}
		}
	}
	return out, indisponibles
}

// mesuresAExaminer rend les clés demandées, ou toutes les mesures gardées du catalogue.
func mesuresAExaminer(demandees string) ([]string, error) {
	var gardees []string
	for _, d := range playerdims.Catalog() {
		if d.Guarded {
			gardees = append(gardees, d.Key)
		}
	}
	if strings.TrimSpace(demandees) == "" {
		return gardees, nil
	}
	known := map[string]bool{}
	for _, k := range gardees {
		known[k] = true
	}
	var keys []string
	for _, k := range strings.Split(demandees, ",") {
		if k = strings.TrimSpace(k); !known[k] {
			return nil, fmt.Errorf("mesure %q inconnue ou non gardée (gardées : %s)", k, strings.Join(gardees, ", "))
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func ensembleDeXUID(liste string) map[string]bool {
	out := map[string]bool{}
	for _, x := range strings.Split(liste, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out[x] = true
		}
	}
	return out
}

func imprimerRapport(out *sortieRapport, r playerdims.ValidityReport, samples []playerdims.ValiditySample, now time.Time) {
	out.printf("\n%s\n", r.Key)
	imprimerCouverture(out, samples)
	out.printf("  observations           : %d\n", r.Samples)
	out.printf("  pairs/impairs          : %d joueurs, corrélation %.3f (seuil %.1f)\n",
		r.ParityPlayers, r.ParityCorrelation, playerdims.ParityCorrelationMin)
	out.printf("  victoires - défaites   : %d joueurs, écarts positifs %d, négatifs %d, écart global %+.4f\n",
		r.OutcomePlayers, r.PositiveGaps, r.NegativeGaps, r.PooledGap)
	for _, g := range playerdims.OutcomeGapsByPlayer(samples) {
		out.printf("    joueur %s : %d victoires, %d défaites, écart %+.4f\n", g.XUID, g.Wins, g.Losses, g.Gap)
	}
	if r.Kept {
		out.printf("  verdict                : GARDÉE ; ligne à consigner dans playerdims/validity.go :\n")
		out.printf("    %q: {Kept: true, Date: %q, ParityCorrelation: %.3f, WinLossGapSign: %d},\n",
			r.Key, now.Format("2006-01-02"), r.ParityCorrelation, r.GapSign())
		return
	}
	out.printf("  verdict                : ÉCARTÉE (%s)\n", strings.Join(r.Reasons, ", "))
}

// sortieRapport écrit le rapport et garde la première erreur d'écriture, rendue en fin de rapport.
type sortieRapport struct {
	w   io.Writer
	err error
}

func (s *sortieRapport) printf(format string, args ...any) {
	if s.err != nil {
		return
	}
	_, s.err = fmt.Fprintf(s.w, format, args...)
}
