/**
 * ProfilProofCards — une carte de preuve par point fort puis par point à travailler : la valeur du
 * joueur face à celle des autres joueurs des mêmes matchs, sur une échelle commune.
 */
import { ReferenceBars } from '@/components/charts/ReferenceBars'
import { SectionTitle } from '@/components/ui/detail-section'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import type { AscensionProfile } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { buildProofCards, formatPosition, type ProofCard } from './profil_logic'
import { useProfilI18n, type ProfilT } from './useProfilI18n'

const BADGE_KEY = {
  'strength:level': 'ascension_profil.proof.badge_strength',
  'strength:trend': 'ascension_profil.proof.badge_up',
  'improve:level': 'ascension_profil.proof.badge_to_work',
  'improve:trend': 'ascension_profil.proof.badge_down',
} as const

function Badge({ card, t }: { card: ProofCard; t: ProfilT }) {
  const token: SemanticToken = card.side === 'strength' ? 'outcome-win' : 'warning'
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
      <span className="inline-block h-2 w-2 rounded-full" style={{ backgroundColor: tokenCssVar(token) }} aria-hidden />
      {t(BADGE_KEY[`${card.side}:${card.kind}`])}
    </span>
  )
}

function ProofCardView({ card, t, intlTag }: { card: ProofCard; t: ProfilT; intlTag: string }) {
  const parts = [t('ascension_profil.proof.tip_player', { value: card.valueText })]
  if (card.referenceText != null) parts.push(t('ascension_profil.proof.tip_others', { value: card.referenceText }))
  if (card.position != null) {
    parts.push(t('ascension_profil.proof.tip_position', { position: formatPosition(card.position, intlTag) }))
  }
  const legend = [{ key: 'player', label: t('ascension_profil.proof.legend_player'), color: tokenCssVar('chart-series-1') }]
  if (card.referenceText != null) {
    legend.push({ key: 'others', label: t('ascension_profil.proof.legend_others'), color: tokenCssVar('chart-series-2') })
  }
  return (
    <ChartCard testId={`proof-${card.key}`} title={card.label} trailing={<Badge card={card} t={t} />} legend={legend}>
      <ReferenceBars
        ariaLabel={card.label}
        hideLabels
        max={card.scaleMax}
        rows={[
          {
            key: card.key,
            label: card.label,
            value: card.value,
            reference: card.reference,
            valueText: card.valueText,
            tooltip: parts.join(' · '),
          },
        ]}
      />
    </ChartCard>
  )
}

export function ProfilProofCards({ profile }: { profile: AscensionProfile }) {
  const { t, intlTag } = useProfilI18n()
  const { strengths, toWork } = buildProofCards(profile, intlTag)
  const groups = [
    { id: 'strengths', title: t('ascension_profil.proof.strengths'), cards: strengths },
    { id: 'to-work', title: t('ascension_profil.proof.to_work'), cards: toWork },
  ].filter((g) => g.cards.length > 0)
  return (
    <>
      {groups.map((g) => (
        <section key={g.id} className="space-y-3" data-testid={`proofs-${g.id}`}>
          <SectionTitle>{g.title}</SectionTitle>
          <div className="grid gap-4 @grille-md/page:grid-cols-2">
            {g.cards.map((c) => (
              <ProofCardView key={c.key} card={c} t={t} intlTag={intlTag} />
            ))}
          </div>
        </section>
      ))}
    </>
  )
}
