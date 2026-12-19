/**
 * filterLink — encodage du contexte de filtre pour le paramètre `?f=`.
 *
 * Source UNIQUE de l'encodage `?f=` (enveloppe v2 `{ t: titleSlug, c: ctx }`,
 * `btoa(encodeURIComponent(JSON.stringify(...)))`) : `createFilterStore.encodeToUrl`
 * consomme le même `encodeFilterContextParam` — pas de duplication de format.
 *
 * NB : `?f=` n'est décodé qu'au rehydrate du store (fresh-load, cf.
 * `createFilterStore.onRehydrateStorage` → `decodeFromUrl`).
 */
import type { FilterContextInput } from '@/lib/api/types'
import { DEFAULT_TITLE_SLUG } from '@/lib/staticAssets'

/**
 * Encode l'enveloppe v2 `{ t, c }` en chaîne base64 pour `?f=`. Point unique de
 * vérité du format (partagé avec createFilterStore).
 */
export function encodeFilterContextParam(titleSlug: string, ctx: FilterContextInput): string {
  const payload = { t: titleSlug || DEFAULT_TITLE_SLUG, c: ctx }
  return btoa(encodeURIComponent(JSON.stringify(payload)))
}

/** Fenêtre « la journée du record » (UTC) à partir d'un timestamp ISO. */
export function dayWindowUTC(iso: string): { start: string; end: string } {
  const day = new Date(iso).toISOString().slice(0, 10)
  return { start: day, end: day }
}
