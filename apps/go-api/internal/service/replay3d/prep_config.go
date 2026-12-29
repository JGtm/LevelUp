package replay3d

import (
	"context"
	"time"

	"levelup/go-api/internal/analysis/replay3dcache"
	"levelup/go-api/internal/analysis/replay3dqueue"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Valeurs par défaut des rythmes de la préparation.
const (
	// DefaultPollEvery est l'intervalle où la boucle relit l'état d'une construction et où elle cherche la demande
	// suivante quand rien ne l'a réveillée.
	DefaultPollEvery = 2 * time.Second
	// defaultUsageTTL est la durée pendant laquelle la mesure du dossier se réutilise : elle parcourt tous les
	// fichiers construits, et la page de l'onglet Jeux relit l'état toutes les deux secondes.
	defaultUsageTTL = 30 * time.Second
	// DefaultFilmRetryEvery est le délai avant la première reprise d'un match dont le film n'est pas à l'archive ;
	// il double à chaque reprise, jusqu'à [maxFilmRetryDelay].
	DefaultFilmRetryEvery = time.Minute
	maxFilmRetryDelay     = 30 * time.Minute
	// DefaultFilmMaxRetries borne les reprises : avec les délais par défaut, environ deux heures d'attente.
	DefaultFilmMaxRetries = 8
	// DefaultLibrariesRetryEvery est le délai entre deux demandes des éléments communs tant que le jeu se télécharge ;
	// il borne aussi l'attente des matchs retenus une fois le jeu complet. Chaque demande fait analyser les dossiers du
	// jeu par la scène, qui écrit un avertissement.
	DefaultLibrariesRetryEvery = 2 * time.Minute
)

// PrepConfig est ce que la préparation 3D demande au serveur. Chaque champ vide prend son défaut ou désarme la
// partie qu'il sert (dit à chaque champ).
type PrepConfig struct {
	// TitleSupports dit si un titre porte la capacité `film.replay_3d`. Nil : aucun titre.
	TitleSupports func(titleSlug string) bool
	// MatchInfo lit un match au registre. Une erreur se journalise et ferme la demande en échec réessayable.
	MatchInfo func(ctx context.Context, titleSlug, matchID string) (port.Replay3DMatchInfo, error)
	// ReadChunk0 rend le premier morceau du film du match, décompressé, lu à l'archive des films par le lecteur
	// d'archive existant ; [domain.ErrReplay3DFilmMissing] quand le film n'y est pas.
	ReadChunk0 func(titleSlug, matchID string) ([]byte, error)
	// EnsureKillCauses range les causes des frags d'un rejeu qui n'en a pas, depuis les faits rangés. Une erreur est
	// journalisée : le rejeu se prépare sans elles. Nil : rien.
	EnsureKillCauses func(ctx context.Context, titleSlug, matchID string) error
	// HeavyAllowed est la porte du mode jeu (la même que la régénération 2D) : faux pendant une partie. Nil : toujours vraie.
	HeavyAllowed func() bool
	// FreeBytes rend l'espace libre du disque qui porte le chemin. Une erreur journalisée désarme la garde pour cet appel.
	FreeBytes func(path string) (int64, error)
	// MaxAuto : bornes de la préparation automatique ; zéro = [replay3dqueue.DefaultMaxAuto].
	MaxAuto int
	// SameMap lit au registre les cartes et les matchs d'une carte pour préparer de fond les autres matchs d'une carte
	// déjà construite (same_map.go). Nil : cette préparation est désarmée.
	SameMap port.Replay3DSameMapSource
	// MaxBackground : bornes des préparations de fond en attente ; zéro = [replay3dqueue.DefaultMaxBackground].
	MaxBackground int
	// MinFreeBytes : espace à garder libre après une construction ; zéro = [replay3dcache.DefaultMinFreeBytes].
	MinFreeBytes int64
	// PollEvery ; zéro = [DefaultPollEvery].
	PollEvery time.Duration
	// UsageTTL ; zéro = 30 s.
	UsageTTL time.Duration
	// FilmRetryEvery : délai avant la première reprise d'un match dont le film n'est pas à l'archive ; zéro =
	// [DefaultFilmRetryEvery]. FilmMaxRetries : nombre de reprises avant d'abandonner ; zéro = [DefaultFilmMaxRetries].
	FilmRetryEvery time.Duration
	FilmMaxRetries int
	// LibrariesRetryEvery : délai entre deux demandes des éléments communs tant que le jeu se télécharge ; zéro =
	// [DefaultLibrariesRetryEvery].
	LibrariesRetryEvery time.Duration
	// Now rend l'instant présent ; nil = [time.Now].
	Now func() time.Time
}

func (c PrepConfig) maxAuto() int {
	if c.MaxAuto > 0 {
		return c.MaxAuto
	}
	return replay3dqueue.DefaultMaxAuto
}

func (c PrepConfig) minFree() int64 {
	if c.MinFreeBytes > 0 {
		return c.MinFreeBytes
	}
	return replay3dcache.DefaultMinFreeBytes
}

func (c PrepConfig) pollEvery() time.Duration {
	if c.PollEvery > 0 {
		return c.PollEvery
	}
	return DefaultPollEvery
}

func (c PrepConfig) usageTTL() time.Duration {
	if c.UsageTTL > 0 {
		return c.UsageTTL
	}
	return defaultUsageTTL
}

func (c PrepConfig) filmMaxRetries() int {
	if c.FilmMaxRetries > 0 {
		return c.FilmMaxRetries
	}
	return DefaultFilmMaxRetries
}

func (c PrepConfig) librariesRetryEvery() time.Duration {
	if c.LibrariesRetryEvery > 0 {
		return c.LibrariesRetryEvery
	}
	return DefaultLibrariesRetryEvery
}

// filmRetryDelay est l'attente avant la reprise numéro n (1 pour la première) : le délai de base, doublé à chaque
// reprise, plafonné.
func (c PrepConfig) filmRetryDelay(n int) time.Duration {
	base := c.FilmRetryEvery
	if base <= 0 {
		base = DefaultFilmRetryEvery
	}
	ceiling := max(maxFilmRetryDelay, base)
	d := base
	for range n - 1 {
		d = min(d*2, ceiling)
	}
	return d
}

func (c PrepConfig) heavyAllowed() bool { return c.HeavyAllowed == nil || c.HeavyAllowed() }

func (c PrepConfig) supports(titleSlug string) bool {
	return c.TitleSupports != nil && c.TitleSupports(titleSlug)
}

// capBytes rend le plafond du cache des cartes : le réglage, ou son défaut.
func (s *Service) capBytes() int64 {
	if st, err := s.cfg.Settings(); err == nil && st.CacheCap > 0 {
		return st.CacheCap
	}
	return domain.Replay3DDefaultCapBytes
}

// WithPrep pose la configuration de la préparation. À appeler au câblage, avant [Service.Start].
func (s *Service) WithPrep(cfg PrepConfig) *Service {
	s.cfg.Prep = cfg
	return s
}

// now rend l'instant présent, en UTC.
func (s *Service) now() time.Time {
	if s.cfg.Prep.Now != nil {
		return s.cfg.Prep.Now().UTC()
	}
	return time.Now().UTC()
}
