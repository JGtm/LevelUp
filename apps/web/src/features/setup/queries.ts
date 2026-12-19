/**
 * Queries TanStack Query — Setup (Slice 1).
 *
 * Note : useSettings et useUpdateSettings ont été déplacés dans
 * features/settings/queries.ts (Sprint 51).
 */
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api/client'
import { queryKeys } from '@/lib/query/keys'
import type { Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'
import type {
  DeviceFlowStartResponse,
  DeviceFlowStatusResponse,
  CreatePlayerProfileRequest,
  CreatePlayerProfileResponse,
  SmokeTestStartRequest,
  AsyncJobStatus,
  InitialSyncStartRequest,
  SessionContextResponse,
} from '@/lib/api/types'

// useSetupStatus() supprimé (sprint 29) : GET /setup/status est un artefact mort.
// Utiliser BootstrapResponse.setup_state à la place.

export function useStartDeviceFlow() {
  return useMutation({
    mutationFn: () => api.post<DeviceFlowStartResponse>('/auth/device-flow/start', {}),
  })
}

/**
 * Réponse de GET /auth/xbox/login (profil desktop, capacité `can_login_via_browser`) : la route est
 * montée à la main, hors du contrat OpenAPI, donc son type vit ici.
 */
export interface BrowserLoginStartResponse {
  attempt_id: string
  /** Adresse Microsoft à ouvrir dans le navigateur par défaut (jamais dans la fenêtre de l'app). */
  authorize_url: string
  /** Durée de validité de la tentative, en secondes. */
  expires_in: number
  poll_interval_sec: number
}

/** Ouvre une tentative de connexion par le navigateur ; son état se sonde comme celui du code d'appareil. */
export function useStartBrowserLogin() {
  return useMutation({
    mutationFn: () => api.get<BrowserLoginStartResponse>('/auth/xbox/login'),
  })
}

/** Intervalle de sondage d'une tentative de connexion (ms). */
const DEVICE_FLOW_POLL_MS = 5_000

/**
 * Vrai quand la tentative a abouti. Au succès le serveur fait tourner la session : toute
 * requête suivante sur l'ancienne tentative peut répondre 404 attempt_not_found, ce qui
 * n'est plus un signe de tentative perdue.
 */
export function isDeviceFlowSucceeded(status: string | null | undefined): boolean {
  return status === 'authorized' || status === 'provisioned'
}

export function useDeviceFlowStatus(attemptId: string, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.deviceFlow(attemptId),
    queryFn: () => api.get<DeviceFlowStatusResponse>(`/auth/device-flow/${attemptId}`),
    enabled: enabled && !!attemptId,
    // Le sondage s'arrête une fois la tentative aboutie (voir isDeviceFlowSucceeded).
    refetchInterval: (query) =>
      isDeviceFlowSucceeded(query.state.data?.status) ? false : DEVICE_FLOW_POLL_MS,
    staleTime: 0,
    // Polling : ne pas réessayer un 404 (attempt_not_found, ex. tentative balayée
    // ou backend redémarré). L'erreur doit remonter vite pour que l'onboarding
    // relance proprement un nouveau flow (cf. StepDeviceCode / XboxLoginPage).
    retry: false,
  })
}

export function useCreatePlayer() {
  return useMutation({
    mutationFn: (req: CreatePlayerProfileRequest) =>
      api.post<CreatePlayerProfileResponse>('/setup/players', req),
  })
}

export function useStartSmokeTest() {
  return useMutation({
    mutationFn: (req: SmokeTestStartRequest) =>
      api.post<AsyncJobStatus>('/setup/smoke-test', req),
  })
}

export function useStartInitialSync() {
  return useMutation({
    mutationFn: (req: InitialSyncStartRequest) =>
      api.post<AsyncJobStatus>('/sync/initial', req),
  })
}

export function useStartDeltaSync() {
  return useMutation({
    mutationFn: (playerSlug: string) =>
      api.post<AsyncJobStatus>(`/players/${playerSlug}/sync`, {}),
  })
}

export function useStartSyncAll() {
  return useMutation({
    mutationFn: () => api.post<AsyncJobStatus>('/sync/all', {}),
  })
}

export function useJobStatus(jobId: string, enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.job(jobId),
    queryFn: () => api.get<AsyncJobStatus>(`/jobs/${jobId}`),
    enabled: enabled && !!jobId,
    refetchInterval: (query) => {
      const status = query.state.data?.status
      if (status === 'succeeded' || status === 'failed' || status === 'cancelled' || status === 'interrupted') return false
      return 3_000
    },
    staleTime: 0,
  })
}

/**
 * Langue d'un compte (POST /session/context) : instance à comptes, où la langue de l'instance n'est
 * pas celle de l'invité. Au succès l'écran prend la langue et relit les réponses localisées, comme
 * `useUpdateSettings` ; un refus est journalisé et ne bloque pas l'assistant (la langue de l'écran
 * reste celle d'avant).
 */
export function useSetAccountLocale() {
  const qc = useQueryClient()
  const setLocale = useAppShellStore((s) => s.setLocale)
  return useMutation({
    mutationFn: (locale: Locale) => api.post<SessionContextResponse>('/session/context', { locale }),
    onSuccess: (_data, locale) => {
      setLocale(locale)
      void qc.invalidateQueries()
    },
    onError: (err) => {
      console.warn('[setup] langue du compte non enregistrée', err)
    },
  })
}
