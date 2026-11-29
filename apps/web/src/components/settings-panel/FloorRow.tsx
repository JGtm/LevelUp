/**
 * FloorRow — LA COUPE PAR ÉTAGE d'un panneau de réglages : un segmenté « Tout » puis un rang par étage détecté (« Bas »,
 * « Étage 1 »…), et un curseur « Hauteur » TOUJOURS visible. Les étages sont des RANGS, jamais des hauteurs : une unité du
 * jeu vaut environ 3 m.
 *
 * RIEN N'EST MASQUÉ : le curseur reste à sa place quand il ne commande rien — grisé, avec la phrase qui dit pourquoi (aucune
 * coupe choisie, ou une coupe qu'un suivi règle à la place de l'utilisateur : `sliderLock`). Sur une carte sans maillage de
 * navigation, toute la ligne est grisée avec sa raison : jamais un choix ou un curseur qui ne commanderaient rien.
 *
 * AU-DELÀ DE SIX ÉTAGES le segmenté défile horizontalement : la rangée garde une hauteur.
 *
 * La ligne lit la commande d'étage de la vue commune (`ReliefViewFloor`) : le rejeu et le plan de la Tactique la produisent
 * de la même façon. Une pastille peut porter plus que la vue commune n'en dit (les anneaux du rejeu) : `chipHint` s'en sert.
 */
import type { ReactNode } from 'react'

import type { FloorRank } from '@/lib/replay/relief'
import { isCutAtLevel, nearestChip, type ViewFloorState } from '@/lib/replay/reliefViewLogic'

import { DISABLED_ROW, inertProps } from './settingRowStyle'

/** Au-delà de ce nombre d'étages, le segmenté défile. La brique n'en cuit aujourd'hui que cinq au plus. */
const FLOOR_SEGMENTS_SCROLL_MAX = 6

const SEGMENT_CLASS =
  'flex min-h-6 shrink-0 cursor-pointer items-center justify-center rounded-[5px] px-2 py-0.5 text-center text-[11px] font-medium tabular-nums leading-tight transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:cursor-not-allowed'

function segmentTone(selected: boolean): string {
  return selected ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground disabled:hover:bg-transparent'
}

/** Les mots de la ligne, dans la langue de la page. */
export interface FloorRowText {
  /** Le nom accessible du segmenté. */
  title: string
  all: string
  allHint: string
  rankFmt: (rank: number) => string
  height: string
  heightAria: string
  /** Pourquoi le curseur est grisé quand aucune coupe n'est choisie. */
  heightNeedsCut: string
}

/** La commande d'étage que la ligne lit ; ses pastilles peuvent porter plus que `FloorRank` (le type `C`). */
export interface FloorControls<C extends FloorRank = FloorRank> {
  state: Exclude<ViewFloorState, { state: 'ready' }> | { state: 'ready'; chips: readonly C[]; min: number; max: number }
  cut: number | null
  selectAll: () => void
  selectRank: (z: number) => void
  setHeight: (z: number) => void
}

interface PartProps<C extends FloorRank> {
  floor: FloorControls<C>
  text: FloorRowText
  chips: readonly C[]
  active: boolean
}

/** Le segmenté : « Tout » puis un rang par étage. */
function FloorSegments<C extends FloorRank>({
  floor, text, chips, active, chipHint,
}: PartProps<C> & { chipHint?: (chip: C, rankLabel: string) => string | undefined }) {
  const { cut } = floor
  return (
    <div
      role="radiogroup"
      aria-label={text.title}
      className={`flex gap-px rounded-md border border-border p-px ${chips.length > FLOOR_SEGMENTS_SCROLL_MAX ? 'overflow-x-auto' : ''}`}
    >
      <button
        type="button"
        role="radio"
        aria-checked={cut === null}
        disabled={!active}
        title={active ? text.allHint : undefined}
        onClick={floor.selectAll}
        className={`${SEGMENT_CLASS} flex-1 ${segmentTone(cut === null)}`}
      >
        {text.all}
      </button>
      {chips.map((chip) => {
        const rank = text.rankFmt(chip.rank)
        const selected = isCutAtLevel(cut, chip.z)
        return (
          <button
            key={chip.rank}
            type="button"
            role="radio"
            aria-checked={selected}
            disabled={!active}
            title={active ? chipHint?.(chip, rank) : undefined}
            onClick={() => floor.selectRank(chip.z)}
            className={`${SEGMENT_CLASS} flex-1 ${segmentTone(selected)}`}
          >
            {rank}
          </button>
        )
      })}
    </div>
  )
}

/** Le curseur de hauteur : toujours visible, grisé avec sa raison quand il ne commande rien. */
function HeightSlider<C extends FloorRank>({
  floor, text, chips, active, sliderLock,
}: PartProps<C> & { sliderLock?: string }) {
  const { state, cut } = floor
  const min = state.state === 'ready' ? state.min : 0
  const max = state.state === 'ready' ? state.max : 0
  const named = cut === null ? null : nearestChip(chips, cut)
  const value = cut === null ? text.all : named === null ? '' : text.rankFmt(named.rank)
  const sliderOn = active && cut !== null && sliderLock === undefined
  const sliderWhy = !active ? undefined : cut === null ? text.heightNeedsCut : sliderLock
  return (
    <label
      title={sliderWhy}
      {...(active && !sliderOn ? ({ tabIndex: 0, 'aria-disabled': true } as const) : {})}
      className={`flex items-center gap-2 rounded text-[11.5px] text-muted-foreground ${sliderOn || !active ? '' : 'cursor-not-allowed opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'}`}
    >
      <span className="shrink-0">{text.height}</span>
      <input
        type="range"
        min={min}
        max={max}
        step={0.25}
        value={cut ?? (min + max) / 2}
        disabled={!sliderOn}
        aria-label={text.heightAria}
        onChange={(e) => floor.setHeight(Number(e.target.value))}
        className="min-w-0 flex-1 accent-primary disabled:cursor-not-allowed"
      />
      <output className="min-w-[6ch] shrink-0 text-right tabular-nums">{value}</output>
    </label>
  )
}

export function FloorRow<C extends FloorRank = FloorRank>({
  id, label, floor, text, active, tip, sliderLock, chipHint,
}: {
  /** Le `data-setting` de la ligne. */
  id: string
  /** Le libellé de la ligne (un nœud : l'appelant y pose son surlignage de recherche, ou son infobulle). */
  label: ReactNode
  floor: FloorControls<C>
  text: FloorRowText
  active: boolean
  tip?: string
  /** Pourquoi le curseur ne peut pas bouger alors qu'une coupe est choisie (un suivi la règle) ; absent = il bouge. */
  sliderLock?: string
  /** L'infobulle d'un étage ; absente = aucune. */
  chipHint?: (chip: C, rankLabel: string) => string | undefined
}) {
  const chips: readonly C[] = floor.state.state === 'ready' ? floor.state.chips : []
  return (
    <div
      data-setting={id}
      title={tip || undefined}
      {...inertProps(active)}
      className={`flex flex-col gap-1 rounded px-2 pb-1.5 pt-0.5 text-xs ${active ? '' : DISABLED_ROW}`}
    >
      <div className="text-muted-foreground">{label}</div>
      <FloorSegments floor={floor} text={text} chips={chips} active={active} chipHint={chipHint} />
      <HeightSlider floor={floor} text={text} chips={chips} active={active} sliderLock={sliderLock} />
    </div>
  )
}
