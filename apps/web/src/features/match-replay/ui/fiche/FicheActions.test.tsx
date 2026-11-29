/**
 * Tests — LES DEUX ACTIONS de la fiche (`FicheActions`) : « Seul » (bouton à bascule, `aria-pressed`) et « Lire de son
 * côté » (le point de vue), deux petits boutons côte à côte de 24 px. Libellé et infobulle de chaque état dans les
 * deux langues, accessibles au clavier, la souris ne vole pas le focus. La commande de point de vue n'est jamais cachée :
 * grisée (`aria-disabled`) et expliquée sur le joueur déjà lu et sur un joueur sans ligne de score.
 */
import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { REPLAY_TEXT } from '../../i18n/i18n'
import { COTES_FICHE_INSTANT } from '../../model/cotesFicheInstant'
import { FicheActions } from './FicheActions'
import type { FicheViewpoint } from './ficheViewpoint'

const C = COTES_FICHE_INSTANT.actions
const LIBELLE = 'Lire de son côté'

function monter(solo = false, locale: 'fr' | 'en' = 'fr', takeViewpoint?: FicheViewpoint) {
  const onSolo = vi.fn()
  render(<FicheActions name="JGtm" solo={solo} onSolo={onSolo} locale={locale} takeViewpoint={takeViewpoint} />)
  return { onSolo, groupe: screen.getByRole('group', { name: 'JGtm' }) }
}

const viewpoint = (over: Partial<FicheViewpoint> = {}): FicheViewpoint => ({
  current: false,
  inert: false,
  onTake: vi.fn(),
  ...over,
})

