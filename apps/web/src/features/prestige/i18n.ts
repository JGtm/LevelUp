/**
 * i18n du module Prestige (dictionnaire local FR/EN, même pattern que
 * features/ascension/i18n). Les composants Prestige étaient historiquement
 * français-only (strings hardcodées) ; ce module centralise les libellés pour
 * les rendre i18n-compatibles et lever les warnings `no-hardcoded-strings`.
 *
 * Règle : la version FR doit être en français PROPRE (pas de franglais). Les
 * emprunts anglais (baseline, deadline, preset, headshot…) sont traduits.
 */
import type { ManifestLocale } from '@/lib/i18n/format'

export interface PrestigeText {
  // ── Objectif (ObjectiveRow) ──
  objectiveSquadBadge: string
  objectivePPTooltip: string
  // ── Arc (ArcSummary) ──
  arcCompleted: string
  arcPreset: string
  arcTotalPPTooltip: string
  /** Petit tag accolé au bonus de complétion d'arc (ex: "+150 PP bonus"). */
  arcBonusBadge: string
  arcBonusPPTooltip: string
  // ── Formulaire de création (CreateChallengeForm) ──
  formNewChallenge: string
  formCancel: string
  formModeHybrid: string
  formModeAuto: string
  formFieldMetric: string
  formFieldTarget: string
  formFieldWindow: string
  windowSessions: string
  windowRollingDays: string
  windowDeadline: string
  formFieldDate: string
  formFieldValue: string
  formFieldCadence: string
  cadenceFree: string
  cadenceDaily: string
  cadenceWeekly: string
  cadenceMonthly: string
  formFieldLabel: string
  formLabelPlaceholder: string
  formLoadingSuggestions: string
  formNoTemplates: string
  formHybridHint: string
  formFieldAdjustedTarget: string
  formGenerating: string
  formAutoHint: string
  /** Interpolé : `{target}` remplacé par le palier Héroïque. */
  formAcceptHeroic: string
  formCreating: string
  formCreate: string
  // ── Cooldown anti-farming (métrique en repos) ──
  /** Badge sur un modèle indisponible. Interpolé : `{time}` (ex: "3 h", "2 j"). */
  cooldownBadge: string
  cooldownUnitHour: string
  cooldownUnitDay: string
  /** Message affiché si la création est refusée (429 cooldown_active). */
  cooldownErrorMessage: string
  /** Refus 400 challenge_too_easy : la cible est trop proche du niveau du joueur. */
  tooEasyErrorMessage: string
  /** Refus 400 invalid_input. */
  invalidInputErrorMessage: string
  /** Message affiché si l'arc visé n'accepte plus d'objectif (409 arc_not_open). */
  arcNotOpenErrorMessage: string
  /** Tout autre refus de création : jamais le texte du serveur. */
  createErrorGeneric: string
}

