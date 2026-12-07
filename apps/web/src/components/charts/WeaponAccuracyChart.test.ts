import { afterEach, describe, expect, it } from 'vitest'

import { useAppShellStore } from '@/stores/appShellStore'

import { buildWeaponAccuracyOption } from './WeaponAccuracyChart'

afterEach(() => useAppShellStore.setState({ locale: 'fr' }))

type Formatter = (p: unknown) => string
const point = { name: 'BR75', value: 53.456, data: { shotsLanded: 1234, shotsFired: 2300, className: 'Précision' } }

describe('infobulle de la précision par arme', () => {
  it('écrit le pourcentage et le décompte à la langue de l’application, avec l’unité traduite', () => {
    const series = [{ key: 'a', datapoints: [{ label: 'BR75', accuracyPct: 53.456, shotsFired: 2300, shotsLanded: 1234 }] }]
    const fr = buildWeaponAccuracyOption(series, 'fr') as unknown as { tooltip: { formatter: Formatter } }
    const htmlFr = fr.tooltip.formatter(point).normalize('NFKC')
    expect(htmlFr).toContain('53,5 %')
    expect(htmlFr).toContain('1 234 / 2 300 tirs')
    useAppShellStore.setState({ locale: 'en' })
    const en = buildWeaponAccuracyOption(series, 'en') as unknown as { tooltip: { formatter: Formatter } }
    const htmlEn = en.tooltip.formatter(point).normalize('NFKC')
    expect(htmlEn).toContain('53.5 %')
    expect(htmlEn).toContain('1,234 / 2,300 shots')
    expect(htmlEn).not.toContain('tirs')
  })
})

describe('marque « approximatif » de la précision par arme', () => {
  const pt = (approximate?: boolean) => ({ label: 'BR75', accuracyPct: 50, shotsFired: 10, shotsLanded: 5, approximate })
  type Opt = {
    tooltip: { formatter: Formatter }
    series: { label: { formatter: Formatter } }[]
  }
  const build = (approximate?: boolean, locale: 'fr' | 'en' = 'fr') =>
    buildWeaponAccuracyOption([{ key: 'a', datapoints: [pt(approximate)] }], locale) as unknown as Opt
  const labelOf = (o: Opt, approximate?: boolean) =>
    o.series[0].label.formatter({ value: 50, data: { approximate } }).normalize('NFKC')

  it('« ≈ » devant la valeur d’une arme approximative, rien devant une valeur exacte', () => {
    expect(labelOf(build(true), true)).toContain('≈')
    expect(labelOf(build(true), true)).toContain('50,0 %')
    expect(labelOf(build(false), false)).not.toContain('≈')
    expect(labelOf(build(undefined), undefined)).not.toContain('≈')
  })

  it('l’infobulle du graphe explique la marque, dans la langue de l’application', () => {
    const p = { ...point, data: { ...point.data, approximate: true } }
    expect(build(true).tooltip.formatter(p)).toContain('Valeur approximative')
    expect(build(true, 'en').tooltip.formatter(p)).toContain('Approximate value')
    expect(build(false).tooltip.formatter(point)).not.toContain('approximative')
  })
})
