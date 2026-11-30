/** Fixture de l'état d'ensemble de la préparation 3D du poste (GET /desktop/replay-3d/state). */
/** L'état d'ensemble de la préparation 3D d'un poste sans fichier 3D : rien en file, rien d'occupé. */
export const replay3dDesktopFixture = {
  enabled: true,
  libraries: { state: 'absent' as string, progress: 0, message: '' },
  queue_length: 0,
  waiting_for_game: false,
  queue: [] as { title_slug: string; match_id: string; quality: string; position: number; requested: boolean; active: boolean }[],
  maps: [] as { map_key: string; name: string; bytes: number; last_opened?: string }[],
  maps_bytes: 0,
  over_cap_bytes: 0,
  libraries_bytes: 0,
  cap_bytes: 20 * 2 ** 30,
  free_bytes: 100 * 2 ** 30,
  min_free_bytes: 10 * 2 ** 30,
}
