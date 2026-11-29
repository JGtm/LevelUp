package pool

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"levelup/go-api/internal/platform/ratebudget"
)

// poolImpl implémente Pool avec round-robin PolicyAnyPublic et pinned PolicyPinnedPlayer.
// Gère N tokens en parallèle, chacun avec son rate limiter (RPS par token).
type poolImpl struct {
	resolver Resolver

	// titleSlug : titre propriétaire du pool (Phase 1.6). Un pool est mono-titre
	// (Discovery scanne les sources d'UN titre) ; titleSlug compose la clé des
	// slots pour interdire toute collision/contamination cross-titre.
	titleSlug string

	// Slots : chaque slot = 1 token réactivé + rate limiter (HaloAPIClient).
	slots []*slot
	// slotsByKey : clé composite (titleSlug, gamertag) → slot index (PolicyPinnedPlayer).
	// Cf. gtKey. La clé inclut le titre pour le multi-titres (Phase 1.6).
	slotsByKey map[string]int
	slotMu     sync.RWMutex

	// Round-robin pour PolicyAnyPublic — canal buffered.
	anyPublicChan chan int // indice slot

	// Configuration.
	maxSize         int
	perTokenRPS     int
	refreshInterval time.Duration
	globalCooldown  time.Duration

	// État global de cooldown (429/503).
	coolingDown    bool
	cooldownUntil  time.Time
	cooldownMu     sync.Mutex
	cooldownCancel context.CancelFunc // canceller le refresher loop pour respecter cooldown
	cooldownCtx    context.Context
	consecutive429 int // compteur backoff exponentiel 429 (protégé par cooldownMu)

	// Goroutine refresher en arrière-plan.
	stopOnce sync.Once
	stopCh   chan struct{}

	// consent : les décisions de SetShared, lues par AddOrUpdateSource pour ne pas les écraser (pool_sharing.go).
	consent consentLog

	// fill : la résolution des comptes en tâche de fond (PoolOptions.ResolveInBackground). Nil sinon.
	fill *bootFill
	// afterFailedTryHook : crochet de test, appelé entre un essai d'acquisition publique infructueux et la
	// mise en attente. Nil en production.
	afterFailedTryHook func()
}

// hotAddPublicSlots : places du tour de rôle réservées aux slots ajoutés après le démarrage.
const hotAddPublicSlots = 16

// poolTitleOf retourne le premier titleSlug non vide parmi les sources — le
// titre propriétaire du pool (les sources d'un même scan partagent ce titre).
func poolTitleOf(sources []CredentialSource) string {
	for _, s := range sources {
		if s.TitleSlug != "" {
			return s.TitleSlug
		}
	}
	return ""
}

// newPoolImpl assemble le pool et son cooldown. opts porte déjà ses valeurs par défaut. Le tour de rôle
// public n'est pas rempli : l'appelant y pose les indices des slots qu'il a créés.
func newPoolImpl(
	resolver Resolver, title string, slots []*slot, slotsByKey map[string]int, publicCap int, opts PoolOptions,
) *poolImpl {
	cooldownCtx, cancel := context.WithCancel(context.Background())
	return &poolImpl{
		resolver:        resolver,
		titleSlug:       title,
		slots:           slots,
		slotsByKey:      slotsByKey,
		anyPublicChan:   make(chan int, publicCap),
		maxSize:         opts.MaxSize,
		perTokenRPS:     opts.PerTokenRPS,
		refreshInterval: opts.RefreshInterval,
		globalCooldown:  opts.GlobalCooldown,
		stopCh:          make(chan struct{}),
		cooldownCtx:     cooldownCtx,
		cooldownCancel:  cancel,
	}
}

// newSlotFor crée le slot d'un compte résolu : son rate limiter est le budget PAR COMPTE partagé
// process-wide (sujet 2 T1) — tous les consommateurs du même xuid (pool, career_live, worldenrich)
// attendent sur le MÊME token bucket, le pool voit la vraie pression.
func newSlotFor(src CredentialSource, resolved *ResolvedTokens, perTokenRPS int) *slot {
	return &slot{
		gamertag:    src.Gamertag,
		xuid:        src.XUID,
		resolved:    resolved,
		limiter:     ratebudget.ForXUID(src.XUID, float64(perTokenRPS)),
		healthy:     true,
		lastRefresh: time.Now(),
		excluded:    src.PoolExcluded,
	}
}

