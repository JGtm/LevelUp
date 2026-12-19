/**
 * Tests de rendu (jsdom) de la carte « Zones touchées » : les lignes Z2 et Z5 à Z12 du tableau de conformité
 * (plan des zones, 4.8) sont affirmées ici sur le DOM. Z1 : `spartanShape.test.ts` ; Z3 et Z4 : `zoneRamp.test.ts`.
 */
import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { zoneRampColor, zoneRampInk } from '@/lib/accessibility/zoneRamp'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

import { HitZonesCard, type HitZonesCardProps } from './HitZonesCard'
import { BR75, plain } from './hitZones.testutil'
import type { PrecisionZones } from './hitZones.types'
import { ORDER } from './spartanShape'

const WEAPONS = [
  { key: 'br75', label: 'BR75' },
  { key: 'needler', label: 'Needler' },
]
const NEEDLER: PrecisionZones = { state: 'known', hits: 100, head: 9, chest: 48, pelvis: 12, left_arm: 10, right_arm: 11, left_leg: 5, right_leg: 5, none: 0 }
const UNKNOWN: PrecisionZones = { state: 'unknown' }

function card(props: Partial<HitZonesCardProps> = {}) {
  return <HitZonesCard zones={BR75} weapons={WEAPONS} selectedKey="" onSelectWeapon={() => {}} {...props} />
}
const zone = (key: string) => document.querySelector(`g[data-zone="${key}"]`) as SVGGElement
const tipOf = (el: Element) => el.querySelector('title')!.textContent ?? ''
const paint = (hex: string) => {
  const probe = document.createElement('span')
  probe.style.color = hex
  return probe.style.color
}

beforeEach(() => {
  useAppShellStore.setState({ locale: 'fr' })
  useSettingsDraftStore.setState((s) => ({ localUiPrefs: { ...s.localUiPrefs, theme: 'light', colorPalette: 'default' } }))
})
afterEach(() => {
  cleanup()
  useAppShellStore.setState({ locale: 'fr' })
})

describe('cadre de la figure (Z2)', () => {
  it('pleine : largeur min(100 %, 476 px), rapport 500/402, jamais réduite par la mise en page', () => {
    render(card())
    const box = screen.getByTestId('hit-zones-figure-box')
    expect(box.className).toContain('w-[min(100%,476px)]')
    expect(box.className).toContain('aspect-[500/402]')
    expect(box.className).toContain('flex-none')
    const svg = screen.getByTestId('hit-zones-figure')
    expect(svg.getAttribute('viewBox')).toBe('0 6 500 402')
    expect(svg.getAttribute('width')).toBe('500')
    expect(svg.getAttribute('height')).toBe('402')
  })

  it('compacte : 170 px, rapport 308/402', () => {
    render(card({ compact: true, playerName: 'Spartan A', onSelectWeapon: undefined }))
    const box = screen.getByTestId('hit-zones-figure-box')
    expect(box.className).toContain('w-[170px]')
    expect(box.className).toContain('aspect-[308/402]')
    expect(screen.getByTestId('hit-zones-figure').getAttribute('viewBox')).toBe('6 6 308 402')
  })

  it('dessine les cinq zones affichées dans l’ordre de dessin, teintées par leur palier', () => {
    render(card())
    const drawn = [...document.querySelectorAll('g[data-zone]')].map((p) => p.getAttribute('data-zone'))
    expect(drawn).toEqual([...ORDER])
    expect(zone('head').getAttribute('data-step')).toBe('3')
    expect(zone('chest').getAttribute('data-step')).toBe('2')
    expect(zone('pelvis').getAttribute('data-step')).toBe('0')
    expect(zone('arms').getAttribute('data-step')).toBe('1')
    expect(zone('legs').getAttribute('data-step')).toBe('1')
    expect(zone('head').style.fill).toBe(paint(zoneRampColor('default', 'light', 3)))
  })

  it('suit le thème et la palette choisis', () => {
    useSettingsDraftStore.setState((s) => ({ localUiPrefs: { ...s.localUiPrefs, theme: 'dark', colorPalette: 'cividis' } }))
    render(card())
    expect(zone('head').style.fill).toBe(paint(zoneRampColor('cividis', 'dark', 3)))
  })
})

