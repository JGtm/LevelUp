/**
 * RoleStackedBars — les parts de rôles en barres empilées à 100 %, commun aux Séries temporelles
 * (une barre par période) et à l'Escouade (une barre par membre).
 *
 * Titre neutre + bouton d'information + graphique + légende des rôles en bas, rien d'autre. Les
 * couleurs viennent des jetons de rôle ; l'ordre d'empilement est LVP, aucun, MVP. Sans barre
 * mesurée, la carte garde sa place et dit la cause (bloc en pointillé).
 */
import { useMemo } from 'react'

import { InfoTooltip } from '@/components/ui/info-tooltip'
import { ROLE_STACK_ORDER, ROLE_TOKENS, type RoleKey } from '@/lib/charts/roles/model'
import type { RoleStackedPoint } from '@/lib/charts/roles/stacked'
import { useRoleText } from '@/lib/charts/roles/text'
import type { SemanticToken } from '@/lib/accessibility/semantic-tokens'

import { BarStackedChart } from './BarStackedChart'
import { RoleLegend } from './RoleLegend'

const percentText = (v: number) => `${Math.round(v)} %`

export interface RoleStackedBarsProps {
  title: string
  /** Aide du bouton d'information. */
  help: string
  points: readonly RoleStackedPoint[]
  /** Message de l'état vide : la cause de l'absence. */
  emptyMessage: string
  orientation?: 'vertical' | 'horizontal'
  height?: number
}

export function RoleStackedBars({
  title,
  help,
  points,
  emptyMessage,
  orientation = 'vertical',
  height = 260,
}: RoleStackedBarsProps) {
  const { labels } = useRoleText()
  const series = useMemo(
    () => (points.length > 0 ? [{ key: 'roles', datapoints: points.map((p) => ({ ...p })) }] : []),
    [points],
  )
  const componentColors = useMemo(() => {
    const out: Record<string, SemanticToken> = {}
    for (const k of Object.keys(ROLE_TOKENS) as RoleKey[]) out[labels[k]] = ROLE_TOKENS[k]
    return out
  }, [labels])
  const componentOrder = useMemo(() => ROLE_STACK_ORDER.map((k) => labels[k]), [labels])
  return (
    <div data-testid="role-stacked-bars">
      <BarStackedChart
        title={
          <span className="inline-flex items-center gap-2">
            {title}
            <InfoTooltip content={help} />
          </span>
        }
        series={series}
        orientation={orientation}
        componentColors={componentColors}
        componentOrder={componentOrder}
        showLegend={false}
        valueFormat={percentText}
        height={height}
        emptyMessage={emptyMessage}
        legend={points.length > 0 ? <RoleLegend /> : undefined}
      />
    </div>
  )
}
