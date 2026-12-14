package duckdb

// kill_distances_repo.go — la distance de chaque frag mesuré, avec son tueur ET sa victime, pour les
// matchs d'une liste. C'est la jointure « mort mesurée » de kill_measured.go, sans classification d'arme :
// seul le couple (tueur, victime) et la distance importent ici. Les mêmes gardes s'appliquent (passe
// publiable, arme unanime, frag unique).

import (
	"context"
	"fmt"
	"time"

	"levelup/go-api/internal/port"
)

const killDistancesQueryTimeout = 30 * time.Second

// MeasuredDistance est la distance 3D, en mètres, d'un frag mesuré. VictimXUID est vide pour une victime
// sans identité (bot).
type MeasuredDistance struct {
	MatchID    string
	KillerXUID string
	VictimXUID string
	Meters     float64
}

// KillDistancesRepo lit les distances de frags sur le SharedReader du joueur.
type KillDistancesRepo struct {
	pdb *PlayerDB
}

// NewKillDistancesRepo construit le dépôt à partir de la player DB.
func NewKillDistancesRepo(pdb *PlayerDB) *KillDistancesRepo { return &KillDistancesRepo{pdb: pdb} }

// LoadKillDistances rend les frags mesurés des matchs donnés, tous joueurs. Liste vide : rien. Table de
// positions absente : games.ErrCapabilityNotSupported.
func (r *KillDistancesRepo) LoadKillDistances(ctx context.Context, matchIDs []string) ([]MeasuredDistance, error) {
	if len(matchIDs) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, killDistancesQueryTimeout)
	defer cancel()
	db, release, err := r.pdb.SharedReadDB().Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("KillDistancesRepo: shared reader: %w", err)
	}
	defer release()
	fragScope, where, args := buildWeaponRangeScope(port.WeaponRangeFilters{MatchIDs: matchIDs, AllPlayers: true})
	measured, err := queryMeasuredKills(ctx, db, measuredKillsQuery(positionsAtKill, fragScope, where), args, "LoadKillDistances")
	if err != nil {
		return nil, echecLecture(ctx, "LoadKillDistances", r.pdb.TitleSlug, positionsAtKill, err)
	}
	out := make([]MeasuredDistance, 0, len(measured))
	for _, m := range measured {
		out = append(out, MeasuredDistance{MatchID: m.matchID, KillerXUID: m.killerXUID, VictimXUID: m.victimXUID, Meters: m.distanceM})
	}
	return out, nil
}
