/**
 * ReplayViewPanel.views.test.tsx — LES VUES DU PANNEAU, de bout en bout sur les vrais réglages : le menu des vues en tête
 * (préréglages, « Mes vues » à trois au plus, étoile de la vue d'ouverture, crayon, corbeille), l'icône de sauvegarde active
 * seulement quand les réglages diffèrent de la vue, le point du bouton des réglages, l'ouverture d'un rejeu, et la reprise
 * d'une vue enregistrée qui porte un réglage retiré.
 */
import { fireEvent, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'

import { FULL_FILM, SLAYER_FILM } from '../test/settingsContextFixtures'
import { renderOpenPanel } from './replayViewPanelHarness'

const sw = (name: string | RegExp) => screen.getByRole('switch', { name })
const viewsButton = () => screen.getByRole('button', { name: /^(Mes vues|My views) :/ })
const openViews = () => {
  fireEvent.click(viewsButton())
  return screen.getByRole('group', { name: /^(Mes vues|My views)$/ })
}
/** Une ligne du menu des vues : le bouton qui applique la vue (son nom commence par celui de la vue). */
const listOf = () => screen.getByRole('group', { name: /^(Mes vues|My views)$/ })
const pick = (name: string | RegExp) => within(listOf()).getByRole('button', { name })
/** Le bouton du formulaire de nom, qui porte le même mot que l'icône de sauvegarde : on le cherche dans son formulaire. */
const submit = () => fireEvent.click(within(screen.getByRole('textbox', { name: 'Nom de la vue' }).closest('form') as HTMLElement).getByRole('button', { name: 'Enregistrer' }))
const disk = () => screen.getByRole('button', { name: /^(Enregistrer|Save)$/ })
const settingsButton = () => screen.getByRole('button', { name: /^(Réglages|Settings)/ })
const hasDot = () => settingsButton().querySelector('[data-replay-settings-dot]') !== null
const current = (menu: HTMLElement) => within(menu).getAllByRole('button').filter((b) => b.getAttribute('aria-current') === 'true').map((b) => b.querySelector('span')?.textContent)

beforeEach(() => window.localStorage.clear())

describe('le bouton des réglages et le point', () => {
  it('est une icône seule : ni le mot « Vue », ni « modifié », ni le nom de la vue', () => {
    renderOpenPanel()
    expect(settingsButton()).toHaveAccessibleName('Réglages')
    expect(settingsButton().textContent).toBe('')
    expect(screen.queryByText(/modifié/)).toBeNull()
    expect(hasDot()).toBe(false)
  })

  it('un point apparaît quand les réglages diffèrent de la vue, et le nom accessible le dit', () => {
    renderOpenPanel()
    fireEvent.click(sw('Visée'))
    expect(hasDot()).toBe(true)
    expect(settingsButton()).toHaveAccessibleName('Réglages (différents de la vue)')
    fireEvent.click(sw('Visée'))
    expect(hasDot()).toBe(false)
  })
})

describe('les préréglages souples', () => {
  it('quatre préréglages dans le menu ; Complet est la vue d’ouverture, courante, sans point', () => {
    renderOpenPanel()
    const menu = openViews()
    const names = within(menu).getAllByRole('button').filter((b) => b.querySelector('span.font-semibold')).map((b) => b.querySelector('span.font-semibold')?.textContent)
    expect(names).toEqual(['Complet', 'Combat', 'Déplacements', 'Objectif'])
    expect(current(menu)).toEqual(['Complet'])
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Complet')
    expect(hasDot()).toBe(false)
  })

  it('choisir Combat écrit ses réglages (morts et tueurs allumés, zones éteintes, fil sur les éliminations) sans point', () => {
    renderOpenPanel()
    openViews()
    fireEvent.click(pick(/^Combat/))
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Combat')
    expect(window.localStorage.getItem('replay-show-deaths')).toBe('true')
    expect(window.localStorage.getItem('replay-show-killers')).toBe('true')
    expect(window.localStorage.getItem('replay-show-zones')).toBe('false')
    expect(window.localStorage.getItem('replay-feed-cat-pickups')).toBe('false')
    expect(window.localStorage.getItem('replay-feed-cat-vehicles')).toBe('false')
    expect(window.localStorage.getItem('replay-feed-cat-kills')).toBeNull()
    expect(window.localStorage.getItem('replay-view-preset')).toBe('combat')
    expect(hasDot()).toBe(false)
  })

  it('Objectif ne laisse cochée que la case des objectifs du fil, et allume les quatre interrupteurs de répliques', () => {
    renderOpenPanel({ film: { ...FULL_FILM, chatter: { lines: true, voice: true } } })
    openViews()
    fireEvent.click(pick(/^Objectif/))
    expect(window.localStorage.getItem('replay-feed-cat-kills')).toBe('false')
    expect(window.localStorage.getItem('replay-feed-cat-pickups')).toBe('false')
    expect(window.localStorage.getItem('replay-show-chatter-feed')).toBeNull()
  })

  it('un réglage changé à la main met le point ; la ligne de la vue active dit « Revenir à ce préréglage »', () => {
    renderOpenPanel()
    openViews()
    fireEvent.click(pick(/^Combat/))
    fireEvent.click(sw('Visée'))
    expect(hasDot()).toBe(true)
    const menu = openViews()
    expect(within(menu).getByText('Revenir à ce préréglage')).toBeInTheDocument()
  })

  it('« Revenir » en choisissant la même ligne rétablit la vue et efface le point', () => {
    renderOpenPanel()
    openViews()
    fireEvent.click(pick(/^Combat/))
    fireEvent.click(sw('Visée'))
    openViews()
    fireEvent.click(pick(/^Combat/))
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'true')
    expect(hasDot()).toBe(false)
    expect(screen.getByRole('status')).toHaveTextContent('Vue rétablie : Combat')
  })

  it('un réglage sans objet sur ce match ne rend pas la vue modifiée', () => {
    renderOpenPanel({ film: SLAYER_FILM })
    openViews()
    fireEvent.click(pick(/^Combat/))
    expect(hasDot()).toBe(false)
  })

  it('l’état modifié se déduit : rebasculer le réglage rend la vue telle quelle, rien n’est écrit pour lui', () => {
    renderOpenPanel()
    openViews()
    fireEvent.click(pick(/^Déplacements/))
    fireEvent.click(sw('Visée'))
    expect(hasDot()).toBe(true)
    fireEvent.click(sw('Visée'))
    expect(hasDot()).toBe(false)
  })

  it('le fond, l’orientation, l’étage et la couleur des points ne font pas partie des préréglages', () => {
    renderOpenPanel()
    fireEvent.click(screen.getByRole('radio', { name: 'Par joueur' }))
    expect(hasDot()).toBe(false)
    openViews()
    fireEvent.click(pick(/^Objectif/))
    expect(screen.getByRole('radio', { name: 'Par joueur' })).toHaveAttribute('aria-checked', 'true')
  })

  it('en anglais : Full, Combat, Movement, Objective et « Back to this preset »', () => {
    renderOpenPanel({ locale: 'en' })
    const menu = openViews()
    const names = within(menu).getAllByRole('button').filter((b) => b.querySelector('span.font-semibold')).map((b) => b.querySelector('span.font-semibold')?.textContent)
    expect(names).toEqual(['Full', 'Combat', 'Movement', 'Objective'])
    fireEvent.click(pick(/^Combat/))
    fireEvent.click(sw('Aim'))
    expect(within(openViews()).getByText('Back to this preset')).toBeInTheDocument()
  })
})