describe('libellés (Z5)', () => {
  it('pose trois libellés à filet et deux sur la zone', () => {
    render(card())
    const leaders = [...document.querySelectorAll('[data-label-kind="leader"]')].map((g) => g.getAttribute('data-zone-label'))
    const onZone = [...document.querySelectorAll('[data-label-kind="on-zone"]')].map((g) => g.getAttribute('data-zone-label'))
    expect(leaders.sort()).toEqual(['arms', 'head', 'legs'])
    expect(onZone.sort()).toEqual(['chest', 'pelvis'])
    const head = document.querySelector('[data-zone-label="head"]')!
    expect(head.querySelector('path')).not.toBeNull()
    expect(head.querySelector('circle')).not.toBeNull()
    expect([...head.querySelectorAll('text')].map((t) => plain(t.textContent ?? ''))).toEqual(['Tête', '34 %'])
  })

  it('encre les libellés posés en noir ou blanc selon le palier de la zone', () => {
    render(card())
    const chestText = document.querySelector('[data-zone-label="chest"] text')!
    expect((chestText as SVGTextElement).style.fill).toBe(paint(zoneRampInk('default', 'light', 2)))
    const pelvisText = document.querySelector('[data-zone-label="pelvis"] text')!
    expect((pelvisText as SVGTextElement).style.fill).toBe(paint(zoneRampInk('default', 'light', 0)))
    expect(plain(pelvisText.textContent ?? '')).toBe('Bassin 5 %')
  })

  it('met l’encre blanche sur un palier sombre du thème clair', () => {
    expect(zoneRampInk('default', 'light', 4)).toBe('#ffffff')
    expect(zoneRampInk('default', 'dark', 4)).toBe('#000000')
  })
})

describe('« Sans zone » (Z6)', () => {
  it('s’écrit sous la figure avec sa part et ses touches, et son infobulle exacte', () => {
    render(card())
    const none = screen.getByTestId('hit-zones-none')
    expect(plain(none.textContent ?? '')).toBe('Sans zone 7 % (144)')
    expect(plain(none.getAttribute('title') ?? '')).toBe(
      'Sans zone · 7 % des touches (144)\nLe film ne dit pas quelle zone a été touchée',
    )
  })

  it('suit la langue', () => {
    useAppShellStore.setState({ locale: 'en' })
    render(card())
    const none = screen.getByTestId('hit-zones-none')
    expect(none.textContent).toBe('No zone 7% (144)')
    expect(none.getAttribute('title')).toBe('No zone · 7% of hits (144)\nThe film does not say which zone was hit')
  })
})

