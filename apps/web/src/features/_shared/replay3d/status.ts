/**
 * Le réglage « Rejeu 3D » et l'état de l'installation du jeu (GET /settings/replay-3d), lus par l'onglet Jeux
 * des réglages et par la page de rejeu, qui n'ont pas le droit de s'importer l'un l'autre. La route n'est lue
 * que sous la capacité de déploiement `can_use_game_install` (`enabled`).
 */
import { useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'

/**
 * Réponse de GET /settings/replay-3d. Écrit à la main : la route n'est montée que sous la capacité du bureau et
 * n'entre pas dans le contrat généré (liste MANUAL_CAPABILITY_TYPES de lib/api/response-types.guard.test.ts). Les
 * noms suivent `domain/settings_replay_3d.go`.
 */
export interface Replay3DStatus {
  /** État du rejeu 3D : question pas encore posée, refusée, ou activée. */
  etat: 'non_demande' | 'refuse' | 'actif'
  /** Dossier deploy de l'installation de Halo Infinite (chemin absolu) ; vide tant qu'aucune n'est choisie. */
  deploy: string
  /** Dossier des fichiers 3D (chemin absolu). Vide = emplacement par défaut. */
  dossier: string
  /** Emplacement des fichiers 3D quand le réglage est vide. */
  dossier_defaut: string
  /** Vrai quand le dossier du jeu enregistré existe et contient les cartes de Halo Infinite. */
  jeu_trouve: boolean
  /** Prépare d'elle-même la 3D des autres matchs des 30 derniers jours d'une carte déjà préparée. */
  meme_carte_auto: boolean
  /** Plafond du cache des fichiers 3D, en octets (20 Go par défaut, 1 Go au minimum). */
  plafond_cache: number
  /** Vrai quand la scène 3D est compilée dans ce serveur. */
  scene_compilee: boolean
}

/** Lecture du réglage ; ne part que sous la capacité (`enabled`). */
export function useReplay3DStatus(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.replay3d,
    queryFn: () => api.get<Replay3DStatus>('/settings/replay-3d'),
    enabled,
    staleTime: 30 * 1000,
  })
}
