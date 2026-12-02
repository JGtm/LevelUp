/**
 * clipSelectionStore — LA SÉLECTION DES MOMENTS À METTRE EN CLIP, une seule pour les deux endroits (l'onglet « Temps
 * forts » de Médias et la section de la page du match) : un moment coché dans l'un se retrouve coché dans l'autre. Elle
 * vit en mémoire, le temps de la visite : une sélection oubliée d'un jour à l'autre génèrerait des clips que
 * l'utilisateur ne se rappelle pas avoir demandés.
 */
import { create } from 'zustand'

/** Un moment coché : sa clé (`momentKey`), son match, son identité et la durée proposée pour son clip. */
export interface PickedMoment {
  key: string
  matchId: string
  momentId: string
  durationS: number
}

interface ClipSelectionState {
  picked: Record<string, PickedMoment>
  /** Coche ou décoche un moment. */
  toggle: (moment: PickedMoment) => void
  /** Coche (`on`) ou décoche tous les moments donnés. */
  setMany: (moments: readonly PickedMoment[], on: boolean) => void
  /** Retire les moments demandés de la sélection (clés). */
  remove: (keys: readonly string[]) => void
  clear: () => void
}

export const useClipSelectionStore = create<ClipSelectionState>()((set) => ({
  picked: {},
  toggle: (moment) =>
    set((s) => {
      const next = { ...s.picked }
      if (next[moment.key]) delete next[moment.key]
      else next[moment.key] = moment
      return { picked: next }
    }),
  setMany: (moments, on) =>
    set((s) => {
      const next = { ...s.picked }
      for (const m of moments) {
        if (on) next[m.key] = m
        else delete next[m.key]
      }
      return { picked: next }
    }),
  remove: (keys) =>
    set((s) => {
      const next = { ...s.picked }
      for (const k of keys) delete next[k]
      return { picked: next }
    }),
  clear: () => set({ picked: {} }),
}))
