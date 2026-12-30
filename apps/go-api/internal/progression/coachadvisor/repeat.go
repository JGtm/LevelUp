package coachadvisor

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"levelup/go-api/internal/prestige"
)

// repeat.go — une proposition n'est émise qu'une fois : le crochet de synchronisation relance la
// génération à chaque passage, et un signal « à travailler » reste vrai tant que la mesure ne bouge pas.

// DismissedCooldown : durée pendant laquelle une proposition ignorée par le joueur ne revient pas.
const DismissedCooldown = 14 * 24 * time.Hour

// ReachJudgementReader relit le dernier jugement d'atteignabilité rangé pour un joueur et un modèle (le
// type d'événement de télémétrie, ok faux si aucun). Implémenté par le dépôt de télémétrie du joueur ;
// sans lui, chaque jugement est rangé.
type ReachJudgementReader interface {
	LastReachJudgement(ctx context.Context, userID, templateID string) (kind string, ok bool, err error)
}

// ChallengeReader relit un objectif de Prestige (optionnel : le service Prestige réel le satisfait). Sans lui,
// une suggestion acceptée n'est pas retenue contre une nouvelle.
type ChallengeReader interface {
	GetChallenge(ctx context.Context, id string) (prestige.Challenge, error)
}

// ArcReader relit un arc de Prestige et ses étapes en cours (optionnel : le service Prestige réel le satisfait).
// Sans lui, une suggestion d'arc acceptée n'est pas retenue contre une nouvelle.
type ArcReader interface {
	GetArc(ctx context.Context, id string) (prestige.Arc, error)
	ListChallenges(ctx context.Context, userID, titleSlug string, statuses []prestige.ChallengeStatus) ([]prestige.Challenge, error)
}

// Le service Prestige réel relit objectifs et arcs : les deux lectures optionnelles ne tombent pas en silence.
var (
	_ ChallengeReader = prestige.Service(nil)
	_ ArcReader       = prestige.Service(nil)
)

// proposalKey identifie ce qu'une proposition vise : le modèle pour un objectif, l'axe pour un arc.
func proposalKey(p Proposal) string {
	if p.Kind == ProposalKindArc {
		return "arc|" + p.RadarAxis
	}
	return "challenge|" + p.TemplateID
}

// dropRepeated retire les propositions déjà faites : une en attente pour la même cible, sauf si la nouvelle
// est assez plus forte pour la remplacer (supersession, supersedeOlder) ; une ignorée depuis moins de
// DismissedCooldown ; une acceptée dont l'objectif est encore en cours (brouillon ou actif), ou dont l'arc est en cours (non terminé, avec au moins une étape brouillon ou
// active). Une acceptée dont l'objectif est terminé (réussi, expiré, abandonné) ou introuvable, ou dont l'arc est
// terminé, abandonné (étapes toutes terminées ou abandonnées) ou supprimé, ne retient plus rien : le signal qui
// persiste après la fin de l'objectif refait une suggestion, sans la règle « nettement plus forte », réservée
// à la suggestion en attente qu'elle viendrait doubler. Une lecture impossible n'empêche pas l'émission (mieux vaut un doublon qu'un
// coach muet) mais est journalisée.
func (s *service) dropRepeated(ctx context.Context, in GenerateInput, proposals []Proposal) []Proposal {
	if len(proposals) == 0 {
		return proposals
	}
	existing, err := s.deps.Repo.ListByUser(ctx, in.UserID, in.TitleSlug, "")
	if err != nil {
		slog.WarnContext(ctx, "coach_advisor: existing proposals unreadable, repeat check skipped",
			"err", err, "user", in.UserID, "titleSlug", in.TitleSlug)
		return proposals
	}
	uplift := s.deps.Tuning.SupersessionStrengthUplift
	if uplift <= 0 {
		uplift = 1
	}
	idx := s.indexExisting(ctx, existing, in.Now)
	out := make([]Proposal, 0, len(proposals))
	for _, p := range proposals {
		k := proposalKey(p)
		if strength, waiting := idx.pending[k]; idx.recentlyDismissed[k] || idx.running[k] || (waiting && strength > p.Strength/uplift) {
			slog.DebugContext(ctx, "coach_advisor: proposal already made, skipped",
				"key", k, "user", in.UserID)
			continue
		}
		out = append(out, p)
	}
	return out
}

