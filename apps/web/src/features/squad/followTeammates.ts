/**
 * followTeammates — suivre des coéquipiers depuis l'Escouade : leur profil est créé (POST /setup/players),
 * puis le serveur lance la synchronisation. Le joueur courant de la session ne change pas.
 */
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import type { CreatePlayerProfileRequest, CreatePlayerProfileResponse, HistoryLimit } from '@/lib/api/types'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

export interface TeammateToFollow {
  gamertag: string
  xuid: string
}

interface FollowOutcome {
  followed: string[]
  failed: string[]
}

/**
 * Crée les profils l'un après l'autre (un seul fichier de profils côté serveur). Un refus n'arrête pas
 * les suivants : le résultat nomme les joueurs suivis et ceux qui ne le sont pas.
 */
export function useFollowTeammates() {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async ({ players, limit }: { players: TeammateToFollow[]; limit: HistoryLimit }) => {
      const outcome: FollowOutcome = { followed: [], failed: [] }
      for (const { gamertag, xuid } of players) {
        const body: CreatePlayerProfileRequest = {
          gamertag,
          xuid,
          // L'identité n'est pas celle de la session : le mode « xbox » la refuserait.
          profile_mode: 'azure_manual',
          title_slug: titleSlug,
          history_limit: limit,
          keep_current_player: true,
        }
        try {
          await api.post<CreatePlayerProfileResponse>('/setup/players', body)
          outcome.followed.push(gamertag)
        } catch (err) {
          console.warn('[squad] suivi du coéquipier refusé', gamertag, err)
          outcome.failed.push(gamertag)
        }
      }
      return outcome
    },
    onSuccess: ({ followed }) => {
      if (followed.length === 0) return
      void queryClient.invalidateQueries({ queryKey: queryKeys.bootstrap })
      void queryClient.invalidateQueries({ queryKey: queryKeys.teammatesAll })
    },
  })
}
