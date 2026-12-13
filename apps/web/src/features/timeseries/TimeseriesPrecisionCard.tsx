/**
 * TimeseriesPrecisionCard — la carte « Précision » des Séries temporelles : un point par match, la précision
 * à gauche et la part des têtes à droite. Outils : la liste « Arme » ; contexte : « N matchs ».
 *
 * « Toutes armes » vient de la réponse de la page ; une autre arme se charge à la sélection
 * (`useTimeseriesPrecisionSeries`). Toute décision d'affichage vit dans `precisionSeries.logic.ts`.
 */
import { useState } from 'react'

import { PrecisionSeriesChart } from '@/components/charts/PrecisionSeriesChart'
import { precisionInfoText } from '@/components/precision/precisionBlock.logic'
import { PRECISION_TEXT } from '@/components/precision/precisionBlock.text'
import { Select } from '@/components/ui/select'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import type { FilterContextInput, PrecisionSeries } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'

import { buildPrecisionSeriesView, effectivePrecisionWeapon } from './precisionSeries.logic'
import { PRECISION_SERIES_TEXT } from './precisionSeries.text'
import { useTimeseriesPrecisionSeries } from './queries'

export interface TimeseriesPrecisionCardProps {
  /** Série « Toutes armes » et liste des armes, servies avec la page. */
  series: PrecisionSeries
  playerSlug: string
  filters: FilterContextInput
  filterHash: string
}

export function TimeseriesPrecisionCard({ series, playerSlug, filters, filterHash }: TimeseriesPrecisionCardProps) {
  const locale = useAppShellStore((s) => s.locale)
  const t = PRECISION_TEXT[locale]
  const text = PRECISION_SERIES_TEXT[locale]
  const weapons = series.weapons ?? []
  const [chosen, setChosen] = useState('')
  const weaponId = effectivePrecisionWeapon(chosen, weapons)
  const weaponQuery = useTimeseriesPrecisionSeries(playerSlug, filters, filterHash, weaponId)
  const shown = weaponId === '' ? series : weaponQuery.data
  const view = buildPrecisionSeriesView(shown, locale)
  const headCapable = weapons.length === 0 || weapons[0].head_state !== 'unavailable'
  const failed = weaponId !== '' && weaponQuery.isError

  const tools = weapons.length > 1 && (
    <Select
      aria-label={text.weaponList}
      value={weaponId}
      className="w-auto font-normal"
      onChange={(e) => setChosen(e.target.value)}
    >
      {weapons.map((w) => (
        <option key={w.weapon_id} value={w.weapon_id}>
          {w.label}
        </option>
      ))}
    </Select>
  )
  const trailing = (
    <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
      {tools && <span className="flex flex-wrap items-center gap-1.5">{tools}</span>}
      <span className="ms-auto text-[13px] font-normal text-muted-foreground" data-testid="precision-series-context">
        {view.context}
      </span>
    </span>
  )

  return (
    <SectionCard
      title={t.title}
      label={t.title}
      titleAdornment={titleWithInfo(precisionInfoText(headCapable, locale), { trailing })}
    >
      <div className={`px-4 pb-3 pt-3 ${weaponId !== '' && weaponQuery.isPlaceholderData ? 'opacity-60' : ''}`}>
        {failed ? (
          <p className="text-sm text-muted-foreground" data-testid="precision-series-error">
            {text.loadError}
          </p>
        ) : view.kind === 'chart' ? (
          <PrecisionSeriesChart
            points={view.points}
            headAxis={view.headAxis}
            locale={locale}
            labels={{ accuracy: t.title, headShare: text.legendHeadShare }}
          />
        ) : view.kind === 'unused' ? (
          <p className="py-8 text-center text-sm text-muted-foreground" data-testid="precision-series-unused">
            {view.message}
          </p>
        ) : null}
        {view.note && (
          <p className="mt-2 text-center text-[13px] text-muted-foreground" data-testid="precision-series-note">
            {view.note}
          </p>
        )}
      </div>
    </SectionCard>
  )
}
