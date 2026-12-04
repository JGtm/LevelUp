// Package replaybuild — artifact_store.go : RANGER un artefact construit AILLEURS.
//
// C'est le dernier maillon du transport (piste F §1) : l'ouvrier n'a aucun port
// entrant, il POUSSE son artefact vers le web, et le web le VALIDE puis le RANGE.
// Ce fichier porte les deux gestes, hors de la couche HTTP — un handler ne décide
// pas de ce qui mérite d'atterrir sur le disque.
//
// TROIS REFUS AVANT LA MOINDRE ÉCRITURE, et l'ordre compte :
//
//  1. ça se désérialise en ReplayDocument (sinon ce n'est pas un artefact) ;
//  2. la version de schéma est CELLE DE CE DÉPÔT (un artefact construit par un
//     décodeur plus ancien se refuse, il ne se range pas — c'est déjà la clé de
//     reprise des backfills, cf. ArtifactUpToDate) ;
//  3. le match est BIEN celui du job (un artefact rangé sous le nom d'un autre
//     match serait servi comme le rejeu de ce match, sans que rien ne le signale).
//
// ET UN QUATRIÈME CAS, QUI N'EST NI UN REFUS NI UNE ÉCRITURE : l'artefact est ACCEPTÉ mais
// RIEN N'EST ÉCRIT, parce qu'il rétrograderait celui déjà en place (compteurs de joueur
// présents sur le disque, absents dans le candidat, même schéma). L'appelant reçoit un accusé
// décrivant CE QUI RESTE RANGÉ, un WARN est journalisé et un compteur monte.
//
// Ce n'est pas une erreur de protocole : l'expéditeur a bien travaillé, avec ce qu'on lui
// avait donné. Le lui rendre en 400 lui ferait perdre son bail et re-décoder deux fois de plus
// pour le même résultat. Le garde ne vit PAS dans ce fichier-ci mais au point d'écriture
// (`writeArtifactBytes`), que ce dépôt partage avec les trois autres écrivains canoniques.
//
// L'ÉCRITURE EST ATOMIQUE (temporaire puis renommage, via platform/atomicfile) :
// le service de lecture sert le fichier tel quel, sans verrou ni version — une
// écriture en place lui ferait servir un artefact à moitié écrit à qui consulte
// pendant le dépôt.
package replaybuild

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// StoredArtifact décrit ce qui a été rangé, tel qu'on le rend à l'ouvrier. Bytes est la taille STOCKÉE (le fichier
// compressé sur disque, cf. internal/replayartifact/gate.go).
type StoredArtifact struct {
	Path          string
	MatchID       string
	Bytes         int
	Tracks        int
	SchemaVersion int
}

// StoreArtifact valide un artefact reçu d'un ouvrier et l'écrit à la place
// canonique du match (PathResolver.ReplayArtifactPath). matchID est celui du JOB,
// jamais celui que l'expéditeur revendique.
//
// Tout refus rend une erreur qui enveloppe domain.ErrBuildArtifactInvalid et
// n'écrit RIEN.
func StoreArtifact(ctx context.Context, repoRoot, titleSlug, matchID string, blob []byte) (StoredArtifact, error) {
	return StoreArtifactAt(ctx, title.NewPathResolver(repoRoot).ReplayArtifactPath(titleSlug, matchID),
		titleSlug, matchID, blob)
}

// StoreArtifactAt est [StoreArtifact] vers un chemin EXPLICITE : mêmes validations, même
// garde anti-régression, même écriture atomique. Il sert les rejeux figés de la démo, rangés
// dans sa disposition (title.DemoLayout.ReplayArtifactPath) et non à la place canonique.
func StoreArtifactAt(ctx context.Context, outPath, titleSlug, matchID string, blob []byte) (StoredArtifact, error) {
	if err := validateArtifact(titleSlug, matchID, blob); err != nil {
		return StoredArtifact{}, err
	}
	// Le garde anti-régression n'est PAS ici : il vit au point d'écriture, que ce dépôt
	// partage avec les trois autres écrivains (cf. writeArtifactBytes). L'accusé décrit ce
	// que le disque porte APRÈS l'appel — donc l'artefact conservé quand l'écriture est
	// refusée, et le nouveau sinon.
	surDisque, err := writeArtifactBytes(ctx, outPath, titleSlug, matchID, blob)
	if err != nil {
		return StoredArtifact{}, fmt.Errorf("écriture artefact %s: %w", outPath, err)
	}
	return StoredArtifact{
		Path: outPath, MatchID: matchID, Bytes: surDisque.Bytes,
		Tracks: surDisque.Tracks, SchemaVersion: surDisque.SchemaVersion,
	}, nil
}

