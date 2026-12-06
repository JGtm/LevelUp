/** Fixture de l'état d'ensemble de la préparation 3D du poste (GET /desktop/replay-3d/state). */
import type {
  Replay3DJobActive,
  Replay3DJobDone,
  Replay3DJobFailed,
  Replay3DJobQueued,
} from '@/features/_shared/replay3d/desktop'

/** L'état d'ensemble de la préparation 3D d'un poste sans fichier 3D : rien en file, rien d'occupé. */
export const replay3dDesktopFixture = {
  libraries: { state: 'absent' as string, message: '' },
  queue_length: 0,
  maps: [] as { map_key: string }[],
  maps_bytes: 0,
  textures_bytes: 0,
  over_cap_bytes: 0,
  libraries_bytes: 0,
  cap_bytes: 20 * 2 ** 30,
  free_bytes: 100 * 2 ** 30,
  active: undefined as Replay3DJobActive | undefined,
  queue: [] as Replay3DJobQueued[],
  failures: [] as Replay3DJobFailed[],
  failures_total: 0,
  ready_total: 0,
  recent: [] as Replay3DJobDone[],
  format_notice: undefined as string | undefined,
}