describe('épingle (Z7)', () => {
  it('un clic épingle la zone, annonce son détail, un second clic la retire', () => {
    render(card())
    const head = zone('head')
    head.focus()
    fireEvent.click(head)
    expect(head.getAttribute('aria-pressed')).toBe('true')
    expect(head.getAttribute('data-pinned')).toBe('')
    expect(plain(screen.getByTestId('hit-zones-pinned').textContent ?? '')).toBe('Tête · 34 % des touches (703)')
    expect(screen.getByTestId('hit-zones-pinned').getAttribute('aria-live')).toBe('polite')
    expect(document.activeElement).toBe(head)
    fireEvent.click(head)
    expect(head.getAttribute('aria-pressed')).toBe('false')
    expect(screen.getByTestId('hit-zones-pinned').textContent).toBe('')
    expect(document.activeElement).toBe(head)
  })

  it('Entrée et Espace épinglent aussi', () => {
    render(card())
    const chest = zone('chest')
    fireEvent.keyDown(chest, { key: 'Enter' })
    expect(chest.getAttribute('aria-pressed')).toBe('true')
    fireEvent.keyDown(chest, { key: ' ' })
    expect(chest.getAttribute('aria-pressed')).toBe('false')
    fireEvent.keyDown(chest, { key: 'a' })
    expect(chest.getAttribute('aria-pressed')).toBe('false')
  })

  it('une seule zone est épinglée à la fois', () => {
    render(card())
    fireEvent.click(zone('head'))
    fireEvent.click(zone('chest'))
    expect(zone('head').getAttribute('aria-pressed')).toBe('false')
    expect(zone('chest').getAttribute('aria-pressed')).toBe('true')
  })

  it('un clic sur un libellé épingle la zone et lui rend le focus', () => {
    render(card())
    fireEvent.click(document.querySelector('[data-zone-label="arms"]')!)
    expect(zone('arms').getAttribute('aria-pressed')).toBe('true')
    expect(document.activeElement).toBe(zone('arms'))
    fireEvent.click(document.querySelector('[data-zone-label="chest"]')!)
    expect(zone('chest').getAttribute('aria-pressed')).toBe('true')
    expect(zone('arms').getAttribute('aria-pressed')).toBe('false')
  })

  it('le bouton des bras réunit les tracés des deux bras ; un clic sur l’un ou l’autre épingle « Bras »', () => {
    render(card())
    const arms = zone('arms')
    expect(arms.getAttribute('role')).toBe('button')
    expect([...arms.querySelectorAll('path')].map((p) => p.getAttribute('data-zone-part')).sort()).toEqual(['left_arm', 'right_arm'])
    expect([...zone('legs').querySelectorAll('path')].map((p) => p.getAttribute('data-zone-part')).sort()).toEqual(['left_leg', 'right_leg'])
    expect(document.querySelector('[data-zone="left_arm"], [data-zone="right_arm"]')).toBeNull()
    fireEvent.click(arms.querySelector('path[data-zone-part="right_arm"]')!)
    expect(arms.getAttribute('aria-pressed')).toBe('true')
    expect(plain(screen.getByTestId('hit-zones-pinned').textContent ?? '')).toBe('Bras · 17 % des touches (350)')
    fireEvent.click(arms.querySelector('path[data-zone-part="left_arm"]')!)
    expect(arms.getAttribute('aria-pressed')).toBe('false')
    fireEvent.click(arms.querySelector('path[data-zone-part="left_arm"]')!)
    expect(arms.getAttribute('aria-pressed')).toBe('true')
  })

  it('changer d’arme retire l’épingle', () => {
    const { rerender } = render(card())
    fireEvent.click(zone('head'))
    expect(zone('head').getAttribute('aria-pressed')).toBe('true')
    rerender(card({ zones: NEEDLER, selectedKey: 'needler' }))
    expect(zone('head').getAttribute('aria-pressed')).toBe('false')
    expect(screen.getByTestId('hit-zones-pinned').textContent).toBe('')
  })

  it('le contour d’une zone épinglée prend la couleur du texte, au survol et au focus aussi', () => {
    render(card())
    const head = zone('head')
    expect(head.getAttribute('class')).toContain('hover:stroke-foreground')
    expect(head.getAttribute('class')).toContain('focus-visible:stroke-foreground')
    expect(head.getAttribute('class')).toContain('stroke-card')
    fireEvent.click(head)
    expect(head.getAttribute('class')).toMatch(/(^| )stroke-foreground( |$)/)
    expect(head.getAttribute('class')).not.toContain('stroke-card')
  })
})

describe('légende (Z8)', () => {
  it('liste « Part des touches » et les cinq paliers, teintés par la rampe', () => {
    render(card())
    const legend = screen.getByTestId('hit-zones-legend')
    expect(plain(legend.textContent ?? '')).toBe('Part des touches< 10 %10–20 %20–30 %30–40 %≥ 40 %')
    const swatches = legend.querySelectorAll('i')
    expect(swatches).toHaveLength(5)
    expect((swatches[4] as HTMLElement).style.backgroundColor).toBe(paint(zoneRampColor('default', 'light', 4)))
  })

  it('est absente en compact et en zones inconnues', () => {
    const { unmount } = render(card({ compact: true, playerName: 'A' }))
    expect(screen.queryByTestId('hit-zones-legend')).toBeNull()
    unmount()
    render(card({ zones: UNKNOWN }))
    expect(screen.queryByTestId('hit-zones-legend')).toBeNull()
  })
})

