package domain

import "strings"

// moment_vote.go — LE VOTE D'UN JOUEUR SUR UN MOMENT FORT (D-12). Supprimer le clip d'un moment l'écarte : le rejet est
// rangé comme un vote « nul » (table append-only `highlight_moment_votes_history`, vue `_latest`). Un seul lecteur : la
// liste des temps forts du joueur, qui n'affiche plus le moment écarté tant qu'aucun clip vivant ne le porte.

// MomentVoteNul : valeur de `highlight_moment_votes_history.vote` quand le joueur n'en veut pas ; la suppression de son
// clip le dit.
const MomentVoteNul = "nul"

// MomentVote est un vote d'un joueur sur un moment des temps forts d'un match.
type MomentVote struct {
	// VoterSlug : le joueur qui vote (propriétaire du clip supprimé), tel que [MomentVoter] le normalise.
	VoterSlug string
	// MatchID : le match, tel que le rattachement du clip le donne (forme complète ou courte).
	MatchID string
	// MomentID : l'identité du moment dans les temps forts du match.
	MomentID string
	// XUID : le joueur dont le moment montre la vue.
	XUID string
	// Vote : une valeur de [MomentVoteNul].
	Vote string
}

// MomentVoteKey est la clé sous laquelle les lecteurs rangent un moment voté : le match (forme courte, comme le reste des
// temps forts), le moment et le joueur dont il montre la vue.
func MomentVoteKey(shortMatchID, momentID, xuid string) string {
	return strings.ToLower(shortMatchID) + "/" + momentID + "/" + xuid
}

// MomentVoter est la forme sous laquelle un joueur est rangé et lu dans les votes : sans espace de bord, en minuscules.
// L'écriture (propriétaire du média) et la lecture (gamertag du joueur actif) la partagent : leurs casses peuvent différer.
func MomentVoter(slug string) string {
	return strings.ToLower(strings.TrimSpace(slug))
}