// wouldDowngrade dit si `blob` RÉTROGRADERAIT l'artefact déjà en place : même version de
// schéma, mais des compteurs de joueur présents sur le disque et absents dans le candidat.
// Rend aussi le digest de ce qui est en place, pour que l'appelant sache quoi rapporter.
//
// LE GARDE NE MONTE PAS DE VERSION : à schéma DIFFÉRENT il se tait. Une montée de schéma doit
// TOUJOURS passer — c'est une reconstruction voulue, et un artefact d'un autre schéma ne se
// compare pas à celui-ci.
func wouldDowngrade(outPath string, blob []byte) (enPlace Digest, oui bool) {
	current, ok := ArtifactDigest(outPath)
	if !ok {
		return Digest{}, false // rien à protéger
	}
	incoming, lisible := digestFromBytes(blob)
	if !lisible {
		return current, false
	}
	// LA RÉGRESSION DE DÉCODAGE, ET ELLE EST NEUVE AU LOT 4.4.1. Un artefact cuit par les
	// révisions COURANTES ne se laisse pas écraser par un candidat cuit sous une couche périmée
	// — quel que soit son schéma. Le garde de compteurs ci-dessous, lui, ne parle QU'À schéma
	// égal, et c'est pour cela qu'il ne voyait pas ce cas : une republication venue d'un binaire
	// en retard monte parfois AUSSI le schéma, et se glissait alors dans son silence.
	//
	// LE CRITÈRE EST CE QUE L'ON SAIT PROUVER, et rien de plus : « en place intact, candidat qui
	// ne l'est pas ». Ordonner deux révisions pour dire laquelle est la plus ancienne
	// demanderait de comparer des dates dans des chaînes — une comparaison que rien ne garde, et
	// qui se tromperait au premier rang de la même journée.
	if current.decodageIntact() && !incoming.decodageIntact() {
		return current, true
	}
	// LE PAS EST UNE MARQUE DE FRAÎCHEUR AU MÊME TITRE QUE LE SCHÉMA ([CadenceUpToDate], la source
	// unique). Un artefact au pas courant ne se laisse pas écraser par un candidat à un autre pas (un
	// retour à une grille périmée), et un artefact à un pas périmé se laisse remplacer par un candidat au
	// pas courant : c'est la reconstruction voulue, comme une montée de schéma, que le garde de compteurs
	// ci-dessous ne doit pas arrêter.
	switch {
	case CadenceUpToDate(current.FrameIntervalMS) && !CadenceUpToDate(incoming.FrameIntervalMS):
		return current, true
	case !CadenceUpToDate(current.FrameIntervalMS) && CadenceUpToDate(incoming.FrameIntervalMS):
		return current, false
	}
	if current.Players == 0 {
		return current, false // rien à protéger sur l'axe des compteurs
	}
	if incoming.Players > 0 || incoming.SchemaVersion != current.SchemaVersion {
		return current, false
	}
	return current, true
}

// errRetrograderait : le puits conserverait l artefact en place, que `blob` retrograderait.
var errRetrograderait = errors.New("l artefact retrograderait celui en place")

// refusParLePuits dit, SANS RIEN ECRIRE, pourquoi le puits refuserait de ranger `blob` — ou nil
// s il le rangerait. C est la MEME decision que [StoreArtifact] puis [writeArtifactBytes] : les
// refus de [validateArtifact], puis la garde anti-regression ([wouldDowngrade]). Ses appelants sont
// `rangerLesFaits` et `rangerLesCauses` : des faits, ou les causes des frags, ne s ecrivent que pour un
// artefact que le puits rangerait.
func refusParLePuits(outPath, titleSlug, matchID string, blob []byte) error {
	if err := validateArtifact(titleSlug, matchID, blob); err != nil {
		return err
	}
	if enPlace, oui := wouldDowngrade(outPath, blob); oui {
		return fmt.Errorf("%w (%d joueur(s) en place, schema %d)", errRetrograderait,
			enPlace.Players, enPlace.SchemaVersion)
	}
	return nil
}