describe('zones inconnues (Z9)', () => {
  it('grise la figure en pointillé, met des tirets, écrit le message, sans ligne « Sans zone »', () => {
    render(card({ zones: UNKNOWN }))
    expect(screen.getByTestId('hit-zones-figure').hasAttribute('data-unknown')).toBe(true)
    for (const key of ORDER) {
      const cls = zone(key).getAttribute('class') ?? ''
      expect(cls).toContain('fill-card')
      expect(cls).toContain('[stroke-dasharray:5_4]')
      expect(cls).toContain('stroke-[var(--zone-unknown)]')
      expect(zone(key).style.fill).toBe('')
      expect(zone(key).hasAttribute('data-step')).toBe(false)
    }
    expect(document.querySelector('[data-visor]')!.getAttribute('class')).toContain('[stroke-dasharray:3_3]')
    const values = [...document.querySelectorAll('[data-zone-label] text')].map((t) => t.textContent)
    expect(values.filter((v) => v === '—')).toHaveLength(4)
    expect(plain(document.querySelector('[data-zone-label="pelvis"] text')!.textContent ?? '')).toBe('Bassin —')
    expect(screen.getByTestId('hit-zones-unknown').textContent).toBe('Zones inconnues pour ces matchs : film sans zone')
    expect(screen.getByTestId('hit-zones-unknown').className).toContain('border-dashed')
    expect(screen.queryByTestId('hit-zones-none')).toBeNull()
    expect(screen.getByTestId('hit-zones-context').textContent).toBe('—')
    expect(tipOf(zone('head'))).toBe('Tête · zone inconnue, film sans zone')
  })

  it('traite « connu mais sans aucune touche répartie » comme inconnu : jamais un zéro', () => {
    render(card({ zones: { state: 'known', hits: 0 } }))
    expect(screen.getByTestId('hit-zones-unknown')).not.toBeNull()
    expect(screen.getByTestId('hit-zones-context').textContent).toBe('—')
  })

  it('reste épinglable : l’épingle annonce la zone inconnue', () => {
    render(card({ zones: UNKNOWN }))
    fireEvent.click(zone('head'))
    expect(screen.getByTestId('hit-zones-pinned').textContent).toBe('Tête · zone inconnue, film sans zone')
  })

  it('est absente pour un titre sans zones', () => {
    const { container } = render(card({ zones: { state: 'unavailable' } }))
    expect(container.firstChild).toBeNull()
  })
})

describe('variante compacte (Z10)', () => {
  it('n’a ni libellés ni liste « Arme » ; liste les cinq zones ; contexte « joueur · arme »', () => {
    render(card({ compact: true, playerName: 'Spartan A', selectedKey: 'br75', onSelectWeapon: undefined }))
    expect(document.querySelector('[data-zone-label]')).toBeNull()
    expect(screen.queryByRole('combobox')).toBeNull()
    expect(screen.getByTestId('hit-zones-context').textContent).toBe('Spartan A · BR75')
    const list = screen.getByTestId('hit-zones-list')
    const items = [...list.querySelectorAll('li')]
    expect(items.map((li) => li.getAttribute('data-zone-li'))).toEqual([
      'head', 'chest', 'pelvis', 'arms', 'legs',
    ])
    expect(plain(items[0]!.textContent ?? '')).toBe('Tête34 %')
    expect(plain(items[0]!.getAttribute('title') ?? '')).toBe('Tête · 34 % des touches (703)')
    expect(plain(screen.getByTestId('hit-zones-none').textContent ?? '')).toBe('Sans zone 7 % (144)')
    expect(screen.getByTestId('hit-zones-pinned').textContent).toBe('')
  })

  it('épingler une zone montre son détail, comme sur la carte pleine, et un second clic le retire', () => {
    render(card({ compact: true, playerName: 'A' }))
    fireEvent.click(zone('head'))
    expect(plain(screen.getByTestId('hit-zones-pinned').textContent ?? '')).toBe('Tête · 34 % des touches (703)')
    fireEvent.click(zone('head'))
    expect(screen.getByTestId('hit-zones-pinned').textContent).toBe('')
  })

  it('passe la liste sur quatre colonnes sous 560 px de page', () => {
    render(card({ compact: true, playerName: 'A' }))
    const cls = screen.getByTestId('hit-zones-list').className
    expect(cls).toContain('grid-cols-2')
    expect(cls).toContain('@max-[35rem]/page:grid-cols-4')
  })

  it('zones inconnues : seulement le message, sans liste', () => {
    render(card({ compact: true, playerName: 'A', zones: UNKNOWN }))
    expect(screen.queryByTestId('hit-zones-list')).toBeNull()
    expect(screen.getByTestId('hit-zones-unknown')).not.toBeNull()
  })
})

