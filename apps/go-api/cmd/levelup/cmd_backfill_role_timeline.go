package main

// cmd_backfill_role_timeline.go — sous-commande `levelup backfill-role-timeline`.
//
// ELLE REMPLIT `shared.match_role_timeline` POUR LES ARTEFACTS DÉJÀ RANGÉS. Le fil de l'eau ne couvre
// que les rejeux générés par les cycles à venir (dérivations post-sync, cf.
// internal/sync/replayartifacts/roles.go) : le corpus existant, et toute passe écrite sous une autre
// révision du calcul, passent par cette commande.
//
// # ELLE NE DÉCODE AUCUN FILM
//
// La source est l'artefact de rejeu déjà rangé (`replayartifacts.LireArtefactRange`) et le tableau
// final du match en base ; la projection est `replayartifacts.ProjeterRoles`, celle du fil de l'eau :
// aucune seconde copie de la règle. Un match sans artefact n'a aucune ligne.
//
// # LA CLÉ DE REPRISE EST LA RÉVISION DU CALCUL
//
// Un match dont la passe retenue porte `calc_rev = roletimeline.Rev` est sauté, sauf `--force`. Une
// passe d'une autre révision, ou l'absence de passe, se (re)projette.
//
// # UN MATCH À LA FOIS, UNE TRANSACTION PAR MATCH
//
// Les rafales d'écriture sont courtes : chaque match s'écrit dans sa propre transaction, aucune
// n'enjambe deux matchs.
//
// # --dry-run N'ÉCRIT RIEN, PAS MÊME UNE MIGRATION
//
// La base est ouverte en LECTURE (cohabite avec un serveur), sans migration ; la commande imprime une
// ligne par match, dont l'accord entre la dernière tranche et le badge de fin de match.
//
// Usage (SERVEUR ARRÊTÉ hors --dry-run) :
//
//	levelup backfill-role-timeline --dry-run --limit 20        # une ligne par match, aucune écriture
//	levelup backfill-role-timeline --match a1b2c3d4,<uuid>     # ces matchs (préfixes 8+ univoques)
//	levelup backfill-role-timeline                             # les révisions différentes, reprenable
//	levelup backfill-role-timeline --db COPIE.duckdb --replays-dir DOSSIER   # sur une copie

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"levelup/go-api/internal/analysis"
	"levelup/go-api/internal/analysis/roletimeline"
	"levelup/go-api/internal/config"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/sync/replayartifacts"
)

// roleTimelineOptions : les réglages de la passe.
type roleTimelineOptions struct {
	titleSlug  string
	limit      int
	force      bool
	dryRun     bool
	match      string
	dbPath     string
	replaysDir string
}

// bilanRoleTimeline : ce que la passe a fait. Un refus n'est pas un échec : il s'écrit avec sa raison.
// `badgeDifferent` compte les passes mesurées dont la dernière tranche ne désigne pas le badge.
type bilanRoleTimeline struct {
	ecrits, mesures, aJour, sansArtefact, sansTableau, echecs, badgeDifferent int
	raisons                                                                   map[string]int
}

func runBackfillRoleTimeline(cfg *config.AppConfig, args []string) error {
	o, err := lireOptionsRoleTimeline(args)
	if err != nil {
		return err
	}
	caps, err := capabilitesDuTitre(cfg, o.titleSlug)
	if err != nil {
		return err
	}
	if !caps.Has(games.CapFilmRoleTimeline) {
		fmt.Printf("le titre %s ne declare pas %s : rien a projeter (passe vide)\n",
			o.titleSlug, string(games.CapFilmRoleTimeline))
		return nil
	}
	pr := cfg.PathResolver()
	if o.dbPath == "" {
		o.dbPath = pr.SharedDBPath(o.titleSlug)
	}
	if o.replaysDir == "" {
		o.replaysDir = pr.ReplayArtifactsDir(o.titleSlug)
	}
	if _, err := os.Stat(o.dbPath); err != nil {
		return fmt.Errorf("base partagee introuvable (%s): %w", o.dbPath, err)
	}
	db, fermer, err := ouvrirSharedCoupDEnvoi(o.dbPath, o.titleSlug, o.dryRun)
	if err != nil {
		return err
	}
	defer fermer()

	ctx := context.Background()
	candidats, err := registreBorne(ctx, db, o.match)
	if err != nil {
		return err
	}
	revs, err := duckdb.ReadRoleTimelineRevs(ctx, db)
	if err != nil {
		return err
	}
	debut := time.Now()
	b := passeRoles{db: db, o: o}.projeterCorpus(ctx, candidats, revs)
	fmt.Print(syntheseRoles(b, time.Since(debut).Round(time.Millisecond)))
	return nil
}