describe('l’icône de sauvegarde', () => {
  const saveFromForm = (name: string) => {
    fireEvent.change(screen.getByRole('textbox', { name: 'Nom de la vue' }), { target: { value: name } })
    submit()
  }
  /** Enregistre l'état courant (Visée éteinte) sous ce nom, par le bouton « Enregistrer sous un nouveau nom… ». */
  const saveAs = (name: string) => {
    openViews()
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer sous un nouveau nom…' }))
    saveFromForm(name)
  }

  it('est inactive quand rien ne diffère de la vue, et le dit', () => {
    renderOpenPanel()
    expect(disk()).toHaveAttribute('aria-disabled', 'true')
    expect(disk()).toHaveAttribute('title', 'Rien à enregistrer : les réglages sont ceux de la vue.')
    fireEvent.click(disk())
    expect(screen.queryByRole('textbox', { name: 'Nom de la vue' })).toBeNull()
  })

  it('s’active avec une différence ; sur un préréglage elle demande un nom, et la vue enregistrée devient la vue courante', () => {
    const view = renderOpenPanel()
    fireEvent.click(sw('Visée'))
    expect(disk()).not.toHaveAttribute('aria-disabled')
    expect(disk()).toHaveAttribute('title', 'Enregistrer sous un nouveau nom')
    fireEvent.click(disk())
    saveFromForm('Sans regard')
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Sans regard')
    expect(screen.getByRole('status')).toHaveTextContent('Vue « Sans regard » enregistrée.')
    expect(hasDot()).toBe(false)
    view.unmount()
    renderOpenPanel()
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Sans regard')
    expect(JSON.parse(window.localStorage.getItem('replay-views') ?? '[]')[0].name).toBe('Sans regard')
  })

  it('sur une vue enregistrée modifiée, elle la met à jour d’un clic, sans nom à redonner', () => {
    renderOpenPanel()
    fireEvent.click(sw('Visée'))
    saveAs('Ma vue')
    fireEvent.click(sw('Traînée'))
    expect(hasDot()).toBe(true)
    expect(disk()).toHaveAttribute('title', 'Enregistrer dans « Ma vue »')
    fireEvent.click(disk())
    expect(hasDot()).toBe(false)
    expect(screen.getByRole('status')).toHaveTextContent('Vue « Ma vue » mise à jour.')
    expect(screen.queryByRole('textbox', { name: 'Nom de la vue' })).toBeNull()
  })

  it('un nom vide laisse le formulaire ouvert ; Échap ferme le formulaire, puis la liste, puis le panneau', () => {
    renderOpenPanel()
    openViews()
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer sous un nouveau nom…' }))
    submit()
    expect(screen.getByRole('textbox', { name: 'Nom de la vue' })).toBeInTheDocument()
    fireEvent.keyDown(screen.getByRole('textbox', { name: 'Nom de la vue' }), { key: 'Escape' })
    expect(screen.queryByRole('textbox', { name: 'Nom de la vue' })).toBeNull()
    expect(listOf()).toBeInTheDocument()
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('group', { name: 'Mes vues' })).toBeNull()
    expect(screen.getByRole('dialog', { name: 'Réglages du rejeu' })).toBeInTheDocument()
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  it('appliquer une autre vue puis revenir à la sienne rétablit ses réglages', () => {
    renderOpenPanel()
    fireEvent.click(sw('Visée'))
    saveAs('Sans regard')
    openViews()
    fireEvent.click(pick(/^Combat/))
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'true')
    openViews()
    fireEvent.click(pick(/^Sans regard/))
    expect(sw('Visée')).toHaveAttribute('aria-checked', 'false')
  })

  it('trois vues au plus : à la quatrième, « Enregistrer sous un nouveau nom… » est grisé et dit quoi faire', () => {
    renderOpenPanel()
    for (const n of ['A', 'B', 'C']) saveAs(n)
    openViews()
    const nouveau = screen.getByRole('button', { name: 'Enregistrer sous un nouveau nom…' })
    expect(nouveau).toHaveAttribute('aria-disabled', 'true')
    expect(nouveau).toHaveAttribute('title', 'Trois vues au plus : supprimez-en une d’abord.')
    fireEvent.click(nouveau)
    expect(screen.queryByRole('textbox', { name: 'Nom de la vue' })).toBeNull()
  })
})

