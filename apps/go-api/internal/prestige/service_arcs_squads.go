package prestige

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"levelup/go-api/internal/i18n"
)

// service_arcs_squads.go — méthodes Service pour les arcs libres (création,
// liste, suppression, presets). Les défis d'escouade sont dans
// service_squad_challenges.go (extraits pour le seuil 500 L, CLAUDE.md règle 5).
//
// Séparé de service.go pour respecter le seuil 500 L de CLAUDE.md.

// ---------- Arcs ----------

// CreateArc crée un arc libre (non preset) appartenant au joueur.
func (s *service) CreateArc(ctx context.Context, req CreateArcRequest) (Arc, error) {
	if req.UserID == "" || req.TitleSlug == "" || strings.TrimSpace(req.Title) == "" {
		return Arc{}, fmt.Errorf("%w: user_id/title_slug/title requis", ErrInvalidInput)
	}
	now := s.deps.Now()
	a := Arc{
		ID:          newID("arc"),
		UserID:      req.UserID,
		TitleSlug:   req.TitleSlug,
		Title:       req.Title,
		Description: req.Description,
		IsPreset:    false,
		CreatedAt:   now,
	}
	if err := s.deps.Arcs.Create(ctx, a); err != nil {
		return Arc{}, fmt.Errorf("create arc: %w", err)
	}
	slog.InfoContext(ctx, "prestige: arc created",
		"arc_id", a.ID, "user_id", a.UserID, "title", a.Title)
	return a, nil
}

// ListArcs liste les arcs d'un joueur sur un titre donné (preset + libres),
// enrichis avec la récompense PP (objectifs cumulés + bonus de complétion).
func (s *service) ListArcs(ctx context.Context, userID, titleSlug string) ([]Arc, error) {
	if userID == "" || titleSlug == "" {
		return nil, fmt.Errorf("%w: user_id/title_slug requis", ErrInvalidInput)
	}
	arcs, err := s.deps.Arcs.ListByUser(ctx, userID, titleSlug)
	if err != nil {
		return nil, err
	}
	for i := range arcs {
		arcs[i] = s.enrichArcReward(ctx, arcs[i])
	}
	return s.localizeArcs(ctx, arcs), nil
}

// arcCooldownExemptionWindow : un arc supprimé moins d'une heure après sa
// création est considéré « à peine entamé » → ses objectifs sont supprimés
// physiquement (zéro cooldown). Au-delà, ils sont abandonnés (cooldown appliqué).
const arcCooldownExemptionWindow = time.Hour

// DeleteArcOptions paramètre la suppression d'un arc.
type DeleteArcOptions struct {
	// CascadeObjectives : true = supprime aussi les objectifs (abandon, ou
	// hard delete si l'arc est dans la fenêtre d'exemption) ; false = détache
	// les objectifs (arc_id = NULL), ils redeviennent libres.
	CascadeObjectives bool
}

// DeleteArc supprime un arc appartenant à userID.
//
//   - CascadeObjectives=false : les objectifs sont détachés (gardés, libres).
//   - CascadeObjectives=true & arc créé < 1h : objectifs supprimés (zéro cooldown).
//   - CascadeObjectives=true & arc créé ≥ 1h : objectifs actifs abandonnés
//     (cooldown 24h appliqué par métrique), puis l'arc est supprimé.
func (s *service) DeleteArc(ctx context.Context, userID, id string, opts DeleteArcOptions) error {
	arc, err := s.deps.Arcs.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrArcNotFound) {
			return ErrArcNotFound
		}
		return fmt.Errorf("get arc: %w", err)
	}
	if arc.UserID != userID {
		return ErrForbidden
	}

	if opts.CascadeObjectives {
		if err := s.cascadeDeleteObjectives(ctx, arc); err != nil {
			return err
		}
	} else if err := s.deps.Challenges.DetachFromArc(ctx, id); err != nil {
		return fmt.Errorf("objectives unlink failed: %w", err)
	}

	if err := s.deps.Arcs.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete arc: %w", err)
	}
	slog.InfoContext(ctx, "prestige: arc deleted",
		"arc_id", id, "user_id", userID, "cascade", opts.CascadeObjectives)
	return nil
}

