/**
 * replayCompose.test.ts — L'ORDRE DE LA SCÈNE ET SES BASCULES, au contexte enregistreur.
 *
 * CE QUE CES CAS PROTÈGENT, ET QUE RIEN NE PROTÉGEAIT (registre 2026-09-05, M3) : la
 * composition du rejeu vivait dans une fonction de deux cents lignes du canvas, et le SEUL
 * test qui nommait ce fichier comptait ses lignes. Une inversion de calques — les morts sous
 * le sol, la chaleur par-dessus les joueurs — ou un interrupteur du tiroir qui cesse de
 * couper ne se voyait qu'à l'oeil, sur un rejeu, par quelqu'un qui savait quoi chercher.
 *
 * LE CONTEXTE ENREGISTREUR EST LA PREUVE. Chaque peintre témoin écrit son nom DANS le
 * contexte (`fillText(id, frame, dpr)`) : le journal du contexte dit donc l'ordre RÉEL des
 * gestes, pas seulement ce que la fonction prétend rendre — et il dit du même coup que
 * l'image et la densité de pixels sont bien transmises à chaque calque.
 */
import { describe, expect, it } from 'vitest'

import {
  composeScene,
  LAYER_ORDER,
  sceneLayers,
  type LayerPaint,
  type ReplayLayerId,
  type ReplayScene,
} from './replayCompose'

/** Le contexte témoin : il n'enregistre que ce que les calques lui écrivent. */
function contexteEnregistreur(): { ctx: CanvasRenderingContext2D; journal: string[] } {
  const journal: string[] = []
  const ctx = {
    fillText: (texte: string, x: number, y: number) => journal.push(`${texte}@${x}/${y}`),
  } as unknown as CanvasRenderingContext2D
  return { ctx, journal }
}

/** Un peintre témoin : il écrit son nom, l'image et la densité dans le contexte. */
function temoin(id: ReplayLayerId): LayerPaint {
  return (ctx, frame, dpr) => ctx.fillText(id, frame, dpr)
}

const TOUT_ALLUME: ReplayScene['toggles'] = {
  zones: true,
  shotFx: true,
  placements: true,
  killFx: true,
  modeObjectives: true,
  lives: { spawns: true, deaths: true, killers: true },
  respawnForecast: true,
  chatter: true,
}

const TOUT_A_PEINDRE: ReplayScene['has'] = {
  background: true,
  floor: true,
  reliefLines: true,
  heat: true,
  zoneNames: true,
  objectivesCooked: true,
  projectiles: true,
  placements: true,
  rifts: true,
  fireMarks: true,
  shotFx: true,
  zoneStates: true,
  objectivePulses: true,
  killFx: true,
  lives: { spawns: true, deaths: true, killers: true },
  respawnForecast: true,
  chatter: true,
}

function scene(over: Partial<ReplayScene> = {}): ReplayScene {
  return {
    toggles: { ...TOUT_ALLUME },
    has: { ...TOUT_A_PEINDRE },
    paint: Object.fromEntries(LAYER_ORDER.map((id) => [id, temoin(id)])) as ReplayScene['paint'],
    ...over,
  }
}

/** Les noms des calques réellement peints, dans l'ordre où le CONTEXTE les a reçus. */
function peints(s: ReplayScene, frame = 42, dpr = 2): string[] {
  const { ctx, journal } = contexteEnregistreur()
  const rendus = composeScene(ctx, sceneLayers(s), frame, dpr)
  // Le journal du contexte et la liste rendue doivent dire la MÊME chose : sans quoi la
  // valeur de retour serait une déclaration d'intention et non un constat.
  expect(journal.map((e) => e.split('@')[0])).toEqual(rendus)
  return rendus
}

/**
 * L'ORDRE ATTENDU, ÉCRIT À LA MAIN — l'oracle de ce fichier.
 *
 * Il ne dérive PAS de `LAYER_ORDER` (2026-09-06, revue R1, constat C3) : l'assertion
 * précédente comparait `layers.map((l) => l.id)` à `LAYER_ORDER`, c'est-à-dire la sortie d'un
 * `map` SUR la liste à la liste elle-même. Une tautologie : intervertir `chaleur` et
 * `zones-nommees` dans la source la laissait verte, alors que les zones nommées se seraient
 * peintes SOUS la nappe de chaleur — le renversement que l'en-tête du module dit figer.
 *
 * Chaque ligne ci-dessous est donc une DÉCISION de lisibilité, recopiée depuis l'ancien
 * `draw` : le sol, le terrain lu, les objets, les joueurs, les événements, les morts.
 */