// NewPool crée un Pool à partir d'une liste de CredentialSources découvertes.
// opts.MaxSize = nombre maximal de slots SAINS (0 = tous ceux que les sources permettent) ;
// les sources sont prises dans l'ordre alphabétique des gamertags, et une résolution en
// échec ne consomme pas le quota. Les comptes sont résolus en parallèle : le Resolver doit
// accepter des appels concurrents pour des comptes distincts (cf. resolveBootSources).
// opts.PerTokenRPS = 0 → défaut 1 RPS.
//
// Constructeur : câblage cohésif des dépendances du pool (sources, rate limiter,
// refresher, cooldown) ; découper fragmenterait l'assemblage DI (K3f, exemption).
//
//nolint:funlen
func NewPool(
	ctx context.Context,
	resolver Resolver,
	sources []CredentialSource,
	opts PoolOptions,
) (Pool, error) {
	// Appliquer les valeurs par défaut. Un plafond négatif (`--token-pool-size -1`) veut
	// dire « sans plafond », comme 0 : seul point de normalisation de MaxSize.
	if opts.MaxSize < 0 {
		opts.MaxSize = 0
	}
	if opts.PerTokenRPS == 0 {
		opts.PerTokenRPS = 1
	}
	if opts.RefreshInterval == 0 {
		opts.RefreshInterval = 3*time.Hour + 30*time.Minute
	}
	if opts.GlobalCooldown == 0 {
		opts.GlobalCooldown = 30 * time.Second
	}

	if len(sources) == 0 && !opts.AllowEmpty {
		return nil, fmt.Errorf("pool: aucune source de credential pour créer un pool")
	}

	// Titre propriétaire du pool (Phase 1.6) — compose la clé des slots.
	poolTitle := poolTitleOf(sources)

	// MaxSize plafonne les slots SAINS, pas les sources TENTÉES (D2, plan robustesse
	// 2026-09-16). L'ancienne troncature `sources[:MaxSize]` coupait AVANT de résoudre :
	// avec `--token-pool-size 1`, la première source du scan (Joueur90001, dont le refresh
	// token est révoqué) était la seule tentée et le pool échouait sur « aucun slot créé ».
	// Le scan vient d'une map : son ordre change d'une exécution à l'autre, d'où le tri par
	// gamertag — un plafond doit donner le MÊME parc à chaque passe.
	sorted := make([]CredentialSource, len(sources))
	copy(sorted, sources)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Gamertag < sorted[j].Gamertag })

	// Résolution en tâche de fond : le pool naît vide et se remplit (pool_background.go).
	if opts.ResolveInBackground {
		return startBackgroundPool(ctx, resolver, poolTitle, sorted, opts), nil
	}

	// Créer les slots. Une source en échec est SKIPPÉE et on passe à la SUIVANTE. Les
	// comptes sont résolus en parallèle (cf. resolveBootSources : même parc, même ordre
	// qu'une résolution en série, durée du plus lent au lieu de la somme).
	resolveStart := time.Now()
	resolvedSources := resolveBootSources(ctx, resolver, sorted, opts.MaxSize)
	resolveDuration := time.Since(resolveStart)

	slots := make([]*slot, 0, len(resolvedSources))
	slotsByKey := make(map[string]int)
	for _, rs := range resolvedSources {
		slotsByKey[gtKey(poolTitle, rs.src.Gamertag)] = len(slots)
		slots = append(slots, newSlotFor(rs.src, rs.resolved, opts.PerTokenRPS))
	}
	poolSize := len(slots)

	if poolSize == 0 && !opts.AllowEmpty {
		return nil, fmt.Errorf("pool: aucun slot créé (toutes les résolutions ont échoué)")
	}
	// Capacité du tour de rôle : les slots du démarrage plus une marge pour les ajouts à
	// chaud (sans elle, un pool né vide ne servirait ses slots qu'en politique épinglée).
	publicCap := poolSize + hotAddPublicSlots

	p := newPoolImpl(resolver, poolTitle, slots, slotsByKey, publicCap, opts)

	// Initialiser le canal round-robin avec tous les slots.
	for i := 0; i < poolSize; i++ {
		p.anyPublicChan <- i
	}

	slog.InfoContext(ctx, "pool: créé",
		"size", len(p.slots), "perTokenRPS", opts.PerTokenRPS,
		"sources", len(sorted), "resolve_ms", resolveDuration.Milliseconds())

	// Lancer le refresher en arrière-plan (ne pas attendre).
	go p.refresherLoop(context.Background())

	return p, nil
}

