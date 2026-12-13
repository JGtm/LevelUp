// Package weaponprecision rattrape la précision par arme et ses zones (`match_weapon_accuracy`) des matchs dont
// l'artefact de rejeu est déjà rangé. Une seule fonction, [Backfill], sert le démarrage du serveur
// ([ApplyRevision], quand la révision rangée diffère de la projection du binaire) et la commande
// `levelup backfill-weapon-accuracy`.
//
// COÛT ET MEMOIRE : un artefact se lit en entier à la décompression (de 5 à 60 Mo de JSON), mais seuls trois
// champs sont décodés ([replayartifacts.LireDocumentPrecision]) ; les artefacts se lisent UN PAR UN, hors de
// l'écrivain partagé, et rien ne se cuit. Seules les passes projetées (petites) attendent l'écriture.
//
// ECRITURE : par rafales de [DefaultLotSize] matchs, chacune sous un segment court de l'écrivain partagé
// (INSERT seuls, ADR 0019/0026). Avant chaque lecture d'artefact, la passe attend qu'aucune partie ne soit en
// cours (même porte que les temps forts).
//
// REPRISE : la dernière passe d'un match porte `projection_rev` ; un match déjà à la révision courante est sauté,
// donc un arrêt en cours de route (application fermée) ne refait rien et n'empile aucune passe. La révision du
// `sync_meta` partagé ne se range qu'une fois toute la passe réussie : sans échec d'écriture ni artefact illisible
// (un match sans artefact n'a rien à rattraper et ne la retient pas). Un artefact sans bilan par arme (schéma
// ancien) n'écrit aucune ligne : il se relit à un redémarrage qui reprendrait une passe interrompue, jamais
// après une passe complète. Un artefact d'un schéma sans zone est projeté sans zone quand son match n'a aucune
// ligne (la table naît vide : un match sans film garde son rejeu ancien) ; quand le match a déjà des lignes,
// il est sauté et compté `OldSchema`, même avec Force.
package weaponprecision

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"levelup/go-api/internal/analysis/weaponprecision"
	"levelup/go-api/internal/persist"
	"levelup/go-api/internal/sync/replayartifacts"
)

// DefaultLotSize : matchs par rafale d'écriture.
const DefaultLotSize = 100

// DefaultPollEvery : délai entre deux consultations de la porte « partie en cours ».
const DefaultPollEvery = 30 * time.Second

// ErrPartial : l'écriture d'au moins un match a échoué ; la révision n'est pas rangée.
var ErrPartial = errors.New("weaponprecision: rattrapage partiel")

// ErrUnreadable : au moins un artefact présent est resté illisible après une nouvelle lecture ; la révision n'est
// pas rangée (le match garderait ses têtes inconnues pour toujours), le prochain passage ne relit que les matchs en retard.
var ErrUnreadable = errors.New("weaponprecision: artefact illisible")

// Access ouvre les segments de la base partagée : Read pour lire (liste, reprise, révision), Write pour une
// rafale d'écriture. Chaque fonction rend le handle et sa libération.
type Access struct {
	Read  func(ctx context.Context) (*sql.DB, func(), error)
	Write func(ctx context.Context) (*sql.DB, func(), error)
}

// Options règle un rattrapage.
type Options struct {
	TitleSlug string
	// ArtifactPath rend le chemin de l'artefact de rejeu d'un match.
	ArtifactPath func(matchID string) string
	// LotSize : matchs par rafale ; <= 0 vaut DefaultLotSize.
	LotSize int
	// HeavyAllowed : faux tant qu'une partie est en cours ; la passe attend avant chaque artefact. Nil : toujours permis.
	HeavyAllowed func() bool
	// PollEvery : délai entre deux consultations de HeavyAllowed ; <= 0 vaut DefaultPollEvery.
	PollEvery time.Duration
	// Zones : le titre porte `film.weapon_hit_zones` (games.CapFilmWeaponHitZones), lue par l'appelant ; faux, la
	// projection n'écrit aucune zone (colonnes NULL).
	Zones bool
	// Force réécrit aussi les matchs déjà à la révision courante.
	Force bool
	// DryRun projette et compte sans écrire (segment de lecture seulement).
	DryRun bool
	// Match : ne traiter que ce match (identifiant complet du registre) ; vide = tous.
	Match string
	// Limit borne le nombre de matchs projetés ; <= 0 = aucune borne.
	Limit int
	// Observe est appelée pour chaque passe projetée, écrite ou non (lignes de simulation de la commande).
	Observe func(matchID string, batch persist.WeaponAccuracyBatch)
}

// Report est le bilan d'un rattrapage.
type Report struct {
	// Matches : matchs du registre examinés.
	Matches int
	// Current : sautés, leur dernière passe porte déjà la révision courante.
	Current int
	// NoArtifact : sans artefact de rejeu rangé.
	NoArtifact int
	// NoBreakdown : artefact lu, sans bilan par arme (schéma antérieur à 130, film sans tir lu) : rien d'écrit.
	NoBreakdown int
	// OldSchema : artefact d'un schéma antérieur à replayartifacts.SchemaZonesMin dont le match a DÉJÀ des
	// lignes : rien n'est écrit (elles se lisent déjà « zones inconnues »). Sans aucune ligne, un tel artefact est
	// projeté sans zone et n'est pas compté ici. Ce n'est pas un défaut : il ne retient pas la révision, et une
	// régénération du rejeu écrit ses zones par la chaîne de génération.
	OldSchema int
	// Unreadable : artefact présent mais illisible après une seconde lecture ; il est compté et journalisé, et
	// retient la révision ([ErrUnreadable]) : le prochain passage ne relit que les matchs en retard.
	Unreadable int
	// Written : matchs dont la passe est écrite ; Projected : matchs projetés (égal à Written hors simulation).
	Written, Projected int
	// Failed : matchs dont l'écriture a échoué ; FailedExample en nomme un.
	Failed        int
	FailedExample string
}

