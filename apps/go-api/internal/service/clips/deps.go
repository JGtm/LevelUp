// Package clips tient la file des clips des temps forts : un clip est le MP4 qu'une page de rendu du bureau tire du
// rejeu 3D pour un moment. La file suit le modèle de `internal/replayregen` : demandes persistées (reprise propre après
// un arrêt), un rendu à la fois, doublon sans effet, annulation, attente de la fin d'une partie. Elle n'a pas de
// moteur de rendu : la page du web rend, le serveur DÉCIDE (quand, quoi, dans quelles conditions) et RANGE le MP4.
//
// Ordre des travaux lourds du poste : régénération des rejeux, préparation 3D, clips. Un clip attend donc la partie
// en cours, la synchronisation, la régénération des rejeux et toute construction 3D, puis un disque qui garde au
// moins [domain.ClipMinFreeBytes] libres. Une partie ou une construction 3D qui démarre pendant un rendu l'abandonne : le
// clip repart en tête de file, sans compter comme un échec. Rien n'est jamais supprimé automatiquement.
package clips

import (
	"context"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/port"
)

// Moment : ce que le service des temps forts dit d'un moment demandé.
type Moment struct {
	// XUID : le joueur qui réalise le moment ; sa vue est celle du clip.
	XUID string
	// Kind : la nature du moment, pour la marge d'avant de son clip.
	Kind string
	// StartReplayMs et EndReplayMs : les bornes du moment sur l'axe du rejeu ; ActsMs : les instants de ses actes.
	StartReplayMs, EndReplayMs int64
	ActsMs                     []int64
	// StartMatchMs : le début du moment au chrono du match ; nil quand le coup d'envoi n'est pas lu dans le film.
	StartMatchMs *int64
}

// HighState : l'état de la scène 3D d'un match en haute définition, pour un clip.
type HighState int

const (
	// HighReady : la scène haute définition du match est prête.
	HighReady HighState = iota
	// HighPending : la préparation est en file ou en cours (déjà demandée à la façade).
	HighPending
	// HighFailed : la scène haute définition ne se prépare pas (carte inconnue, jeu absent, place) : le clip échoue.
	HighFailed
)

