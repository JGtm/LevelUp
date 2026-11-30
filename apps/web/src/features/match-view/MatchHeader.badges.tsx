/**
 * MatchHeader.badges — le bouclier du match classé et le badge de domination du bandeau d'en-tête.
 *
 * Sortis de MatchHeader.card.tsx : la carte et la ligne de chiffres (`MatchHeader.stats.tsx`) les posent toutes
 * deux, et un import croisé entre elles serait circulaire.
 */
import { tokenCssVar } from '@/lib/accessibility'
import type { SemanticToken } from '@/lib/accessibility'
import { asDominance } from '@/components/charts/outcomeSequence'
import { DOMINANCE_COLOR_TOKENS } from '@/lib/narrative/dominance'
import { matchViewManifest, type MatchViewManifestKey } from '@/lib/i18n/generated/match_view'
import type { MatchViewLocale } from './i18n'

// ── RankedIcon ─────────────────────────────────────────────────────────────
// Bouclier SVG (≠ étoile favori) indiquant un match classé officiel (CSR).

export function RankedIcon({ className }: { className?: string }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      fill="currentColor"
      className={className}
      aria-hidden="true"
    >
      {/* currentColor uniquement — couleur hérité du contexte */}
      <path
        fillRule="evenodd"
        d="M12 1.5a.75.75 0 0 1 .493.186l7.5 6.75A.75.75 0 0 1 20.25 9v6a6.75 6.75 0 0 1-13.5 0V9a.75.75 0 0 1 .257-.564l7.5-6.75A.75.75 0 0 1 12 1.5Zm0 1.652L5.25 9.283V15a5.25 5.25 0 0 0 10.5 0V9.283L12 3.152Z"
        clipRule="evenodd"
      />
      <path d="m11.47 10.22-1.5 1.5a.75.75 0 0 0 1.06 1.06l.97-.97.97.97a.75.75 0 1 0 1.06-1.06l-1.5-1.5a.75.75 0 0 0-1.06 0Z" />
    </svg>
  )
}

// ── DominanceBadgeInline ───────────────────────────────────────────────────

// Le color_token backend ("narrative.dominance.loss.strong") ne correspond pas
// aux SemanticTokens frontend — on mappe par flag numérique via la table CANONIQUE
// partagée avec ExplorerMatchesTable et la bande de résultats (lib/narrative/dominance,
// D-10 V721-14a — ex-copie locale DOMINANCE_TOKENS supprimée).

interface DominanceBadgeInlineProps {
  labelKey: string
  flag: number
  locale: MatchViewLocale
}

export function DominanceBadgeInline({ labelKey, flag, locale }: DominanceBadgeInlineProps) {
  const entry = matchViewManifest[labelKey as MatchViewManifestKey]
  const label = entry ? entry[locale] : labelKey
  const dominanceValue = asDominance(flag)
  const token = dominanceValue ? DOMINANCE_COLOR_TOKENS[dominanceValue] : undefined
  if (!token) return null
  const bgColor = tokenCssVar(token)
  const textColor = tokenCssVar(`${token}-text` as SemanticToken)
  return (
    <span
      className="self-center rounded px-2.5 py-0.5 text-sm font-bold uppercase tracking-wide"
      style={{ backgroundColor: bgColor, color: textColor }}
      data-testid="match-header-dominance-badge"
    >
      {label}
    </span>
  )
}
