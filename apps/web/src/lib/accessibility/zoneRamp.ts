/**
 * zoneRamp.ts — LA RAMPE DE LA SILHOUETTE « Zones touchées » ET DE LA BARRE DÉCOMPOSÉE, et la seule.
 *
 * Cinq paliers de teinte par palette d'accessibilité et par thème (4 x 2 x 5 = 40 valeurs), du
 * moins touché au plus touché : en clair la rampe fonce, en sombre elle s'éclaircit. Les valeurs
 * sont celles de la maquette validée (`PAL.light` et `PAL.dark`) ; les jetons `--ac-*` ne dépendent
 * pas du thème, d'où une table ici (modèle : `reliefRamp.ts`), choisie par le thème résolu.
 *
 * Paliers FIXES, pas une échelle propre à chaque arme : deux armes se comparent d'un coup d'œil.
 * Bornes de part des touches : moins de 10 %, 10 à 20, 20 à 30, 30 à 40, 40 % et plus.
 *
 * Contrat avec les composants (`components/hitzones/`, `components/precision/`) : `zoneStepOf`,
 * `zoneRampColor`, `zoneRampInk`. Le garde-fou `zoneRamp.test.ts` mesure chaque palier contre la
 * carte et la piste, entre voisins (aussi sous protanopie et deutéranopie), et l'encre posée dessus.
 */
import { contrastRatio } from './wcagContrast'

export type ZonePaletteKey = 'default' | 'okabe-ito' | 'cividis' | 'tol-bright'
export type ZoneTheme = 'light' | 'dark'
/** Palier de la rampe : 0 = moins de 10 % des touches, 4 = 40 % et plus. */
export type ZoneStep = 0 | 1 | 2 | 3 | 4

type Ramp = readonly [string, string, string, string, string]

/** Bornes basses des paliers 1 à 4, en part des touches (0..1). */
export const ZONE_STEP_EDGES = [0.1, 0.2, 0.3, 0.4] as const

const ZONE_RAMP: Record<ZonePaletteKey, Record<ZoneTheme, Ramp>> = {
  default: {
    light: ['#4485f8', '#2464d4', '#0144af', '#002b77', '#001543'],
    dark: ['#3074ed', '#5c97ff', '#91bafe', '#c5dafe', '#f7faff'],
  },
  'okabe-ito': {
    light: ['#3592d4', '#0571b0', '#035382', '#023657', '#001b30'],
    dark: ['#1382c7', '#53a1dd', '#82c0f3', '#b8defe', '#f6fbfe'],
  },
  cividis: {
    light: ['#8f8b6d', '#6d6e74', '#4c546c', '#293b5f', '#00224e'],
    dark: ['#747476', '#979069', '#bcac55', '#e1c752', '#fee839'],
  },
  'tol-bright': {
    light: ['#3091d7', '#0471b2', '#025283', '#013658', '#001b30'],
    dark: ['#0582cb', '#50a1e0', '#80c0f5', '#b9defe', '#f6fbff'],
  },
}

/** Dégradé de la visière de la silhouette (détail décoratif, doré, identique dans toutes les palettes et les deux thèmes). */
export const ZONE_VISOR_STOPS = [
  { offset: 0, color: '#ffe08a' },
  { offset: 0.45, color: '#e0a628' },
  { offset: 1, color: '#94600e' },
] as const

export const ZONE_PALETTE_KEYS = Object.keys(ZONE_RAMP) as ZonePaletteKey[]

const INK_DARK = '#000000'
const INK_LIGHT = '#ffffff'

/** zoneStepOf rend le palier (0 à 4) d'une part des touches (0..1) ; une valeur non finie ou négative vaut 0. */
export function zoneStepOf(part: number): ZoneStep {
  if (!Number.isFinite(part)) return 0
  let step = 0
  for (const edge of ZONE_STEP_EDGES) if (part >= edge) step += 1
  return step as ZoneStep
}

/** zoneRampColor rend la teinte (#rrggbb) d'un palier pour la palette et le thème résolus. */
export function zoneRampColor(palette: ZonePaletteKey, theme: ZoneTheme, step: ZoneStep): string {
  return ZONE_RAMP[palette][theme][step]
}

/** zoneRampInk rend l'encre posée sur un palier : noir ou blanc, celle des deux qui contraste le plus. */
export function zoneRampInk(palette: ZonePaletteKey, theme: ZoneTheme, step: ZoneStep): string {
  const fill = zoneRampColor(palette, theme, step)
  return contrastRatio(fill, INK_DARK) >= contrastRatio(fill, INK_LIGHT) ? INK_DARK : INK_LIGHT
}
