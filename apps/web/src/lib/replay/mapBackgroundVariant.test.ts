import { describe, expect, it } from 'vitest'

import {
  backgroundImagePath,
  baseImageVariant,
  loadedBackground,
  MAP_BACKGROUND_VARIANTS,
  normalizeBackgroundStyle,
  reliefDataPath,
  resolveBackgroundVariant,
  resolveImageVariant,
} from './mapBackgroundVariant'

describe('MAP_BACKGROUND_VARIANTS', () => {
  it('propose les fonds dans l’ordre Plan, Rendu, Relief, Vue 3D, le défaut en premier', () => {
    expect(MAP_BACKGROUND_VARIANTS).toEqual(['plan', 'rendu', 'relief', 'vue3d'])
  })
})

describe('normalizeBackgroundStyle', () => {
  it('reconnait plan, rendu, relief et vue3d ; tout le reste est le défaut, le plan', () => {
    expect(normalizeBackgroundStyle('vue3d')).toBe('vue3d')
    expect(normalizeBackgroundStyle('plan')).toBe('plan')
    expect(normalizeBackgroundStyle('rendu')).toBe('rendu')
    expect(normalizeBackgroundStyle('relief')).toBe('relief')
    expect(normalizeBackgroundStyle('Relief')).toBe('plan')
    expect(normalizeBackgroundStyle('PLAN')).toBe('plan')
    expect(normalizeBackgroundStyle('autre')).toBe('plan')
    expect(normalizeBackgroundStyle(null)).toBe('plan')
    expect(normalizeBackgroundStyle(undefined)).toBe('plan')
  })
})

describe('resolveBackgroundVariant', () => {
  it('demande le plan quand il est voulu et que le fond en porte un', () => {
    expect(resolveBackgroundVariant('plan', 'plan.png')).toBe('plan')
  })

  it('retombe sur le rendu sans image plan, quelle que soit la preference', () => {
    expect(resolveBackgroundVariant('plan', undefined)).toBe('rendu')
    expect(resolveBackgroundVariant('plan', null)).toBe('rendu')
    expect(resolveBackgroundVariant('plan', '')).toBe('rendu')
  })

  it('garde le rendu quand c est lui qui est voulu, plan disponible ou non', () => {
    expect(resolveBackgroundVariant('rendu', 'plan.png')).toBe('rendu')
    expect(resolveBackgroundVariant('rendu', undefined)).toBe('rendu')
  })
})

describe('resolveBackgroundVariant — le relief et ses replis', () => {
  const offert = { available: true, failed: false }

  it('pose le relief quand il est voulu ET offert', () => {
    expect(resolveBackgroundVariant('relief', 'plan.png', offert)).toBe('relief')
    expect(resolveBackgroundVariant('relief', null, offert)).toBe('relief')
  })

  it('retombe sur le plan quand le fond n’a pas de relief', () => {
    expect(resolveBackgroundVariant('relief', 'plan.png', { available: false, failed: false })).toBe('plan')
  })

  it('retombe sur le plan quand la lecture du relief a échoué (ReliefError)', () => {
    expect(resolveBackgroundVariant('relief', 'plan.png', { available: true, failed: true })).toBe('plan')
  })

  it('retombe sur le rendu quand il n’y a ni relief lisible ni plan', () => {
    expect(resolveBackgroundVariant('relief', undefined, { available: false, failed: false })).toBe('rendu')
    expect(resolveBackgroundVariant('relief', null, { available: true, failed: true })).toBe('rendu')
  })

  it('sans le troisième argument, le relief n’est jamais offert : plan ou rendu, jamais relief', () => {
    expect(resolveBackgroundVariant('relief', 'plan.png')).toBe('plan')
    expect(resolveBackgroundVariant('relief', undefined)).toBe('rendu')
  })

  it('le plan voulu reste le plan, relief offert ou non ; le rendu voulu reste le rendu', () => {
    expect(resolveBackgroundVariant('plan', 'plan.png', offert)).toBe('plan')
    expect(resolveBackgroundVariant('plan', true, offert)).toBe('plan')
    expect(resolveBackgroundVariant('rendu', 'plan.png', offert)).toBe('rendu')
  })
})

describe('resolveBackgroundVariant — Satellite prend la place du Rendu (D-15)', () => {
  const offert = { available: true, failed: false }
  const absent = { available: false, failed: false }

  // Les quatre combinaisons préférence (rendu, vue3d) x offert (oui, non).
  it('préférence « vue3d » : Satellite si offert, Rendu sinon', () => {
    expect(resolveBackgroundVariant('vue3d', 'plan.png', offert, true)).toBe('vue3d')
    expect(resolveBackgroundVariant('vue3d', 'plan.png', offert, false)).toBe('rendu')
    expect(resolveBackgroundVariant('vue3d', 'plan.png', offert)).toBe('rendu')
  })

  it('préférence « rendu » : Satellite si offert, Rendu sinon', () => {
    expect(resolveBackgroundVariant('rendu', 'plan.png', offert, true)).toBe('vue3d')
    expect(resolveBackgroundVariant('rendu', 'plan.png', offert, false)).toBe('rendu')
    expect(resolveBackgroundVariant('rendu', undefined, absent, true)).toBe('vue3d')
  })

  it('sans image plan, la place de Rendu est tenue par Satellite quand il est offert', () => {
    expect(resolveBackgroundVariant('plan', undefined, absent, true)).toBe('vue3d')
    expect(resolveBackgroundVariant('relief', undefined, absent, true)).toBe('vue3d')
    expect(resolveBackgroundVariant('relief', undefined, { available: true, failed: true }, true)).toBe('vue3d')
  })

  it('le Plan reste le défaut et le relief offert reste le relief, Satellite offert ou non', () => {
    expect(resolveBackgroundVariant('plan', 'plan.png', offert, true)).toBe('plan')
    expect(resolveBackgroundVariant('relief', 'plan.png', offert, true)).toBe('relief')
    expect(resolveBackgroundVariant('relief', 'plan.png', absent, true)).toBe('plan')
  })
})

