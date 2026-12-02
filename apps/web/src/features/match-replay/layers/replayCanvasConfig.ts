/**
 * replayCanvasConfig.ts — LES RÉGLAGES CONSTANTS DU CANVAS DE REJEU.
 *
 * DIXIÈME EXTRACTION IMPOSÉE PAR LE SEUIL DE `ReplayCanvas.tsx` (cf. `max-lines` eslint, R5) :
 * trois valeurs qui ne dépendent d'aucun état, d'aucune propriété et d'aucun hook. Elles étaient
 * en tête du composant et le composant n'en avait besoin qu'à la lecture — les sortir ne déplace
 * pas une ligne de logique et rend au canvas la marge qu'un calque de plus lui prend.
 */
import type { CSSProperties } from 'react'

import type { SemanticToken } from '@/lib/accessibility/semantic-tokens'
import type { HighlightMoment } from '@/lib/api/types'

import type { CalloutZoneReady } from '../../../lib/replay/calloutsPaint'
import type { ReplayFeedEntry } from '../model/killFeedLogic'
import { COTES_MINIMAP } from '../model/stageOverlayLayout'
import type { ReplayMediaItem } from '../model/replayTimelineTracksLogic'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'

/**
 * 8 tokens de série : une teinte par GRANDE ZONE NOMMÉE (cyclés au-delà de 8 via
 * getSeriesColors), et — depuis le 2026-08-24 — la palette des COULEURS DISTINCTES PAR JOUEUR
 * quand l'option du tiroir la choisit. Par défaut un joueur porte la couleur de son ÉQUIPE (D1).
 */
export const SERIES_TOKENS: SemanticToken[] = [
  'chart-series-1', 'chart-series-2', 'chart-series-3', 'chart-series-4',
  'chart-series-5', 'chart-series-6', 'chart-series-7', 'chart-series-8',
]

/** Référence STABLE pour « pas de zones » : un `?? []` inline recuirait le calque à chaque rendu. */
export const EMPTY_ZONES: CalloutZoneReady[] = []

/**
 * Référence STABLE pour « pas de médias » : depuis la phase 2 (2026-08-28), la donnée arrive
 * bien de la page (`buildReplayMedia` sur l'onglet médias du match) et cette constante est le
 * DÉFAUT de l'option `media` de `useReplayTimeline` — le canvas peut être monté avant que la
 * vue du match soit là. Une référence nommée plutôt qu'un `[]` inline pour la même raison que
 * les zones : il reconstruirait le placement de la piste à chaque rendu.
 */
export const EMPTY_MEDIA: ReplayMediaItem[] = []

/**
 * Référence STABLE pour « pas de temps forts » (canevas monté sans la page, titre sans la capacité, match sans
 * fichier) : la même raison que `EMPTY_MEDIA` — un `[]` inline reconstruirait les repères à chaque rendu.
 */
export const EMPTY_MOMENTS: HighlightMoment[] = []

/**
 * Référence STABLE pour « pas de fil » : le canvas peut être monté sans que la page ait encore
 * assemblé le fil aligné (la vue du match arrive après l'artefact). Un `?? []` inline
 * reconstruirait les pistes de la frise à chaque rendu, pour un résultat identique.
 */
export const EMPTY_FEED: ReplayFeedEntry[] = []

/**
 * Cadence de publication de l'image courante vers React, en millisecondes.
 *
 * POURQUOI PAS À CHAQUE IMAGE. Le canvas se redessine à la cadence de l'écran ; les fiches
 * joueur, elles, sont du DOM. Les re-rendre 60 fois par seconde coûterait tout le budget
 * d'animation pour un contenu qui change à peine. 150 ms reste bien en deçà de ce que l'œil
 * perçoit comme un retard sur un compteur, et divise le travail de React par dix.
 */
export const FRAME_PUBLISH_MS = 150

/**
 * LE SAUT DES DEUX BOUTONS qui encadrent la lecture, en secondes — et celui des flèches ←/→
 * (cf. `useReplayShortcuts`). Dix secondes est la convention des lecteurs vidéo, et le libellé
 * des boutons PORTE la durée (`skipBackFmt`/`skipForwardFmt`) : la changer ici change les deux
 * commandes, leur nom accessible et le raccourci, sans qu'aucun texte ne mente.
 *
 * ELLE VIT ICI ET NON DANS `ReplayTransport.tsx` (où le design l'avait posée) : un export qui
 * n'est pas un composant, depuis un fichier de composant, déclenche `react-refresh/
 * only-export-components` — la même raison qui a sorti `SlidersIcon` et les hooks du canvas.
 */
export const SKIP_SECONDS = 10

/**
 * Référence STABLE pour « pas de roster » : le menu de point de vue de la frise (2026-09-07) se
 * construit sur `model.players`, qui n'existe pas avant que la vue du match soit là. Même raison
 * que les trois constantes ci-dessus — un `?? []` inline rebâtirait les sections du menu à
 * chaque rendu, pour la même liste vide.
 */
export const EMPTY_PLAYERS: ReplayPlayer[] = []

/**
 * Geste NEUTRE pour « personne n'écoute le choix de point de vue » : le canvas monté sans page
 * (tests de calque, export hors route) rend un menu qui ne change rien plutôt qu'un menu absent.
 * Référence stable, pour ne pas remémoïser la frise à chaque rendu.
 */
export const NO_VIEWPOINT_SELECT = (): void => {}

/**
 * LA TOILE 2D EN MINI-CARTE DE LA VUE 3D : la même toile, réduite en carré dans le coin bas gauche de la BOÎTE de la
 * scène, sur la même horloge. Sa taille et sa marge sont celles de `model/stageOverlayLayout`, identiques dans les trois
 * cadres ; au Cinéma son bas est relevé de la hauteur de la barre posée sur le plan (`bottomPx`). Au-dessus de la scène (`z-10`), sous les commandes de la scène (`z-20`).
 */
export const MINIMAP_CLASS = 'absolute z-10 rounded-md border border-border shadow-sm'
export function minimapStyle(sidePx: number, bottomPx: number = COTES_MINIMAP.margePx): CSSProperties {
  return { left: COTES_MINIMAP.margePx, bottom: bottomPx, width: sidePx, height: sidePx, objectFit: 'contain' }
}