// Acquire implémente Pool.Acquire() avec support PolicyAnyPublic et PolicyPinnedPlayer.
func (p *poolImpl) Acquire(ctx context.Context, policy AcquirePolicy, pinnedGamertag string) (*Lease, error) {
	switch policy {
	case PolicyAnyPublic:
		return p.acquireAnyPublic(ctx)
	case PolicyPinnedPlayer:
		return p.acquirePinnedPlayer(ctx, pinnedGamertag)
	default:
		return nil, fmt.Errorf("pool: policy inconnue %v", policy)
	}
}

// ErrNoHealthySlot — aucun slot sain n'est disponible pour PolicyAnyPublic : tous les
// tokens du parc sont soit malsains (401/403 en attente de refresh), soit en cooldown
// AIMD après un 429. Sentinelle typée (et non message nu) parce que l'appelant en tire
// une DÉCISION : la pagination d'historique attend le cooldown puis rejoue la page au
// lieu d'abandonner la passe (D1, plan robustesse 2026-09-16). Le texte est inchangé :
// des tests et des journaux le citent.
var ErrNoHealthySlot = errors.New("pool: aucun slot sain disponible (PolicyAnyPublic)")

// acquireAnyPublic : round-robin parmi les slots sains. Pendant la résolution de fond, un pool sans
// slot acquérable attend (dans la limite de ctx) qu'un slot le redevienne au lieu d'échouer : compte résolu,
// retour de santé, consentement rendu, ou fin du repos d'un slot rate-limité. Hors résolution de fond,
// l'échec ErrNoHealthySlot est rendu tout de suite, comme avant (les appelants rejouent après le repos).
func (p *poolImpl) acquireAnyPublic(ctx context.Context) (*Lease, error) {
	for {
		// Le canal de réveil est pris AVANT l'essai : un slot installé entre l'essai et l'attente ferme CE
		// canal, l'attente le voit (pas de réveil perdu).
		wake, filling := p.fill.watch()
		essaiA := time.Now()
		lease, err := p.tryAcquireAnyPublic(ctx)
		if !errors.Is(err, ErrNoHealthySlot) || !filling {
			return lease, err
		}
		if p.afterFailedTryHook != nil {
			p.afterFailedTryHook()
		}
		if !p.waitForUsableSlot(ctx, wake, essaiA) {
			if cerr := ctx.Err(); cerr != nil {
				return nil, cerr
			}
			return nil, err
		}
	}
}