// repeatIndex range, par cible, ce que les propositions déjà faites retiennent.
type repeatIndex struct {
	pending           map[string]float64 // la force de la plus forte en attente
	recentlyDismissed map[string]bool
	running           map[string]bool // cibles dont l'objectif ou l'arc accepté est en cours
}

// indexExisting classe les propositions déjà faites selon ce qu'elles retiennent à l'instant `now`.
func (s *service) indexExisting(ctx context.Context, existing []Proposal, now time.Time) repeatIndex {
	idx := repeatIndex{
		pending:           make(map[string]float64, len(existing)),
		recentlyDismissed: make(map[string]bool, len(existing)),
		running:           make(map[string]bool, len(existing)),
	}
	for _, e := range existing {
		k := proposalKey(e)
		switch e.Status {
		case ProposalPending:
			if cur, ok := idx.pending[k]; !ok || e.Strength > cur {
				idx.pending[k] = e.Strength
			}
		case ProposalAccepted:
			if s.acceptedWorkRunning(ctx, e) {
				idx.running[k] = true
			}
		case ProposalDismissed:
			if e.ResolvedAt != nil && now.Sub(*e.ResolvedAt) < DismissedCooldown {
				idx.recentlyDismissed[k] = true
			}
		}
	}
	return idx
}

// acceptedWorkRunning dit si ce qui est né de l'acceptation d'une suggestion (un objectif ou un arc) est
// encore en cours.
func (s *service) acceptedWorkRunning(ctx context.Context, p Proposal) bool {
	if p.ResolvedRef == "" {
		return false
	}
	if p.Kind == ProposalKindArc {
		return s.arcRunning(ctx, p)
	}
	return s.objectiveRunning(ctx, p)
}

// arcRunning dit si l'arc né de l'acceptation est en cours : il existe, n'est pas terminé et garde au moins une
// étape brouillon ou active (un arc dont toutes les étapes sont terminées ou abandonnées est fini, même sans date
// de fin). Même convention de lecture que objectiveRunning : un arc introuvable est fini, une lecture impossible
// ne retient rien mais est journalisée. Les étapes sont rangées sous PrestigeUserID (AcceptProposal).
func (s *service) arcRunning(ctx context.Context, p Proposal) bool {
	reader, ok := s.deps.Prestige.(ArcReader)
	if !ok {
		return false
	}
	arc, err := reader.GetArc(ctx, p.ResolvedRef)
	if err != nil {
		if !errors.Is(err, prestige.ErrArcNotFound) {
			slog.WarnContext(ctx, "coach_advisor: accepted arc unreadable, repeat check skipped",
				"err", err, "arc_id", p.ResolvedRef)
		}
		return false
	}
	if arc.CompletedAt != nil {
		return false
	}
	open, err := reader.ListChallenges(ctx, s.deps.PrestigeUserID, p.TitleSlug,
		[]prestige.ChallengeStatus{prestige.StatusDraft, prestige.StatusActive})
	if err != nil {
		slog.WarnContext(ctx, "coach_advisor: accepted arc steps unreadable, repeat check skipped",
			"err", err, "arc_id", p.ResolvedRef)
		return false
	}
	for _, c := range open {
		if c.ArcID == p.ResolvedRef {
			return true
		}
	}
	return false
}

// objectiveRunning dit si l'objectif né de l'acceptation d'une suggestion est encore en cours. Une lecture
// impossible ne retient rien (mieux vaut un doublon qu'un coach muet) mais est journalisée ; un objectif
// introuvable est un objectif terminé.
func (s *service) objectiveRunning(ctx context.Context, p Proposal) bool {
	reader, ok := s.deps.Prestige.(ChallengeReader)
	if !ok {
		return false
	}
	ch, err := reader.GetChallenge(ctx, p.ResolvedRef)
	if err != nil {
		if !errors.Is(err, prestige.ErrChallengeNotFound) {
			slog.WarnContext(ctx, "coach_advisor: accepted objective unreadable, repeat check skipped",
				"err", err, "challenge_id", p.ResolvedRef)
		}
		return false
	}
	return ch.Status == prestige.StatusActive || ch.Status == prestige.StatusDraft
}
