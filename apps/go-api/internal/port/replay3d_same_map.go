package port

import (
	"context"
	"time"
)

// Replay3DSameMapWindow est la fenêtre de la préparation de fond des autres matchs d'une carte : seuls les matchs des
// trente derniers jours, comptés à l'heure de début canonique du registre, s'y rangent. Un match plus ancien se prépare à
// son ouverture. C'est un choix du produit, sans réglage.
const Replay3DSameMapWindow = 30 * 24 * time.Hour

// replay3d_same_map.go — ce que la préparation 3D lit au registre pour préparer d'elle-même les autres matchs d'une
// carte déjà construite.
//
// Le lien d'un match à sa carte : la scène nomme la carte d'un match par sa clé (module de la carte, ou identifiant
// d'actif de la carte pour une carte Forge), qu'elle tire du premier morceau du film à l'enregistrement. Un match
// que la scène n'a pas encore enregistré n'a donc pas de clé que LevelUp puisse calculer ; LevelUp le relie à la
// carte par l'identifiant de carte du registre (`match_registry.map_id`, l'actif de la carte), qui est la même
// carte que celle du film. La version de la carte (`map_version_id`) n'entre pas dans la clé de la scène : une
// carte Forge se distingue par son actif, ses variantes par le calque propre à chaque match.

// Replay3DMapMatch est un match joué sur une carte, candidat à la préparation automatique.
type Replay3DMapMatch struct {
	// MatchID est l'identifiant complet du registre.
	MatchID string
	// XUID est un joueur suivi qui a joué le match : son jeton sert aux lectures de l'API Halo.
	XUID string
	// EndedAt est la fin du match (UTC) ; zéro quand le registre n'en porte pas.
	EndedAt time.Time
}

// Replay3DSameMapSource lit, pour un titre, les cartes des matchs et les matchs d'une carte.
type Replay3DSameMapSource interface {
	// MapIDs rend, pour chaque match de matchIDs que le registre connaît et dont il nomme la carte, l'identifiant de
	// cette carte. Les autres n'y figurent pas.
	MapIDs(ctx context.Context, titleSlug string, matchIDs []string) (map[string]string, error)
	// MatchesOnMap rend les matchs de la carte mapID joués par un joueur suivi du titre dans la fenêtre
	// [Replay3DSameMapWindow] qui précède now, dont le rejeu 2D est rangé et dont le mode se rejoue, le plus récent
	// d'abord. Aucune écriture.
	MatchesOnMap(ctx context.Context, titleSlug, mapID string, now time.Time) ([]Replay3DMapMatch, error)
}
