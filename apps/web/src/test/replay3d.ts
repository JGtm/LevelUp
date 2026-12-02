/**
 * Faux serveur du réglage « Rejeu 3D » pour les tests : GET /settings/replay-3d rend un état tenu en mémoire,
 * PATCH /settings avec une clé `replay_3d` le modifie (ou refuse, au choix du test) et POST
 * /desktop/game-install/search rend les candidats donnés. Les corps reçus sont gardés dans l'ordre.
 */
import { http, HttpResponse } from 'msw'
import { replay3dFixture } from './handlers'
import { replay3dDesktopFixture } from './replay3dDesktopFixture'
import { server } from './setup'

const API = '/api/v1'

export interface Replay3DServer {
  /** L'état servi par GET /settings/replay-3d. */
  state: typeof replay3dFixture
  /** Les écritures `replay_3d` reçues du PATCH /settings. */
  patches: Record<string, unknown>[]
  /** Les boutiques cherchées. */
  searches: string[]
  /** L'état d'ensemble de la préparation 3D servi par GET /desktop/replay-3d/state. */
  desktop: typeof replay3dDesktopFixture
  /** Les purges reçues de POST /desktop/replay-3d/purge, dans l'ordre. */
  purges: Record<string, unknown>[]
  /** Les commandes des tâches reçues de POST /desktop/replay-3d/jobs/<route>, dans l'ordre. */
  jobCommands: { route: string; body: unknown }[]
}

interface Options {
  state?: Partial<typeof replay3dFixture>
  /** Candidats rendus par boutique ; absent = liste vide. */
  candidates?: Record<string, string[]>
  /** L'état d'ensemble de la préparation 3D du poste. */
  desktop?: Partial<typeof replay3dDesktopFixture>
  /** Refus rendu par le PATCH au lieu d'écrire. */
  refusal?: { status: number; code: string; message: string }
  /** Refus rendu par la purge au lieu de supprimer (une préparation tourne : 409). */
  purgeRefusal?: { status: number; code: string; message: string }
}

export function serveReplay3D(options: Options = {}): Replay3DServer {
  const fake: Replay3DServer = {
    state: { ...replay3dFixture, ...options.state },
    patches: [],
    searches: [],
    desktop: { ...replay3dDesktopFixture, ...options.desktop },
    purges: [],
    jobCommands: [],
  }
  server.use(
    http.get(`${API}/settings/replay-3d`, () => HttpResponse.json(fake.state)),
    http.get(`${API}/desktop/replay-3d/state`, () => HttpResponse.json(fake.desktop)),
    http.post(`${API}/desktop/replay-3d/purge`, async ({ request }) => {
      const body = (await request.json()) as Record<string, unknown>
      fake.purges.push(body)
      if (options.purgeRefusal) return HttpResponse.json(options.purgeRefusal, { status: options.purgeRefusal.status })
      const key = body.map_key
      const gone = fake.desktop.maps.filter((m) => m.map_key === key || key === undefined)
      fake.desktop = { ...fake.desktop, maps: fake.desktop.maps.filter((m) => !gone.includes(m)) }
      return HttpResponse.json({ message: 'Place libérée.' })
    }),
    http.post(`${API}/desktop/replay-3d/jobs/:route`, async ({ params, request }) => {
      const text = await request.text()
      fake.jobCommands.push({ route: String(params.route), body: text ? JSON.parse(text) : undefined })
      return HttpResponse.json(fake.desktop)
    }),
    http.patch(`${API}/settings`, async ({ request }) => {
      const body = (await request.json()) as { replay_3d?: Record<string, unknown> }
      if (options.refusal) {
        return HttpResponse.json(options.refusal, { status: options.refusal.status })
      }
      if (body.replay_3d) {
        fake.patches.push(body.replay_3d)
        fake.state = { ...fake.state, ...body.replay_3d } as typeof replay3dFixture
        if (typeof body.replay_3d.deploy === 'string') fake.state.jeu_trouve = body.replay_3d.deploy !== ''
      }
      return HttpResponse.json({ lang: 'fr' })
    }),
    http.post(`${API}/desktop/game-install/search`, async ({ request }) => {
      const { store } = (await request.json()) as { store: string }
      fake.searches.push(store)
      return HttpResponse.json({ store, candidates: options.candidates?.[store] ?? [] })
    }),
  )
  return fake
}
