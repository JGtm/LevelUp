package settings

// replay_3d.go — les règles du réglage « Rejeu 3D » (clé `replay_3d` de app_settings.json).
//
// Défauts : état `non_demande`, plafond du cache de 20 Go (domain.Replay3DDefaultCapBytes), chemins vides,
// préparation des autres matchs d'une carte déjà préparée active (`meme_carte_auto`).
// Les clés absentes d'un objet `replay_3d` partiel gardent ces défauts. Le PATCH refuse un état inconnu
// ou un plafond sous le minimum ([CheckReplay3D], sur les seules clés écrites) ; la LECTURE d'un fichier
// édité à la main replie l'état et le plafond ([normalizeReplay3D], journalisé une fois). Les chemins
// ne sont pas vérifiés ici : le handler le fait, le disque étant son affaire.

import (
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"

	"levelup/go-api/internal/domain"
)

// Erreurs de CheckReplay3D : leur identité fixe le code d'API que le handler rend.
var (
	ErrReplay3DState = errors.New("settings: replay_3d.etat doit valoir non_demande, refuse ou actif")
	ErrReplay3DCap   = errors.New("settings: replay_3d.plafond_cache doit valoir au moins 1 Go")
)

// defaultReplay3D rend le réglage d'un fichier qui n'en dit rien.
func defaultReplay3D() domain.Replay3DSettings {
	return domain.Replay3DSettings{State: domain.Replay3DStateNotAsked, CacheCap: domain.Replay3DDefaultCapBytes, SameMapAuto: true}
}

// validReplay3DState dit si s est l'un des trois états du réglage.
func validReplay3DState(s string) bool {
	switch s {
	case domain.Replay3DStateNotAsked, domain.Replay3DStateRefused, domain.Replay3DStateActive:
		return true
	}
	return false
}

// applyReplay3D applique les clés d'une écriture partielle de `replay_3d`.
func applyReplay3D(cfg *AppSettings, req *domain.Replay3DUpdate) {
	if req == nil {
		return
	}
	if req.State != nil {
		cfg.Replay3D.State = *req.State
	}
	if req.Deploy != nil {
		cfg.Replay3D.Deploy = *req.Deploy
	}
	if req.CacheCap != nil {
		cfg.Replay3D.CacheCap = *req.CacheCap
	}
	if req.Dir != nil {
		cfg.Replay3D.Dir = *req.Dir
	}
	if req.SameMapAuto != nil {
		cfg.Replay3D.SameMapAuto = *req.SameMapAuto
	}
}

// CheckReplay3D refuse une valeur hors bornes parmi les clés ÉCRITES de req (les autres ne sont pas
// jugées : un fichier édité à la main ne bloque pas l'écriture d'une autre clé).
func CheckReplay3D(cfg *AppSettings, req *domain.Replay3DUpdate) error {
	if req == nil {
		return nil
	}
	if req.State != nil && !validReplay3DState(cfg.Replay3D.State) {
		return fmt.Errorf("%w (reçu %q)", ErrReplay3DState, cfg.Replay3D.State)
	}
	if req.CacheCap != nil && cfg.Replay3D.CacheCap < domain.Replay3DMinCapBytes {
		return fmt.Errorf("%w (reçu %d)", ErrReplay3DCap, cfg.Replay3D.CacheCap)
	}
	return nil
}

// replay3DFoldWarned : un repli a déjà été journalisé dans ce processus (Load est appelée à chaque requête).
var replay3DFoldWarned atomic.Bool

// normalizeReplay3D replie un état inconnu sur `non_demande` et un plafond sous le minimum sur le défaut.
func normalizeReplay3D(cfg *AppSettings) {
	folded := false
	if !validReplay3DState(cfg.Replay3D.State) {
		cfg.Replay3D.State, folded = domain.Replay3DStateNotAsked, true
	}
	if cfg.Replay3D.CacheCap < domain.Replay3DMinCapBytes {
		cfg.Replay3D.CacheCap, folded = domain.Replay3DDefaultCapBytes, true
	}
	if folded && replay3DFoldWarned.CompareAndSwap(false, true) {
		slog.Warn("settings: réglage replay_3d hors bornes dans app_settings.json, valeur repliée",
			"etat", cfg.Replay3D.State, "plafond_cache", cfg.Replay3D.CacheCap)
	}
}