const FR: PrestigeText = {
  objectiveSquadBadge: 'Escouade',
  objectivePPTooltip: 'Points de Prestige gagnés à la complétion',
  arcCompleted: 'Accompli',
  arcPreset: 'Préréglage',
  arcTotalPPTooltip: "Points de Prestige cumulés des objectifs de l'arc",
  arcBonusBadge: 'bonus',
  arcBonusPPTooltip:
    "Bonus de complétion de l'arc, crédité une fois toutes les étapes terminées — en plus des PP de chaque objectif.",
  formNewChallenge: 'Nouvel objectif',
  formCancel: 'Annuler',
  formModeHybrid: 'Hybride',
  formModeAuto: 'Automatique',
  formFieldMetric: 'Métrique',
  formFieldTarget: 'Cible',
  formFieldWindow: 'Fenêtre',
  windowSessions: 'Sessions',
  windowRollingDays: 'Jours glissants',
  windowDeadline: 'Échéance',
  formFieldDate: 'Date (AAAA-MM-JJ)',
  formFieldValue: 'Valeur',
  formFieldCadence: 'Cadence',
  cadenceFree: 'Libre',
  cadenceDaily: 'Quotidien',
  cadenceWeekly: 'Hebdomadaire',
  cadenceMonthly: 'Mensuel',
  formFieldLabel: 'Libellé (optionnel)',
  formLabelPlaceholder: 'Ex. Slayer Niv. 2',
  formLoadingSuggestions: 'Chargement des suggestions…',
  formNoTemplates: 'Aucun modèle disponible. Passer en mode libre permet de créer un objectif personnalisé.',
  formHybridHint: 'Choisir un modèle ; la cible peut être ajustée.',
  formFieldAdjustedTarget: 'Cible ajustée',
  formGenerating: 'Génération des propositions…',
  formAutoHint: '3 objectifs tirés du catalogue, à accepter directement.',
  formAcceptHeroic: 'Accepter (Héroïque : {target})',
  formCreating: 'Création…',
  formCreate: "Créer l'objectif",
  cooldownBadge: 'Disponible dans {time}',
  cooldownUnitHour: 'h',
  cooldownUnitDay: 'j',
  cooldownErrorMessage: 'Métrique en période de repos : réessayer plus tard.',
  tooEasyErrorMessage: 'Objectif trop facile pour ce niveau : viser plus haut.',
  invalidInputErrorMessage: 'Vérifier les valeurs saisies.',
  arcNotOpenErrorMessage: "Cet arc n'accepte plus d'objectif : il est terminé ou introuvable.",
  createErrorGeneric: 'Création impossible. Réessayer dans un instant.',
}

const EN: PrestigeText = {
  objectiveSquadBadge: 'Squad',
  objectivePPTooltip: 'Prestige Points earned on completion',
  arcCompleted: 'Completed',
  arcPreset: 'Preset',
  arcTotalPPTooltip: "Total Prestige Points from the arc's objectives",
  arcBonusBadge: 'bonus',
  arcBonusPPTooltip:
    "Arc completion bonus, credited once all steps are done — on top of each objective's PP.",
  formNewChallenge: 'New objective',
  formCancel: 'Cancel',
  formModeHybrid: 'Hybrid',
  formModeAuto: 'Automatic',
  formFieldMetric: 'Metric',
  formFieldTarget: 'Target',
  formFieldWindow: 'Window',
  windowSessions: 'Sessions',
  windowRollingDays: 'Rolling days',
  windowDeadline: 'Deadline',
  formFieldDate: 'Date (YYYY-MM-DD)',
  formFieldValue: 'Value',
  formFieldCadence: 'Cadence',
  cadenceFree: 'Free',
  cadenceDaily: 'Daily',
  cadenceWeekly: 'Weekly',
  cadenceMonthly: 'Monthly',
  formFieldLabel: 'Label (optional)',
  formLabelPlaceholder: 'e.g. Slayer Lv.2',
  formLoadingSuggestions: 'Loading suggestions…',
  formNoTemplates: 'No template available. Switching to free mode allows creating a custom objective.',
  formHybridHint: 'Pick a template; the target can be adjusted.',
  formFieldAdjustedTarget: 'Adjusted target',
  formGenerating: 'Generating proposals…',
  formAutoHint: '3 objectives drawn from the catalog, to accept directly.',
  formAcceptHeroic: 'Accept (Heroic: {target})',
  formCreating: 'Creating…',
  formCreate: 'Create objective',
  cooldownBadge: 'Available in {time}',
  cooldownUnitHour: 'h',
  cooldownUnitDay: 'd',
  cooldownErrorMessage: 'Metric in its rest period: try again later.',
  tooEasyErrorMessage: 'Target too easy for this level: aim higher.',
  invalidInputErrorMessage: 'Check the values entered.',
  arcNotOpenErrorMessage: 'This arc no longer accepts objectives: it is finished or cannot be found.',
  createErrorGeneric: 'Could not create. Try again in a moment.',
}

const TEXT: Record<ManifestLocale, PrestigeText> = { fr: FR, en: EN }

export function getPrestigeText(locale: ManifestLocale): PrestigeText {
  return TEXT[locale]
}
