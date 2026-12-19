package port

import (
	"context"

	"levelup/go-api/internal/domain"
)

// FinalScoreboard : le tableau des scores FINAL d'un match (les lignes de la page du match, sans
// nom, fantômes écartés, réduites aux colonnes du badge et au rang) et la taille du lobby, qui est TOUJOURS le nombre de ces lignes (bots
// compris) : une place « 1/N » se lit sur un tableau de N lignes.
type FinalScoreboard struct {
	Rows      []domain.ScoreboardRaw
	LobbySize int
}

// FinalScoreboardRepository lit, en UNE lecture bornée par la liste des matchs (ADR 0036), le
// tableau des scores final de chaque match. Sert la place et le titre de fin de match d'une page
// de résultats. Un match absent du résultat n'a pas de ligne de participant.
type FinalScoreboardRepository interface {
	LoadFinalScoreboards(ctx context.Context, matchIDs []string) (map[string]FinalScoreboard, error)
}
