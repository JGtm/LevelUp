/**
 * PrecisionBlock — le bloc « Précision » commun aux pages (vue du match, Sessions et leur comparaison,
 * Synthèse, Escouade) : la barre des tirs par ligne, découpée par zone du corps de la cible, la valeur, la légende.
 *
 * Le bloc ne trie ni ne charge rien : la page lui passe des lignes déjà rangées (`precisionRowsFromBlock`
 * pour le cas courant, un ordre commun pour la comparaison), ses outils (tri, liste « Arme ») et son
 * contexte d'en-tête. Toute décision vit dans `precisionBlock.logic.ts`.
 */
import type { ReactNode } from 'react'

import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { useZonePaint } from '@/components/hitzones/useZonePaint'
import type { Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'

import {
  precisionFillStyle,
  precisionLegendKeys,
  precisionLegendLabel,
  precisionLegendSwatch,
  type PrecisionLegendKey,
} from './precisionBar.logic'
import {
  precisionInfoText,
  type PrecisionGridLayout,
  type PrecisionLineRow,
  type PrecisionRow,
} from './precisionBlock.logic'
import { PRECISION_TEXT } from './precisionBlock.text'
import { PrecisionBarRow, PrecisionOffRowView } from './PrecisionRow'

export interface PrecisionBlockProps {
  /** Capacité du titre : les zones touchées existent (Halo Infinite ; `zones_capable` de l'API). Faux : précision seule (Halo 5). */
  zonesCapable: boolean
  /** Ligne « Toutes armes » posée en tête ; absente (Escouade) : `null` ou omise. */
  total?: PrecisionLineRow | null
  /** Lignes déjà rangées : barres et lignes grisées. */
  rows: readonly PrecisionRow[]
  /** Texte gris aligné à droite de l'en-tête (« Houseki · Assassin », « session du 10 décembre »). */
  context?: string
  /** Outils de l'en-tête : `PrecisionSortControl` ou liste « Arme ». */
  tools?: ReactNode
  /** `compare` : une colonne de la comparaison de deux sessions. */
  layout?: PrecisionGridLayout
  /** Cadre pointillé sous les lignes (match sans détail par arme, `precisionNoticeText`). */
  notice?: string | null
  /** Petit texte gris sous les lignes (note des films incomplets d'une session). */
  footnote?: ReactNode
  /**
   * Sélection de ligne (pages à silhouette) : clé de la ligne choisie (« total » par défaut) et rappel au clic.
   * Sans `onSelect`, les lignes ne sont pas cliquables.
   */
  selectedKey?: string
  onSelect?: (key: string) => void
}

/** Clé de la ligne « Toutes armes », choisie tant que la page n'a pas désigné d'arme. */
export const PRECISION_TOTAL_KEY = 'total'

export function PrecisionBlock({
  zonesCapable,
  total,
  rows,
  context,
  tools,
  layout = 'full',
  notice,
  footnote,
  selectedKey = PRECISION_TOTAL_KEY,
  onSelect,
}: PrecisionBlockProps) {
  const locale = useAppShellStore((s) => s.locale)
  const t = PRECISION_TEXT[locale]
  const all: PrecisionRow[] = total ? [total, ...rows] : [...rows]
  const trailing =
    tools != null || context ? (
      <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
        {tools != null && <span className="flex flex-wrap items-center gap-1.5">{tools}</span>}
        {context && <span className="ms-auto text-[13px] font-normal text-muted-foreground">{context}</span>}
      </span>
    ) : undefined
  return (
    <SectionCard
      title={t.title}
      label={t.title}
      titleAdornment={titleWithInfo(precisionInfoText(zonesCapable, locale), { trailing })}
    >
      <div className="@container/precision px-4 pb-3 pt-3">
        {total && (
          <PrecisionBarRow
            row={total}
            total
            layout={layout}
            locale={locale}
            selected={selectedKey === total.key}
            onSelect={onSelect && (() => onSelect(total.key))}
          />
        )}
        {rows.map((row) =>
          row.off ? (
            <PrecisionOffRowView key={row.key} row={row} layout={layout} locale={locale} />
          ) : (
            <PrecisionBarRow
              key={row.key}
              row={row}
              total={false}
              layout={layout}
              locale={locale}
              selected={selectedKey === row.key}
              onSelect={onSelect && (() => onSelect(row.key))}
            />
          ),
        )}
        {notice && (
          <div
            className="mt-1.5 rounded-lg border border-dashed border-border p-3.5 text-center text-sm text-muted-foreground"
            data-testid="precision-notice"
          >
            {notice}
          </div>
        )}
        {footnote != null && (
          <div className="mt-2 text-[13px] text-muted-foreground" data-testid="precision-footnote">
            {footnote}
          </div>
        )}
        <PrecisionLegend keys={precisionLegendKeys(all, zonesCapable)} locale={locale} />
      </div>
    </SectionCard>
  )
}

function PrecisionLegend({ keys, locale }: { keys: PrecisionLegendKey[]; locale: Locale }) {
  const paint = useZonePaint()
  return (
    <div
      className="mt-3 flex flex-wrap justify-center gap-x-[18px] gap-y-1.5 border-t border-border pt-2.5 text-[13px] text-muted-foreground"
      data-testid="precision-legend"
    >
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
  )
}