// Deps : tout ce que la file demande au serveur. Un champ nil désarme la règle qu'il porte, sauf mention.
type Deps struct {
	// Store : le magasin de la file ([FileStore] sur [title.PathResolver.ClipQueuePath]). nil = rien n'est persisté.
	Store Store
	// Media range le MP4 reçu et mesure la place des clips. Obligatoire pour recevoir un clip.
	Media port.ClipMediaStore
	// Participated dit si le joueur a joué le match (la même règle que les routes d'un match). nil : toute demande
	// est refusée (`unavailable`) : une file sans cette garde ne sert personne.
	Participated func(ctx context.Context, playerSlug, matchID string) (bool, error)
	// ResolveMoment rend le moment d'un match depuis les temps forts du match ; il enveloppe
	// [domain.ErrClipMomentNotFound] quand le moment n'y est pas. Obligatoire pour demander un clip.
	ResolveMoment func(ctx context.Context, titleSlug, playerSlug, matchID, momentID string) (Moment, error)
	// MatchInfo rend la carte, le mode et la date du match d'un clip, comme la file du rejeu 3D les nomme. Une erreur ou un
	// match inconnu laissent le clip sans carte. nil : les clips ne portent ni carte, ni mode, ni date.
	MatchInfo func(ctx context.Context, titleSlug, matchID string) (MatchInfo, error)
	// High prépare au besoin et dit l'état de la scène haute définition du match d'un clip ; il demande lui-même la
	// préparation à la façade quand elle manque. nil : la scène est supposée prête.
	High func(ctx context.Context, job domain.ClipJob) (HighState, error)
	// HeavyAllowed : la porte du mode jeu ; faux pendant une partie.
	HeavyAllowed func() bool
	// SyncRunning : un cycle de synchronisation est en cours.
	SyncRunning func() bool
	// ReplayRegenBusy : le lot de régénération des rejeux tourne, ou une génération de rejeu est en vol.
	ReplayRegenBusy func() bool
	// Preparation3DBusy : une construction 3D tourne (jamais une demande qui attend, ni son film). Elle retient la prise
	// d'un clip ET coupe un rendu en cours qu'elle surprend : le clip repart en tête, comme pour une partie.
	Preparation3DBusy func() bool
	// Scene3DStarting : la scène 3D voulue par le réglage n'est pas encore ouverte, le démarrage du serveur est en train de
	// l'ouvrir. Retient la prise d'un clip le temps de cette ouverture (quelques secondes) au lieu de le faire échouer.
	Scene3DStarting func() bool
	// FreeBytes : l'espace libre du disque qui porte les clips. En erreur, la garde s'efface (journalisé) : un disque
	// qui ne se lit pas ne bloque pas la file pour toujours.
	FreeBytes func() (int64, error)
	// Usage : le total des clips générés présents dans la bibliothèque, tous titres. nil : zéro.
	Usage func(ctx context.Context) (port.ClipUsage, error)
	// TempDir : le dossier de réception d'un MP4 (même volume que la bibliothèque, pour un simple renommage). Doit
	// exister ou être créable ; en erreur, la réception est refusée sans rien créer. Obligatoire pour recevoir un clip.
	TempDir func(ctx context.Context, titleSlug, playerSlug string) (string, error)
	// MediaStored est appelé quand un clip entre dans la bibliothèque (galerie : version du flux). nil = rien.
	MediaStored func()
	// RenderFinished est appelé une fois quand le rendu d un clip s est terminé et que son MP4 est rangé : le clip est prêt.
	// Il ne bloque pas. nil = rien.
	RenderFinished func(ctx context.Context)

	// MaxBytes : la taille maximale du MP4 reçu ; zéro = [domain.ClipMaxBytes].
	MaxBytes int64
	// FPS : la cadence servie à la page de rendu, 30 ou 60 ; toute autre valeur = [DefaultFPS].
	FPS int
	// Every : la période de surveillance du rendu en cours ; zéro = [DefaultEvery].
	Every time.Duration
	// StaleAfter : le silence de la page de rendu au-delà duquel le rendu est repris ; zéro = [DefaultStaleAfter].
	StaleAfter time.Duration
	// MaxAttempts : les prises qui calent avant l'échec ; zéro = [DefaultMaxAttempts].
	MaxAttempts int
	// Now : l'horloge ; nil = time.Now.
	Now func() time.Time
}

// Valeurs par défaut de la file.
const (
	// DefaultFPS : 30 images par seconde tant que la mesure du rendu (C.1) n'a pas validé 60.
	DefaultFPS = domain.ClipFPS30
	// DefaultEvery : le pas de la surveillance du rendu en cours.
	DefaultEvery = 5 * time.Second
	// DefaultStaleAfter : un rendu qui n'a rien dit depuis deux minutes est repris.
	DefaultStaleAfter = 2 * time.Minute
	// DefaultMaxAttempts : un clip dont le rendu cale trois fois échoue.
	DefaultMaxAttempts = 3
	// retryAfterS : le délai conseillé à la page quand la file n'a rien à lui donner.
	retryAfterS = 10
	// maxDone : les échecs et les annulations que la file garde (le plus ancien sort). Les clips prêts ne sont pas bornés.
	maxDone = 200
)

func (d Deps) fps() int {
	if d.FPS == domain.ClipFPS60 {
		return domain.ClipFPS60
	}
	return DefaultFPS
}

func (d Deps) maxBytes() int64 {
	if d.MaxBytes > 0 {
		return d.MaxBytes
	}
	return domain.ClipMaxBytes
}

func (d Deps) every() time.Duration {
	if d.Every > 0 {
		return d.Every
	}
	return DefaultEvery
}

func (d Deps) staleAfter() time.Duration {
	if d.StaleAfter > 0 {
		return d.StaleAfter
	}
	return DefaultStaleAfter
}

func (d Deps) maxAttempts() int {
	if d.MaxAttempts > 0 {
		return d.MaxAttempts
	}
	return DefaultMaxAttempts
}

func (d Deps) now() time.Time {
	if d.Now != nil {
		return d.Now().UTC()
	}
	return time.Now().UTC()
}
