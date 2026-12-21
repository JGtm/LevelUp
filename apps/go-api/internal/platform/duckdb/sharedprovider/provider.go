package sharedprovider

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	duckdbpkg "levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/platform/readbudget"
)

// defaultReadyTimeout est le délai max d'attente d'un Get pendant un swap RW.
const defaultReadyTimeout = 30 * time.Second

// defaultRetryBaseBackoff est le délai initial du retry exponentiel quand la
// réouverture RO post-sync échoue. Backoff : 1s, 2s, 4s, 8s, 16s = 31s max
// sur 5 tentatives (aligné avec le retry metadata main.go:222-236).
const defaultRetryBaseBackoff = time.Second

// retryMaxAttempts borne le retry loop avant abandon définitif.
const retryMaxAttempts = 5

// defaultDrainTimeout est le délai max d'attente du drain des readers en vol
// avant un swap RW. Dépassé → rollback (le sync engine retentera).
//
// En pratique les Get sont brefs (queries DuckDB <100ms), drain quasi-immédiat.
// Le timeout sert de garde-fou si un consumer fait un Get + transaction longue.
const defaultDrainTimeout = 5 * time.Second

// defaultCloseDrainTimeout est le délai max d'attente du drain à Close.
// Plus court que defaultDrainTimeout — au shutdown on accepte de forcer la
// fermeture du handle plutôt que de bloquer indéfiniment.
const defaultCloseDrainTimeout = 3 * time.Second

// defaultRWHoldWatchdog est le seuil au-delà duquel un writer RW encore tenu
// déclenche un WARN + compteur (étape 0 attribution contention). 2s : les
// fenêtres saines (batch persist) sont sub-seconde, et le budget user-facing
// fail-fast est de 3s — le watchdog pré-alerte donc AVANT l'impact utilisateur.
// Fire par ACQUISITION (une fois), pas en boucle : pas de spam.
const defaultRWHoldWatchdog = 2 * time.Second

// defaultHoldAlarm : durée au-delà de laquelle une prise du writer ou une lecture est journalisée à coup sûr,
// même sous un épisode de dépassements déjà annoncé (hold_journal.go). Les rafales du rejeu ne tiennent
// l'écrivain que 2 s ; 30 s est une tenue anormale.
const defaultHoldAlarm = 30 * time.Second

// defaultSlowSwapThreshold est la durée à partir de laquelle une phase du cycle
// B-swap (drain des readers, swap RO→RW, swap RW→RO) cesse d'être nominale : en
// dessous elle est journalisée en DEBUG, à partir du seuil elle repasse en INFO
// avec sa durée et threshold_ms (cf. logSwapPhase).
//
// Pourquoi démoter le nominal — mesure prod du 2026-08-25 : provider.log prenait
// ~100 Mo/JOUR (rotation quotidienne pleine, ~430 Mo retenus sur un VPS au disque
// contraint), soit 77 331 INFO en 8 h (~2,7 lignes/s) pour ~40 acquisitions du
// writer par minute journalisées 4 fois chacune. 99,8 % de ce volume était du
// cycle nominal, qui noyait le signal utile de la même fenêtre (121 WARN « drain
// timeout » + 2 recoveries StateError).
//
// Pourquoi 2s : même frontière « sain vs suspect » que defaultRWHoldWatchdog —
// les fenêtres saines sont sub-seconde (Get brefs, drain quasi-immédiat) et le
// budget de lecture user-facing fail-fast est de 3s
// (middleware.DefaultUserFacingReadBudget), donc le seuil alerte AVANT l'impact
// utilisateur. <= 0 désactive la remontée INFO (tout en DEBUG).
const defaultSlowSwapThreshold = 2 * time.Second