describe('animations (Z11)', () => {
  it('apparition décalée de 45 ms par zone, aucune animation sous prefers-reduced-motion', () => {
    render(card())
    const delays = ORDER.map((k) => zone(k).style.animationDelay)
    expect(delays).toEqual(['0ms', '45ms', '90ms', '135ms', '180ms'])
    for (const key of ORDER) {
      expect(zone(key).getAttribute('class')).toContain('animate-zone-in')
      expect(zone(key).getAttribute('class')).toContain('motion-reduce:animate-none')
      expect(zone(key).getAttribute('class')).toContain('motion-reduce:transition-none')
    }
    expect(screen.getByTestId('hit-zones-labels').getAttribute('class')).toContain('animate-zone-fade')
    expect(screen.getByTestId('hit-zones-labels').getAttribute('class')).toContain('motion-reduce:animate-none')
  })

  it('un fondu court remplace l’apparition au changement d’arme', () => {
    const { rerender } = render(card())
    rerender(card({ zones: NEEDLER, selectedKey: 'needler' }))
    for (const key of ORDER) {
      expect(zone(key).getAttribute('class')).toContain('animate-zone-swap')
      expect(zone(key).getAttribute('class')).not.toContain('animate-zone-in')
      expect(zone(key).style.animationDelay).toBe('')
    }
  })

  it('définit les images clés et leurs durées dans la feuille de style', () => {
    const css = readFileSync(resolve(__dirname, '../../styles/globals.css'), 'utf8')
    expect(css).toContain('--animate-zone-in: zone-in 0.55s ease-out both;')
    expect(css).toContain('--animate-zone-swap: zone-swap 0.3s ease-out;')
    expect(css).toContain('--animate-zone-fade: zone-fade 0.5s ease-out 0.4s both;')
    expect(css).toMatch(/@keyframes zone-in \{\s*from \{ opacity: 0; transform: scale\(0\.94\); \}/)
  })
})

describe('aide et infobulles (Z12)', () => {
  it('écrit les infobulles de zone en français', () => {
    render(card())
    expect(plain(tipOf(zone('head')))).toBe('Tête · 34 % des touches (703)')
    expect(plain(zone('head').getAttribute('aria-label') ?? '')).toBe('Tête · 34 % des touches (703)')
    expect(plain(tipOf(document.querySelector('[data-zone-label="legs"]')!))).toBe('Jambes · 14 % des touches (280)')
  })

  it('écrit les infobulles de zone en anglais américain', () => {
    useAppShellStore.setState({ locale: 'en' })
    render(card())
    expect(tipOf(zone('head'))).toBe('Head · 34% of hits (703)')
    expect(tipOf(zone('arms'))).toBe('Arms · 17% of hits (350)')
  })

  it('l’aide (i) du titre est celle du plan, sans la phrase sur l’écart avec le bloc', async () => {
    render(card())
    const heading = screen.getByRole('heading', { name: /Zones touchées/ })
    const info = within(heading).getByRole('button')
    await act(async () => {
      fireEvent.click(info)
    })
    const expected =
      'Part des touches reçue par chaque zone du corps de la cible, d’après le film. Les deux bras comptent ensemble, les deux jambes aussi. Les touches dont le film ne donne pas la zone sont comptées à part.'
    expect(screen.getByText(expected)).not.toBeNull()
  })

  it('l’aide (i) existe en anglais', async () => {
    useAppShellStore.setState({ locale: 'en' })
    render(card())
    const info = within(screen.getByRole('heading', { name: /Hit zones/ })).getByRole('button')
    await act(async () => {
      fireEvent.click(info)
    })
    expect(
      screen.getByText(
        'Share of hits taken by each zone of the target’s body, from the film. Both arms count together, and so do both legs. Hits whose zone the film does not give are counted apart.',
      ),
    ).not.toBeNull()
  })

})

describe('liste « Arme » et en-tête', () => {
  it('propose « Toutes armes » puis les armes, et prévient la page du choix', () => {
    const onSelect = vi.fn()
    render(card({ onSelectWeapon: onSelect, selectedKey: 'br75' }))
    const select = screen.getByRole('combobox', { name: 'Arme' }) as HTMLSelectElement
    expect([...select.options].map((o) => o.textContent)).toEqual(['Toutes armes', 'BR75', 'Needler'])
    expect(select.value).toBe('br75')
    fireEvent.change(select, { target: { value: 'needler' } })
    expect(onSelect).toHaveBeenCalledWith('needler')
    fireEvent.change(select, { target: { value: '' } })
    expect(onSelect).toHaveBeenLastCalledWith('')
  })

  it('écrit les touches en contexte gris et nomme la figure par l’arme', () => {
    render(card({ zones: { ...BR75, hits: 11208 }, selectedKey: 'br75' }))
    expect(plain(screen.getByTestId('hit-zones-context').textContent ?? '')).toBe('11 208 touches')
    expect(screen.getByRole('group', { name: 'Silhouette d’un Spartan, zones touchées : BR75' })).not.toBeNull()
  })
})
