/**
 * flushNames.ts — LA FIN D'UNE IMAGE POUR UN TEST DE PIONS : les calques des pions et des véhicules ne dessinent plus
 * les noms eux-mêmes, ils les déposent sur la planche des écrits (`layers/writingBoard`) que le calque « noms » résout et
 * écrit. Un test qui peint un calque de pions seul appelle cette fonction après lui pour lire les noms émis.
 */
import { drawWrittenNames, solveWritings, writingsOf } from '../layers/writingBoard'

/** Résout la planche du contexte (sans bulle ni frag) et écrit les noms déposés. */
export function flushNames(ctx: Parameters<typeof solveWritings>[0], size: { width: number; height: number }, k = 1): void {
  const layout = solveWritings(ctx, writingsOf(ctx), { width: size.width, height: size.height, k }, { bubbles: [], focus: null })
  drawWrittenNames(ctx, layout)
}