// Provider est le contrat exposé aux consommateurs. Une implémentation owne
// le handle DuckDB pour un chemin donné et arbitre l'accès lecture/écriture.
//
// Une instance Provider est sûre pour usage concurrent : Get peut être
// appelé depuis N goroutines en parallèle. AcquireWriter est sérialisé via
// dblease.AcquireWriterCtx.
//
// INVARIANT (ADR 0013/0016, mono-process) : ce provider est l'unique owner du
// handle DuckDB pour un chemin donné. Jamais de sql.Open direct sur ce fichier
// ailleurs — RO et RW coexistent via un swap arbitré (drain), pas via des
// handles concurrents (limite native duckdb-go « different configuration »).
// OpenReadOnly partage un handle ref-compté par chemin : une seule référence
// tenue hors du provider survit à la fermeture de son handle RO et fait refuser
// l'OpenReadWrite du swap, à chaque tentative, tant qu'elle n'est pas rendue.
type Provider interface {
	// Get retourne un *sql.DB en mode RO + une fonction release qui DOIT
	// être appelée (typiquement via defer) une fois les lectures terminées.
	// Tant que release n'est pas appelé, le provider considère qu'un reader
	// est en vol — un AcquireWriter concurrent attendra (drain) avant de
	// fermer le handle RO.
	//
	// Si err != nil, release est nil — pas besoin de le defer.
	//
	// Erreurs possibles :
	//   - ErrProviderClosed : le provider est fermé
	//   - ErrSwapFailed     : reopen RO post-sync a échoué (StateError)
	//   - ErrSwapTimeout    : attente swap > readyTimeout
	//   - ctx.Err()         : contexte annulé/expiré
	//
	// Usage idiomatique :
	//
	//	db, release, err := provider.Get(ctx)
	//	if err != nil {
	//	    return err
	//	}
	//	defer release()
	//	var n int
	//	return db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ...").Scan(&n)
	Get(ctx context.Context) (*sql.DB, func(), error)

	// AcquireWriter prend un lease writer exclusif (via dblease), drain les
	// readers en vol, puis bascule le handle global en mode RW.
	//
	// Le WriterHandle retourné DOIT être Released (typiquement via defer).
	// Une vidange expirée sur la borne du provider rend ErrDrainTimeout
	// (transitoire, retentable) ; un ctx appelant fini rend ctx.Err().
	AcquireWriter(ctx context.Context) (*WriterHandle, error)

	// State retourne l'état courant. Lecture atomique, sans verrou.
	State() State

	// Path retourne le chemin absolu de la DB ciblée.
	Path() string

	// Close ferme le handle DuckDB sous-jacent et marque le provider comme
	// fermé. Best-effort drain des readers en vol (timeout court 3s) avant
	// fermeture forcée. Idempotent.
	Close() error
}

// providerImpl est l'implémentation par défaut.
type providerImpl struct {
	path     string
	timezone string

	state atomic.Int32

	// mu protège handle, ready, et les transitions d'état.
	mu     sync.Mutex
	handle *duckdbpkg.DB
	ready  chan struct{}

	// swapBlockStart marque le début de la fenêtre où les Get sont gatés
	// (gateToDraining). Lu à la réouverture RO pour mesurer la durée TOTALE de
	// blocage des lecteurs (drain + maintien RW + reopen). Protégé par p.mu —
	// un seul swap à la fois (dblease sérialise les writers).
	swapBlockStart time.Time

	// rwWindowStart marque l'instant où le handle passe RW (swapToRW). Lu au
	// releaseWriter pour mesurer la fenêtre RW STRICTE (durée pendant laquelle
	// les Get sont gatés en RW). Protégé par p.mu — un seul swap à la fois.
	rwWindowStart time.Time

	// rwHolderLabel : label du DÉTENTEUR courant du writer (ctxkeys.DBWriterLabel),
	// capturé au swapToRW, consommé au releaseWriter pour ventiler la fenêtre RW
	// par détenteur (étape 0 attribution). Protégé par p.mu.
	rwHolderLabel string
	// rwWatchdog : timer armé au passage RW — WARN + compteur si le writer est
	// tenu au-delà de rwHoldWatchdog (les lectures sont gatées pendant ce temps).
	// Désarmé au releaseWriter. Protégé par p.mu ; le callback du timer ne prend
	// AUCUN lock (valeurs capturées) — pas de deadlock possible.
	rwWatchdog *time.Timer
	// rwAlarm : second seuil, plus long, armé en même temps que le watchdog (defaultRWHoldAlarm). Il écrit
	// TOUJOURS sa ligne, même quand le journal des épisodes a tu le premier dépassement : un writer bloqué
	// ne peut pas rester silencieux.
	rwAlarm *time.Timer
	// rwHold : suivi de l'acquisition RW en cours (lectures retenues, dépassement annoncé).
	// Posé au swapToRW, lu au releaseWriter ; protégé par p.mu.
	rwHold *rwHoldRecord
	// holdJournal et readerJournal : un épisode de dépassement = une ligne (hold_journal.go).
	holdJournal   journalDepassements
	readerJournal journalDepassements

	// readers compte les Get en vol : incrémenté sous p.mu quand state=RO,
	// décrémenté par le release retourné. AcquireWriter attend qu'il retombe à
	// zéro avant de fermer le handle, sinon le caller verrait "database is
	// closed". drainCh est le canal d'attente de ce drain, créé à la demande et
	// fermé par le DERNIER release — cf. reader_drain.go pour le motif (un
	// sync.WaitGroup ici a fait paniquer le serveur le 2026-09-16).
	// Tous deux protégés par p.mu.
	readers int
	drainCh chan struct{}
	// enVol : les lecteurs en vol par numéro (instant du Get + appelant), prochainLecteur leur
	// numéroteur ; protégés par p.mu (cf. reader_inflight.go).
	enVol           map[uint64]lecteurEnVol
	prochainLecteur uint64

	// lecteursEnAttente compte les Get endormis sur `ready` (état non « lecture ») ; attentesVidesCh,
	// créé à la demande par l'écrivain qui attend leur passage, est fermé quand le compte retombe à
	// zéro. derniereAdmission date la dernière admission d'un lecteur qui avait attendu. Tous
	// protégés par p.mu (cf. reader_turn.go).
	lecteursEnAttente int
	attentesVidesCh   chan struct{}
	derniereAdmission time.Time

	readyTimeout     time.Duration
	retryBaseBackoff time.Duration
	drainTimeout     time.Duration
	rwHoldWatchdog   time.Duration
	// readerTurnTimeout / readerWindow : attente maximale du passage des lectures en attente avant la
	// fermeture de la porte, puis fenêtre de lecture qui le suit (<= 0 : tour désactivé / sans fenêtre).
	readerTurnTimeout time.Duration
	readerWindow      time.Duration
	// rwHoldAlarm / readerAlarm : durée au-delà de laquelle une prise du writer ou une lecture est journalisée
	// quel que soit l'épisode en cours (<= 0 : désactivé).
	rwHoldAlarm time.Duration
	readerAlarm time.Duration
	// slowSwapThreshold : au-delà de cette durée, une phase du cycle B-swap est
	// journalisée en INFO au lieu de DEBUG (cf. defaultSlowSwapThreshold).
	slowSwapThreshold time.Duration
	// slowReaderThreshold : au-delà, une lecture est journalisée au relâchement (cf.
	// defaultSlowReaderThreshold).
	slowReaderThreshold time.Duration

	failNextReopen atomic.Bool
}

