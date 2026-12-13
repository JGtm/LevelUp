// Package duckdb — weapon_accuracy_repo.go : implémentation DuckDB de port.WeaponAccuracyRepository.
//
// Deux sources, une par famille de titre : la table native weapon_accuracy (Halo 5, alimentée par
// halo_5/ingest/weapon_accuracy.go depuis les events weapon_drop) et la précision lue du film (Halo Infinite,
// vue match_weapon_accuracy_latest). Les lectures vivent dans weapon_accuracy_bymatch_repo.go.
//
// ADR 0016 : queries exécutées via SharedReadDB().Get(ctx), connexion directe au fichier
// shared_matches_v2.duckdb du titre. Si aucune des deux sources n'existe, la lecture rend
// games.ErrCapabilityNotSupported (dégradation gracieuse côté service).
package duckdb

// WeaponAccuracyRepo implémente port.WeaponAccuracyRepository.
type WeaponAccuracyRepo struct {
	pdb *PlayerDB
}

// NewWeaponAccuracyRepo crée un WeaponAccuracyRepo lié à un PlayerDB.
func NewWeaponAccuracyRepo(pdb *PlayerDB) *WeaponAccuracyRepo {
	return &WeaponAccuracyRepo{pdb: pdb}
}
