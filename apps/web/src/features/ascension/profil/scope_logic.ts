/**
 * Logique pure du périmètre de matchs de l'onglet Profil (Tout, Classé, Hors classé) : clé portée par
 * l'adresse, et état de chaque choix du sélecteur d'après les comptes servis par le serveur.
 */
import type { AscensionScopeCounts } from '../types'

export const SCOPE_KEYS = ['all', 'ranked', 'social'] as const
export type ScopeKey = (typeof SCOPE_KEYS)[number]
export const DEFAULT_SCOPE: ScopeKey = 'all'

/** Sous ce nombre de matchs, le profil du périmètre est « en construction » (seuil du serveur). */
export const SCOPE_MIN_MATCHES = 30

/** Le périmètre porté par l'adresse ; absent ou inconnu, tous les matchs. */
export function resolveScope(raw: unknown): ScopeKey {
  return SCOPE_KEYS.find((k) => k === raw) ?? DEFAULT_SCOPE
}

export interface ScopeOption {
  key: ScopeKey
  /** Matchs que retiendrait le profil de ce périmètre ; absent tant que la réponse n'est pas là. */
  matches: number | null
  /** Un périmètre sans aucun match n'est pas sélectionnable. */
  disabled: boolean
  /** Sélectionnable mais sous le seuil : le profil serait en construction. */
  building: boolean
}

/** Un état par périmètre, dans l'ordre du sélecteur. Sans comptes, aucun choix n'est grisé. */
export function buildScopeOptions(counts: AscensionScopeCounts | undefined): ScopeOption[] {
  return SCOPE_KEYS.map((key) => {
    const matches = counts ? counts[key] : null
    return {
      key,
      matches,
      disabled: matches === 0,
      building: matches != null && matches > 0 && matches < SCOPE_MIN_MATCHES,
    }
  })
}
