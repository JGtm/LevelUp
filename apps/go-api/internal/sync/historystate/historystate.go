// Package historystate porte la règle du rattrapage de l'historique d'un joueur : une seule clé,
// une seule lecture, une seule écriture, un seul budget, pour les deux chemins qui rattrapent (cycle V2, runner Halo 5).
// Le moteur V1 est un delta pur : il ne lit ni n'écrit cet état (il n'emprunte que [MaxDepth], pour le
// parcours de RunFull).
//
// Règle : un delta s'arrête après domain.DeltaKnownRun matchs connus d'affilée, donc une première
// synchronisation interrompue (plafond, fermeture du poste, page perdue) laisserait un trou définitif
// derrière les matchs déjà rangés. Tant que la fin de l'historique n'a pas été vue (clé [Key] absente de `sync_meta`), la
// passe saute les matchs connus au lieu de s'arrêter dessus, et range les inconnus plus anciens
// par tranches de [PassBudget] matchs. La clé se range seulement quand la fin a été vue sans perte.
//
// État illisible : une lecture de la clé en échec n'est jamais prise pour « complet » ([Complete]
// rend l'erreur) : la passe fait un delta ordinaire, n'écrit rien de l'état et reste « en attente ».
//
// Marque-page : une passe de rattrapage qui s'arrête avant la fin range sa position ([SaveCursor],
// clé [CursorKey], voir [Cursor]) pour que la suivante reprenne là au lieu de reparcourir la liste
// depuis le début ; [MarkComplete] l'efface.
//
// Abandon : un match (Infinite) ou une page (Halo 5) qui échoue plusieurs passes de suite est abandonné pour ne
// pas garder le joueur au rattrapage à vie, mais pas pour toujours : [AbandonRetryAfter] plus tard, il est
// retenté ([SkipSet.Due] pour un match, [HoleDue] puis [Reopen] pour une page). Un 404/410 reste exclu.
//
// Bail d'écriture : [MarkComplete], [SaveCursor] et [ClearCursor] écrivent dans la base joueur ; l'APPELANT tient le bail d'écriture
// de ce joueur pendant l'appel (règle ART n°4, `dblease.AcquireWriterCtx` / `AcquirePlayerWriterTimeout`),
// ce paquet n'en prend pas. Le cycle V2 et le runner Halo 5 l'appellent sous le bail joueur de leur passe.
//
// Seul ce paquet nomme ses clés : le garde-rail `archlint.TestHistoryKeyLiteralOnlyInHistorystate`
// refuse leurs littéraux ailleurs.
package historystate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/sync/syncmeta"
)

const (
	// Key est la clé de `sync_meta` qui porte, par joueur, l'instant où une passe a vu la fin de
	// l'historique du titre, suivi de la limite d'historique sous laquelle elle l'a vue (« <horodatage> <limite> »,
	// voir [MarkComplete]). Absente ou vide : l'historique n'a jamais été parcouru jusqu'au bout (ou a
	// été rouvert par [Reopen]). Le nom est inchangé depuis son introduction : un joueur déjà marqué le reste
	// (sa valeur, un horodatage seul, vaut « tout l'historique »).
	Key = "history_complete_at"

	// MaxDepth borne la profondeur d'un parcours de l'historique : au-delà, la passe s'arrête avec
	// un avertissement, sans ranger la fin d'historique. Très au-dessus du plus grand historique
	// connu (7 000 matchs), le plus profond parcours réel reste donc complet.
	MaxDepth = 50_000
)

// passBudgetOverride : le budget posé par [PassBudgetForTest] ; 0 = aucun.
var passBudgetOverride atomic.Int64

// PassBudget est le nombre de matchs inconnus qu'une passe de rattrapage range au plus : le
// plafond par défaut d'une passe de synchronisation, sans valeur propre.
func PassBudget() int {
	if n := passBudgetOverride.Load(); n > 0 {
		return int(n)
	}
	return domain.DefaultSyncOptions().MaxMatches
}

// PassBudgetForTest pose le budget d'une passe de rattrapage (n > 0) pour un test d'intégration qui rejoue
// plusieurs passes sur un petit parc : la persistance d'un match coûte une fraction de seconde, et les passes
// de 200 matchs font des tests de plusieurs minutes. Rend la fonction qui rétablit le budget par défaut. Jamais
// appelée hors des tests.
func PassBudgetForTest(n int) (restore func()) {
	prev := passBudgetOverride.Swap(int64(n))
	return func() { passBudgetOverride.Store(prev) }
}

// ErrNoPlayerDB : Complete a reçu une base joueur absente (handle nil).
var ErrNoPlayerDB = errors.New("historystate: base joueur absente")