describe('Mes vues : le menu', () => {
  const withOneView = () => {
    renderOpenPanel()
    fireEvent.click(sw('Visée'))
    openViews()
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer sous un nouveau nom…' }))
    fireEvent.change(screen.getByRole('textbox', { name: 'Nom de la vue' }), { target: { value: 'Ma vue' } })
    submit()
    openViews()
  }

  it('dit combien de vues sur trois, et aucune vue quand il n’y en a pas', () => {
    renderOpenPanel()
    const menu = openViews()
    expect(within(menu).getByText('0 sur 3')).toBeInTheDocument()
    expect(within(menu).getByText('Aucune vue enregistrée.')).toBeInTheDocument()
    expect(within(menu).getByText(/L’étoile marque la vue appliquée à l’ouverture/)).toBeInTheDocument()
  })

  it('renomme une vue par le crayon', () => {
    withOneView()
    fireEvent.click(screen.getByRole('button', { name: 'Renommer la vue Ma vue' }))
    fireEvent.change(screen.getByRole('textbox', { name: 'Nom de la vue' }), { target: { value: 'Autre nom' } })
    fireEvent.click(screen.getByRole('button', { name: 'OK' }))
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Autre nom')
    expect(screen.getByRole('button', { name: 'Supprimer la vue Autre nom' })).toBeInTheDocument()
  })

  it('l’étoile pose la vue d’ouverture et la retire, sur un préréglage comme sur une vue enregistrée', () => {
    withOneView()
    const etoile = screen.getByRole('button', { name: 'Vue d’ouverture : Ma vue' })
    expect(etoile).toHaveAttribute('aria-pressed', 'false')
    fireEvent.click(etoile)
    expect(window.localStorage.getItem('replay-view-default')).not.toBe('')
    expect(screen.getByRole('button', { name: 'Vue d’ouverture : Ma vue' })).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(screen.getByRole('button', { name: 'Vue d’ouverture : Combat' }))
    expect(window.localStorage.getItem('replay-view-default')).toBe('combat')
    expect(screen.getByRole('button', { name: 'Vue d’ouverture : Ma vue' })).toHaveAttribute('aria-pressed', 'false')
    fireEvent.click(screen.getByRole('button', { name: 'Vue d’ouverture : Combat' }))
    expect(window.localStorage.getItem('replay-view-default')).toBe('')
  })

  it('le rattachement à un mode est facultatif, propose les enjeux du film, et se lit sous le nom de la vue', () => {
    withOneView()
    fireEvent.click(screen.getByRole('button', { name: 'Renommer la vue Ma vue' }))
    const mode = screen.getByRole('combobox', { name: 'Rattacher « Ma vue » à un mode de jeu' })
    expect(within(mode).getAllByRole('option').map((o) => o.textContent)).toEqual(['Aucun', 'à drapeau', 'à crâne', 'à VIP', 'à bombe', 'à zones', 'sans objectif'])
    fireEvent.change(mode, { target: { value: 'flag' } })
    expect(JSON.parse(window.localStorage.getItem('replay-views') ?? '[]')[0].mode).toBe('flag')
    fireEvent.click(screen.getByRole('button', { name: 'OK' }))
    expect(screen.getByText('Matchs à drapeau')).toBeInTheDocument()
  })

  it('supprimer la vue active ramène à Complet ; la vue disparaît du menu', () => {
    withOneView()
    fireEvent.click(screen.getByRole('button', { name: 'Supprimer la vue Ma vue' }))
    expect(screen.queryByRole('button', { name: 'Renommer la vue Ma vue' })).toBeNull()
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Complet')
    // Les réglages restent comme ils sont : la vue Complet, dont la visée éteinte s'écarte, met le point.
    expect(hasDot()).toBe(true)
    expect(screen.getByRole('status')).toHaveTextContent('Vue « Ma vue » supprimée.')
  })

  it('un clic hors de la liste la ferme, sans fermer le panneau', () => {
    renderOpenPanel()
    openViews()
    fireEvent.pointerDown(document.body)
    expect(screen.queryByRole('group', { name: 'Mes vues' })).toBeNull()
    expect(screen.getByRole('dialog', { name: 'Réglages du rejeu' })).toBeInTheDocument()
  })
})