const ORDRE_ATTENDU = [
  'fond-carte',
  'sol-forge',
  'traits-relief',
  'chaleur',
  'zones-nommees',
  'reapparition-fond',
  'objectifs-cuits',
  'projectiles',
  'socles-armes',
  'armes-au-sol',
  'poses-equipement',
  'vehicules',
  'vies-apparitions',
  'vies-morts',
  'vies-tueurs',
  'trajectoires',
  'failles',
  'marques-de-tir',
  'gestes-capacite',
  'tirs',
  'fin-de-vol',
  'etat-zones',
  'drapeaux',
  'objets-objectif',
  'couronne-vip',
  'crane-porte',
  'bombe-portee',
  'deflagration',
  'pulses-objectif',
  'morts',
  'reapparition-reperes',
  'noms',
  'repliques',
  'mise-en-valeur',
  'etiquettes-mise-en-valeur',
] as const

describe('sceneLayers — l’ordre de la scène', () => {
  it('rend les trente-cinq calques, dans l’ordre attendu, sans doublon ni oubli', () => {
    const layers = sceneLayers(scene())
    expect(layers.map((l) => l.id)).toEqual([...ORDRE_ATTENDU])
    // La table de la source ne s'écarte pas de l'oracle : le second garde le premier.
    expect([...LAYER_ORDER]).toEqual([...ORDRE_ATTENDU])
    expect(new Set(LAYER_ORDER).size).toBe(LAYER_ORDER.length)
  })

  it('PEINT du fond vers le sujet : le sol d’abord, la mise en valeur d’une élimination en dernier', () => {
    const ordre = peints(scene({ has: { ...TOUT_A_PEINDRE, floor: false } }))
    expect(ordre[0]).toBe('fond-carte')
    expect(ordre[ordre.length - 1]).toBe('etiquettes-mise-en-valeur')
    // Le voile et les équerres au-dessus des pions et des morts, les étiquettes au-dessus des équerres.
    expect(ordre.indexOf('trajectoires')).toBeLessThan(ordre.indexOf('mise-en-valeur'))
    expect(ordre.indexOf('morts')).toBeLessThan(ordre.indexOf('mise-en-valeur'))
    expect(ordre.indexOf('mise-en-valeur')).toBeLessThan(ordre.indexOf('etiquettes-mise-en-valeur'))
    // Les repères qui décident de la lisibilité : le terrain sous les joueurs, les joueurs
    // sous les événements.
    expect(ordre.indexOf('chaleur')).toBeLessThan(ordre.indexOf('trajectoires'))
    expect(ordre.indexOf('zones-nommees')).toBeLessThan(ordre.indexOf('trajectoires'))
    expect(ordre.indexOf('vehicules')).toBeLessThan(ordre.indexOf('trajectoires'))
    // Les traces des vies (creuses, fines) passent SOUS les pions, au-dessus du terrain et des objets.
    for (const trace of ['vies-apparitions', 'vies-morts', 'vies-tueurs']) {
      expect(ordre.indexOf('vehicules')).toBeLessThan(ordre.indexOf(trace))
      expect(ordre.indexOf(trace)).toBeLessThan(ordre.indexOf('trajectoires'))
    }
    expect(ordre.indexOf('trajectoires')).toBeLessThan(ordre.indexOf('tirs'))
    expect(ordre.indexOf('tirs')).toBeLessThan(ordre.indexOf('morts'))
    // La probabilité de réapparition : la teinte avec les zones, sous tout ce qui bouge ; les repères
    // (anneau, point réel, légende) au-dessus des pions et des morts, sous la mise en valeur d'un frag.
    expect(ordre.indexOf('zones-nommees')).toBeLessThan(ordre.indexOf('reapparition-fond'))
    expect(ordre.indexOf('reapparition-fond')).toBeLessThan(ordre.indexOf('trajectoires'))
    expect(ordre.indexOf('morts')).toBeLessThan(ordre.indexOf('reapparition-reperes'))
    expect(ordre.indexOf('reapparition-reperes')).toBeLessThan(ordre.indexOf('mise-en-valeur'))
    // Les écrits : les noms (qui résolvent la mise en page commune) après les pions et leurs événements, avant les bulles, sous la
    // mise en valeur d'un frag ; les plaques du frag ferment la scène, par-dessus le voile.
    expect(ordre.indexOf('trajectoires')).toBeLessThan(ordre.indexOf('noms'))
    expect(ordre.indexOf('vehicules')).toBeLessThan(ordre.indexOf('noms'))
    expect(ordre.indexOf('morts')).toBeLessThan(ordre.indexOf('noms'))
    expect(ordre.indexOf('noms')).toBeLessThan(ordre.indexOf('repliques'))
    // Les répliques (bulles et icônes) se lisent sur les joueurs et leurs événements, sous la mise en valeur d'un frag.
    expect(ordre.indexOf('trajectoires')).toBeLessThan(ordre.indexOf('repliques'))
    expect(ordre.indexOf('morts')).toBeLessThan(ordre.indexOf('repliques'))
    expect(ordre.indexOf('repliques')).toBeLessThan(ordre.indexOf('mise-en-valeur'))
  })

  it('transmet À CHAQUE calque l’image courante et la densité de pixels', () => {
    const { ctx, journal } = contexteEnregistreur()
    composeScene(ctx, sceneLayers(scene()), 1_337, 3)
    expect(journal.every((e) => e.endsWith('@1337/3'))).toBe(true)
  })
})

