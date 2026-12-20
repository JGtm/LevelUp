/**
 * index.ts — Barrel export du module accessibilité.
 *
 * Les composants importent depuis ce barrel :
 *   import { resolveToken, tokenCssVar } from '@/lib/accessibility'
 *
 * Règle : n'importer depuis les sous-modules directs (palettes/, scales/)
 * que si on a une raison explicite. Les composants n'ont jamais besoin des
 * palettes brutes.
 */

// Tokens sémantiques — contrat central
export { tokenCssVar, tokenVar } from './semantic-tokens'
export type { SemanticToken, Palette } from './semantic-tokens'

// Application de palette (usage : ThemeProvider)
export { applyPalette } from './applyPalette'

// Résolution synchrone (usage : Plotly layouts, canvas)
export { resolveToken } from './resolveToken'

// Hook React (usage : composants JSX)
export { useColorPaletteVersion } from './useColorPaletteVersion'

// Helper série-colors (usage : chart builders ECharts)
export { getSeriesColors } from './plotlyColorscale'

// Couleur complémentaire (usage : barres négatives des charts, hue +180°)
export { hexComplement } from './hexComplement'

// Ton derive d'un jeton (meme teinte, clarte decalee vers le premier plan du theme).
export { tokenTone } from './tokenTone'

// Palettes brutes (usage : ThemeProvider uniquement)
export { defaultPalette } from './palettes/default'
export { okabePalette } from './palettes/okabe-ito'
export { cividisPalette } from './palettes/cividis'
export { tolBrightPalette } from './palettes/tol-bright'
