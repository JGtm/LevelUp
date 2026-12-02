/**
 * stageBox — LA BOÎTE DE LA VUE 3D : une seule décision, au 16:9 fixe, pour les trois cadres (Standard, Cinéma, plein écran).
 *
 * La scène 3D remplit sa boîte avec un champ de vision VERTICAL fixe : une boîte plus large montre plus de décor sur les
 * côtés au lieu d'agrandir l'image. La boîte garde donc toujours les mêmes proportions ; c'est sa taille qui suit la
 * fenêtre, et agrandir la fenêtre agrandit l'image sans changer ce que le joueur voit.
 *
 * Cette boîte n'a rien de commun avec celle de la toile 2D : ni la forme de la carte (`usefulHeight`) ni le plafond de
 * hauteur de la 2D (`CANVAS_HEIGHT_CEILING`, garde-fou mémoire des calques cuits) ne la bornent. La toile 2D réduite en
 * mini-carte garde, elle, son propre calcul de taille de dessin.
 */
import { CANVAS_HEIGHT_MIN } from '../hooks/useReplayView'

/** Les proportions de la boîte : largeur sur hauteur. */
export const STAGE_ASPECT = 16 / 9
const ASPECT_W = 16
const ASPECT_H = 9

/** La boîte de la scène en px CSS. `width` vaut 0 tant que la largeur offerte n'est pas mesurée (l'écran pose alors 100 %). */
export interface StageBox {
  width: number
  height: number
}

/**
 * fitStageBox rend la plus grande boîte 16:9 qui tienne dans la largeur et la hauteur libre offertes :
 * `height = min(hauteur libre, largeur x 9/16)`, `width = height x 16/9`. La boîte est centrée par l'appelant.
 *
 * LE PLANCHER (`CANVAS_HEIGHT_MIN`) porte sur la hauteur libre, comme pour la 2D : sous ce seuil la boîte ne rétrécit
 * plus et la page défile, car une scène plus basse ne se lit pas. La largeur offerte, elle, reste une borne dure : sur un
 * écran étroit la boîte est plus basse que le plancher plutôt que de déborder.
 */
export function fitStageBox(offeredWidth: number, freeHeight: number): StageBox {
  const room = Math.max(Math.floor(freeHeight), CANVAS_HEIGHT_MIN)
  const width = Math.max(Math.floor(offeredWidth), 0)
  if (width === 0) return { width: 0, height: room }
  const height = Math.min(room, Math.floor((width * ASPECT_H) / ASPECT_W))
  return { width: Math.min(width, Math.floor((height * ASPECT_W) / ASPECT_H)), height }
}