describe('la forme : deux petits boutons côte à côte', () => {
  it('sans point de vue donné, « Seul » est la seule action', () => {
    const { groupe } = monter()
    expect(groupe.querySelectorAll('button')).toHaveLength(1)
  })

  it('ni Suivre ni Masquer ne sont dans la fiche', () => {
    monter()
    expect(screen.queryByRole('button', { name: 'Caméra : suivre' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Masquer' })).toBeNull()
  })

  it("l'anneau du focus clavier est visible", () => {
    monter()
    expect(screen.getByRole('button').className).toContain('focus-visible:ring-2')
  })

  it('les deux boutons ont la cote de la maquette (24 px, rayon 6) et sont sur une même rangée', () => {
    const { groupe } = monter(false, 'fr', viewpoint())
    const boutons = groupe.querySelectorAll('button')
    expect(boutons).toHaveLength(2)
    for (const b of boutons) {
      expect(b.style.height).toBe(`${C.hauteurPx}px`)
      expect(b.style.borderRadius).toBe(`${C.rayonPx}px`)
    }
    expect(groupe.className).toContain('flex')
    expect(groupe.style.gap).toBe(`${C.ecartPx}px`)
  })
})

describe('« Seul »', () => {
  it('au repos : « Seul », non enfoncé, texte discret', () => {
    monter(false)
    const bouton = screen.getByRole('button', { name: 'Seul' })
    expect(bouton.getAttribute('aria-pressed')).toBe('false')
    expect(bouton.className).toContain('text-muted-foreground')
    expect(bouton.className).not.toContain('border-ring')
  })

  it("actif : « Tout réafficher », enfoncé, fond d'accent et contour d'anneau", () => {
    monter(true)
    const bouton = screen.getByRole('button', { name: 'Tout réafficher' })
    expect(bouton.getAttribute('aria-pressed')).toBe('true')
    expect(bouton.className).toContain('bg-accent')
    expect(bouton.className).toContain('border-ring')
  })

  it.each([
    ['fr', false, 'Seul', "Masque tous les autres joueurs. L'œil d'une tuile en réaffiche un."],
    ['fr', true, 'Tout réafficher', 'Réaffiche tous les joueurs.'],
    ['en', false, 'Solo', "Hides every other player. A tile's eye shows one again."],
    ['en', true, 'Show all', 'Shows every player again.'],
  ] as const)('%s, actif=%s : « %s » et son infobulle', (locale, solo, libelle, infobulle) => {
    monter(solo, locale)
    const bouton = screen.getByRole('button')
    expect(bouton.textContent).toBe(libelle)
    expect(bouton.getAttribute('title')).toBe(infobulle)
  })

  it('un clic demande Seul, une seule fois, même actif (la logique décide)', () => {
    const { onSolo } = monter(true)
    fireEvent.click(screen.getByRole('button', { name: 'Tout réafficher' }))
    expect(onSolo).toHaveBeenCalledTimes(1)
  })

  it('au clavier : Tab atteint le bouton, Entrée et Espace activent', async () => {
    const user = userEvent.setup()
    const { onSolo } = monter()
    await user.tab()
    expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Seul' }))
    await user.keyboard('{Enter}')
    await user.keyboard(' ')
    expect(onSolo).toHaveBeenCalledTimes(2)
  })

  it('la souris ne prend pas le focus (Espace reste « Lecture »)', () => {
    monter()
    const evenement = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
    screen.getByRole('button', { name: 'Seul' }).dispatchEvent(evenement)
    expect(evenement.defaultPrevented).toBe(true)
  })
})

describe('« Lire de son côté »', () => {
  it('un clic prend le point de vue de ce joueur, une seule fois', () => {
    const v = viewpoint()
    monter(false, 'fr', v)
    fireEvent.click(screen.getByRole('button', { name: LIBELLE }))
    expect(v.onTake).toHaveBeenCalledTimes(1)
  })

  it("l'infobulle du cas normal est une phrase qui dit la différence avec « Suivre »", () => {
    monter(false, 'fr', viewpoint())
    const bouton = screen.getByRole('button', { name: LIBELLE })
    expect(bouton.getAttribute('title')).toBe(REPLAY_TEXT.fr.playerPanel.viewpoint.hint)
    expect(bouton.getAttribute('title')).toContain('Suivre')
    expect(bouton.getAttribute('aria-disabled')).toBe('false')
  })

  it('le joueur déjà lu de son côté : commande GRISÉE avec son infobulle, jamais cachée ni remplacée', () => {
    const v = viewpoint({ current: true })
    monter(false, 'fr', v)
    const bouton = screen.getByRole('button', { name: LIBELLE })
    expect(bouton.getAttribute('aria-disabled')).toBe('true')
    expect(bouton.getAttribute('title')).toBe(REPLAY_TEXT.fr.playerPanel.viewpoint.hintCurrent)
    expect(bouton.style.opacity).toBe(String(C.indisponibleOpacite))
    fireEvent.click(bouton)
    expect(v.onTake).not.toHaveBeenCalled()
  })

  it('un joueur sans ligne de tableau de score : grisée aussi, avec la raison en infobulle', () => {
    const v = viewpoint({ inert: true })
    monter(false, 'fr', v)
    const bouton = screen.getByRole('button', { name: LIBELLE })
    expect(bouton.getAttribute('aria-disabled')).toBe('true')
    expect(bouton.getAttribute('title')).toBe(REPLAY_TEXT.fr.viewpointNoData)
    fireEvent.click(bouton)
    expect(v.onTake).not.toHaveBeenCalled()
  })

  it("grisée, la commande reste au clavier (le focus y accède, l'infobulle s'y lit)", async () => {
    const user = userEvent.setup()
    monter(false, 'fr', viewpoint({ current: true }))
    await user.tab()
    await user.tab()
    expect(document.activeElement).toBe(screen.getByRole('button', { name: LIBELLE }))
  })

  it('en anglais : « Read from their side », une phrase aussi', () => {
    monter(false, 'en', viewpoint())
    const bouton = screen.getByRole('button', { name: 'Read from their side' })
    expect(bouton.getAttribute('title')).toBe(REPLAY_TEXT.en.playerPanel.viewpoint.hint)
  })

  it('la souris ne prend pas le focus (Espace reste « Lecture »)', () => {
    monter(false, 'fr', viewpoint())
    const evenement = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
    screen.getByRole('button', { name: LIBELLE }).dispatchEvent(evenement)
    expect(evenement.defaultPrevented).toBe(true)
  })
})