// Complete dit si la fin de l'historique a déjà été vue pour ce joueur SOUS LA LIMITE DEMANDÉE : (vrai, nil)
// clé rangée dont la limite est exactement `limit`, (faux, nil) clé absente ou vide ([Reopen] la vide) ou fin
// vue sous une autre limite. La valeur de la clé porte sa limite (« <horodatage> <limite> », voir
// [MarkComplete]) ; une valeur sans limite (joueur marqué avant la limite) vaut « tout l'historique ».
//
// Élargir la limite rouvre le rattrapage, et RESSERRER aussi : la passe reparcourt, saute les matchs connus,
// ne récupère rien et range la fin sous la limite plus étroite. Une fin qui resterait valable sous une limite
// plus large après un resserrement laisserait un trou que rien ne rouvre (plus de N matchs joués avant un
// élargissement ultérieur). Une limite rangée illisible ne vaut pour aucune limite. Une lecture en échec (ou
// une base absente, ErrNoPlayerDB) rend (faux, erreur) : l'état est INCONNU, jamais « complet ». L'appelant ne
// rattrape pas et n'écrit rien de l'état à cette passe (delta ordinaire), garde le joueur « en attente » pour
// que la cadence courte réessaie, et journalise l'erreur.
func Complete(ctx context.Context, db *sql.DB, limit domain.HistoryLimit) (bool, error) {
	if db == nil {
		return false, ErrNoPlayerDB
	}
	value, ok, err := syncmeta.Get(ctx, db, Key)
	if err != nil {
		return false, fmt.Errorf("historystate: lecture de %s: %w", Key, err)
	}
	fields := strings.Fields(value)
	if !ok || len(fields) == 0 {
		return false, nil
	}
	recorded := domain.HistoryLimit{Kind: domain.HistoryLimitAll}
	if len(fields) > 1 {
		if recorded, ok = domain.ParseHistoryLimitKey(fields[1]); !ok {
			slog.WarnContext(ctx, "sync: limite rangée avec la fin d'historique illisible — l'historique sera reparcouru",
				"key", Key, "value", value)
			return false, nil
		}
	}
	return recorded.Key() == limit.Key(), nil
}

// EndSeen dit si la fin de l'historique a déjà été vue pour ce joueur, sous une limite quelconque : (vrai, nil)
// clé rangée et non vide. À la différence de [Complete], une fin vue sous une autre limite compte : la question
// est « le premier parcours de l'historique est-il fini », pas « l'est-il sous la limite courante ». Même contrat
// d'erreur que [Complete] : une lecture en échec, ou une base absente, rend (faux, erreur).
func EndSeen(ctx context.Context, db *sql.DB) (bool, error) {
	if db == nil {
		return false, ErrNoPlayerDB
	}
	value, ok, err := syncmeta.Get(ctx, db, Key)
	if err != nil {
		return false, fmt.Errorf("historystate: lecture de %s: %w", Key, err)
	}
	return ok && strings.TrimSpace(value) != "", nil
}

// MarkComplete range l'instant de fin d'historique dans la base joueur, suivi de la limite sous laquelle la
// fin a été vue (`limit`, lue par [Complete]) : « <horodatage RFC 3339> <limite> ». Une SEULE écriture porte
// les deux, donc jamais un état où la limite serait rangée sans la fin ou la fin sans sa limite. L'appelant tient
// le bail d'écriture du joueur (voir le doc du paquet). Un échec est journalisé : la passe suivante
// reparcourra l'historique (coût borné, les matchs connus sont sautés). Rend vrai quand la clé est rangée,
// faux sinon : l'appelant s'en sert pour dire si la passe laisse l'historique en attente.
func MarkComplete(ctx context.Context, db *sql.DB, gamertag string, limit domain.HistoryLimit) bool {
	if db == nil {
		slog.WarnContext(ctx, "sync: fin d'historique vue mais base joueur indisponible — non rangée", "gamertag", gamertag)
		return false
	}
	if err := syncmeta.Set(ctx, db, Key, time.Now().UTC().Format(time.RFC3339)+" "+limit.Key()); err != nil {
		slog.WarnContext(ctx, "sync: écriture de la fin d'historique échouée", "gamertag", gamertag, "err", err)
		return false
	}
	// La fin rangée prime sur le marque-page : un effacement en échec (journalisé par ClearCursor)
	// laisse une valeur que plus aucune passe ne lit.
	ClearCursor(ctx, db)
	slog.InfoContext(ctx, "sync: fin de l'historique atteinte — les passes suivantes seront des deltas",
		"gamertag", gamertag, "limit", limit.Key())
	return true
}