describe('sceneLayers — le calque des répliques', () => {
  it('se peint quand un affichage est allumé et que le film a une réplique affichable', () => {
    expect(peints(scene())).toContain('repliques')
  })

  it('ne se peint pas quand les deux affichages sont éteints, ni sans réplique', () => {
    expect(peints(scene({ toggles: { ...TOUT_ALLUME, chatter: false } }))).not.toContain('repliques')
    expect(peints(scene({ has: { ...TOUT_A_PEINDRE, chatter: false } }))).not.toContain('repliques')
  })
})

describe('sceneLayers — les deux replis du sol, exclusifs', () => {
  it('pose l’IMAGE calée quand la carte en a une, et pas les props Forge', () => {
    const ordre = peints(scene())
    expect(ordre).toContain('fond-carte')
    expect(ordre).not.toContain('sol-forge')
  })

  it('retombe sur les props Forge quand l’image manque', () => {
    const ordre = peints(scene({ has: { ...TOUT_A_PEINDRE, background: false } }))
    expect(ordre).toContain('sol-forge')
    expect(ordre).not.toContain('fond-carte')
  })

  it('ne pose AUCUN sol quand ni l’image ni les props n’existent', () => {
    const ordre = peints(scene({ has: { ...TOUT_A_PEINDRE, background: false, floor: false } }))
    expect(ordre).not.toContain('fond-carte')
    expect(ordre).not.toContain('sol-forge')
  })
})

describe('sceneLayers — chaque interrupteur du tiroir coupe SES calques, et eux seuls', () => {
  /** Ce que chaque bascule doit retirer de la scène, exactement. */
  const COUPE: Array<[keyof ReplayScene['toggles'], ReplayLayerId[]]> = [
    ['zones', ['zones-nommees']],
    // Un seul geste éteint l'éclair de bouche ET le « ! » du tireur : c'est le même événement.
    ['shotFx', ['marques-de-tir', 'tirs']],
    // Les failles du translocateur suivent la bascule des poses : un seul geste les éteint.
    ['placements', ['poses-equipement', 'failles']],
    ['killFx', ['morts']],
    // Trois calques pour UN objet (2026-09-18) : la géométrie cuite, l'état vivant des zones
    // et les pulses d'action. Les objets PORTÉS (drapeaux, couronne, crâne, bombe) ne sont
    // PAS dans cette liste : ils ont leur propre bascule, et le « exactement » le prouve.
    ['modeObjectives', ['objectifs-cuits', 'etat-zones', 'pulses-objectif']],
  ]

  it.each(COUPE)('« %s » coupé retire exactement %s', (bascule, attendus) => {
    const complet = peints(scene())
    const coupe = peints(scene({ toggles: { ...TOUT_ALLUME, [bascule]: false } }))
    expect(complet.filter((id) => !coupe.includes(id))).toEqual(attendus)
  })

  it('LA MESURE NE S’ÉTEINT PAS AVEC LE DESSIN : couper les morts ne touche pas la chaleur', () => {
    // `killFx` alimente la lecture « éliminations » de la carte de chaleur, qui n'est pas un
    // effet : l'interrupteur du tiroir n'éteint que le calque des morts.
    const coupe = peints(scene({ toggles: { ...TOUT_ALLUME, killFx: false } }))
    expect(coupe).toContain('chaleur')
    expect(coupe).not.toContain('morts')
  })
})

describe('sceneLayers — la probabilité de réapparition : un interrupteur, deux calques', () => {
  const DEUX: ReplayLayerId[] = ['reapparition-fond', 'reapparition-reperes']

  it('interrupteur coupé : la teinte et les repères se retirent ensemble, rien d’autre', () => {
    const complet = peints(scene())
    const coupe = peints(scene({ toggles: { ...TOUT_ALLUME, respawnForecast: false } }))
    expect(complet.filter((id) => !coupe.includes(id))).toEqual(DEUX)
  })

  it('réponse non prête : aucun des deux ne s’ouvre', () => {
    const complet = peints(scene())
    const sans = peints(scene({ has: { ...TOUT_A_PEINDRE, respawnForecast: false } }))
    expect(complet.filter((id) => !sans.includes(id))).toEqual(DEUX)
  })
})