func lireOptionsRoleTimeline(args []string) (roleTimelineOptions, error) {
	fs := flag.NewFlagSet("backfill-role-timeline", flag.ExitOnError)
	o := roleTimelineOptions{}
	fs.StringVar(&o.titleSlug, "title", titlePkg.DefaultSlug, "slug du titre")
	fs.IntVar(&o.limit, "limit", 0, "borne le nombre de matchs projetes (0 = tous)")
	fs.BoolVar(&o.force, "force", false, "re-ecrire meme les matchs dont la passe porte deja la revision courante")
	fs.BoolVar(&o.dryRun, "dry-run", false,
		"projeter et imprimer une ligne par match sans rien ecrire (base en lecture seule, aucune migration)")
	fs.StringVar(&o.match, "match", "", "ne traiter que ces matchs : liste separee par des virgules, identifiants complets ou "+
		"prefixes univoques d'au moins 8 caracteres, resolus contre le registre (refus sinon, rien d'ecrit)")
	fs.StringVar(&o.dbPath, "db", "", "base partagee a traiter (defaut : celle du titre)")
	fs.StringVar(&o.replaysDir, "replays-dir", "", "dossier des artefacts de rejeu (defaut : celui du titre)")
	return o, fs.Parse(args)
}

// passeRoles : ce que la projection d'un lot a besoin de tenir.
type passeRoles struct {
	db *sql.DB
	o  roleTimelineOptions
}

// projeterCorpus lit (et écrit, hors --dry-run) les matchs du lot, UN ARTEFACT À LA FOIS.
func (p passeRoles) projeterCorpus(ctx context.Context, candidats []string, revs map[string]int) bilanRoleTimeline {
	b := bilanRoleTimeline{raisons: map[string]int{}}
	persister := persist.NewRoleTimelinePersister(p.db)
	projetes := 0
	for _, id := range candidats {
		if p.o.limit > 0 && projetes >= p.o.limit {
			break
		}
		if rev, ok := revs[id]; ok && rev == roletimeline.Rev && !p.o.force {
			b.aJour++
			continue
		}
		batch, badge, ok := p.projeterUn(ctx, id, &b)
		if !ok {
			continue
		}
		projetes++
		comptabiliserRoles(&b, batch, badge)
		if p.o.dryRun {
			fmt.Println(ligneDryRunRoles(id, batch, badge))
			continue
		}
		if err := persister.PersistPass(ctx, batch); err != nil {
			fmt.Println("  ECHEC", id, ":", err)
			b.echecs++
			continue
		}
		b.ecrits++
	}
	return b
}

// projeterUn lit l'artefact et le tableau d'UN match et rend sa passe, avec le badge de fin de match
// calculé sur le même tableau. ok faux : rien à écrire (compté au bilan).
func (p passeRoles) projeterUn(
	ctx context.Context, id string, b *bilanRoleTimeline,
) (persist.RoleTimelineBatch, analysis.ScoreboardExtremes, bool) {
	doc, err := replayartifacts.LireArtefactRange(filepath.Join(p.o.replaysDir, titlePkg.ReplayArtifactFileName(id)))
	if errors.Is(err, os.ErrNotExist) {
		b.sansArtefact++
		return persist.RoleTimelineBatch{}, analysis.ScoreboardExtremes{}, false
	}
	if err != nil {
		fmt.Println("  ECHEC", id, ":", err)
		b.echecs++
		return persist.RoleTimelineBatch{}, analysis.ScoreboardExtremes{}, false
	}
	lus, err := replayartifacts.LireMatchsRoles(ctx, p.db, p.o.titleSlug, []string{id})
	if err != nil {
		fmt.Println("  ECHEC", id, ":", err)
		b.echecs++
		return persist.RoleTimelineBatch{}, analysis.ScoreboardExtremes{}, false
	}
	m, ok := lus[id]
	if !ok {
		b.sansTableau++
		return persist.RoleTimelineBatch{}, analysis.ScoreboardExtremes{}, false
	}
	return replayartifacts.ProjeterRoles(id, doc, m), analysis.ComputeMVPLVP(m.Tableau), true
}