describe('l’ouverture d’un rejeu', () => {
  const seed = (views: unknown, extra: Record<string, string> = {}) => {
    window.localStorage.setItem('replay-views', JSON.stringify(views))
    for (const [k, v] of Object.entries(extra)) window.localStorage.setItem(k, v)
  }
  const MA_VUE = (mode: string | null = null) => ({
    id: 'v1', name: 'Ma vue', mode,
    values: { aim: false, trail: true, forecast: true },
  })

  it('sans choix, les réglages restent tels qu’ils ont été laissés', () => {
    window.localStorage.setItem('replay-show-aim', 'false')
    renderOpenPanel()
    expect(window.localStorage.getItem('replay-show-aim')).toBe('false')
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Complet')
  })

  it('la vue d’ouverture s’applique à l’ouverture du rejeu', () => {
    seed([MA_VUE()], { 'replay-view-default': 'v1' })
    renderOpenPanel()
    expect(window.localStorage.getItem('replay-show-aim')).toBe('false')
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Ma vue')
  })

  it('une vue rattachée au mode du match passe avant la vue d’ouverture', () => {
    seed([MA_VUE('flag')], { 'replay-view-default': 'combat' })
    renderOpenPanel({ film: FULL_FILM })
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Ma vue')
  })

  it('une vue rattachée à un autre mode ne s’applique pas : la vue d’ouverture reste', () => {
    seed([MA_VUE('bomb')], { 'replay-view-default': 'combat' })
    renderOpenPanel({ film: FULL_FILM })
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Combat')
  })
})