describe('resolveImageVariant — les vues sans relief dans leur décision (Tactique, Occupation du terrain)', () => {
  it('pose Satellite pour une préférence rendu ou vue3d quand il est offert, Rendu sinon', () => {
    expect(resolveImageVariant('rendu', 'plan.png', true)).toBe('vue3d')
    expect(resolveImageVariant('vue3d', 'plan.png', true)).toBe('vue3d')
    expect(resolveImageVariant('rendu', 'plan.png', false)).toBe('rendu')
    expect(resolveImageVariant('vue3d', 'plan.png', false)).toBe('rendu')
  })

  it('le plan voulu reste le plan quand le fond en porte un ; sans plan, la place du Rendu', () => {
    expect(resolveImageVariant('plan', 'plan.png', true)).toBe('plan')
    expect(resolveImageVariant('relief', 'plan.png', true)).toBe('plan')
    expect(resolveImageVariant('plan', undefined, true)).toBe('vue3d')
    expect(resolveImageVariant('plan', undefined, false)).toBe('rendu')
    expect(resolveImageVariant('plan', undefined)).toBe('rendu')
  })
})

describe('baseImageVariant', () => {
  it('le relief voulu charge l’image plan quand elle existe (posée en attendant, ou à sa place), le rendu sinon', () => {
    expect(baseImageVariant('relief', 'plan.png')).toBe('plan')
    expect(baseImageVariant('relief', true)).toBe('plan')
    expect(baseImageVariant('relief', undefined)).toBe('rendu')
  })

  it('le relief sans plan charge Satellite quand il est offert, à la place du rendu', () => {
    expect(baseImageVariant('relief', undefined, true)).toBe('vue3d')
    expect(baseImageVariant('relief', 'plan.png', true)).toBe('plan')
  })

  it('Satellite se charge tel quel, comme une image', () => {
    expect(baseImageVariant('vue3d', 'plan.png')).toBe('vue3d')
    expect(baseImageVariant('vue3d', undefined)).toBe('vue3d')
  })

  it('le plan et le rendu se chargent tels quels', () => {
    expect(baseImageVariant('plan', undefined)).toBe('plan')
    expect(baseImageVariant('rendu', 'plan.png')).toBe('rendu')
  })
})

describe('backgroundImagePath', () => {
  it('laisse l adresse du rendu nue et marque celle du plan et celle du relief', () => {
    expect(backgroundImagePath('/a/background.png', 'rendu')).toBe('/a/background.png')
    expect(backgroundImagePath('/a/background.png', 'plan')).toBe('/a/background.png?variante=plan')
    expect(backgroundImagePath('/a/background.png', 'relief')).toBe('/a/background.png?variante=relief')
    expect(backgroundImagePath('/a/background.png', 'vue3d')).toBe('/a/background.png?variante=vue3d')
  })
})

describe('reliefDataPath', () => {
  it('donne la route sœur des données du relief, sur les deux préfixes (rejeu et Tactique)', () => {
    expect(reliefDataPath('/players/p/matches/m/replay/background.png')).toBe('/players/p/matches/m/replay/background.relief.json')
    expect(reliefDataPath('/players/p/tactical/streets/background.png')).toBe('/players/p/tactical/streets/background.relief.json')
  })
})

describe('loadedBackground', () => {
  it('plan demandé et chargé : le plan, variante plan', () => {
    expect(loadedBackground('plan', 'P', 'R')).toEqual({ image: 'P', variante: 'plan' })
  })

  it('plan demandé mais échoué : le rendu en repli, variante rendu', () => {
    expect(loadedBackground('plan', undefined, 'R')).toEqual({ image: 'R', variante: 'rendu' })
  })

  it('rendu demandé : le rendu, même si un plan est en cache', () => {
    expect(loadedBackground('rendu', 'P', 'R')).toEqual({ image: 'R', variante: 'rendu' })
  })

  it('Vue 3D demandée et chargée : la Vue 3D, variante vue3d', () => {
    expect(loadedBackground('vue3d', 'P', 'R', 'V')).toEqual({ image: 'V', variante: 'vue3d' })
  })

  it('Satellite demandé mais échoué : le Rendu en repli (jamais le plan)', () => {
    expect(loadedBackground('vue3d', 'P', 'R', undefined)).toEqual({ image: 'R', variante: 'rendu' })
    expect(loadedBackground('vue3d', undefined, 'R', undefined)).toEqual({ image: 'R', variante: 'rendu' })
    expect(loadedBackground('vue3d', 'P', undefined, undefined)).toEqual({ image: null, variante: 'vue3d' })
  })

  it('plan ou rendu demandé : la Vue 3D en cache ne les remplace pas', () => {
    expect(loadedBackground('plan', 'P', 'R', 'V')).toEqual({ image: 'P', variante: 'plan' })
    expect(loadedBackground('rendu', 'P', 'R', 'V')).toEqual({ image: 'R', variante: 'rendu' })
  })

  it('rien de chargé : pas d’image, la variante demandée', () => {
    expect(loadedBackground('vue3d', undefined, undefined, undefined)).toEqual({ image: null, variante: 'vue3d' })
    expect(loadedBackground('plan', undefined, undefined)).toEqual({ image: null, variante: 'plan' })
    expect(loadedBackground('rendu', undefined, undefined)).toEqual({ image: null, variante: 'rendu' })
  })
})