func comptabiliserRoles(b *bilanRoleTimeline, batch persist.RoleTimelineBatch, badge analysis.ScoreboardExtremes) {
	if !batch.Measured {
		b.raisons[batch.Reason]++
		return
	}
	b.mesures++
	if !accordeAuBadge(batch, badge) {
		b.badgeDifferent++
	}
}

// accordeAuBadge : la dernière tranche d'une passe mesurée désigne les mêmes joueurs que le badge.
func accordeAuBadge(batch persist.RoleTimelineBatch, badge analysis.ScoreboardExtremes) bool {
	if len(batch.Slices) == 0 {
		return false
	}
	last := batch.Slices[len(batch.Slices)-1]
	return last.MVPXUID == badge.MVPXUID && last.LVPXUID == badge.LVPXUID
}

// ligneDryRunRoles rend la ligne --dry-run d'UN match : mesure ou raison, durée, tranches, estimation,
// changements de MVP et de LVP, accord avec le badge.
func ligneDryRunRoles(id string, batch persist.RoleTimelineBatch, badge analysis.ScoreboardExtremes) string {
	mvp, lvp := changementsDeTitulaire(batch.Slices)
	accord := "-"
	if batch.Measured {
		accord = fmt.Sprintf("%v", accordeAuBadge(batch, badge))
	}
	return fmt.Sprintf("  %-40s mesure=%-5v duree_s=%4d tranches=%3d estime=%-5v changements_mvp=%2d changements_lvp=%2d badge=%s raison=%s",
		id, batch.Measured, batch.MeasuredMS/1000, len(batch.Slices), batch.Estimated, mvp, lvp, accord,
		raisonOuTiret(batch.Reason))
}

// changementsDeTitulaire compte les tranches dont le MVP (le LVP) diffère de la précédente.
func changementsDeTitulaire(slices []persist.RoleTimelineSlice) (mvp, lvp int) {
	for i := 1; i < len(slices); i++ {
		if slices[i].MVPXUID != slices[i-1].MVPXUID {
			mvp++
		}
		if slices[i].LVPXUID != slices[i-1].LVPXUID {
			lvp++
		}
	}
	return mvp, lvp
}

func syntheseRoles(b bilanRoleTimeline, duree time.Duration) string {
	nonMesures := 0
	for _, n := range b.raisons {
		nonMesures += n
	}
	s := fmt.Sprintf("roles : %d ecrits, %d a jour, %d sans artefact, %d sans tableau, %d echecs — %s\n",
		b.ecrits, b.aJour, b.sansArtefact, b.sansTableau, b.echecs, duree)
	s += fmt.Sprintf("projetes : %d mesures (dont %d dont la derniere tranche differe du badge), %d non mesures\n",
		b.mesures, b.badgeDifferent, nonMesures)
	for _, r := range raisonsTriees(b.raisons) {
		s += fmt.Sprintf("  non mesure : %-22s %d\n", r, b.raisons[r])
	}
	return s
}

// raisonsTriees rend les raisons de refus par effectif décroissant, puis par nom.
func raisonsTriees(raisons map[string]int) []string {
	out := make([]string, 0, len(raisons))
	for r := range raisons {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if raisons[out[i]] != raisons[out[j]] {
			return raisons[out[i]] > raisons[out[j]]
		}
		return out[i] < out[j]
	})
	return out
}