// New ouvre une nouvelle instance Provider sur path en mode read-only.
func New(path string, timezone ...string) (Provider, error) {
	tz := ""
	if len(timezone) > 0 {
		tz = timezone[0]
	}

	handle, err := duckdbpkg.OpenReadOnly(path, tz)
	if err != nil {
		return nil, fmt.Errorf("sharedprovider: open RO %s: %w", path, err)
	}

	p := &providerImpl{
		path:             path,
		timezone:         tz,
		handle:           handle,
		ready:            newClosedChan(),
		readyTimeout:     defaultReadyTimeout,
		retryBaseBackoff: defaultRetryBaseBackoff,
		drainTimeout:     defaultDrainTimeout,
		rwHoldWatchdog:   defaultRWHoldWatchdog,
		rwHoldAlarm:      defaultHoldAlarm,
		readerAlarm:      defaultHoldAlarm,

		readerTurnTimeout: defaultReaderTurnTimeout,
		readerWindow:      defaultReaderWindow,

		slowSwapThreshold:   defaultSlowSwapThreshold,
		slowReaderThreshold: defaultSlowReaderThreshold,
	}
	p.state.Store(int32(StateRO))
	recordStateTransition(StateRO, StateRO)
	return p, nil
}

func newClosedChan() chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

// Get implémente Provider.Get.
func (p *providerImpl) Get(ctx context.Context) (*sql.DB, func(), error) {
	// Fenêtre d'attente d'un swap : readyTimeout par défaut (robuste aux swaps
	// légitimes côté sync). Un caller user-facing peut poser un budget plus court
	// via WithSwapWaitBudget → fail-fast (503 Retry-After) au lieu de pendre 30s
	// quand un sync tient le writer RW. On ne borne QUE l'attente du swap, pas
	// l'exécution des requêtes (le db retourné garde le ctx du caller).
	// Le budget d'une requête est partagé par toutes ses lectures (swapDeadline).
	var deadline time.Time // posé à la première attente réelle
	// Phase 0 — stall lecteur réel : waitStart posé au 1er passage en attente
	// (état non-RO) ; le defer ajoute la durée totale d'attente UNE fois à la
	// sortie (évite le double-comptage entre itérations de la boucle).
	var waitStart time.Time
	compteeRetenue := false
	// enAttente : ce Get figure au compte des lectures en attente (reader_turn.go). Il en sort sous
	// p.mu dès qu'il est admis, ou par le defer sur toute autre sortie.
	enAttente := false
	// budgetOuvert : budget de la requête dont ce Get a ouvert une attente (readbudget.WaitBegin) ; refermé à
	// l'admission, sinon par le defer (expiration, annulation, fermeture).
	var budgetOuvert *readbudget.Budget
	defer func() {
		if budgetOuvert != nil {
			budgetOuvert.WaitEnd(time.Now(), false)
		}
		if !waitStart.IsZero() {
			readerStallNsTotal.Add(time.Since(waitStart).Nanoseconds())
		}
		if enAttente {
			p.mu.Lock()
			p.lecteurQuitteAttenteLocked()
			p.mu.Unlock()
		}
	}()
	for {
		p.mu.Lock()
		s := State(p.state.Load())
		switch s {
		case StateClosed:
			p.mu.Unlock()
			return nil, nil, lectureIndisponible(ctx, ErrProviderClosed)
		case StateError:
			p.mu.Unlock()
			return nil, nil, lectureIndisponible(ctx, ErrSwapFailed)
		case StateRO:
			handle := p.handle
			if handle == nil {
				p.mu.Unlock()
				return nil, nil, lectureIndisponible(ctx, ErrSwapFailed)
			}
			// Track le reader AVANT de relâcher mu — sinon race possible
			// avec un swap qui drain trop tôt (sans nous attendre).
			id := p.trackReaderLocked(nouveauLecteur())
			if enAttente {
				p.lecteurAdmisLocked()
				enAttente = false
				if budgetOuvert != nil {
					budgetOuvert.WaitEnd(time.Now(), true)
					budgetOuvert = nil
				}
			}
			p.mu.Unlock()

			db := handle.SQLDb()
			release := sync.OnceFunc(func() { p.releaseReader(id) })
			return db, release, nil
		}

		// state ∈ {Draining, RW, Reopening} → attendre.
		if waitStart.IsZero() {
			waitStart = time.Now()
			if b, ok := readbudget.From(ctx); ok {
				b.WaitBegin(waitStart)
				budgetOuvert = b
			}
			deadline = swapDeadline(ctx, waitStart, p.readyTimeout)
			readerDelayedTotal.Add(1)
			p.lecteurEntreEnAttenteLocked()
			enAttente = true
		}
		if s == StateRW && !compteeRetenue && p.rwHold != nil {
			compteeRetenue = true
			p.rwHold.lecturesRetenues.Add(1)
		}
		ready := p.ready
		p.mu.Unlock()

		if err := attendreRetourLecture(ctx, ready, deadline); err != nil {
			return nil, nil, err
		}
	}
}

