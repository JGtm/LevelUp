package notifications

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"levelup/go-api/internal/observability"
)

// syncscope.go — la portée d'une synchronisation : de BeginSync à EndSync, les émissions soumises au
// plafond (budget.go) sont retenues en mémoire ; à la dernière fermeture, EndSync départage et écrit.
//
// Le Service d'un joueur est le point de passage commun de toutes les émissions (deltas d'après-sync,
// progression et coach, Prestige, médailles, rivaux, fin de synchronisation) : la portée y vit, sans que
// chaque émetteur sache qu'il est plafonné. Les ouvertures sont comptées (une synchronisation HTTP ouvre
// la sienne, le moteur et le hook Prestige aussi) ; l'écriture a lieu à la fermeture qui ramène le
// compte à zéro, c'est-à-dire une fois les verrous de la synchronisation rendus.
//
// Hors portée, ou pour une catégorie exemptée, Emit écrit tout de suite, comme avant.

// syncScopeMaxAge borne la vie d'une portée restée ouverte (synchronisation tuée entre l'ouverture et la
// fermeture) : au-delà, elle ne retient plus rien et la prochaine ouverture la vide. Plus long que le
// délai maximal d'un job de synchronisation (30 minutes).
const syncScopeMaxAge = 3 * time.Hour

// SyncScopeInfo décrit la synchronisation ouverte.
type SyncScopeInfo struct {
	// DigestRoute : route que la ligne « N autres nouveautés » ouvre (journal du Parcours du joueur).
	DigestRoute string
}

// SyncScoper est implémenté par les émetteurs qui plafonnent les émissions d'une synchronisation.
type SyncScoper interface {
	BeginSync(ctx context.Context, info SyncScopeInfo)
	EndSync(ctx context.Context)
}

// OpenSyncScope ouvre la portée d'une synchronisation sur em et rend sa fermeture, idempotente. Un
// émetteur sans portée (nil, NoopEmitter) rend une fermeture sans effet.
func OpenSyncScope(ctx context.Context, em Emitter, info SyncScopeInfo) (end func(context.Context)) {
	sc, ok := em.(SyncScoper)
	if !ok {
		return func(context.Context) {}
	}
	sc.BeginSync(ctx, info)
	var once sync.Once
	return func(c context.Context) { once.Do(func() { sc.EndSync(c) }) }
}

// Bornes du lot retenu après un échec d'écriture (voir flushScope) : au-delà, les plus anciennes sont
// perdues, avec un log d'erreur qui en donne le nombre.
const (
	maxRetainedEmits = 200
	maxRetainedAge   = 24 * time.Hour
)

type syncScope struct {
	depth  int
	opened time.Time
	info   SyncScopeInfo
	staged []StagedEmit
}

// BeginSync ouvre (ou imbrique) la portée de la synchronisation du joueur. Une portée périmée est vidée
// d'abord : rien n'est perdu.
func (s *Service) BeginSync(ctx context.Context, info SyncScopeInfo) {
	s.scopeMu.Lock()
	var stale *syncScope
	if s.scope != nil && time.Since(s.scope.opened) > syncScopeMaxAge {
		stale, s.scope = s.scope, nil
	}
	if s.scope == nil {
		s.scope = &syncScope{opened: time.Now(), info: info}
	}
	s.scope.depth++
	s.scopeMu.Unlock()
	if stale != nil {
		slog.WarnContext(ctx, "notifications: portée de synchronisation périmée, vidée", "retenues", len(stale.staged))
		s.flushScope(ctx, stale)
	}
}

// EndSync ferme une ouverture ; la dernière écrit les notifications retenues, plafond appliqué. Une
// fermeture sans ouverture est sans effet.
func (s *Service) EndSync(ctx context.Context) {
	s.scopeMu.Lock()
	sc := s.scope
	if sc == nil {
		s.scopeMu.Unlock()
		return
	}
	sc.depth--
	if sc.depth > 0 {
		s.scopeMu.Unlock()
		return
	}
	s.scope = nil
	s.scopeMu.Unlock()
	s.flushScope(ctx, sc)
}

