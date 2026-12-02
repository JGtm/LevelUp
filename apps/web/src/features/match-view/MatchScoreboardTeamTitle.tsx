/**
 * MatchScoreboardTeamTitle — le bandeau de la carte d'une équipe du tableau des scores : pastille
 * de la couleur d'équipe réglée dans l'accessibilité, logo, nom de l'équipe et issue du match.
 *
 * Le nom et l'issue prennent la couleur de l'issue servie par les correspondances du titre
 * (`useOutcomeMapping`, jeton `outcome-*`) ; sans correspondance (pas encore chargée, issue
 * inconnue), le bandeau ne montre que le nom, à l'encre du thème. La pastille suit le jeton
 * d'allégeance `team-ally` / `team-enemy` : le réglage d'accessibilité de l'utilisateur prime sur
 * la couleur officielle du jeu (cf. `MatchScoreboard.test.tsx`, G.5).
 */
import { tokenCssVar } from '@/lib/accessibility'
import type { SemanticToken } from '@/lib/accessibility'
import { useOutcomeMapping } from '@/lib/i18n/fieldMappings'

interface Props {
  /** Nom de l'équipe, déjà résolu (cascade `resolveTeamLabel`). */
  teamLabel: string
  /** Clé canonique d'issue de l'équipe (`win`, `loss`, `tie`, `dnf`), absente si inconnue. */
  outcome: string | undefined
  /** Jeton CSS d'allégeance de l'équipe (`var(--ac-team-ally)` ou `var(--ac-team-enemy)`). */
  teamColor: string
  /** Chemin du logo d'équipe, `null` quand le titre n'en a pas. */
  logoSrc: string | null
}

export function MatchScoreboardTeamTitle({ teamLabel, outcome, teamColor, logoSrc }: Props) {
  const mapping = useOutcomeMapping(outcome ?? '')
  const outcomeColor = mapping?.color_token
    ? tokenCssVar(mapping.color_token as SemanticToken)
    : undefined
  return (
    <span className="flex items-center gap-2" style={outcomeColor ? { color: outcomeColor } : undefined}>
      <span
        data-testid="team-swatch"
        aria-hidden="true"
        className="h-2.5 w-2.5 shrink-0 rounded-full"
        style={{ backgroundColor: teamColor }}
      />
      {logoSrc && (
        <img
          src={logoSrc}
          alt={teamLabel}
          className="h-6 w-6 shrink-0 object-contain"
          onError={(e) => {
            e.currentTarget.style.display = 'none'
          }}
        />
      )}
      <span className="font-semibold">{teamLabel}</span>
      {mapping?.label && (
        <>
          <span aria-hidden="true">·</span>
          <span data-testid="team-outcome">{mapping.label}</span>
        </>
      )}
    </span>
  )
}
