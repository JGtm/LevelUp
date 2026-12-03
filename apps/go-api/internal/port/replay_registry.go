package port

// replay_registry.go — ce que le registre des matchs dit d'un match pour construire son rejeu : son
// identité complète, sa carte, et si le rejeu sait fabriquer son mode.

import (
	"context"
	"time"
)

// ReplayRegistryMatch : une ligne du registre des matchs, telle que la mise en file d'un rejeu la lit.
type ReplayRegistryMatch struct {
	// ID est le match_id COMPLET (le registre est indexé par l'identifiant complet).
	ID string
	// RawMapName est le nom de carte brut du registre, sans espaces de bord ; vide si absent.
	RawMapName string
	// MapID est l'identifiant de carte, sans espaces de bord ; vide si absent.
	MapID string
	// PairName est le nom de mode brut du registre (`pair_name`), sans espaces de bord ; vide si absent.
	PairName string
	// PairID est l'identifiant stable de la paire (`pair_id`) ; vide si absent. Il sert à nommer le mode dans la
	// langue de la requête (asset_translations).
	PairID string
	// UnmanagedMode dit que le rejeu ne fabrique pas le mode du match (règle du prédicat
	// sqlfrag.SQLModeNonGere).
	UnmanagedMode bool
}

// ReplayMatchClock : l'horloge d'un match au registre, de quoi dater un instant de son déroulé.
type ReplayMatchClock struct {
	// StartUTC : le début canonique du match (UTC) ; zéro quand le match est absent ou sans heure de début.
	StartUTC time.Time
	// T0Ms : le coup d'envoi en ms depuis ce début ; nil quand il est inconnu.
	T0Ms *int64
}

// ReplayRegistryRepo lit le registre des matchs (base partagée) et les noms de carte (metadata).
type ReplayRegistryRepo interface {
	// MatchesByIDOrPrefix rend au plus trois matchs dont l'identifiant est matchID ou commence par lui.
	MatchesByIDOrPrefix(ctx context.Context, matchID string) ([]ReplayRegistryMatch, error)
	// MatchClock rend l'horloge du match d'identifiant COMPLET matchID ; vide quand le match est absent.
	MatchClock(ctx context.Context, matchID string) (ReplayMatchClock, error)
	// EnglishMapName rend le nom EN d'une carte (traduction d'asset `en-US`) ; vide si metadata est
	// absente ou ne la connaît pas, l'erreur d'une lecture impossible.
	EnglishMapName(ctx context.Context, mapID string) (string, error)
	// UnmanagedModeMatchIDs rend les identifiants complets des matchs dont le rejeu ne fabrique pas le mode.
	UnmanagedModeMatchIDs(ctx context.Context) ([]string, error)
}