// validateArtifact désérialise et contrôle l'artefact.
func validateArtifact(titleSlug, matchID string, blob []byte) error {
	var doc replay.ReplayDocument
	if len(blob) == 0 {
		return fmt.Errorf("%w (corps vide)", domain.ErrBuildArtifactInvalid)
	}
	if titleSlug == "" || matchID == "" {
		return fmt.Errorf("%w (titre et match du job requis)", domain.ErrBuildArtifactInvalid)
	}
	if err := json.Unmarshal(blob, &doc); err != nil {
		return fmt.Errorf("%w (JSON illisible: %v)", domain.ErrBuildArtifactInvalid, err)
	}
	if doc.SchemaVersion != replay.SchemaVersion {
		return fmt.Errorf("%w (schéma %d, attendu %d)",
			domain.ErrBuildArtifactInvalid, doc.SchemaVersion, replay.SchemaVersion)
	}
	// LE PAS EST UNE MARQUE DE FRAICHEUR COMME LE SCHEMA (cf. cadence.go) : un ouvrier d'une autre
	// cadence depose un artefact que le critere jugerait aussitot a recuire.
	if !CadenceUpToDate(doc.FrameIntervalMS) {
		return fmt.Errorf("%w (pas %d ms, attendu %d)", domain.ErrBuildArtifactInvalid,
			FrameIntervalOrHistorical(doc.FrameIntervalMS), CookFrameIntervalMS())
	}
	// La comparaison porte sur la forme COURTE : c'est l'identité sous laquelle
	// l'artefact est rangé (ReplayArtifactPath), donc la seule qui décide où le
	// fichier atterrit. Un ouvrier qui rend l'id complet et un job qui porte la
	// forme courte désignent le même match — et le même chemin.
	if title.FilmShortMatchID(doc.MatchID) != title.FilmShortMatchID(matchID) {
		return fmt.Errorf("%w (match %q, attendu %q)",
			domain.ErrBuildArtifactInvalid, doc.MatchID, matchID)
	}
	if doc.TitleSlug != "" && doc.TitleSlug != titleSlug {
		return fmt.Errorf("%w (titre %q, attendu %q)",
			domain.ErrBuildArtifactInvalid, doc.TitleSlug, titleSlug)
	}
	if len(doc.Tracks) == 0 {
		// Même règle que ErrNoTracks à la construction : un document sans
		// trajectoire se servirait comme un rejeu « propre » d'un match vide.
		return fmt.Errorf("%w (aucune trajectoire)", domain.ErrBuildArtifactInvalid)
	}
	return nil
}

