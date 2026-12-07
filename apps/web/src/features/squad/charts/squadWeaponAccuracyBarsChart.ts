/**
 * squadWeaponAccuracyBarsChart — « Précision par rôle » comparatif multi-joueurs (Escouade).
 *
 * Pendant précision de teammates.09 (kills par arme) : MÊME grammaire visuelle — barres
 * horizontales groupées, 1 barre par joueur et par rôle d'arme, longueur = précision %
 * (0..100, axe borné pour que la longueur soit honnête : une barre à 50 % fait la moitié).
 * Les ~30 armes sont agrégées PAR RÔLE côté serveur (precision/automatic/sniper/…) ; précision
 * NATIVE Halo 5 (weapon_accuracy) ; grenades/mêlée/capacités déjà exclues côté serveur.
 *
 *   - Y axis : rôles d'arme (ordre backend, ASC par volume de tirs).
 *   - X axis : précision 0..100 % (borné).
 *   - Couleur = joueur (getSquadPlayerColors, cohérent avec les kills).
 *   - Joueur sans tir sur le rôle = valeur absente (null → pas de barre), distinct d'un 0 %.
 *   - Tooltip : rôle + précision % + tirs par joueur.
 */
import type { ChartOption } from '@/components/charts/chartOption'
import {
  CHART_BG,
  escapeHtml,
  getAxisBase,
  getEChartsThemeColors,
  getTooltipBase,
} from '@/components/charts/_utils'
import { axisTooltipFormatter } from '@/components/charts/axisTooltip'
import { tipNumber } from '@/components/charts/tipNumber'
import type { SquadWeaponAccuracy } from '@/lib/api/types'

export interface SquadWeaponAccuracyBarsOpts {
  /** gamertag → couleur hex (cf. getSquadPlayerColors, mêmes couleurs que les kills). */
  colorByPlayer: Record<string, string>
  /** Libellé localisé d'un rôle d'arme (manifeste `frags`, clé frags.role.<role>). */
  roleLabel: (role: string) => string
  /** Libellé « Tirs » (contexte tooltip). */
  shotsLabel: string
  /** Explication de la marque « ≈ » (infobulle), dans la langue de l'application. */
  approximateHint: string
}

/** Précision en %, dans la langue de l'application : entière quand elle l'est, sinon une décimale. */
function accuracyText(v: number): string {
  return `${tipNumber(v, Number.isInteger(v) ? 0 : 1)} %`
}

export function buildSquadWeaponAccuracyBarsOption(
  data: SquadWeaponAccuracy | null | undefined,
  opts: SquadWeaponAccuracyBarsOpts,
): ChartOption {
  const allBars = data?.bars ?? []
  const players = data?.players ?? []
  if (!data || allBars.length === 0 || players.length === 0) {
    return { backgroundColor: CHART_BG }
  }

  const tc = getEChartsThemeColors()
  const axis = getAxisBase(tc)

  // Les rôles sont toujours nommés côté serveur ; on ignore juste un rôle vide s'il arrivait.
  const bars = allBars.filter((b) => (b.role ?? '').trim() !== '')
  if (bars.length === 0) return { backgroundColor: CHART_BG }

  const yLabels = bars.map((b) => opts.roleLabel(b.role))

  // 1 série bar (horizontale, group) par joueur : précision 0..100 % alignée sur yLabels.
  const series = players.map((player) => {
    const color = opts.colorByPlayer[player] ?? '#888' // color-allow(hex): gris structurel pour joueur sans couleur attribuée
    const values = bars.map((b) => {
      const acc = b.accuracy_by_player[player]
      // Absent = pas de tir sur l'arme → null (pas de barre), distinct d'un vrai 0 %.
      return acc === undefined ? null : Math.round(acc * 1000) / 10
    })
    return {
      name: player,
      type: 'bar' as const,
      data: values,
      itemStyle: { color },
      label: {
        show: true,
        position: 'right' as const,
        color: tc.text,
        fontSize: 11,
        fontWeight: 'bold' as const,
        // « ≈ » gris atténué devant la valeur de CE joueur pour CE rôle quand elle est approximative.
        rich: { a: { color: tc.axisLabel, fontWeight: 'normal' as const } },
        formatter: (p: { value: unknown; dataIndex: number }) => {
          if (typeof p.value !== 'number') return ''
          return `${bars[p.dataIndex]?.approximate_by_player?.[player] ? '{a|≈} ' : ''}${accuracyText(p.value)}`
        },
      },
      barCategoryGap: '35%',
      barGap: '8%',
    }
  })

  return {
    backgroundColor: CHART_BG,
    grid: { top: 16, bottom: 24, left: 8, right: 80, containLabel: true },
    tooltip: {
      ...getTooltipBase(tc),
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      // Le rôle en titre, un joueur par ligne dans l'ordre des barres : précision et tirs tentés.
      formatter: axisTooltipFormatter({
        value: (r) => {
          const shots = bars[r.param.dataIndex ?? 0]?.shots_fired_by_player?.[r.name] ?? 0
          const approx = bars[r.param.dataIndex ?? 0]?.approximate_by_player?.[r.name] ? '≈ ' : ''
          return `${approx}${accuracyText(r.value)} (${tipNumber(shots)} ${opts.shotsLabel})`
        },
        footer: (rows) =>
          rows.some((r) => bars[r.param.dataIndex ?? 0]?.approximate_by_player?.[r.name])
            ? `<div style="opacity:0.7;margin-top:6px;max-width:260px;white-space:normal">${escapeHtml(opts.approximateHint)}</div>`
            : '',
      }),
    },
    // Pas de legend — la pill et le multiselect identifient déjà chaque joueur par sa couleur.
    legend: { show: false },
    xAxis: {
      ...axis,
      type: 'value',
      min: 0,
      max: 100,
      axisLabel: { color: tc.axisLabel, fontSize: 10, formatter: '{value} %' },
    },
    yAxis: {
      ...axis,
      type: 'category',
      data: yLabels,
      splitArea: {
        show: true,
        areaStyle: { color: [tc.splitAreaA, tc.splitAreaB] },
      },
    },
    series,
  }
}
