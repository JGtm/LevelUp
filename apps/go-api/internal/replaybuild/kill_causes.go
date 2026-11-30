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
// se calcule et rien ne s'ecrit. Le fichier se sert au bureau seulement (`service` : `WithReplayKillCauses`).
//
// MEME DISCIPLINE QUE LES FAITS : ecriture atomique, echec journalise et NON FATAL (l'artefact est deja construit),
// jamais d'ecriture quand le puits d'artefact refuserait l'artefact de cette cuisson (les causes d'un document
// refuse n'iraient pas avec celui qui reste en place), jamais d'ecriture pour une cuisson sans ecriture.

import (
	"context"
	"log/slog"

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
	causes := b.killCauses.KillCauses(res, doc)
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
