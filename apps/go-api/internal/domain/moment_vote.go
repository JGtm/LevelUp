package domain

import "strings"

// moment_vote.go — LE VOTE D'UN JOUEUR SUR UN MOMENT FORT (D-12). Supprimer le clip d'un moment l'écarte : le rejet est
// rangé comme un vote « nul » (table append-only `highlight_moment_votes_history`, vue `_latest`). Deux lecteurs : la liste
// des temps forts du joueur, qui n'affiche plus le moment écarté, et la vérité terrain du détecteur, qui compte chaque rejet
// comme un vote de plus.

// Valeurs de `highlight_moment_votes_history.vote`, celles de la vérité terrain du détecteur (bon, moyen, nul).
const (
	// MomentVoteNul : le joueur n'en veut pas ; la suppression de son clip le dit.
	MomentVoteNul = "nul"
)

// Origines d'un vote (`highlight_moment_votes_history.source`).
const (
	// MomentVoteSourceClipDeleted : le joueur a supprimé le clip du moment dans sa bibliothèque.
	MomentVoteSourceClipDeleted = "clip_deleted"
)

// MomentVote est un vote d'un joueur sur un moment des temps forts d'un match.
type MomentVote struct {
	// VoterSlug : le joueur qui vote (propriétaire du clip supprimé).
	VoterSlug string
	// MatchID : le match, tel que le rattachement du clip le donne (forme complète ou courte).
	MatchID string
	// MomentID : l'identité du moment dans les temps forts du match.
	MomentID string
	// XUID : le joueur dont le moment montre la vue.
	XUID string
	// Vote : une valeur de [MomentVoteNul] ; Source : une valeur de [MomentVoteSourceClipDeleted].
	Vote, Source string
}

// MomentVoteKey est la clé sous laquelle les lecteurs rangent un moment voté : le match (forme courte, comme le reste des
// temps forts), le moment et le joueur dont il montre la vue.
func MomentVoteKey(shortMatchID, momentID, xuid string) string {
	return strings.ToLower(shortMatchID) + "/" + momentID + "/" + xuid
}