// Backfill projette la précision par arme de chaque match à artefact dont la dernière passe n'est pas à la
// révision courante (ou de tous avec Force) et écrit les passes par rafales. Rend le bilan, ErrPartial quand
// un match a échoué en écriture, ctx.Err() quand le contexte est annulé (le bilan dit ce qui est fait).
func Backfill(ctx context.Context, acc Access, o Options) (Report, error) {
	var rep Report
	ids, revs, err := listMatches(ctx, acc, o.Match)
	if err != nil {
		return rep, err
	}
	size := o.LotSize
	if size <= 0 {
		size = DefaultLotSize
	}
	var pending []persist.WeaponAccuracyBatch
	for _, id := range ids {
		if o.Limit > 0 && rep.Projected >= o.Limit {
			break
		}
		rep.Matches++
		if !o.Force && revs[id] == weaponprecision.ProjectionRev {
			rep.Current++
			continue
		}
		if err := waitTurn(ctx, o); err != nil {
			return rep, err
		}
		batch, ok := projectMatch(ctx, o, id, revs[id] != "", &rep)
		if !ok {
			continue
		}
		rep.Projected++
		if o.Observe != nil {
			o.Observe(id, batch)
		}
		if o.DryRun {
			continue
		}
		pending = append(pending, batch)
		if len(pending) >= size {
			if err := flush(ctx, acc, o, pending, &rep); err != nil {
				return rep, err
			}
			pending = pending[:0]
		}
	}
	if len(pending) > 0 {
		if err := flush(ctx, acc, o, pending, &rep); err != nil {
			return rep, err
		}
	}
	if rep.Failed > 0 {
		return rep, fmt.Errorf("%w : %d match(s) en échec d'écriture, par exemple %s", ErrPartial, rep.Failed, rep.FailedExample)
	}
	return rep, nil
}

// projectMatch lit l'artefact d'un match et le projette. `hasRows` : le match a déjà des lignes en base. Faux quand il n'y a rien à écrire (le bilan en dit la
// raison). Un artefact absent n'est pas un défaut (il ne retient pas la révision) ; un artefact illisible pour une
// autre raison est relu une fois (lecture concurrente d'une réécriture), puis compté et journalisé en erreur.
func projectMatch(ctx context.Context, o Options, id string, hasRows bool, rep *Report) (persist.WeaponAccuracyBatch, bool) {
	doc, err := replayartifacts.LireDocumentPrecision(o.ArtifactPath(id))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		doc, err = replayartifacts.LireDocumentPrecision(o.ArtifactPath(id))
	}
	if errors.Is(err, os.ErrNotExist) {
		rep.NoArtifact++
		return persist.WeaponAccuracyBatch{}, false
	}
	if err != nil {
		slog.ErrorContext(ctx, "précision par arme : artefact illisible, la révision ne sera pas rangée",
			"title_slug", o.TitleSlug, "match_id", id, "err", err)
		rep.Unreadable++
		return persist.WeaponAccuracyBatch{}, false
	}
	// Un rejeu sans zone ne remplace jamais des lignes en place ; sans aucune ligne, il est projete SANS zone
	// (la regle D-3 vit dans ProjeterPrecision : zones NULL sous le schema 156), pour garder un bilan par arme.
	if o.Zones && doc.SchemaVersion < replayartifacts.SchemaZonesMin && hasRows {
		rep.OldSchema++
		return persist.WeaponAccuracyBatch{}, false
	}
	batch := replayartifacts.ProjeterPrecision(ctx, id, *doc, o.Zones)
	if batch.MatchID == "" {
		rep.NoBreakdown++
		return persist.WeaponAccuracyBatch{}, false
	}
	return batch, true
}

// flush écrit les passes d'une rafale sous UN segment d'écriture, après avoir attendu la fin d'une partie en cours. Un match en échec est compté et journalisé ;
// l'impossibilité d'ouvrir le segment est rendue telle quelle (les passes de la rafale ne sont pas écrites,
// elles se refont au prochain passage).
func flush(ctx context.Context, acc Access, o Options, batches []persist.WeaponAccuracyBatch, rep *Report) error {
	if err := waitTurn(ctx, o); err != nil {
		return err
	}
	db, release, err := acc.Write(ctx)
	if err != nil {
		return fmt.Errorf("weaponprecision: segment d'écriture: %w", err)
	}
	defer release()
	p := persist.NewWeaponAccuracyPersister(db)
	for _, b := range batches {
		if err := p.PersistPass(ctx, b); err != nil {
			slog.ErrorContext(ctx, "précision par arme : écriture échouée", "title_slug", o.TitleSlug, "match_id", b.MatchID, "err", err)
			if rep.Failed == 0 {
				rep.FailedExample = b.MatchID
			}
			rep.Failed++
			continue
		}
		rep.Written++
	}
	return nil
}

// waitTurn attend qu'aucune partie ne soit en cours. Rend ctx.Err() quand le contexte est annulé en attendant.
func waitTurn(ctx context.Context, o Options) error {
	every := o.PollEvery
	if every <= 0 {
		every = DefaultPollEvery
	}
	announced := false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if o.HeavyAllowed == nil || o.HeavyAllowed() {
			return nil
		}
		if !announced {
			announced = true
			slog.InfoContext(ctx, "précision par arme : rattrapage différé jusqu'à la fin de la partie", "title_slug", o.TitleSlug)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(every):
		}
	}
}
