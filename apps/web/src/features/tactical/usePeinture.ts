/**
 * usePeinture — la légende, la rampe et la grille de peinture d'une lecture du plan. La rampe est résolue une fois par changement de
 * palette d'accessibilité, jamais par cellule ; la légende la prélève.
 */
import { useMemo } from 'react'

import { heatmapRampTokens } from '@/components/charts/heatmapColors'
import { resolveToken } from '@/lib/accessibility/resolveToken'
import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import type { TacticalRaster } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters'
import type { Locale } from '@/lib/i18n/locale'
import { heatRamp, heatRampDivergent } from '@/lib/replay/heatPaint'

import type { TacticalText } from './i18n'
import { legendeDuPlan } from './plan.logic'
import { grilleDuPlan, unitForQuestion, type RepereTactique, type TacticalQuestion } from './tacticalView.logic'

export function usePeinture(
  t: TacticalText,
  locale: Locale,
  question: TacticalQuestion,
  lecture: TacticalRaster | undefined,
  repere: RepereTactique | null,
) {
  const paletteVersion = useColorPaletteVersion()
  const numFmt = useMemo(() => new Intl.NumberFormat(intlLocale(locale), { maximumFractionDigits: 2 }), [locale])
  const legende = lecture ? legendeDuPlan(lecture.echelle, unitForQuestion(t, question), (n) => numFmt.format(n)) : null
  const modeRampe = legende?.mode ?? 'intensity'
  const ramp = useMemo(() => {
    void paletteVersion
    const tokens = heatmapRampTokens(modeRampe).map(resolveToken)
    return modeRampe === 'divergent' ? heatRampDivergent(tokens) : heatRamp(tokens)
  }, [paletteVersion, modeRampe])
  const grid = useMemo(
    () => (lecture && repere ? grilleDuPlan(lecture.cellules ?? [], repere, lecture.echelle) : null),
    [lecture, repere],
  )
  return { legende, ramp, grid }
}
