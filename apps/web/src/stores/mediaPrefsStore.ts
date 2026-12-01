/**
 * mediaPrefsStore — choix de filtrage de la page Médias, retenus d'une visite à
 * l'autre (localStorage, portée GLOBALE : présentation, pas donnée de joueur).
 *
 * Retenus : auteurs, type, tri, regroupement, « aimés ». Carte, mode, liste de
 * lecture et « sans match » restent propres à la visite : retenus, ils masqueraient
 * des médias sans que l'on s'en souvienne.
 *
 * `authorSlugs` distingue trois états :
 *  - `null`   : jamais choisi -> la page applique son défaut « mes médias » ;
 *  - `[]`     : tous les auteurs ;
 *  - une liste de slugs : sélection explicite (filtrée à l'usage sur les auteurs
 *    disponibles de la page, voir `features/media/mediaAuthors.logic.ts`).
 */
import { create } from 'zustand'
import { persist } from 'zustand/middleware'

export interface MediaPrefsValues {
  authorSlugs: string[] | null
  kindFilter: string
  sortKey: string
  groupBy: string
  likedOnly: boolean
}

interface MediaPrefsState extends MediaPrefsValues {
  setAuthorSlugs: (slugs: string[]) => void
  setKindFilter: (kind: string) => void
  setSortKey: (sort: string) => void
  setGroupBy: (groupBy: string) => void
  setLikedOnly: (likedOnly: boolean) => void
}

export const MEDIA_PREFS_DEFAULTS: MediaPrefsValues = {
  authorSlugs: null,
  kindFilter: '',
  sortKey: 'date_desc',
  groupBy: '',
  likedOnly: false,
}

/**
 * migrateMediaPrefs — normalise l'état persisté (exportée pour test). Toute
 * valeur absente ou d'un type inattendu retombe sur son défaut : un état
 * corrompu ne doit jamais empêcher la page de s'ouvrir.
 */
export function migrateMediaPrefs(persisted: unknown): MediaPrefsValues {
  const raw = (persisted && typeof persisted === 'object' ? persisted : {}) as Record<string, unknown>
  const authors = raw.authorSlugs
  return {
    authorSlugs:
      Array.isArray(authors) && authors.every((s) => typeof s === 'string')
        ? (authors as string[])
        : MEDIA_PREFS_DEFAULTS.authorSlugs,
    kindFilter: typeof raw.kindFilter === 'string' ? raw.kindFilter : MEDIA_PREFS_DEFAULTS.kindFilter,
    sortKey: typeof raw.sortKey === 'string' && raw.sortKey ? raw.sortKey : MEDIA_PREFS_DEFAULTS.sortKey,
    groupBy: typeof raw.groupBy === 'string' ? raw.groupBy : MEDIA_PREFS_DEFAULTS.groupBy,
    likedOnly: typeof raw.likedOnly === 'boolean' ? raw.likedOnly : MEDIA_PREFS_DEFAULTS.likedOnly,
  }
}

export const useMediaPrefsStore = create<MediaPrefsState>()(
  persist(
    (set) => ({
      ...MEDIA_PREFS_DEFAULTS,
      setAuthorSlugs: (authorSlugs) => set({ authorSlugs }),
      setKindFilter: (kindFilter) => set({ kindFilter }),
      setSortKey: (sortKey) => set({ sortKey }),
      setGroupBy: (groupBy) => set({ groupBy }),
      setLikedOnly: (likedOnly) => set({ likedOnly }),
    }),
    {
      name: 'levelup-media-prefs',
      version: 1,
      partialize: (s): MediaPrefsValues => ({
        authorSlugs: s.authorSlugs,
        kindFilter: s.kindFilter,
        sortKey: s.sortKey,
        groupBy: s.groupBy,
        likedOnly: s.likedOnly,
      }),
      migrate: (persisted) => migrateMediaPrefs(persisted),
    },
  ),
)
