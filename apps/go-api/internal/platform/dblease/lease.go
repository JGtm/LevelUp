// Package dblease — write lease par chemin DB, partagé entre sync et platform.
//
// Garantit qu'une seule goroutine à la fois écrit dans une base DuckDB donnée.
// Extrait de internal/sync pour permettre à PersistSink (platform/duckdb) de
// partager le même mécanisme sans créer de cycle d'import.
//
// Deux variantes :
//   - AcquireLease(path, timeout) — attente bornée (tests, chemins best-effort).
//   - AcquireLeaseCtx(ctx, path) — attente pilotée par le contexte appelant
//     (syncs longs, backfill, pipeline weapons).
//
// ÉQUITÉ : le bail d'un chemin est un jeton servi dans l'ordre d'arrivée (verrous.Jeton), pour
// les quatre fonctions de prise. À chaque libération, le bail passe directement au plus ancien
// demandeur encore en attente ; un détenteur qui rend puis reprend aussitôt se range derrière
// lui. Aucun demandeur n'attend donc sans fin derrière un détenteur qui rend et reprend (rejeu des
// notes par rafales) : il attend au plus les tenues de ceux arrivés avant lui. Un demandeur qui
// renonce (délai, contexte) quitte la file sans prendre le bail.
//
// Usage :
//
//	release, err := AcquireLeaseCtx(ctx, dbPath)
//	if err != nil { return err }
//	defer release()
package dblease

import (
	"context"
	"fmt"
	"time"

	"levelup/go-api/internal/platform/verrous"
)

const (
	// PlayerLeaseTimeout est le timeout best-effort pour les chemins player courts.
	PlayerLeaseTimeout = 5 * time.Second
	// MetadataLeaseTimeout est le timeout best-effort pour metadata.duckdb.
	MetadataLeaseTimeout = 10 * time.Second
	// SharedLeaseTimeout est le timeout best-effort pour shared_matches_v2.duckdb.
	// Utilisé pour les tests à borne dure et les backfills autonomes.
	SharedLeaseTimeout = 45 * time.Second
)

// leases porte le jeton de chaque chemin DB (registre partagé du dépôt, `platform/verrous`).
var leases verrous.Jetons

// leaseTurn retourne (et crée si absent) le jeton associé à un chemin DB.
func leaseTurn(path string) *verrous.Jeton {
	return leases.De(path)
}

// AcquireLease tente d'acquérir le verrou d'écriture pour un chemin DB, en attendant son tour au
// plus `timeout` (un délai nul ou négatif fait un essai unique).
//
// Retourne une fonction release() à appeler (via defer) une fois l'écriture terminée.
// Retourne une erreur si le verrou n'est pas obtenu dans le délai imparti.
// Préférer AcquireLeaseCtx pour les flux de sync longs.
func AcquireLease(path string, timeout time.Duration) (func(), error) {
	turn := leaseTurn(path)
	if !turn.PrendreAvant(timeout) {
		return nil, fmt.Errorf("write lease timeout (%v) pour %s — autre sync en cours?", timeout, path)
	}
	return turn.Rendre, nil
}

// AcquireLeaseCtx tente d'acquérir le verrou d'écriture pour un chemin DB.
// L'attente s'arrête si le contexte est annulé (opération longue, shutdown).
// Un contexte déjà fini est refusé même verrou libre : pas d'écriture après l'arrêt.
//
// Retourne une fonction release() à appeler (via defer) une fois l'écriture terminée.
// Retourne une erreur si le contexte est annulé avant l'acquisition.
func AcquireLeaseCtx(ctx context.Context, path string) (func(), error) {
	turn := leaseTurn(path)
	if err := turn.Prendre(ctx); err != nil {
		return nil, fmt.Errorf("write lease annulée (contexte fermé) pour %s: %w", path, err)
	}
	return turn.Rendre, nil
}
