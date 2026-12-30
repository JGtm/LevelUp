/**
 * Logique pure du réglage « Rejeu 3D » : quand la question de l'installation se pose, conversion du plafond
 * entre octets et gibioctets (le serveur compte des multiples de 2^30, que les systèmes de fichiers affichent
 * comme des « Go »), et lecture de la saisie du plafond.
 */
import { intlLocale } from '@/lib/formatters/intlLocale'
import type { Locale } from '@/lib/i18n/locale'
import type { Replay3DDesktopState } from '@/features/_shared/replay3d/desktop'

import type { Replay3DStatus } from './replay3dQueries'
import type { Replay3DText } from './replay3dText'

const BYTES_PER_GIB = 2 ** 30

/** Plafond le plus bas que le serveur accepte, en Go. */
const MIN_CACHE_CAP_GIB = 1

/** La question « Où est installé Halo Infinite ? » est due tant que l'utilisateur n'y a pas répondu. */
export function isQuestionPending(status: Pick<Replay3DStatus, 'etat'> | undefined): boolean {
  return status?.etat === 'non_demande'
}

/** Le rejeu 3D est activé. */
export function isActive(status: Pick<Replay3DStatus, 'etat'> | undefined): boolean {
  return status?.etat === 'actif'
}

/** Octets -> Go, arrondis au dixième pour l'affichage d'un champ de saisie. */
export function bytesToGiB(bytes: number): number {
  return Math.round((bytes / BYTES_PER_GIB) * 10) / 10
}

/** Go -> octets entiers. */
export function gibToBytes(gib: number): number {
  return Math.round(gib * BYTES_PER_GIB)
}

/**
 * Lit la saisie d'un plafond en Go (virgule ou point décimal). `null` quand elle n'est pas un nombre
 * supérieur ou égal au minimum accepté.
 */
export function parseCapGiB(raw: string): number | null {
  const n = Number(raw.trim().replace(',', '.'))
  if (!Number.isFinite(n) || n < MIN_CACHE_CAP_GIB) return null
  return n
}

/** Y a-t-il quelque chose à mesurer : une carte, un calque ou des éléments communs construits. */
export function hasFiles(state: Replay3DDesktopState | undefined): state is Replay3DDesktopState {
  return !!state && (state.maps.length > 0 || state.libraries_bytes > 0 || state.maps_bytes > 0)
}

/** « 12,5 Go » : les octets en gibioctets, l'unité de la langue. */
export function sizeLabel(bytes: number, t: Replay3DText, locale: Locale): string {
  return `${bytesToGiB(bytes).toLocaleString(intlLocale(locale))} ${t.capUnit}`
}
