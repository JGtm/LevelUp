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
	// HasWindow, WindowStartMs et WindowEndMs : la fenêtre du moment écarté, sur l'axe du rejeu (images du document x pas, en
	// millisecondes), quand les temps forts du match la donnent. Sans fenêtre (moment absent du fichier), le rejet ne vaut que
	// pour l'identité exacte.
	HasWindow                  bool
	WindowStartMs, WindowEndMs int64
}

// RejectedWindow est la fenêtre rangée avec le rejet d'un moment : le match (forme courte), le joueur dont le moment montre la
// vue, et les bornes du moment écarté sur l'axe du rejeu.
type RejectedWindow struct {
	ShortMatchID, XUID string
	StartMs, EndMs     int64
}

// RejectedMoments est ce qu'un joueur a écarté. Exact : les moments écartés par leur identité, sous la clé de
// [MomentVoteKey] (tous les rejets, avec ou sans fenêtre). Windows : les fenêtres des rejets qui en portent une. Alive : les
// moments que porte un clip vivant du joueur, sous la même clé ; aucun rejet, exact ou par fenêtre, ne les écarte.
type RejectedMoments struct {
	Exact   map[string]struct{}
	Windows []RejectedWindow
	Alive   map[string]struct{}
}

// Len rend le nombre de moments écartés.
func (r RejectedMoments) Len() int { return len(r.Exact) }

// Rejects dit si le moment (match en forme courte, identité, joueur) est écarté : par son identité, ou parce que son acte
// d'ancrage (`anchorMs`, sur l'axe du rejeu ; nil quand le fichier ne le donne pas) tombe dans la fenêtre d'un rejet du même
// match et du même joueur, bornes comprises. Une révision du détecteur qui déplace l'acte d'ancrage change l'identité mais pas
// la fenêtre. Un rejet sans fenêtre ne vaut que par l'identité exacte. Un moment que porte un clip vivant ([RejectedMoments].Alive)
// n'est jamais écarté.
func (r RejectedMoments) Rejects(shortMatchID, momentID, xuid string, anchorMs *int64) bool {
	if _, ok := r.Alive[MomentVoteKey(shortMatchID, momentID, xuid)]; ok {
		return false
	}
	if _, ok := r.Exact[MomentVoteKey(shortMatchID, momentID, xuid)]; ok {
		return true
	}
	if anchorMs == nil {
		return false
	}
	match := strings.ToLower(shortMatchID)
	for _, w := range r.Windows {
		if w.XUID == xuid && w.ShortMatchID == match && *anchorMs >= w.StartMs && *anchorMs <= w.EndMs {
			return true
		}
	}
	return false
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