// cascadeDeleteObjectives traite les objectifs d'un arc supprimé en cascade :
// hard delete si l'arc est dans la fenêtre d'exemption (zéro cooldown), sinon
// abandon des objectifs encore actifs (cooldown appliqué, télémétrie conservée).
func (s *service) cascadeDeleteObjectives(ctx context.Context, arc Arc) error {
	if s.deps.Now().Sub(arc.CreatedAt) < arcCooldownExemptionWindow {
		if err := s.deps.Challenges.DeleteByArc(ctx, arc.ID); err != nil {
			return fmt.Errorf("delete objectives: %w", err)
		}
		return nil
	}
	objs, err := s.deps.Challenges.List(ctx, ChallengeFilter{ArcID: &arc.ID})
	if err != nil {
		return fmt.Errorf("list objectives: %w", err)
	}
	for _, c := range objs {
		if !CanAbandon(c) {
			continue
		}
		if err := s.AbandonChallenge(ctx, c.ID); err != nil {
			return fmt.Errorf("abandon objective %s: %w", c.ID, err)
		}
	}
	return nil
}

// GetArc retourne un arc par ID, enrichi avec sa récompense PP.
func (s *service) GetArc(ctx context.Context, id string) (Arc, error) {
	a, err := s.deps.Arcs.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrArcNotFound) {
			return Arc{}, ErrArcNotFound
		}
		return Arc{}, fmt.Errorf("get arc: %w", err)
	}
	return s.localizeArc(ctx, s.enrichArcReward(ctx, a)), nil
}

// enrichArcReward calcule ObjectivesPP (somme des PP des objectifs) et
// CompletionBonusPP (bonus de complétion) pour l'affichage. Best-effort :
// si la liste des objectifs échoue, l'arc est retourné non enrichi.
func (s *service) enrichArcReward(ctx context.Context, a Arc) Arc {
	objectives, err := s.deps.Challenges.List(ctx, ChallengeFilter{
		UserID: a.UserID, TitleSlug: a.TitleSlug, ArcID: &a.ID,
	})
	if err != nil {
		slog.WarnContext(ctx, "prestige: enrich arc reward failed", "arc_id", a.ID, "err", err)
		return a
	}
	objectivesPP := 0
	for _, o := range objectives {
		objectivesPP += PPForCompletion(s.deps.Tuning, o.Tier, false, o.DataTier)
	}
	a.ObjectivesPP = objectivesPP
	a.CompletionBonusPP = PPForArcCompletion(s.deps.Tuning, objectivesPP)
	return a
}

// ListArcPresets retourne le catalogue d'arcs preset du titre, chaque preset
// hydraté avec ses étapes. Best-effort sur l'hydratation des étapes (un preset
// dont les étapes échouent est tout de même retourné, sans steps).
func (s *service) ListArcPresets(ctx context.Context, _ /*userID*/, titleSlug string) ([]PresetArc, error) {
	if titleSlug == "" {
		return nil, fmt.Errorf("%w: title_slug requis", ErrInvalidInput)
	}
	presets, err := s.deps.PresetArcs.ListByTitle(ctx, titleSlug)
	if err != nil {
		return nil, fmt.Errorf("list preset arcs: %w", err)
	}
	loc := i18n.FromContext(ctx)
	for i := range presets {
		presets[i] = presets[i].Localized(loc)
		steps, err := s.deps.PresetArcs.GetSteps(ctx, presets[i].ID)
		if err != nil {
			slog.WarnContext(ctx, "prestige: preset steps load failed",
				"preset_id", presets[i].ID, "err", err)
			continue
		}
		presets[i].Steps = steps
	}
	return presets, nil
}

// AdoptPresetArc matérialise un arc preset pour le joueur : crée l'arc
// (IsPreset=true, PresetID) puis un objectif libre par étape (template + palier
// cible). Une cible trop facile monte de palier (createPresetStep) ; la période
// de repos des métriques ne s'applique pas. Toutes les étapes sont créées ou
// l'adoption échoue (ErrInvalidInput) et l'arc est retiré : jamais un arc amputé.
func (s *service) AdoptPresetArc(ctx context.Context, userID, titleSlug, presetID string) (Arc, error) {
	if userID == "" || titleSlug == "" || presetID == "" {
		return Arc{}, fmt.Errorf("%w: user_id/title_slug/preset_id requis", ErrInvalidInput)
	}
	preset, err := s.deps.PresetArcs.GetByID(ctx, presetID)
	if err != nil {
		return Arc{}, ErrArcNotFound
	}
	if preset.TitleSlug != titleSlug {
		return Arc{}, fmt.Errorf("%w: preset hors du titre demandé", ErrInvalidInput)
	}
	steps, err := s.deps.PresetArcs.GetSteps(ctx, presetID)
	if err != nil {
		return Arc{}, fmt.Errorf("get preset steps: %w", err)
	}

	arc := Arc{
		ID:          newID("arc"),
		UserID:      userID,
		TitleSlug:   titleSlug,
		Title:       preset.StoredTitle(),
		Description: preset.StoredDescription(),
		IsPreset:    true,
		PresetID:    presetID,
		CreatedAt:   s.deps.Now(),
	}
	if err := s.deps.Arcs.Create(ctx, arc); err != nil {
		return Arc{}, fmt.Errorf("create preset arc: %w", err)
	}

	templates, err := s.deps.Templates.ListByTitle(ctx, titleSlug)
	if err != nil {
		return Arc{}, fmt.Errorf("list templates: %w", err)
	}
	byID := make(map[string]Template, len(templates))
	for _, t := range templates {
		byID[t.ID] = t
	}

	for _, st := range steps {
		tmpl, ok := byID[st.TemplateID]
		var stepErr error
		if !ok {
			stepErr = fmt.Errorf("modèle %s absent du catalogue", st.TemplateID)
		} else {
			stepErr = s.createPresetStep(ctx, arc.ID, userID, titleSlug, tmpl, st)
		}
		if stepErr != nil {
			// Un arc prédéfini s'adopte en entier ou pas du tout : jamais un arc amputé d'étapes.
			slog.WarnContext(ctx, "prestige: preset step failed, adoption refused",
				"template_id", st.TemplateID, "position", st.Position, "preset_id", presetID, "err", stepErr)
			s.rollbackAdoptedArc(ctx, arc.ID)
			return Arc{}, fmt.Errorf("%w: étape %d de l'arc %s indisponible: %w", ErrInvalidInput, st.Position, presetID, stepErr)
		}
	}
	slog.InfoContext(ctx, "prestige: preset arc adopted",
		"arc_id", arc.ID, "preset_id", presetID, "user_id", userID, "steps_created", len(steps))
	return s.localizeArc(ctx, arc), nil
}

