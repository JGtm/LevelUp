/**
 * ReplayFloorRow — LA COUPE PAR ÉTAGE dans la rubrique « Carte » : un segmenté « Tout » puis un rang par étage détecté
 * (« Bas », « Étage 1 »…), et un curseur « Hauteur » TOUJOURS visible. Les étages sont des RANGS, jamais des hauteurs : une
 * unité du jeu vaut environ 3 m. L'infobulle d'un étage dit combien d'anneaux porte un pion à cet étage — le langage d'étage
 * des marqueurs.
 *
 * RIEN N'EST MASQUÉ : le curseur reste à sa place quand il ne commande rien — grisé, avec la phrase qui dit pourquoi (aucune
 * coupe choisie, ou la coupe qui suit la fiche ouverte). Sur une carte sans maillage de navigation, toute la ligne est grisée
 * avec sa raison : jamais un choix ou un curseur qui ne commanderaient rien.
 *
 * AU-DELÀ DE SIX ÉTAGES le segmenté défile horizontalement : la rangée garde une hauteur.
 *
 * LA COUPE NE MASQUE AUCUN JOUEUR : le fond, ses traits et le relief suivent la coupe, les marqueurs restent tous
 * affichés. « Étage de la fiche ouverte » est une ligne à part (`ToggleRow`, fille de celle-ci) ; la note qui l'explique
 * se compose dans `settingsText` (`followNote`).
 */
import { isCutAtLevel, nearestChip } from '@/lib/replay/reliefViewLogic'

import { REPLAY_TEXT } from '../i18n/i18n'
import { SettingLabel } from './ReplaySettingLabel'
import { DISABLED_ROW, inertProps, useRowState } from './settingRowStyle'
import { defOf } from './settingsTable'
import type { ReplayViewPanelModel } from './viewPanelModel'

/** Au-delà de ce nombre d'étages, le segmenté défile. La brique n'en cuit aujourd'hui que cinq au plus. */
const FLOOR_SEGMENTS_SCROLL_MAX = 6

const SEGMENT_CLASS =
  'flex min-h-6 shrink-0 cursor-pointer items-center justify-center rounded-[5px] px-2 py-0.5 text-center text-[11px] font-medium tabular-nums leading-tight transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:cursor-not-allowed'

function segmentTone(selected: boolean): string {
  return selected ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground disabled:hover:bg-transparent'
}

export function FloorRow({ model, query }: { model: ReplayViewPanelModel; query?: string }) {
  const t = REPLAY_TEXT[model.locale].relief
  const { floor } = model
  const { state, cut } = floor
  const { label, active, tip } = useRowState(defOf('floor'), model)
  const chips = state.state === 'ready' ? state.chips : []
  const min = state.state === 'ready' ? state.min : 0
  const max = state.state === 'ready' ? state.max : 0
  const named = cut === null ? null : nearestChip(chips, cut)
  const value = cut === null ? t.floorAll : named === null ? '' : t.floorRankFmt(named.rank)
  // Le suivi de la fiche ouverte règle la coupe à chaque image : le curseur n'y peut rien tant qu'il est allumé.
  const following = floor.follow.on && floor.follow.available
  const sliderOn = active && cut !== null && !following
  const sliderWhy = !active ? undefined : cut === null ? t.floorHeightNeedsCut : following ? t.floorHeightFollowing : undefined
  return (
    <div
      data-setting="floor"
      title={tip || undefined}
      {...inertProps(active)}
      className={`flex flex-col gap-1 rounded px-2 pb-1.5 pt-0.5 text-xs ${active ? '' : DISABLED_ROW}`}
    >
      <div className="text-muted-foreground"><SettingLabel text={label} query={query} /></div>
      <div
        role="radiogroup"
        aria-label={t.floorTitle}
        className={`flex gap-px rounded-md border border-border p-px ${chips.length > FLOOR_SEGMENTS_SCROLL_MAX ? 'overflow-x-auto' : ''}`}
      >
        <button
          type="button"
          role="radio"
          aria-checked={cut === null}
          disabled={!active}
          title={active ? t.floorAllHint : undefined}
          onClick={floor.selectAll}
          className={`${SEGMENT_CLASS} flex-1 ${segmentTone(cut === null)}`}
        >
          {t.floorAll}
        </button>
        {chips.map((chip) => {
          const rank = t.floorRankFmt(chip.rank)
          const selected = isCutAtLevel(cut, chip.z)
          return (
            <button
              key={chip.rank}
              type="button"
              role="radio"
              aria-checked={selected}
              disabled={!active}
              title={active ? t.floorChipHintFmt(rank, chip.rings) : undefined}
              onClick={() => floor.selectRank(chip.z)}
              className={`${SEGMENT_CLASS} flex-1 ${segmentTone(selected)}`}
            >
              {rank}
            </button>
          )
        })}
      </div>
      <label
        title={sliderWhy}
        {...(active && !sliderOn ? ({ tabIndex: 0, 'aria-disabled': true } as const) : {})}
        className={`flex items-center gap-2 rounded text-[11.5px] text-muted-foreground ${sliderOn || !active ? '' : 'cursor-not-allowed opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'}`}
      >
        <span className="shrink-0">{t.floorHeight}</span>
        <input
          type="range"
          min={min}
          max={max}
          step={0.25}
          value={cut ?? (min + max) / 2}
          disabled={!sliderOn}
          aria-label={t.floorHeightAria}
          onChange={(e) => floor.setHeight(Number(e.target.value))}
          className="min-w-0 flex-1 accent-primary disabled:cursor-not-allowed"
        />
        <output className="min-w-[6ch] shrink-0 text-right tabular-nums">{value}</output>
      </label>
    </div>
  )
}
