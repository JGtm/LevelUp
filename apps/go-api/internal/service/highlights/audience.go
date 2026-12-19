package highlights

import (
	"context"
	"maps"
)

// audience.go — DE QUI LES TEMPS FORTS SE LISENT : le joueur de la page et ses amis, jamais un inconnu (un joueur
// du film qui n'est pas l'un des deux).
//
// UN SEUL POINT DE FILTRAGE. Le fichier par match garde tous les joueurs du film ; seule la lecture filtre, et elle
// passe toujours par [Audience.Players] : la route d'un match (la page du match et les repères du rejeu), la liste d'un
// périmètre de matchs (Médias) et la demande de clips (le moment d'un inconnu est refusé).
//
// Les amis sont ceux du joueur de la page (liste d'amis par joueur, en gamertags), résolus en xuids par l'appelant : le
// xuid est la clé d'identité (ADR 0035), le gamertag n'est que le nom que les réglages d'amis portent. Un ami que rien ne
// résout en xuid n'est pas listé ; une liste d'amis illisible laisse le joueur de la page seul.

// FriendXUIDs rend l'ensemble des xuids des amis du joueur de la page ; nil ou vide : aucun ami. Un échec de lecture se
// journalise chez l'appelant et rend l'ensemble vide : il ne s'ouvre jamais sur les inconnus.
type FriendXUIDs func(ctx context.Context) map[string]struct{}

// Audience est l'ensemble des joueurs dont on lit les temps forts, pour le joueur d'une page.
type Audience struct {
	active  string
	friends FriendXUIDs
}

// NewAudience construit l'audience du joueur `activeXUID` et de ses amis. `friends` nil : aucun ami.
func NewAudience(activeXUID string, friends FriendXUIDs) *Audience {
	return &Audience{active: activeXUID, friends: friends}
}

// Players rend les xuids lisibles : le joueur de la page et ses amis. Une audience nil ne lit personne.
func (a *Audience) Players(ctx context.Context) map[string]struct{} {
	out := map[string]struct{}{}
	if a == nil {
		return out
	}
	if a.friends != nil {
		maps.Copy(out, a.friends(ctx))
	}
	if a.active != "" {
		out[a.active] = struct{}{}
	}
	delete(out, "")
	return out
}

// Allows dit si les temps forts de `xuid` se lisent.
func (a *Audience) Allows(ctx context.Context, xuid string) bool {
	_, ok := a.Players(ctx)[xuid]
	return ok
}
