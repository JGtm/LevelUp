package port

import (
	"context"
	"io"

	"levelup/go-api/internal/domain"
)

// clips.go — LES CLIPS DES TEMPS FORTS : la file que les routes pilotent, et le rangement du MP4 reçu dans la
// bibliothèque des médias (ADR 0046). La file vit dans `service/clips` ; le rangement est écrit par `ops` derrière
// `ClipMediaStore`, pour que ni la file ni les handlers ne portent de SQL.

// ClipRequestCall : une demande de clips pour un joueur suivi, sur le titre courant.
type ClipRequestCall struct {
	TitleSlug  string
	PlayerSlug string
	Items      []domain.ClipRequestItem
}

// ClipQueue est la file des clips vue par les handlers. Les erreurs sont celles de `domain` : [domain.ErrClipUnavailable],
// [domain.ErrClipNotFound], [domain.ErrClipNotCancellable], [domain.ErrClipClaimLost], [domain.ErrClipTooLarge],
// [domain.ErrClipBadType], [domain.ErrClipInvalid].
type ClipQueue interface {
	// Request met en file les clips des moments demandés. Un doublon (déjà en file, en cours ou déjà rendu) est sans
	// effet. Un moment refusé porte son code dans son résultat ; seule une panne d'ensemble rend une erreur.
	Request(ctx context.Context, call ClipRequestCall) ([]domain.ClipRequestResult, error)
	// State rend la file, la place occupée par les clips et l'espace libre. Lecture seule : elle ne prend aucune tâche.
	State(ctx context.Context) (domain.ClipQueueState, error)
	// Cancel retire un clip de la file ou abandonne son rendu en cours. Rend l'état mis à jour.
	Cancel(ctx context.Context, jobID string) (domain.ClipQueueState, error)
	// SetWarnBytes règle le seuil d'avertissement du total occupé par les clips. Rend l'état mis à jour.
	SetWarnBytes(ctx context.Context, bytes int64) (domain.ClipQueueState, error)
	// NextTask donne à la page de rendu son prochain clip, ou dit pourquoi il n'y en a pas.
	NextTask(ctx context.Context) (domain.ClipNextResponse, error)
	// Progress note l'avancement du rendu et rend `abort` quand la prise est perdue.
	Progress(ctx context.Context, jobID, claim string, progress float64) (domain.ClipProgressResponse, error)
	// Fail déclare l'échec du rendu (code de domain.ClipFailCodeRender ; detail pour le journal seulement).
	Fail(ctx context.Context, jobID, claim, code, detail string) error
	// Receive reçoit le MP4 du clip en flux, le range dans la bibliothèque et clôt le clip. Rien n'est rendu en retour : la
	// page de rendu n'a besoin que du succès, et l'état du clip (prêt, chemin du média) se lit par State.
	Receive(ctx context.Context, jobID, claim string, body io.Reader) error
}

// ClipMedia : ce qu'il faut savoir d'un clip pour le ranger comme média.
type ClipMedia struct {
	TitleSlug  string
	PlayerSlug string
	MatchID    string
	MomentID   string
	XUID       string
	// TempPath : le MP4 reçu, entier, dans un fichier temporaire que le rangement consomme (déplacé ou supprimé).
	TempPath string
	// Stem : le nom du fichier sans extension, pour un nouveau média.
	Stem string
	// StartMatchMs : le début du moment sur l'horloge du match (le coup d'envoi se lit 0) ; nil quand il n'est pas lu. Avec
	// le début du match au registre, il donne la date du clip dans la bibliothèque.
	StartMatchMs *int64
	// StartReplayMs et EndReplayMs : les bornes du moment sur l'axe du rejeu au moment du rendu, rangées avec le clip : elles
	// retrouvent le moment si une révision du détecteur change son identité avant qu'on écarte le clip.
	StartReplayMs, EndReplayMs int64
}

// ClipMediaResult : le média qui porte le clip.
type ClipMediaResult struct {
	MediaID   int64
	FilePath  string
	SizeBytes int64
	// ThumbnailPath : la miniature animée du média, sous la forme stockée en base ; vide quand il n'en a pas.
	ThumbnailPath string
	// Created : faux quand un média de même contenu (même empreinte) existait déjà : rien n'a été créé.
	Created bool
}

// ClipUsage : le total des clips générés présents dans la bibliothèque.
type ClipUsage struct {
	Count int
	Bytes int64
}

// ClipMediaStore range le MP4 reçu dans la bibliothèque des médias et retrouve le média d'un moment. La place occupée
// par les clips se mesure par [ClipUsage] (voir `Deps.Usage` de la file).
type ClipMediaStore interface {
	// Ingest range le clip : un seul média par empreinte de contenu, rattaché au match, au joueur et au moment, et
	// marqué comme clip généré depuis le rejeu 3D. Idempotent : un second appel avec le même contenu rend le média
	// existant (Created faux) et supprime le fichier temporaire.
	Ingest(ctx context.Context, clip ClipMedia) (ClipMediaResult, error)
	// Find rend le média PRÉSENT du clip de ce moment (titre, match, moment et joueur dont le clip montre la vue), s'il
	// existe : ni supprimé par l'utilisateur ni introuvable sur le disque. La file décide d'un doublon sur cette
	// lecture, jamais sur un chemin (la réconciliation avec le disque le change). Faux sans erreur : aucun média.
	Find(ctx context.Context, titleSlug, matchID, momentID, xuid string) (ClipMediaResult, bool, error)
}