// tryAcquireAnyPublic : un tour de round-robin sur les slots présents.
func (p *poolImpl) tryAcquireAnyPublic(ctx context.Context) (*Lease, error) {
	// Éviter boucle infinie si tous les slots sont malsains. Lu sous slotMu : la résolution de fond
	// et AddOrUpdateSource ajoutent des slots concurremment.
	p.slotMu.RLock()
	maxRetries := len(p.slots)
	p.slotMu.RUnlock()

	for attempt := 0; attempt < maxRetries; attempt++ {
		select {
		case slotIdx := <-p.anyPublicChan:
			// Lire p.slots sous slotMu : AddOrUpdateSource peut append (réalloc du
			// backing array) concurremment (re-scan Discovery 15min).
			p.slotMu.RLock()
			slot := p.slots[slotIdx]
			p.slotMu.RUnlock()

			// Sain ET hors cooldown 429 ? Sinon remettre dans le canal et tenter
			// le suivant. Un slot rate-limité (429 sur SON token) est skippé sans
			// pénaliser les autres — fini le scorched-earth d'un 429 isolé. La
			// capture des tokens/limiter est cohérente (sous un seul RLock). Un slot dont
			// le propriétaire n'a pas consenti à la mise en commun n'est jamais servi ici :
			// le test partage le verrou des autres conditions, donc un retrait prend effet
			// à la requête suivante.
			resolved, gamertag, limiter, ok := slot.sharedLeaseData(time.Now())
			if !ok {
				p.anyPublicChan <- slotIdx
				continue
			}

			// Slot sain, créer un Lease.
			return &Lease{
				Tokens:   resolved.Tokens,
				Gamertag: gamertag,
				Limiter:  limiter,
				Release: func() {
					// Remettre le slot dans le canal.
					p.anyPublicChan <- slotIdx
				},
			}, nil

		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	// Tous les slots essayés sont malsains.
	return nil, ErrNoHealthySlot
}

// acquirePinnedPlayer : lookup par gamertag, erreur si le compte est absent ou malsain. Un compte encore
// à résoudre en tâche de fond est attendu, dans la limite de ctx.
func (p *poolImpl) acquirePinnedPlayer(ctx context.Context, gamertag string) (*Lease, error) {
	// Un compte encore à résoudre (résolution de fond) : on attend son slot, ou l'échec de sa résolution.
	if p.fill != nil {
		key := p.fill.key(gamertag)
		for p.slotFor(gamertag) == nil && p.fill.waitIfPending(ctx, key) {
			continue
		}
		if p.slotFor(gamertag) == nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
	}
	// Capturer l'index ET le pointeur de slot sous slotMu (append concurrent possible).
	p.slotMu.RLock()
	slotIdx, ok := p.slotsByKey[gtKey(p.titleSlug, gamertag)]
	var slot *slot
	if ok {
		slot = p.slots[slotIdx]
	}
	p.slotMu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("pool: %q n'a pas de token pinné", gamertag)
	}

	// Sain ET hors cooldown 429 ? Un token rate-limité (429) est momentanément
	// indisponible sans être marqué mort — le caller réessaiera. Capture cohérente
	// des tokens/limiter sous un seul RLock (anti-race refresher).
	resolved, _, limiter, acq := slot.leaseData(time.Now())
	if !acq {
		return nil, fmt.Errorf("pool: token %q indisponible (auth invalide ou rate-limité), réessayer", gamertag)
	}

	return &Lease{
		Tokens:   resolved.Tokens,
		Gamertag: gamertag,
		Limiter:  limiter,
		Release:  func() {}, // No-op pour PolicyPinnedPlayer.
	}, nil
}

// HasPlayer implémente Pool.HasPlayer(). Un compte encore à résoudre (résolution de fond) compte
// comme présent : son acquisition épinglée l'attendra.
func (p *poolImpl) HasPlayer(gamertag string) bool {
	p.slotMu.RLock()
	defer p.slotMu.RUnlock()
	key := gtKey(p.titleSlug, gamertag)
	if _, ok := p.slotsByKey[key]; ok {
		return true
	}
	_, pending := p.fill.pendingSource(key)
	return pending
}

// Size implémente Pool.Size() : les slots installés, sans les comptes encore à résoudre.
func (p *poolImpl) Size() int {
	p.slotMu.RLock()
	defer p.slotMu.RUnlock()
	return len(p.slots)
}

// AddOrUpdateSource implémente Pool.AddOrUpdateSource() — hot-add ou refresh
// d'un slot par gamertag (E.v2, cf. PLAN_AUTH_PROVIDER_UNIFICATION.md).
//
// Pre-Resolve hors lock pour ne pas bloquer Acquire() pendant l'appel réseau
// (qui peut prendre 1-3s pour Exchange OAuth).
func (p *poolImpl) AddOrUpdateSource(ctx context.Context, src CredentialSource) error {
	if src.Gamertag == "" {
		return fmt.Errorf("pool: AddOrUpdateSource gamertag vide")
	}

	// Phase 1.6 : un pool est mono-titre. Rejeter toute source d'un autre titre
	// pour ne jamais servir le token d'un titre étranger via ce pool.
	if src.TitleSlug != "" && p.titleSlug != "" && src.TitleSlug != p.titleSlug {
		return fmt.Errorf("pool: AddOrUpdateSource titre %q ≠ titre du pool %q (cross-title interdit)",
			src.TitleSlug, p.titleSlug)
	}

	// Début de l'appel : à défaut de ScannedAt, les décisions de consentement tombées pendant la résolution
	// (une à trois secondes) priment sur le consentement de la source, lu avant (ADR 0038).
	callAt := time.Now()
	resolved, err := p.resolver.Resolve(ctx, src)
	if err != nil {
		return fmt.Errorf("pool: AddOrUpdateSource resolve %s: %w", src.Gamertag, err)
	}

	p.slotMu.Lock()
	defer p.slotMu.Unlock()

	// Pool initialement sans titre (ex. construit vide) : adopter celui de la source.
	if p.titleSlug == "" && src.TitleSlug != "" {
		p.titleSlug = src.TitleSlug
	}
	key := gtKey(p.titleSlug, src.Gamertag)

	// Un ajout à chaud résout ce compte : la résolution de fond n'a plus à le faire. Son consentement en
	// attente entre dans la décision.
	var pendingPtr *CredentialSource
	if pending, wasPending := p.fill.take(key); wasPending {
		pendingPtr = &pending
	}
	p.applyConsent(&src, callAt, pendingPtr)

	// Update existing slot in-place.
	if idx, exists := p.slotsByKey[key]; exists {
		s := p.slots[idx]
		s.mu.Lock()
		s.resolved = resolved
		s.xuid = src.XUID
		s.healthy = true
		s.lastRefresh = time.Now()
		s.excluded = src.PoolExcluded
		s.mu.Unlock()
		p.fill.signal() // un slot redevenu sain réveille les acquisitions en attente (résolution de fond)
		slog.InfoContext(ctx, "pool: slot updated",
			"gamertag", src.Gamertag, "source", src.Source)
		return nil
	}

	// New slot : check MaxSize cap.
	if p.maxSize > 0 && len(p.slots) >= p.maxSize {
		return fmt.Errorf("pool: AddOrUpdateSource pool full (maxSize=%d)", p.maxSize)
	}

	p.appendSlotLocked(ctx, src, resolved, key)
	return nil
}

// appendSlotLocked ajoute le slot d'un compte résolu et l'offre au tour de rôle public (si la capacité
// du canal le permet). slotMu tenu en écriture, la clé n'est pas encore présente.
func (p *poolImpl) appendSlotLocked(ctx context.Context, src CredentialSource, resolved *ResolvedTokens, key string) {
	newIdx := len(p.slots)
	p.slots = append(p.slots, newSlotFor(src, resolved, p.perTokenRPS))
	p.slotsByKey[key] = newIdx

	// Best-effort push dans le canal round-robin (capacité fixe au boot).
	// Si plein → slot reachable uniquement via PolicyPinnedPlayer.
	select {
	case p.anyPublicChan <- newIdx:
	default:
		slog.DebugContext(ctx, "pool: anyPublicChan plein, slot reachable seulement via PolicyPinnedPlayer",
			"gamertag", src.Gamertag, "new_size", len(p.slots))
	}

	slog.InfoContext(ctx, "pool: slot ajouté (hot-add)",
		"gamertag", src.Gamertag, "source", src.Source, "new_size", len(p.slots))
}

// MarkUnhealthy invalide un token après 401/403 et déclenche un Resolver.Refresh asynchrone.
func (p *poolImpl) MarkUnhealthy(gamertag string, reason error) {
	// Index ET slot lus sous le même verrou : un ajout concurrent (résolution de fond, re-scan) réalloue p.slots.
	p.slotMu.RLock()
	slotIdx, ok := p.slotsByKey[gtKey(p.titleSlug, gamertag)]
	var slot *slot
	if ok {
		slot = p.slots[slotIdx]
	}
	p.slotMu.RUnlock()

	if !ok {
		slog.WarnContext(context.Background(), "pool: MarkUnhealthy: gamertag inconnu",
			"gamertag", gamertag)
		return
	}

	// Marquer malsain.
	slot.mu.Lock()
	slot.healthy = false
	slot.mu.Unlock()

	slog.WarnContext(context.Background(), "pool: token marqué malsain",
		"gamertag", gamertag, "reason", reason)

	// Déclencher un refresh asynchrone (le refresherLoop s'en chargera dans son prochain cycle).
}

// Close implémente Pool.Close().
func (p *poolImpl) Close() {
	p.stopOnce.Do(func() {
		close(p.stopCh)
		p.cooldownCancel()
		p.stopFill()
		slog.InfoContext(context.Background(), "pool: fermé")
	})
}
