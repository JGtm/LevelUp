package replaybuild

// kill_causes.go — RANGER LES CAUSES DES FRAGS D'UN MATCH, A COTE DU REJEU ET JAMAIS DEDANS.
//
// La cause de chaque frag (nature de la source du degat fatal, modificateur) se lit dans le resultat du
// decodage `killsource` que la cuisson tient deja : sur le chemin du film, celui qu'elle vient de decoder ; sur
// le chemin des faits, celui que les faits frais portent. Aucun des deux chemins ne decode plus qu'avant : l'appel
// ne fait que relire un resultat deja en memoire, avec le document que la cuisson vient de produire.
//
// Le calcul est celui de la scene 3D (`internal/scene3d`, derriere l'etiquette `scene3d`), joint par l interface
// [KillCauseSource] : ce paquet n'importe pas la scene. Sans source posee ([Builder.WithKillCauses]), rien ne
// se calcule et rien ne s'ecrit. Le fichier se sert par le document complet de la scène 3D seulement (`service` : `NewReplayFullDocumentService`).
//
// MEME DISCIPLINE QUE LES FAITS : ecriture atomique, echec journalise et NON FATAL (l'artefact est deja construit),
// jamais d'ecriture quand le puits d'artefact refuserait l'artefact de cette cuisson (les causes d'un document
// refuse n'iraient pas avec celui qui reste en place), jamais d'ecriture pour une cuisson sans ecriture.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// KillCauseSource lit la cause de chaque frag d'un match dans le resultat du decodage de la source de degat du film
// (celui que la cuisson tient deja) et dans le document de rejeu publie. Il ne decode rien. Un resultat vide
// (decodage absent, lecture ligne par ligne non publiable) veut dire « aucune cause », jamais une erreur.
//
// L'interface vit ici, chez son consommateur, et non dans `port/` : un contrat de port ne nomme pas un type du
// decodeur de plus (`archlint/port_types_decodeur_test.go`). L'implementation est celle de la scene
// (`internal/scene3d`, derriere l'etiquette `scene3d`) ; ce paquet ne l'importe pas.
type KillCauseSource interface {
	KillCauses(res *decfilm.Result, doc replay.ReplayDocument) []replaydoc.KillCause
}

// WithKillCauses pose la source des causes des frags : chaque cuisson range alors, a cote du rejeu, le fichier des
// causes de son match. Nil, ou sans appel : aucune cause calculee ni rangee. Chainable.
func (b *Builder) WithKillCauses(src KillCauseSource) *Builder {
	b.killCauses = src
	return b
}

// causesDe est l'UNIQUE appel du port des causes : la cuisson et le calcul depuis les faits rangés passent par lui.
func (b *Builder) causesDe(res *decfilm.Result, doc replay.ReplayDocument) []replaydoc.KillCause {
	return b.killCauses.KillCauses(res, doc)
}

// rangerLesCauses calcule les causes des frags du document que la cuisson vient de produire et les range. `res` est
// le resultat `killsource` de la cuisson (nil sans decodage abouti : aucune cause).
//
// Un resultat vide RETIRE le fichier en place : la cuisson precedente a pu en ranger un, et la cuisson courante,
// qui ne publie plus de cause, ne doit pas laisser les anciennes se servir avec son document.
func (b *Builder) rangerLesCauses(ctx context.Context, matchID string, blob []byte,
	res *decfilm.Result, doc replay.ReplayDocument,
) {
	if b.killCauses == nil {
		return
	}
	if b.sansEcritureDesFaits {
		slog.DebugContext(ctx, "cuisson: causes des frags non ecrites (cuisson sans ecriture)", "match_id", matchID)
		return
	}
	pr := title.NewPathResolver(b.repoRoot)
	if err := refusParLePuits(pr.ReplayArtifactPath(b.titleSlug, matchID), b.titleSlug, matchID, blob); err != nil {
		slog.WarnContext(ctx, "cuisson: causes des frags NON ecrites — le puits refuserait l'artefact de cette cuisson",
			"match_id", matchID, "raison", err)
		return
	}
	chemin := pr.KillCausesPath(b.titleSlug, matchID)
	causes := b.causesDe(res, doc)
	if len(causes) == 0 {
		if err := replayartifact.RemoveKillCauses(chemin); err != nil {
			slog.WarnContext(ctx, "cuisson: causes des frags d'une cuisson precedente non retirees",
				"match_id", matchID, "path", chemin, "err", err)
		}
		return
	}
	if err := replayartifact.WriteKillCauses(ctx, chemin, causes); err != nil {
		slog.ErrorContext(ctx, "cuisson: causes des frags non ecrites", "match_id", matchID, "path", chemin, "err", err)
		return
	}
	slog.InfoContext(ctx, "cuisson: causes des frags ecrites", "match_id", matchID, "path", chemin, "causes", len(causes))
}

