/**
 * StickyTabBar / StickyTabRow — la ligne d'onglets collante des pages qui ont leurs propres onglets
 * (fiche d'un match, réglages, séries temporelles, aide, administration, Escouade), au style de
 * l'en-tête de page (`PageHeaderTabStrip` : soulignement `border-primary`, hauteur
 * `PAGE_HEADER_TABS_HEIGHT_CLASS`).
 *
 * Deux niveaux, pour deux sortes d'onglets :
 *   - `StickyTabBar` : onglets à boutons (état d'onglet dans la page ou dans l'URL de la page) ;
 *   - `StickyTabRow` : l'enveloppe collante seule, pour des onglets qui sont déjà des liens de route
 *     (administration, Escouade), qui gardent leur balisage.
 *
 * La ligne colle dans le conteneur de défilement de l'application (`main`), à `top` : `0` quand rien
 * de collant ne la précède, sinon la hauteur de ce qui la précède (`useStickyTopBelowFilters` pour le
 * bandeau des filtres). Elle passe sous la ligne d'onglets de l'en-tête de page (`z-30` contre
 * `z-20`). `bleed` : la page a un remplissage `p-6` autour de la ligne, qui déborde alors sur ses marges pour
 * coller de bord à bord.
 *
 * Garde-rail : `stickyTabBar.guard.test.ts` (les pages à onglets importent ce composant ; aucun
 * `role="tab"` de page hors liste datée).
 */
import type { CSSProperties, ReactNode } from 'react'
import { PAGE_HEADER_TABS_HEIGHT_CLASS } from './pageHeaderLogic'
import { edgeFadeMask, useTabStripScroll } from './useTabStripScroll'

export interface StickyTabRowProps {
  /** Décalage de collage : nombre de pixels ou longueur CSS (`'3.5rem'`, `calc(...)`). */
  top?: CSSProperties['top']
  /** La page a un `p-6` autour : la ligne déborde sur ses marges. */
  bleed?: boolean
  className?: string
  children: ReactNode
}

/** L'enveloppe collante : fond plein (le contenu défile dessous), sous la ligne d'onglets de l'en-tête. */
export function StickyTabRow({ top = 0, bleed = false, className, children }: StickyTabRowProps) {
  return (
    <div
      className={['sticky z-20 bg-background px-6', bleed ? '-mx-6' : '', className ?? ''].filter(Boolean).join(' ')}
      style={{ top }}
    >
      {children}
    </div>
  )
}

export interface StickyTab<K extends string> {
  id: K
  label: ReactNode
}

export interface StickyTabBarProps<K extends string> {
  tabs: readonly StickyTab<K>[]
  active: K
  onChange: (id: K) => void
  /** Nom accessible de la liste d'onglets. */
  ariaLabel: string
  top?: StickyTabRowProps['top']
  bleed?: boolean
}

export function StickyTabBar<K extends string>({ tabs, active, onChange, ariaLabel, top, bleed }: StickyTabBarProps<K>) {
  const { ref, edges, onScroll } = useTabStripScroll<HTMLDivElement>(active)
  return (
    <StickyTabRow top={top} bleed={bleed}>
      <div
        ref={ref}
        role="tablist"
        aria-label={ariaLabel}
        className={`relative flex ${PAGE_HEADER_TABS_HEIGHT_CLASS} items-stretch overflow-x-auto border-b border-border [scrollbar-width:none] [&::-webkit-scrollbar]:hidden`}
        style={edgeFadeMask(edges)}
        onScroll={onScroll}
      >
        {tabs.map((tab) => {
          const selected = tab.id === active
          return (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={selected}
              onClick={() => onChange(tab.id)}
              className={[
                'flex shrink-0 items-center whitespace-nowrap border-b-2 px-4 text-sm font-medium transition-colors',
                selected
                  ? 'border-primary text-foreground'
                  : 'border-transparent text-muted-foreground hover:border-border hover:text-foreground',
              ].join(' ')}
            >
              {tab.label}
            </button>
          )
        })}
      </div>
    </StickyTabRow>
  )
}