describe('la reprise des réglages retirés', () => {
  it('une vue enregistrée qui porte un réglage retiré est lue sans erreur, le réglage retiré est ignoré', () => {
    window.localStorage.setItem(
      'replay-views',
      JSON.stringify([{
        id: 'v1', name: 'Ancienne', mode: null,
        values: { aim: false, trail: true, forecast: true, famEnemy: false, chatterFreq: 'rare', placeUnnamed: true, volume: 0.2, feedFilter: 'kills' },
      }]),
    )
    window.localStorage.setItem('replay-view-default', 'v1')
    renderOpenPanel()
    expect(viewsButton()).toHaveAccessibleName('Mes vues : Ancienne')
    expect(window.localStorage.getItem('replay-show-aim')).toBe('false')
    // L'ancien filtre unique « Éliminations » se lit en cases : seule celle des éliminations reste cochée.
    expect(window.localStorage.getItem('replay-feed-cat-pickups')).toBe('false')
    expect(window.localStorage.getItem('replay-feed-cat-vehicles')).toBe('false')
    expect(hasDot()).toBe(false)
  })

  it('une épingle qui porte un réglage retiré est lue sans erreur, et seules les épingles valides restent', () => {
    window.localStorage.setItem('replay-pins', JSON.stringify(['aim', 'famEnemy', 'volume', 'feedFilter', 'placeUnnamed', 'trail']))
    renderOpenPanel()
    expect(screen.getByRole('button', { name: 'Retirer « Visée » de l’accès rapide' })).toBeInTheDocument()
    expect(screen.getByRole('toolbar', { name: 'Accès rapide aux réglages' }).querySelectorAll('button')).toHaveLength(2)
  })
})
