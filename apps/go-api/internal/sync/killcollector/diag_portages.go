package killcollector

// diag_portages.go — LES PORTAGES ET LE PLACEMENT D'UN MATCH, SANS RIEN ECRIRE.
//
// Pour la commande de diagnostic `levelup diag-portages` : elle compare les portages que le sync lit
// (`replay.PortagesAuSync`) à ceux du document de rejeu. Cette méthode rejoue la chaîne de la
// production jusqu'au placement des vies — décodage du film, roster, pont d'identité, portages au
// sync, `replay.PlacementDesVies` — par les MÊMES fonctions (`decodeFilmForMatch`, `buildPositionRows`,
// `portagesDuMatch`, `entreeDuPlacement`), et s'arrête avant toute écriture.
//
// Une seule différence avec la passe réelle, sans effet sur les portages ni sur les temps de vie :
// le journal donné au placement est celui du film, non fusionné avec le crédit (il ne sert qu'au
// compte des frags rattachés).

import (
	"context"
	"fmt"

	"levelup/go-api/internal/games"

	"github.com/JGtm/halo-infinite-film-decoder/decfilm"
	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// DiagPortages est ce que la production tient d'un match au moment du placement des vies.
type DiagPortages struct {
	// Portages : les intervalles de port d'objectif par xuid, sur l'horloge du match.
	Portages map[uint64][]replay.IntervalleDePort
	// Vies : le placement de chaque vie nommée.
	Vies []replay.PlacementVie
	// Bilan : ce que la lecture des portages a fait.
	Bilan replay.BilanPortages
	// PontPubliable : faux = aucun portage n'est lu, chaque vie est « non située ».
	PontPubliable bool
}

// PortagesPourDiagnostic rend les portages et le placement d'un match sans écrire en base. Un film
// absent, expiré ou mis de côté rend son issue (autre que [OutcomeWritten]) et une valeur vide.
func (c *KillSourceCollector) PortagesPourDiagnostic(ctx context.Context, matchID string) (DiagPortages, KillSourceOutcome, error) {
	if !c.caps.Has(games.CapFilmKillPositions) || c.mapNames == nil || c.mapBounds == nil {
		return DiagPortages{}, OutcomeNotSupported, fmt.Errorf(
			"positions non câblées ou capability %s absente : aucun placement à rejouer", games.CapFilmKillPositions)
	}
	matchCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	matchCtx = avecReplisDeLaPasse(matchCtx, decfilm.NouveauCompteur())
	defer cloreLaPasse(ctx, matchCtx, matchID)

	_, film, res, outcome, err := c.decodeFilmForMatch(matchCtx, matchID)
	if outcome != OutcomeWritten {
		return DiagPortages{}, outcome, err
	}
	ids, err := c.roster.IdentitiesForMatch(matchCtx, matchID)
	if err != nil {
		return DiagPortages{}, OutcomeNoFilm, fmt.Errorf("roster %s: %w", matchID, err)
	}
	batch := BuildKillSourceBatch(matchCtx, matchID, res, ids)
	entry, err := c.resolveMapBounds(matchCtx, matchID)
	if err != nil {
		return DiagPortages{}, OutcomeNoFilm, fmt.Errorf("carte du match %s: %w", matchID, err)
	}
	if err := refuserSequenceTrouee(film); err != nil {
		return DiagPortages{}, OutcomeNoFilm, fmt.Errorf("film %s inexploitable: %w", matchID, err)
	}
	_, mat, err := buildPositionRows(matchCtx, film, res, entry, ids, batch.Deaths, matchID)
	if err != nil {
		return DiagPortages{}, OutcomeNoFilm, fmt.Errorf("pont d'identité %s: %w", matchID, err)
	}
	portages, bilan := c.portagesDuMatch(matchCtx, matchID, mat, ids)
	radar := c.placement.porteeDe(ids.Variante)
	vies, _ := replay.PlacementDesVies(entreeDuPlacement(mat, ids, batch, portages, radar))
	return DiagPortages{Portages: portages, Vies: vies, Bilan: bilan, PontPubliable: mat.registre.PontPubliable()}, OutcomeWritten, nil
}
