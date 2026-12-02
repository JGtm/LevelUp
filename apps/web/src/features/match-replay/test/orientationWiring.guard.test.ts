/// <reference types="node" />
// @vitest-environment node
/**
 * Garde-rail — LE CANVAS DONNE L'ORIENTATION À CEUX QUI EN ONT BESOIN, ET NE TRACE AUCUN PLAN DES MURS.
 *
 * POURQUOI UN TEST DE TEXTE (même raison que `playerFocusWiring.guard`) : le canvas n'a pas de test
 * de rendu. Retirer l'une de ces liaisons laisserait tous les tests de calque verts :
 *  - sans le choix retenu au cadrage, la carte ne tourne plus, alors que la commande répond ;
 *  - sans l'orientation EFFECTIVE (celle que `useReplayView` résout, Auto comprise) à Suivre, la carte reste
 *    entière après une rotation jusqu'au prochain déplacement ;
 *  - UN SEUL POINT DE RÉSOLUTION : la règle Auto n'est appliquée que par `useAutoTurned` (`lib/replay`, gardé là-bas),
 *    que le rejeu appelle par `useResolvedTurns` (appelé par `useReplayView`), et le canvas ne lit le choix retenu
 *    qu'une fois, pour le lui donner ;
 *  - chaque fond ne porte que ce qui lui est propre : le canvas ne pose aucun tracé de murs par-dessus le rendu ou le relief.
 */
import { describe, expect, it } from 'vitest'

import { fichierNomme, lire, nomDe, sourcesDeLaFeature } from './featureFiles'

const canvas = () => lire(fichierNomme('ReplayCanvas.tsx'))

describe('garde-rail : orientation câblée dans le canvas, aucun plan des murs par-dessus le fond', () => {
  it('le cadrage prend le choix retenu pour la carte (null = Auto)', () => {
    expect(canvas()).toContain('turns: orientation.retained')
    expect(canvas()).toMatch(/useReplayView\(\{[^}]*turns: orientation\.retained/)
  })

  it('Suivre recadre au changement d’orientation, sur l’orientation EFFECTIVE du cadrage', () => {
    expect(canvas()).toMatch(/const \{[^}]*\bturns\b[^}]*\} = useReplayView\(/)
    expect(canvas()).toMatch(/useReplayPlayerFocus\(\{[^}]*\bturns \}\)/)
  })

  it('le canvas ne lit le choix retenu qu’une fois, et le cadrage rend l’orientation effective', () => {
    expect(canvas().match(/orientation\.retained/g)).toHaveLength(1)
    expect(lire(fichierNomme('useReplayView.ts'))).toMatch(/useResolvedTurns\(scopeKey, choice, bounds, width, freeHeight\)/)
  })

  it('l’état de l’Auto est rangé avec le match affiché : le canvas donne sa portée au cadrage', () => {
    expect(canvas()).toMatch(/useReplayView\(\{[^}]*scopeKey: matchId/)
  })

  it('la règle Auto ne s’applique pas dans la feature : le cadrage passe par useResolvedTurns, qui passe par useAutoTurned', () => {
    const appelants = sourcesDeLaFeature()
      .filter((f) => /\bautoTurns\(/.test(lire(f)))
      .map(nomDe)
    expect(appelants).toEqual([])
    expect(lire(fichierNomme('useResolvedTurns.ts'))).toContain('useAutoTurned(')
  })

  it('le panneau de la vue reçoit l’orientation', () => {
    expect(canvas()).toMatch(/useReplayViewMenu\(\{\s*settings, orientation,/)
  })

  it('la variante du fond posé est celle RÉELLEMENT chargée, pas celle qui est demandée', () => {
    const page = lire(fichierNomme('ReplayPage.tsx'))
    expect(page).toMatch(/const \{ image: mapImage, variante \} = useReplayMapImage\(/)
    expect(page).toMatch(/buildMapBackgroundLayer\(\{[^}]*\bimage: mapImage, variante,/)
    expect(lire(fichierNomme('mapBackgroundLayerLogic.ts'))).toMatch(/image,\s*variante,\s*planAvailable/)
    // Le fond posé est celui que le relief compose à partir du fond de base chargé par la page.
    expect(canvas()).toMatch(/const mapImage = relief\.background/)
  })

  it('la boîte de la toile ne s’anime qu’au repli d’une zone : la transition de hauteur suit `refitting`, jamais un état permanent', () => {
    expect(canvas()).toMatch(/const \{ width, freeHeight, roomHeight, refitting \} = useReplayViewport\(/)
    expect(canvas()).toContain('transition: refitting ?')
  })

  it('aucun tracé de murs par-dessus le fond : ni calque, ni encre, ni interrupteur dans le canvas', () => {
    expect(canvas()).not.toMatch(/wallPlan|isWallPlanDrawn|normalizeWallPlan/)
    expect(lire(fichierNomme('mapBackgroundLayerLogic.ts'))).not.toMatch(/WallPlan/)
  })

  it('la probabilité de réapparition est rognée à l’image plan, comme les zones nommées, et seulement s’il y a une vue plan', () => {
    const c = canvas()
    expect(c).toContain('const planDuFond = mapImage?.zonesClip ?? null')
    expect(c).toMatch(/useReplayRespawnForecast\(\{[^}]*clipMask: usePlanClipMask\(planDuFond\)/s)
    expect(c).toContain('plan: planDuFond }')
  })
})