// writeArtifactBytes écrit un artefact déjà sérialisé, ATOMIQUEMENT — SAUF s'il RÉTROGRADERAIT
// celui déjà en place. Rend le digest de ce que le disque porte APRÈS l'appel : le nouvel
// artefact s'il a été écrit, l'ancien s'il a été conservé.
//
// POURQUOI LE GARDE EST ICI, ET NULLE PART AILLEURS. Quatre écrivains canoniques visent ce même
// fichier : le dépôt d'un ouvrier (`StoreArtifact`), le fil de l'eau post-sync (`buildAll`), le
// CLI de rattrapage (`levelup backfill-replay`, y compris `--only-existing`) et l'action admin
// (`RunReplayBuild`). Les trois derniers passent par `BuildMatch` -> `writeArtifact` ; tous les
// quatre finissent ICI. C'est le seul endroit qui voit À LA FOIS le document candidat et le
// fichier en place — le garder à l'étage au-dessus laisserait trois portes ouvertes, et en
// poser quatre copies violerait la règle des <= 2 exemplaires.
//
// LE SCÉNARIO QU'IL FERME. Des faits VIDES produisent un `scoreTimeline.players` vide, donc un
// artefact appauvri qui porte le bon numéro de schéma. Il écraserait alors un artefact riche,
// SILENCIEUSEMENT et sans réparation possible (la sélection post-sync ne voit que les matchs
// insérés d'un cycle). Les occasions sont réelles et connues : un job enfilé AVANT le transport
// des faits, et `chargerFaitsReplay` qui dégrade à vide pour TOUTE une passe de backfill si son
// unique ouverture de base échoue.
//
// C'EST AUSSI LE FILET DU PRÉDICAT DE FRAÎCHEUR. [Digest.HasPlayerCounters] ne peut que
// PRÉSUMER l'appauvrissement (trois vacuités légitimes, cf. son en-tête) : avec ce garde, une
// présomption fausse coûte au pire un décodage gâché, jamais un artefact rétrogradé.
//
// C'EST ENFIN LE POINT D'OBSERVATION de « un rejeu vient de devenir disponible »
// (artifact_events.go) : parce que les quatre écrivains finissent ici, un seul appel suffit
// à couvrir la construction locale COMME la livraison d'un ouvrier. La publication est
// placée APRÈS l'écriture réelle, et NULLE PART AILLEURS : le refus anti-régression
// ci-dessus rend un digest sans erreur alors que RIEN n'a été écrit — annoncer un rejeu
// « prêt » sur ce chemin annoncerait un fichier que personne n'a touché.
//
// titleSlug et matchID sont ceux de l'APPELANT (identité du job / du registre), pas ceux du
// document : cf. ArtifactStored.
func writeArtifactBytes(ctx context.Context, outPath, titleSlug, matchID string, blob []byte) (Digest, error) {
	if enPlace, oui := wouldDowngrade(outPath, blob); oui {
		// Jamais muet : un artefact non écrit doit s'expliquer, sinon l'admin verra une
		// construction « réussie » sans comprendre pourquoi le fichier n'a pas changé.
		slog.WarnContext(ctx, "replaybuild: écriture d'artefact REFUSÉE — elle rétrograderait celui en place "+
			"(compteurs de joueur présents sur disque, absents dans le candidat, même schéma)",
			"match_id", enPlace.MatchID, "path", outPath, "joueurs_en_place", enPlace.Players,
			"schema", enPlace.SchemaVersion, "octets_refuses", len(blob))
		observability.IncCounter("replay_artifact_downgrade_refused_total")
		return enPlace, nil
	}
	ecritPath, stocke, err := replayartifact.Write(ctx, outPath, blob)
	if err != nil {
		return Digest{}, err
	}
	ecrit, _ := digestFromBytes(blob)
	ecrit.Bytes = len(stocke) // taille stockee, cf. internal/replayartifact/gate.go
	// L'en-tete voisin, APRES l'artefact : un fichier .meta plus recent que l'artefact fait foi (cf. artifact_meta.go),
	// un .meta absent ou plus ancien (arret entre les deux ecritures) fait relire l'artefact.
	ecrireEntete(ctx, ecritPath, ecrit, AppVersion())
	retirerBrutAncien(ctx, ecritPath, blob)
	publishArtifactStored(ctx, ArtifactStored{
		TitleSlug: titleSlug, MatchID: matchID, Path: ecritPath,
		Bytes: ecrit.Bytes, Tracks: ecrit.Tracks, SchemaVersion: ecrit.SchemaVersion,
	})
	return ecrit, nil
}

// retirerBrutAncien supprime le fichier brut `{short8}.json` d'une version ancienne, voisin de l'artefact
// `ecritPath` qui vient d'être écrit, et lui seul. Il ne le retire qu'après avoir RELU l'artefact écrit par la
// porte et constaté qu'il rend les octets de `blob` : tant que le nouvel artefact n'est pas relu, le brut reste.
// Son absence est le cas nominal (silence). Un retrait fait se dit (INFO) ; une relecture ou un retrait en échec se
// dit aussi (WARN) sans faire échouer l'écriture, qui a réussi : le brut n'est de toute façon jamais lu.
func retirerBrutAncien(ctx context.Context, ecritPath string, blob []byte) {
	brut := title.ReplayArtifactLegacyOf(ecritPath)
	if brut == "" {
		return
	}
	if _, err := os.Lstat(brut); errors.Is(err, fs.ErrNotExist) {
		return
	}
	relu, err := replayartifact.ReadBytes(ecritPath)
	if err != nil || !bytes.Equal(relu, blob) {
		slog.WarnContext(ctx, "replaybuild: fichier brut d'une version ancienne non retiré — l'artefact écrit ne se relit pas à l'identique",
			"path", brut, "artefact", ecritPath, "err", err)
		return
	}
	switch err := os.Remove(brut); {
	case err == nil:
		slog.InfoContext(ctx, "replaybuild: fichier brut d'une version ancienne retiré", "path", brut)
	case !errors.Is(err, fs.ErrNotExist):
		slog.WarnContext(ctx, "replaybuild: fichier brut d'une version ancienne non retiré", "path", brut, "err", err)
	}
}