// State implémente Provider.State.
func (p *providerImpl) State() State {
	return State(p.state.Load())
}

// Path implémente Provider.Path.
func (p *providerImpl) Path() string {
	return p.path
}

// Close implémente Provider.Close. Best-effort drain (3s timeout) puis force
// la fermeture du handle. Idempotent.
func (p *providerImpl) Close() error {
	p.mu.Lock()
	prev := State(p.state.Load())
	if prev == StateClosed {
		p.mu.Unlock()
		return nil
	}
	p.state.Store(int32(StateClosed))
	recordStateTransition(prev, StateClosed)
	select {
	case <-p.ready:
	default:
		close(p.ready)
	}
	p.mu.Unlock()
	p.flushJournals()

	// Best-effort drain — ne pas bloquer le shutdown sur des readers stuck.
	drainDone := p.beginDrain()
	timer := time.NewTimer(defaultCloseDrainTimeout)
	select {
	case <-drainDone:
		timer.Stop()
	case <-timer.C:
		// Drain abandonné : on ne laisse AUCUNE attente derrière soi (le canal
		// n'est plus écouté et ne sera jamais fermé).
		p.abandonDrain(drainDone)
		slog.Warn("sharedprovider: Close drain timeout, forcing handle close",
			"path", p.path)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != nil {
		err := p.handle.Close()
		p.handle = nil
		if err != nil {
			return fmt.Errorf("sharedprovider: close %s: %w", p.path, err)
		}
	}
	return nil
}