// Erreurs de [Builder.CausesDepuisLesFaits].
var (
	// ErrCausesSansSource : aucune source de causes n'est posée ([Builder.WithKillCauses]).
	ErrCausesSansSource = errors.New("replaybuild: aucune source des causes des frags")
	// ErrCausesSansFaits : les faits rangés du match sont absents, périmés ou illisibles ; les causes se rangeront
	// à la prochaine cuisson du rejeu, qui les produit en même temps que lui.
	ErrCausesSansFaits = errors.New("replaybuild: faits du match absents ou périmés, causes des frags non calculées")
)

// CausesDepuisLesFaits calcule et range les causes des frags d'un rejeu DÉJÀ GÉNÉRÉ, depuis ses faits rangés et
// son artefact : ni film lu, ni décodage, et l'artefact lui-même n'est pas touché. C'est le chemin des rejeux
// que la cuisson a rangés avant que les causes existent. Rend le nombre de causes rangées.
//
// Sans effet quand le fichier des causes existe déjà (une cuisson courante le tient à jour) ou que la cuisson est
// sans écriture. Un résultat de kill-feed non publiable, ou aucune cause, ne range rien. mapNames sont les
// identités de carte candidates (cf. [Builder.ResolveMapEntry]) : elles valident l'en-tête des faits.
func (b *Builder) CausesDepuisLesFaits(ctx context.Context, matchID string, mapNames []string) (int, error) {
	if b.killCauses == nil {
		return 0, ErrCausesSansSource
	}
	pr := title.NewPathResolver(b.repoRoot)
	chemin := pr.KillCausesPath(b.titleSlug, matchID)
	if b.sansEcritureDesFaits {
		return 0, nil
	}
	if _, err := os.Stat(chemin); err == nil {
		return 0, nil
	}
	entry, err := b.ResolveMapEntry(mapNames)
	if err != nil {
		return 0, err
	}
	faits, _ := b.lireLesFaitsFrais(ctx, matchID, entry)
	if faits == nil {
		return 0, ErrCausesSansFaits
	}
	raw, err := replayartifact.ReadBytes(pr.ReplayArtifactPath(b.titleSlug, matchID))
	if err != nil {
		return 0, fmt.Errorf("artefact de rejeu illisible pour les causes des frags: %w", err)
	}
	var doc replay.ReplayDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return 0, fmt.Errorf("artefact de rejeu invalide pour les causes des frags: %w", err)
	}
	causes := b.causesDe(faits.Kills, doc)
	if len(causes) == 0 {
		return 0, nil
	}
	if err := replayartifact.WriteKillCauses(ctx, chemin, causes); err != nil {
		return 0, err
	}
	slog.InfoContext(ctx, "cuisson: causes des frags rangees depuis les faits", "match_id", matchID, "path", chemin, "causes", len(causes))
	return len(causes), nil
}

// RangerLesCausesDepuisLesFaits est [Builder.CausesDepuisLesFaits] pour l'appelant qui ne tient pas de constructeur :
// il le monte sur la racine et le titre, avec la source des causes donnée. Aucun film n'est décodé.
func RangerLesCausesDepuisLesFaits(ctx context.Context, repoRoot, titleSlug, matchID string, mapNames []string,
	src KillCauseSource,
) (int, error) {
	b, err := NewBuilder(ctx, repoRoot, titleSlug)
	if err != nil {
		return 0, err
	}
	return b.WithKillCauses(src).CausesDepuisLesFaits(ctx, matchID, mapNames)
}
