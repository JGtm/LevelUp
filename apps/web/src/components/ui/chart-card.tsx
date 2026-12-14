/**
 * ChartCard — la carte d'un bloc de page de graphes : titre neutre et aide (i) dans le bandeau, contenu,
 * légende en pied. Aucune phrase d'explication sous le graphique : l'aide est dans le (i).
 */
import type { ReactNode } from 'react'
import { ChartLegend, type ChartLegendItem } from '@/components/charts/ChartLegend'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'

interface ChartCardProps {
  title: string
  /** Aide du bandeau ; absente, le titre se rend sans icône. */
  info?: ReactNode
  /** Contenu posé à droite du bandeau (sélecteur de période, pastille d'état). */
  trailing?: ReactNode
  legend?: ChartLegendItem[]
  /** Nom accessible de la légende ; le titre par défaut. */
  legendLabel?: string
  testId?: string
  children: ReactNode
}

export function ChartCard({ title, info, trailing, legend, legendLabel, testId, children }: ChartCardProps) {
  return (
    <div data-testid={testId} className="min-w-0">
      <SectionCard
        title={title}
        titleAdornment={titleWithInfo(info ?? null, { trailing })}
        footer={
          legend && legend.length > 0 ? (
            <div className="px-3 pb-3 pt-1">
              <ChartLegend items={legend} ariaLabel={legendLabel ?? title} />
            </div>
          ) : undefined
        }
      >
        <div className="p-3">{children}</div>
      </SectionCard>
    </div>
  )
}