// rollbackAdoptedArc retire un arc d'adoption à peine créé et les objectifs déjà posés (zéro trace :
// le joueur n'a rien à abandonner). Une erreur de retrait est journalisée, jamais avalée.
func (s *service) rollbackAdoptedArc(ctx context.Context, arcID string) {
	if err := s.deps.Challenges.DeleteByArc(ctx, arcID); err != nil {
		slog.ErrorContext(ctx, "prestige: rollback adoption: delete challenges failed", "arc_id", arcID, "err", err)
	}
	if err := s.deps.Arcs.Delete(ctx, arcID); err != nil {
		slog.ErrorContext(ctx, "prestige: rollback adoption: delete arc failed", "arc_id", arcID, "err", err)
	}
}

// presetStepTiers : les paliers d'un modèle du plus facile au plus dur.
var presetStepTiers = []Tier{TierNormal, TierHeroic, TierLegendary, TierMythic}

// createPresetStep crée l'objectif d'une étape d'arc. Le palier du preset est un point de départ : si la
// cible est déjà battue par la moyenne du joueur (refus « trop facile »), l'étape monte au palier suivant du
// même modèle plutôt que de disparaître de l'arc. La période de repos de la métrique ne s'applique pas ; tout autre refus est rendu tel quel.
func (s *service) createPresetStep(ctx context.Context, arcID, userID, titleSlug string, tmpl Template, st PresetArcStep) error {
	var err error
	for _, tier := range presetStepTiers {
		if tierRank(tier) < tierRank(st.TargetTier) {
			continue
		}
		target := targetForTier(tmpl, tier)
		if target <= 0 {
			break // le modèle n'a pas ce palier ni les suivants
		}
		_, err = s.CreateChallenge(ctx, CreateChallengeRequest{
			UserID:      userID,
			TitleSlug:   titleSlug,
			ArcID:       arcID,
			Position:    st.Position,
			TemplateID:  tmpl.ID,
			Metric:      tmpl.Metric,
			Target:      target,
			WindowType:  tmpl.WindowType,
			WindowValue: tmpl.WindowValue,
			Cadence:     tmpl.Cadence,
			EvalType:    tmpl.EvalType,
			Mode:        ModeLibre,
			Label:       tmpl.StoredLabel(),
			// Toutes les étapes de l'arc doivent exister : la période de repos d'une métrique ne les retient pas.
			SkipCooldown: true,
			// Adoption d'un preset arc = action initiée par le joueur : origine user (le coach a sa
			// propre voie via coach_advisor). Calage coach, ADR 0020.
			Source: ChallengeSourceUser,
		})
		if !errors.Is(err, ErrTargetTooEasy) {
			return err
		}
	}
	if err == nil {
		err = fmt.Errorf("%w: aucun palier du modèle %s", ErrInvalidInput, tmpl.ID)
	}
	return err
}

// targetForTier sélectionne la cible du template correspondant au palier.
func targetForTier(t Template, tier Tier) float64 {
	switch tier {
	case TierHeroic:
		return t.HeroicTarget
	case TierLegendary:
		return t.LegendaryTarget
	case TierMythic:
		return t.MythicTarget
	default:
		return t.NormalTarget
	}
}
