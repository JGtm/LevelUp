/**
 * PrecisionBlock — le bloc « Précision » commun aux pages (vue du match, Sessions et leur comparaison,
 * Synthèse) : la barre des tirs par ligne, découpée par zone du corps de la cible, la valeur, la légende.
 *
 * Le bloc ne trie ni ne charge rien : la page lui passe des lignes déjà rangées (`precisionRowsFromBlock`
 * pour le cas courant, `precisionRoleRows` pour les lignes par rôle), ses outils (tri, filtre de rôle) et son
 * contexte d'en-tête. Toute décision vit dans `precisionBlock.logic.ts`. Le cadre (titre, aide, légende) est
 * `PrecisionCard`, que l'Escouade réutilise autour de ses fiches par joueur.
 */
import type { ReactNode } from 'react'

import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { useAppShellStore } from '@/stores/appShellStore'

import { precisionInfoText, type PrecisionGridLayout, type PrecisionLineRow, type PrecisionRow } from './precisionBlock.logic'
import { PRECISION_TEXT } from './precisionBlock.text'
import { PrecisionLegend } from './PrecisionLegend'
import { PRECISION_TOTAL_KEY, PrecisionRowList } from './PrecisionRowList'

export interface PrecisionCardProps {
  /** Capacité du titre : les zones touchées existent (Halo Infinite ; `zones_capable` de l'API). Faux : précision seule (Halo 5). */
  zonesCapable: boolean
  /** Texte gris aligné à droite de l'en-tête (« Houseki · Assassin », « session du 10 décembre »). */
  context?: string
  /** Outils de l'en-tête : `PrecisionSortControl` ou liste « Arme ». */
  tools?: ReactNode
  /** Toutes les lignes affichées, dont la légende se lit (zones et classes présentes). */
  legendRows: readonly PrecisionRow[]
  children: ReactNode
}

/** Le cadre du bloc : titre, aide (i), outils, contexte, puis le contenu et la légende. */
export function PrecisionCard({ zonesCapable, context, tools, legendRows, children }: PrecisionCardProps) {
  const locale = useAppShellStore((s) => s.locale)
  const t = PRECISION_TEXT[locale]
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
        {children}
        <PrecisionLegend rows={legendRows} zonesCapable={zonesCapable} locale={locale} />
      </div>
    </SectionCard>
  )
}

export interface PrecisionBlockProps {
  zonesCapable: boolean
  /** Ligne « Toutes armes » posée en tête ; absente : `null` ou omise. */
  total?: PrecisionLineRow | null
  /** Lignes déjà rangées : barres, lignes grisées, lignes dépliables. */
  rows: readonly PrecisionRow[]
  context?: string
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
  /** Rangée de puces posée au-dessus des lignes (filtre de rôle de la Synthèse). */
  filter?: ReactNode
  /** Ouvre ou ferme une ligne dépliable (`row.group`) ; sans lui, ses chevrons ne font rien. */
  onToggleGroup?: (key: string) => void
}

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
  filter,
  onToggleGroup,
}: PrecisionBlockProps) {
  const locale = useAppShellStore((s) => s.locale)
  const all: PrecisionRow[] = total ? [total, ...rows] : [...rows]
  return (
    <PrecisionCard zonesCapable={zonesCapable} context={context} tools={tools} legendRows={all}>
      {filter != null && <div className="mb-2.5">{filter}</div>}
      <PrecisionRowList
        total={total}
        rows={rows}
        layout={layout}
        locale={locale}
        selectedKey={selectedKey}
        onSelect={onSelect}
        onToggleGroup={onToggleGroup}
      />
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
    </PrecisionCard>
  )
}
