/**
 * useReliefSurface — L'IMAGE QUE LE RELIEF POSE À LA PLACE DU FOND DE BASE, peinte une seule fois par changement réel.
 *
 * LA SURFACE NE SE PEINT QUE POUR UNE FRAME DONT LA COUPE CORRESPOND à celle qui est demandée : quand la coupe change,
 * la frame encore en place est celle de l'ancienne coupe, et la peindre ferait une seconde peinture (fausse) avant celle
 * de la bonne frame. Pendant que la bonne frame se calcule, la surface précédente reste posée, comme le curseur qui
 * glisse ne clignote pas : le fond non modulé n'apparaît jamais entre deux coupes.
 *
 * La surface retenue ne vaut que pour la source de fichiers qui l'a produite : une autre carte ne montre jamais celle
 * de la précédente.
 *
 * `pending` DIT QUE LA SURFACE EST EN RETARD : une surface est voulue et celle qui est posée n'est pas encore celle de la demande (la
 * frame de la bonne coupe se calcule, le fond de base se décode, le relief se charge). L'appelant peut atténuer le plan et le dire.
 */
import { useMemo, useState } from 'react'

import type { ReliefFrame } from './relief'
import { ReliefCanvases } from './relief/reliefBackground'
import type { ReliefFilesSource } from './reliefQueries'

/**
 * L'image que le relief pose à la place du fond de base. `image` est un canvas RÉUTILISÉ d'une frame à l'autre (un curseur
 * qui glisse n'alloue pas 11 Mo par pas) : c'est `frame` qui change quand ses pixels changent, pour qui doit les recopier.
 */
export interface ReliefSurface {
  image: HTMLCanvasElement
  frame: ReliefFrame
}

export interface ReliefSurfaceInput {
  /** Où le relief se lit : désigne la carte dont la surface retenue vaut. */
  source: ReliefFilesSource | null
  /** La dernière frame rendue (`null` avant la première). */
  frame: ReliefFrame | null
  /** Une surface est voulue : le relief teinté est le fond, ou une coupe module le fond de base. */
  wantsSurface: boolean
  /** Le fond posé est le Relief (sinon, le fond de base modulé par la coupe). */
  relief: boolean
  /** La coupe que la frame doit porter : la coupe retenue arrondie au quart d'unité, `null` pour « Tout » ou sans maillage. */
  appliedCut: number | null
  baseImage: CanvasImageSource | null
  baseIsPlan: boolean
}

export interface ReliefSurfaceState {
  surface: ReliefSurface | null
  /** Une surface est voulue et celle qui est posée n'est pas encore celle de la demande. */
  pending: boolean
}

export function useReliefSurface(input: ReliefSurfaceInput): ReliefSurfaceState {
  const { source, frame, wantsSurface, relief, appliedCut, baseImage, baseIsPlan } = input
  const [canvases] = useState(() => new ReliefCanvases())
  const fresh = useMemo<ReliefSurface | null>(() => {
    if (!frame || !wantsSurface || frame.cut !== appliedCut) return null
    let image: HTMLCanvasElement | null = null
    if (relief) image = canvases.reliefImage(frame)
    else if (baseImage) image = canvases.maskedImage(frame, baseImage, baseIsPlan)
    return image ? { image, frame } : null
  }, [frame, wantsSurface, relief, appliedCut, baseImage, baseIsPlan, canvases])

  // Ajusté PENDANT LE RENDU (patron React « état dérivé »), pas dans un effet : un effet laisserait un rendu avec une surface de retard.
  // La surface retenue se renouvelle avec la FRAME qui la porte (un état stable), jamais avec l'identité de l'objet : un appelant dont le
  // fond de base change d'identité à chaque rendu ne ferait que boucler.
  // La carte se reconnaît à l'adresse de ses données (une chaîne), pas à l'identité de `source`.
  const carte = source?.dataPath ?? null
  const [held, setHeld] = useState<{ carte: string | null; surface: ReliefSurface } | null>(null)
  if (fresh !== null && (held === null || held.carte !== carte || held.surface.frame !== fresh.frame)) setHeld({ carte, surface: fresh })
  else if (!wantsSurface && held !== null) setHeld(null)

  if (fresh !== null) return { surface: fresh, pending: false }
  return { surface: wantsSurface && held !== null && held.carte === carte ? held.surface : null, pending: wantsSurface }
}
