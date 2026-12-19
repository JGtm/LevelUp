/**
 * ChartLegend — légende HTML réutilisable rendue HORS canvas (pied de card via la
 * prop `legend` de ChartCard, ou en ligne). Chaque entrée = pastille couleur + libellé.
 *
 * Les couleurs sont des valeurs DÉJÀ RÉSOLUES via token (`resolveToken` / `fragClassColor`…)
 * — la MÊME source que les séries ECharts (cf. `_utils.getLegendBase` et les builders).
 * Ce composant est purement présentationnel : la réactivité palette/thème est portée par
 * le composant appelant (qui re-résout ses couleurs sur `useColorPaletteVersion` /
 * `useThemeVersion`, à l'image de FragSunburst). AUCUN littéral hex ici (garde-rail
 * color-tokens) : `backgroundColor` reçoit une valeur runtime, jamais une couleur codée.
 *
 * Style aligné sur la légende de `SquadToggleLegendChart` (pastille `rounded-sm` bordée,
 * texte discret) pour une cohérence visuelle avec l'existant.
 */
import type { CSSProperties } from 'react'

/** Opacité d'une entrée estompée (survol lié : classes/series non survolées). */
const DIMMED_OPACITY = 0.28

export type ChartLegendShape = 'square' | 'circle' | 'diamond' | 'triangle'

/** Découpe de la pastille pour les formes qui ne sont ni un carré ni un rond. */
const SHAPE_CLIP: Partial<Record<ChartLegendShape, string>> = {
  diamond: 'polygon(50% 0, 100% 50%, 50% 100%, 0 50%)',
  triangle: 'polygon(50% 0, 100% 100%, 0 100%)',
}

export interface ChartLegendItem {
  /** Libellé i18n-résolu en amont. */
  label: string
  /** Couleur résolue via token (hex/rgba) — jamais un littéral hex codé en dur ici. */
  color: string
  /** Clé stable (React key + argument des callbacks de survol). Défaut = label. */
  key?: string
  /** Pastille hachurée (diagonales de `color` sur fond transparent) : une absence de mesure, jamais une valeur. */
  hatched?: boolean
  /** Forme de la pastille ; carré par défaut. Une forme distingue deux entrées sans passer par la couleur. */
  shape?: ChartLegendShape
  /** Estompe l'entrée (survol lié : entrée hors de la classe survolée). */
  dimmed?: boolean
}

export interface ChartLegendProps {
  items: ChartLegendItem[]
  /** Alignement horizontal (défaut center — pied de card). */
  align?: 'center' | 'start'
  className?: string
  /** Survol lié optionnel : remonte la clé survolée (ou null en sortie). */
  onItemHover?: (key: string | null) => void
  /**
   * Nom accessible de la liste (`aria-label`). À poser dès qu'une page rend PLUSIEURS
   * légendes : deux listes anonymes ne se distinguent pas au lecteur d'écran. Absent =
   * liste sans nom, exactement le rendu historique.
   */
  ariaLabel?: string
}

export function ChartLegend({
  items,
  align = 'center',
  className = '',
  onItemHover,
  ariaLabel,
}: ChartLegendProps) {
  if (items.length === 0) return null
  const justify = align === 'center' ? 'justify-center' : 'justify-start'
  return (
    <ul
      aria-label={ariaLabel}
      className={`flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground ${justify} ${className}`.trim()}
      data-testid="chart-legend"
    >
      {items.map((it) => {
        const key = it.key ?? it.label
        const shape = it.shape ?? 'square'
        const clip = SHAPE_CLIP[shape]
        const style: CSSProperties = { opacity: it.dimmed ? DIMMED_OPACITY : 1 }
        const hoverProps = onItemHover
          ? { onMouseEnter: () => onItemHover(key), onMouseLeave: () => onItemHover(null) }
          : {}
        return (
          <li key={key} className="inline-flex cursor-default items-center gap-1.5" style={style} {...hoverProps}>
            <span
              data-shape={shape}
              className={`inline-block h-2.5 w-2.5 shrink-0 ${
                clip ? '' : `border border-border ${shape === 'circle' ? 'rounded-full' : 'rounded-sm'}`
              }`}
              style={{
                ...(it.hatched
                  ? { backgroundImage: `repeating-linear-gradient(-45deg, ${it.color} 0 1px, transparent 1px 3px)` }
                  : { backgroundColor: it.color }),
                ...(clip ? { clipPath: clip } : {}),
              }}
              aria-hidden
            />
            <span>{it.label}</span>
          </li>
        )
      })}
    </ul>
  )
}
