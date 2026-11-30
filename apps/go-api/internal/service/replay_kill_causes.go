package service

// replay_kill_causes.go — LES CAUSES DES FRAGS, AJOUTEES AU DOCUMENT SERVI AU BUREAU.
//
// La cuisson du rejeu range la cause de chaque frag dans un fichier a cote de l'artefact (`replaybuild`,
// kill_causes.go) ; elle n'ecrit rien dans l'artefact. Le service les lit a la requete et les pose sous la cle
// `killCauses` du document servi : lecture d'un petit fichier, jamais de decodage. Un rejeu sans fichier se sert
// tel quel, octet pour octet (la cle est omise quand elle est vide).
//
// AU BUREAU SEULEMENT : [WithReplayKillCauses] n'est pose que par le cablage de la capacite de deploiement
// `UseGameInstall`. Sans l'option, le fichier n'est jamais lu.

import (
	"context"
	"log/slog"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/replayartifact"
)

// WithReplayKillCauses fait servir les causes des frags avec le document de rejeu.
func WithReplayKillCauses() ReplayOption {
	return func(s *replayService) { s.servesKillCauses = true }
}

// killCausesOf rend les causes des frags rangees pour ce match, nil sans l'option, en demo ou sans fichier. Un
// fichier illisible est journalise (et compte par la porte) puis ignore : le rejeu se sert sans ses causes.
func (s *replayService) killCausesOf(ctx context.Context, matchID string) []replaydoc.KillCause {
	if !s.servesKillCauses || s.demoIndexPath != "" {
		return nil
	}
	path := title.KillCausesFileIn(s.artifactsDir, title.FilmShortMatchID(matchID))
	causes, err := replayartifact.ReadKillCauses(path)
	if err != nil {
		slog.WarnContext(ctx, "rejeu : causes des frags illisibles — document servi sans elles",
			"match_id", matchID, "path", path, "err", err)
		return nil
	}
	return causes
}