describe('sceneLayers — les trois calques des vies', () => {
  /** Chaque calque a son interrupteur et sa matière : couper l'un ne touche pas les deux autres. */
  const VIES: Array<[keyof ReplayScene['toggles']['lives'], ReplayLayerId]> = [
    ['spawns', 'vies-apparitions'],
    ['deaths', 'vies-morts'],
    ['killers', 'vies-tueurs'],
  ]

  it.each(VIES)('« %s » coupé retire exactement %s', (bascule, attendu) => {
    const complet = peints(scene())
    const toggles = { ...TOUT_ALLUME, lives: { ...TOUT_ALLUME.lives, [bascule]: false } }
    const coupe = peints(scene({ toggles }))
    expect(complet.filter((id) => !coupe.includes(id))).toEqual([attendu])
  })

  it.each(VIES)('sans marque « %s », %s ne se peint pas', (matiere, attendu) => {
    const complet = peints(scene())
    const has = { ...TOUT_A_PEINDRE, lives: { ...TOUT_A_PEINDRE.lives, [matiere]: false } }
    const sans = peints(scene({ has }))
    expect(complet.filter((id) => !sans.includes(id))).toEqual([attendu])
  })
})

describe('sceneLayers — un calque sans matière ne s’ouvre pas', () => {
  /** Ce que chaque absence de matière doit retirer, exactement. */
  const SANS: Array<[keyof ReplayScene['has'], ReplayLayerId[]]> = [
    ['reliefLines', ['traits-relief']],
    ['heat', ['chaleur']],
    ['zoneNames', ['zones-nommees']],
    ['objectivesCooked', ['objectifs-cuits']],
    ['projectiles', ['projectiles']],
    ['placements', ['poses-equipement']],
    ['rifts', ['failles']],
    ['fireMarks', ['marques-de-tir']],
    ['shotFx', ['tirs']],
    ['zoneStates', ['etat-zones']],
    ['objectivePulses', ['pulses-objectif']],
    ['killFx', ['morts']],
  ]

  it.each(SANS)('sans %s, %s ne se peint pas', (matiere, attendus) => {
    const complet = peints(scene())
    const sans = peints(scene({ has: { ...TOUT_A_PEINDRE, [matiere]: false } }))
    expect(complet.filter((id) => !sans.includes(id))).toEqual(attendus)
  })

  it('les calques SANS condition se peignent toujours, même sur une scène vide de matière', () => {
    const vide = {
      ...(Object.fromEntries(Object.keys(TOUT_A_PEINDRE).map((k) => [k, false])) as unknown as ReplayScene['has']),
      lives: { spawns: false, deaths: false, killers: false },
    }
    expect(peints(scene({ has: vide }))).toEqual([
      'socles-armes',
      'armes-au-sol',
      'vehicules',
      'trajectoires',
      'gestes-capacite',
      'fin-de-vol',
      'drapeaux',
      'objets-objectif',
      'couronne-vip',
      'crane-porte',
      'bombe-portee',
      'deflagration',
      // Les noms résolvent la mise en page des écrits pour les trois calques suivants, même sans réplique ni frag.
      'noms',
      // La mise en valeur d'une élimination n'a pas de condition d'ouverture : son peintre ne pose
      // rien tant qu'aucun clic n'a demandé de mise en valeur.
      'mise-en-valeur',
      'etiquettes-mise-en-valeur',
    ])
  })
})

describe('composeScene — la boucle', () => {
  it('ne peint RIEN quand tout est éteint, et ne lève pas', () => {
    const { ctx, journal } = contexteEnregistreur()
    const eteints = sceneLayers(scene()).map((l) => ({ ...l, on: false }))
    expect(composeScene(ctx, eteints, 0, 1)).toEqual([])
    expect(journal).toEqual([])
  })

  it('respecte l’ordre de la LISTE qu’on lui donne, pas celui de la déclaration', () => {
    // C'est ce qui permet à `sceneLayers` d'être la seule source de l'ordre : la boucle, elle,
    // n'a aucune opinion.
    const { ctx, journal } = contexteEnregistreur()
    const inverse = [...sceneLayers(scene())].reverse()
    composeScene(ctx, inverse, 7, 1)
    expect(journal[0]).toBe('etiquettes-mise-en-valeur@7/1')
  })
})
