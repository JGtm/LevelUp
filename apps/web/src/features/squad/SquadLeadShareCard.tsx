/**
 * SquadLeadShareCard — « Mainmise » de la section Dynamique : la part de chaque match du
 * périmètre passée en tête du score par l'équipe du joueur principal, en courbe (le périmètre
 * peut compter des dizaines de matchs), sur l'axe normalisé de 0 à 100 %.
 *
 * Posée sur la rangée de « Engagement équipe ». N'existe que sur un titre qui décode le film ;
 * sans match mesuré, l'état vide dit la cause.
 */
import { useMemo } from 'react'

import { LeadShareChart } from '@/components/charts/LeadShareChart'
import type { SquadLeadSharePoint } from '@/lib/api/types'

import { squadLeadSharePoints } from './squadLeadShare.logic'

interface Props {
  series: SquadLeadSharePoint[] | null | undefined
}

export function SquadLeadShareCard({ series }: Props) {
  const points = useMemo(() => squadLeadSharePoints(series), [series])
  return <LeadShareChart points={points} variant="line" />
}