// stage retient une émission soumise au plafond ; faux (à écrire tout de suite) hors portée, pour une
// catégorie exemptée ou sur une portée périmée.
func (s *Service) stage(in EmitInput, window time.Duration) bool {
	if IsSyncExempt(in.Category) {
		return false
	}
	s.scopeMu.Lock()
	defer s.scopeMu.Unlock()
	sc := s.scope
	if sc == nil || time.Since(sc.opened) > syncScopeMaxAge {
		return false
	}
	in.Params = cloneParams(in.Params)
	in.TargetSearch = cloneParams(in.TargetSearch)
	sc.staged = append(sc.staged, StagedEmit{Input: in, Window: window, At: time.Now()})
	return true
}

func cloneParams(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// flushScope écrit les émissions retenues sous un seul bail d'écriture. Si l'écriture échoue (bail saturé,
// erreur transitoire), ce qui n'a pas été écrit n'est PAS abandonné : il est retenu et rejoué, fusionné au
// lot suivant (plafond appliqué sur l'ensemble), à la prochaine fermeture de portée du même joueur, vide
// ou non. Le lot fusionné est dédoublonné avant le plafond (DedupStaged) : une alerte retenue puis
// recalculée par la synchronisation suivante n'est écrite qu'une fois. Le lot retenu est borné (maxRetainedEmits, maxRetainedAge) ; ce qui dépasse est perdu avec un
// log d'erreur qui en donne le nombre.
func (s *Service) flushScope(ctx context.Context, sc *syncScope) {
	s.scopeMu.Lock()
	batch := append(s.carry, sc.staged...)
	s.carry = nil
	s.scopeMu.Unlock()
	batch = DedupStaged(s.dropExpired(ctx, batch))
	if len(batch) == 0 {
		return
	}
	var failed []StagedEmit
	err := s.withWriter(func() error {
		var ferr error
		failed, ferr = s.flushStaged(ctx, batch, sc.info)
		return ferr
	})
	if err == nil {
		return
	}
	if failed == nil { // le bail n'a pas été obtenu : rien n'a été écrit
		failed = batch
	}
	observability.IncCounter(counterFlushRetained)
	slog.WarnContext(ctx, "notifications: écriture de fin de synchronisation échouée, lot retenu pour la fermeture suivante",
		"retenues", len(failed), "err", err)
	s.retain(ctx, failed)
}

// counterFlushRetained : fermetures de portée dont l'écriture a échoué et dont le lot est retenu.
const counterFlushRetained = "notifications_sync_flush_retained_total"

// retain remet des émissions non écrites en tête du lot retenu, dans la borne de taille.
func (s *Service) retain(ctx context.Context, failed []StagedEmit) {
	s.scopeMu.Lock()
	defer s.scopeMu.Unlock()
	all := append(append([]StagedEmit(nil), failed...), s.carry...)
	if over := len(all) - maxRetainedEmits; over > 0 {
		slog.ErrorContext(ctx, "notifications: lot retenu trop gros, les plus anciennes nouveautés sont perdues",
			"perdues", over, "borne", maxRetainedEmits)
		observability.IncCounter(counterFlushLost)
		all = all[over:]
	}
	s.carry = all
}

// counterFlushLost : abandons d'un lot retenu (taille ou âge dépassés).
const counterFlushLost = "notifications_sync_flush_lost_total"

// dropExpired retire du lot les émissions plus vieilles que maxRetainedAge, avec un log d'erreur.
func (s *Service) dropExpired(ctx context.Context, batch []StagedEmit) []StagedEmit {
	kept := batch[:0:0]
	lost := 0
	for _, it := range batch {
		if !it.At.IsZero() && time.Since(it.At) > maxRetainedAge {
			lost++
			continue
		}
		kept = append(kept, it)
	}
	if lost > 0 {
		slog.ErrorContext(ctx, "notifications: nouveautés retenues trop anciennes, perdues",
			"perdues", lost, "age_max", maxRetainedAge.String())
		observability.IncCounter(counterFlushLost)
	}
	return kept
}

// flushStaged écrit, dans cet ordre : les nouveautés rangées (déjà lues), la ligne de synthèse, puis les
// nouveautés affichées de la moins à la plus importante, pour que la plus importante soit la plus récente
// de la liste. Seules les nouveautés affichées partent vers les relais natif et externe. Rend les
// émissions dont l'écriture a échoué (à retenir) avec l'erreur ; si la synthèse échoue, les affichées
// ne sont pas écrites et sont rendues aussi.
func (s *Service) flushStaged(ctx context.Context, batch []StagedEmit, info SyncScopeInfo) ([]StagedEmit, error) {
	shown, absorbed := SelectForSync(s.enabledOnly(ctx, batch), MaxNotificationsPerSync)
	var failed []StagedEmit
	var errs []error
	for _, st := range absorbed {
		if err := s.insertAbsorbed(ctx, st.Input); err != nil {
			errs = append(errs, err)
			failed = append(failed, st)
		}
	}
	if written := len(absorbed) - len(failed); written > 0 {
		if err := s.insertDigest(ctx, info, written); err != nil {
			errs = append(errs, err)
			return append(failed, shown...), errors.Join(errs...)
		}
	}
	for i := len(shown) - 1; i >= 0; i-- {
		var err error
		if shown[i].Window > 0 {
			err = s.emitCoalescedInner(ctx, shown[i].Input, shown[i].Window)
		} else {
			err = s.emitInner(ctx, shown[i].Input)
		}
		if err != nil {
			errs = append(errs, err)
			failed = append(failed, shown[i])
		}
	}
	return failed, errors.Join(errs...)
}

// enabledOnly retire les émissions dont la catégorie est désactivée : elles ne prennent pas de place. Une
// préférence illisible laisse l'émission passer (l'écriture revérifie).
func (s *Service) enabledOnly(ctx context.Context, items []StagedEmit) []StagedEmit {
	byCat := map[Category]bool{}
	out := make([]StagedEmit, 0, len(items))
	for _, it := range items {
		on, seen := byCat[it.Input.Category]
		if !seen {
			var err error
			on, err = s.repo.IsCategoryEnabled(ctx, it.Input.Category)
			if err != nil {
				slog.WarnContext(ctx, "notifications: préférence illisible, émission conservée",
					"category", it.Input.Category, "err", err)
				on = true
			}
			byCat[it.Input.Category] = on
		}
		if on {
			out = append(out, it)
		}
	}
	return out
}

// insertAbsorbed écrit une nouveauté au-delà du plafond, déjà lue, en une seule écriture : elle reste dans
// la liste et alimente les lecteurs de catégorie (journal du Parcours), sans pastille, sans toast ni relais,
// et n'est jamais visible comme non lue, même un instant.
func (s *Service) insertAbsorbed(ctx context.Context, in EmitInput) error {
	now := time.Now().UTC()
	n, err := s.buildNotification(in, s.idgen.Next(), now)
	if err != nil {
		return err
	}
	n.ReadAt = &now
	if err := s.repo.Insert(ctx, n); err != nil {
		if errors.Is(err, ErrCategoryDisabled) {
			return nil
		}
		return err
	}
	slog.InfoContext(ctx, "notifications: rangée sous la synthèse",
		"category", n.Category, "title_key", n.TitleKey)
	return nil
}

const (
	digestTitleKey    = "notif.sync_digest.title"
	digestTitleKeyOne = "notif.sync_digest.title_one"
	digestBodyKey     = "notif.sync_digest.body"
	digestSource      = "sync_digest"
)

// insertDigest écrit la ligne « N autres nouveautés » : une info (hors pastille), qui ouvre le journal du
// Parcours, jamais relayée hors de l'application.
func (s *Service) insertDigest(ctx context.Context, info SyncScopeInfo, count int) error {
	title := digestTitleKey
	if count == 1 {
		title = digestTitleKeyOne
	}
	n, err := s.buildNotification(EmitInput{
		Category:    CategorySyncDigest,
		Severity:    SeverityInfo,
		TitleKey:    title,
		BodyKey:     digestBodyKey,
		Params:      map[string]any{paramKeyCount: count},
		TargetRoute: info.DigestRoute,
		Source:      digestSource,
	}, s.idgen.Next(), time.Now().UTC())
	if err != nil {
		return err
	}
	return s.insertAndSweep(ctx, n, false)
}
