/**
 * Légende du bloc « Précision » : une rangée des zones (ou « Touché / Manqué » sans zones) et, quand des armes
 * classées sont affichées, une rangée des classes (carré de la couleur de la classe et libellé).
 * Elle se lit sur l'ensemble des lignes données : une seule légende sert plusieurs listes de lignes (Escouade).
 */
import { useZonePaint } from '@/components/hitzones/useZonePaint'
import type { Locale } from '@/lib/i18n/locale'

import {
  precisionFillStyle,
  precisionLegendKeys,
  precisionLegendLabel,
  precisionLegendSwatch,
} from './precisionBar.logic'
import type { PrecisionRow } from './precisionBlock.logic'
import { PRECISION_TEXT } from './precisionBlock.text'
import { precisionClassKeys, precisionClassLabel } from './precisionClass.logic'
import { ClassSwatch } from './PrecisionRow'

export function PrecisionLegend({
  rows,
  zonesCapable,
  locale,
}: {
  /** Toutes les lignes affichées (têtes de liste comprises). */
  rows: readonly PrecisionRow[]
  zonesCapable: boolean
  locale: Locale
}) {
  const paint = useZonePaint()
  const keys = precisionLegendKeys(rows, zonesCapable)
  const classes = precisionClassKeys(rows)
  return (
    <div
      className="mt-3 flex flex-col gap-1.5 border-t border-border pt-2.5 text-[13px] text-muted-foreground"
      data-testid="precision-legend"
    >
      <div className="flex flex-wrap justify-center gap-x-[18px] gap-y-1.5">
        {keys.map((key) => {
          const swatch = precisionLegendSwatch(key)
          return (
            <span key={key} className="inline-flex items-center gap-1.5" data-legend-key={key}>
              {swatch && (
                <span
                  aria-hidden="true"
                  className="inline-block size-3 rounded-[3px]"
                  style={precisionFillStyle(swatch, paint)}
                />
              )}
              {key === 'miss' && (
                <span aria-hidden="true" className="inline-block size-3 rounded-[3px] border border-border bg-muted" />
              )}
              {precisionLegendLabel(key, locale)}
            </span>
          )
        })}
      </div>
      {classes.length > 0 && (
        <div
          role="list"
          aria-label={PRECISION_TEXT[locale].classesLegend}
          className="flex flex-wrap justify-center gap-x-[18px] gap-y-1.5"
          data-testid="precision-class-legend"
        >
          {classes.map((key) => (
            <span key={key} role="listitem" className="inline-flex items-center" data-class-key={key}>
              <ClassSwatch weaponClass={key} locale={locale} />
              {precisionClassLabel(key, locale)}
            </span>
          ))}
        </div>
      )}
    </div>
  )
}
