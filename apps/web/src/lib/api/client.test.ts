/**
 * Non-régression fuite directionnelle inter-titres (PLAN_TITLE_HEADER_LEAK_2026-07),
 * dans les DEUX sens :
 *  - APRÈS hydratation, le client DOIT affirmer le titre courant sur CHAQUE requête
 *    via X-LevelUp-Title, y compris le défaut halo_infinite. Sans header, le backend
 *    retombe sur la session serveur (partagée entre onglets) → une session périmée
 *    sur un autre titre fait fuiter ses données sur le titre affiché (fuite
 *    H5→Infinite).
 *  - AVANT hydratation (slug null), le client NE DOIT PAS envoyer de header : une
 *    requête title-scoped partie avant le bootstrap forcerait sinon halo_infinite et
 *    écraserait une session halo_5 sous une clé de cache sans titre (fuite inverse
 *    Infinite→session).
 * resolveTitleSlug côté backend : header > session > défaut.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, API_BASE_URL, fetchOrNetworkFailure, NetworkFailure, setApiTitleSlug, TITLE_MISMATCH_CODE } from './client'
import { classifyApiError } from './dbBusy'

describe('api client — header X-LevelUp-Title', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    // État module partagé entre tests : ramener le client à l'état de boot
    // (slug null → aucun header, session serveur autoritaire) avant chaque test.
    setApiTitleSlug(null)
    // Court-circuite MSW (le fetch patché) : on n'observe que les headers sortants.
    fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({}), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )
  })

  afterEach(() => {
    fetchSpy.mockRestore() // rend la main au fetch patché par MSW
    setApiTitleSlug(null) // ramène le client à l'état de boot (état module partagé)
  })

  /** Headers de la dernière requête fetch, normalisés (accès insensible à la casse). */
  function lastRequestHeaders(): Headers {
    const calls = fetchSpy.mock.calls
    expect(calls.length).toBeGreaterThan(0)
    const init = calls[calls.length - 1][1] as RequestInit
    return new Headers(init.headers)
  }

  it('avant toute hydratation (slug null), aucune requête ne porte X-LevelUp-Title', async () => {
    // État de boot (setApiTitleSlug(null) en beforeEach) : la session serveur reste
    // autoritaire, aucun header ne doit partir (fuite inverse Infinite→session).
    await api.get('/home')
    expect(lastRequestHeaders().has('X-LevelUp-Title')).toBe(false)
  })

  it('affirme halo_infinite (titre par défaut) — cœur de la non-régression', async () => {
    setApiTitleSlug('halo_infinite')
    await api.get('/home')
    expect(lastRequestHeaders().get('X-LevelUp-Title')).toBe('halo_infinite')
  })

  it('affirme halo_5 (titre non-défaut) — comportement inchangé', async () => {
    setApiTitleSlug('halo_5')
    await api.get('/home')
    expect(lastRequestHeaders().get('X-LevelUp-Title')).toBe('halo_5')
  })
})

/**
 * Garde anti-fuite cross-titre V72-29 (défense en profondeur décisive) : le serveur
 * échoie le titre résolu dans X-LevelUp-Title-Resolved ; le client REJETTE toute
 * réponse dont ce titre diverge du titre qu'il considère actif. Une réponse d'un autre
 * titre (course de bascule) est ainsi jetée AVANT d'entrer dans le cache TanStack.
 */
describe('api client — garde anti-fuite cross-titre (X-LevelUp-Title-Resolved)', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>

  function mockResolved(resolved: string | null, body: unknown = {}): void {
    const headers: Record<string, string> = { 'Content-Type': 'application/json' }
    if (resolved !== null) headers['X-LevelUp-Title-Resolved'] = resolved
    fetchSpy.mockResolvedValue(
      new Response(JSON.stringify(body), { status: 200, headers }),
    )
  }

  beforeEach(() => {
    setApiTitleSlug(null)
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    fetchSpy = vi.spyOn(globalThis, 'fetch')
  })

  afterEach(() => {
    vi.restoreAllMocks()
    setApiTitleSlug(null)
  })

  it('REJETTE (title_mismatch) une réponse dont le titre résolu diverge du titre actif', async () => {
    setApiTitleSlug('halo_infinite')
    mockResolved('halo_5', { leaked: true })
    await expect(api.get('/players/p/pages/home')).rejects.toMatchObject({
      code: TITLE_MISMATCH_CODE,
    })
  })

  it('ACCEPTE une réponse dont le titre résolu correspond au titre actif', async () => {
    setApiTitleSlug('halo_infinite')
    mockResolved('halo_infinite', { ok: true })
    await expect(api.get('/players/p/pages/home')).resolves.toEqual({ ok: true })
  })

  it("n'applique PAS la garde sans header envoyé (page agnostique au boot, session autoritaire)", async () => {
    // slug null → aucun header X-LevelUp-Title : la session serveur fait autorité, on
    // ne rejette pas même si l'écho diverge (flux CLI / SSO / boot non gardés).
    mockResolved('halo_5', { ok: true })
    await expect(api.get('/home')).resolves.toEqual({ ok: true })
  })

  it("n'applique PAS la garde si le serveur n'échoie aucun titre (rétro-compat)", async () => {
    setApiTitleSlug('halo_infinite')
    mockResolved(null, { ok: true })
    await expect(api.get('/players/p/pages/home')).resolves.toEqual({ ok: true })
  })
})

/**
 * LA course elle-même (contre-revue V72) : le titre bascule PENDANT le vol de la
 * requête et le serveur échoie EXACTEMENT le titre envoyé (comportement réel :
 * resolveTitleSlug honore le header). Sans ce test, une régression vers la
 * comparaison au header FIGÉ (`resolved === sentTitle`, toujours vrai) resterait
 * VERTE : les 4 cas ci-dessus ne comparent qu'un titre statique, jamais un titre
 * qui change entre l'envoi et la réception.
 */
describe('api client — course de bascule PENDANT le vol (titre actif ≠ titre envoyé)', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>
  let warnSpy: ReturnType<typeof vi.spyOn>

  /**
   * Réponse dont l'écho VAUT le titre porté par la requête (serveur honorant le
   * header), résolue seulement après avoir exécuté `duringFlight` — qui simule la
   * bascule de titre survenue pendant l'attente réseau.
   */
  function mockEchoWithSwitch(duringFlight?: () => void): void {
    fetchSpy.mockImplementation(async (_url: unknown, init?: RequestInit) => {
      const sent = new Headers(init?.headers).get('X-LevelUp-Title')
      duringFlight?.() // la bascule a lieu AVANT que la réponse ne soit servie
      const headers: Record<string, string> = { 'Content-Type': 'application/json' }
      if (sent) headers['X-LevelUp-Title-Resolved'] = sent
      return new Response(JSON.stringify({ echo: sent }), { status: 200, headers })
    })
  }

  beforeEach(() => {
    setApiTitleSlug(null)
    warnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {})
    fetchSpy = vi.spyOn(globalThis, 'fetch')
  })

  afterEach(() => {
    vi.restoreAllMocks()
    setApiTitleSlug(null)
  })

  it('REJETTE une LECTURE quand le titre bascule pendant le vol (écho = titre envoyé)', async () => {
    setApiTitleSlug('halo_infinite')
    // Pendant l'attente réseau, l'utilisateur bascule sur Halo 5 : la réponse en vol
    // porte encore halo_infinite → elle ne doit PAS entrer dans le cache d'Halo 5.
    mockEchoWithSwitch(() => setApiTitleSlug('halo_5'))

    await expect(api.get('/players/p/pages/home')).rejects.toMatchObject({
      code: TITLE_MISMATCH_CODE,
      details: { resolved: 'halo_infinite', active: 'halo_5', sent: 'halo_infinite' },
    })
  })

  it('ACCEPTE la même lecture SANS bascule pendant le vol (symétrique, anti-faux positif)', async () => {
    setApiTitleSlug('halo_infinite')
    mockEchoWithSwitch() // aucun changement de titre en vol
    await expect(api.get('/players/p/pages/home')).resolves.toEqual({ echo: 'halo_infinite' })
  })

  it('NE REJETTE PAS une MUTATION basculée en vol (écriture déjà appliquée) — warn seulement', async () => {
    setApiTitleSlug('halo_infinite')
    mockEchoWithSwitch(() => setApiTitleSlug('halo_5'))

    // La mutation a réussi côté serveur sur halo_infinite : la rapporter en échec
    // provoquerait un toast trompeur et une re-soumission (double écriture).
    await expect(api.post('/squads', { name: 'x' })).resolves.toEqual({ echo: 'halo_infinite' })
    expect(warnSpy).toHaveBeenCalledWith(
      '[title-guard] mutation appliquée à un autre titre que le titre actif',
      expect.objectContaining({ method: 'POST', resolved: 'halo_infinite', active: 'halo_5' }),
    )
  })

  it('NE REJETTE PAS un DELETE basculé en vol (toutes les méthodes non-lecture)', async () => {
    setApiTitleSlug('halo_infinite')
    mockEchoWithSwitch(() => setApiTitleSlug('halo_5'))
    await expect(api.delete('/squads/1')).resolves.toEqual({ echo: 'halo_infinite' })
  })

  it('NE REJETTE PAS un postForm basculé en vol (upload multipart)', async () => {
    setApiTitleSlug('halo_infinite')
    mockEchoWithSwitch(() => setApiTitleSlug('halo_5'))
    await expect(api.postForm('/media/upload', new FormData())).resolves.toEqual({
      echo: 'halo_infinite',
    })
  })
})

/**
 * Annulation (plan perf 2026-09-23, D3.3) : le `signal` passé par un hook de page
 * (celui de TanStack Query) atteint `fetch`. Sans lui, une requête devenue inutile
 * n'était jamais abandonnée et le serveur calculait jusqu'au bout.
 */
describe('api client — signal d’annulation transmis à fetch', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    setApiTitleSlug(null)
    fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({}), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )
  })

  afterEach(() => {
    fetchSpy.mockRestore()
    setApiTitleSlug(null)
  })

  function lastSignal(): AbortSignal | null | undefined {
    const calls = fetchSpy.mock.calls
    expect(calls.length).toBeGreaterThan(0)
    return (calls[calls.length - 1][1] as RequestInit).signal
  }

  it('get transmet le signal à fetch', async () => {
    const controller = new AbortController()
    await api.get('/players/p/pages/career', undefined, { signal: controller.signal })
    expect(lastSignal()).toBe(controller.signal)
  })

  it('post transmet le signal à fetch', async () => {
    const controller = new AbortController()
    await api.post('/players/p/pages/timeseries', { filters: {} }, undefined, { signal: controller.signal })
    expect(lastSignal()).toBe(controller.signal)
  })

  it('sans option, aucun signal (appels existants inchangés)', async () => {
    await api.get('/home')
    expect(lastSignal()).toBeUndefined()
  })

  it('un signal abandonné pendant le vol rejette la requête (AbortError)', async () => {
    fetchSpy.mockImplementation(
      (_url: unknown, init?: RequestInit) =>
        new Promise<Response>((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () =>
            reject(new DOMException('The operation was aborted.', 'AbortError')),
          )
        }),
    )
    const controller = new AbortController()
    const pending = api.post('/players/p/pages/synthesis', {}, undefined, { signal: controller.signal })
    controller.abort()
    await expect(pending).rejects.toMatchObject({ name: 'AbortError' })
  })
})

/**
 * Ressources hors JSON de l'API (`getText`) et fichiers statiques du site (`getStatic`) : elles
 * passent par le MÊME client que les appels JSON (étape 7.6) — en-têtes de titre et de locale,
 * cookies, erreurs mappées — au lieu d'un `fetch` écrit à la main dans une feature.
 */
describe('api client — getText et getStatic', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    setApiTitleSlug('halo_5')
    fetchSpy = vi.spyOn(globalThis, 'fetch')
  })

  afterEach(() => {
    fetchSpy.mockRestore()
    setApiTitleSlug(null)
  })

  function lastCall(): { url: string; init: RequestInit } {
    const call = fetchSpy.mock.calls[fetchSpy.mock.calls.length - 1]
    return { url: String(call[0]), init: call[1] as RequestInit }
  }

  it('getText lit un corps texte, sous le préfixe de l’API, avec titre, locale, cookies et Accept texte', async () => {
    fetchSpy.mockResolvedValue(new Response('[capabilities]\n', { status: 200, headers: { 'Content-Type': 'text/plain' } }))
    const body = await api.getText('/admin/titles/halo_5/toml-draft')
    expect(body).toBe('[capabilities]\n')
    const { url, init } = lastCall()
    expect(url).toBe(`${API_BASE_URL}/admin/titles/halo_5/toml-draft`)
    expect(init.credentials).toBe('include')
    const headers = new Headers(init.headers)
    expect(headers.get('Accept')).toBe('text/plain')
    expect(headers.get('X-LevelUp-Title')).toBe('halo_5')
    expect(headers.has('X-LevelUp-Locale')).toBe(true)
  })

  it('getText rejette une erreur HTTP par une ApiError', async () => {
    fetchSpy.mockResolvedValue(new Response(JSON.stringify({ code: 'title_not_found', message: 'inconnu' }), { status: 404 }))
    await expect(api.getText('/admin/titles/x/toml-draft')).rejects.toMatchObject({ code: 'title_not_found', status: 404 })
  })

  it('getStatic lit un JSON à la racine du site, SANS le préfixe de l’API', async () => {
    fetchSpy.mockResolvedValue(new Response(JSON.stringify({ emblem_ids: ['a'] }), { status: 200 }))
    const body = await api.getStatic<{ emblem_ids: string[] }>('/titles/halo_5/spartan/spartan-catalog.json')
    expect(body).toEqual({ emblem_ids: ['a'] })
    expect(lastCall().url).toBe('/titles/halo_5/spartan/spartan-catalog.json')
  })

  it('getStatic rejette un fichier absent par une ApiError', async () => {
    fetchSpy.mockResolvedValue(new Response('<html></html>', { status: 404 }))
    await expect(api.getStatic('/titles/halo_5/spartan/absent.json')).rejects.toMatchObject({ status: 404 })
  })
})

describe('api client — putBlob (corps binaire)', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    setApiTitleSlug('halo_infinite')
    fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(null, { status: 204 }))
  })

  afterEach(() => {
    fetchSpy.mockRestore()
    setApiTitleSlug(null)
  })

  it('envoie le blob tel quel, avec son type MIME en Content-Type et les en-têtes de titre et de langue', async () => {
    const image = new Blob(['octets'], { type: 'image/webp' })
    await expect(api.putBlob('/players/jg/matches/m/replay/background.vue3d?width_px=1', image)).resolves.toBeUndefined()
    const [url, init] = fetchSpy.mock.calls[0] as [string, RequestInit]
    expect(url).toBe(`${API_BASE_URL}/players/jg/matches/m/replay/background.vue3d?width_px=1`)
    expect(init.method).toBe('PUT')
    expect(init.body).toBe(image)
    const headers = new Headers(init.headers)
    expect(headers.get('Content-Type')).toBe('image/webp')
    expect(headers.get('X-LevelUp-Title')).toBe('halo_infinite')
    expect(headers.has('X-LevelUp-Locale')).toBe(true)
  })

  it('un refus lève une ApiError avec son code', async () => {
    fetchSpy.mockResolvedValue(
      new Response(JSON.stringify({ code: 'map_vue3d_stale_calibration', message: 'x' }), { status: 409 }),
    )
    await expect(api.putBlob('/x', new Blob(['a'], { type: 'image/png' }))).rejects.toMatchObject({
      status: 409,
      code: 'map_vue3d_stale_calibration',
    })
  })
})

describe('api client — putBlob (type passé par l’appelant)', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    setApiTitleSlug(null)
    fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ ok: true }), { status: 200, headers: { 'Content-Type': 'application/json' } }),
    )
  })

  afterEach(() => {
    fetchSpy.mockRestore()
  })

  it('envoie le fichier tel quel, avec le type donné, sous le préfixe de l’API, cookies inclus', async () => {
    const blob = new Blob(['mp4'])
    await api.putBlob('/desktop/clips/render/j1/video?claim=c', blob, 'video/mp4')
    const [url, init] = fetchSpy.mock.calls[0] as [string, RequestInit]
    expect(url).toBe(`${API_BASE_URL}/desktop/clips/render/j1/video?claim=c`)
    expect(init.method).toBe('PUT')
    expect(init.body).toBe(blob)
    expect(init.credentials).toBe('include')
    expect(new Headers(init.headers).get('content-type')).toBe('video/mp4')
  })

  it('rejette une erreur HTTP par une ApiError', async () => {
    fetchSpy.mockResolvedValue(
      new Response(JSON.stringify({ code: 'clip_claim_lost', message: 'prise perdue' }), { status: 409 }),
    )
    await expect(api.putBlob('/x', new Blob(['a']), 'video/mp4')).rejects.toMatchObject({ code: 'clip_claim_lost', status: 409 })
  })
})

/**
 * Le serveur refuse une période en « AAAA-MM-JJ » (400) : le client est l'unique point où la
 * période du magasin des filtres (préréglage, saisie à la main, saison) devient une date complète.
 */
describe('api client — période envoyée au serveur', () => {
  let fetchSpy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    setApiTitleSlug('halo_infinite')
    fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(new Response(JSON.stringify({}), { status: 200 }))
  })

  afterEach(() => {
    fetchSpy.mockRestore()
    setApiTitleSlug(null)
  })

  it('post convertit period.start_date / end_date en dates complètes', async () => {
    await api.post('/players/jgtm/filters/resolve', {
      filter_mode: 'period',
      period: { start_date: '2026-09-03', end_date: '2026-12-02' },
    })
    const init = fetchSpy.mock.calls[0][1] as RequestInit
    expect(JSON.parse(String(init.body)).period).toEqual({
      start_date: '2026-09-03T00:00:00Z',
      end_date: '2026-12-02T00:00:00Z',
    })
  })
})

describe('api client — échec réseau de fetch', () => {
  afterEach(() => vi.restoreAllMocks())

  it('un rejet TypeError de fetch devient une NetworkFailure, classée passagère', async () => {
    const origine = new TypeError('Failed to fetch')
    vi.spyOn(globalThis, 'fetch').mockRejectedValue(origine)
    const err = await api.get('/x').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(NetworkFailure)
    expect(err).toBeInstanceOf(TypeError)
    expect((err as Error).cause).toBe(origine)
    expect(classifyApiError(err)).toBe('transient')
  })

  it('le fetch hors client (fichier statique, tiers) marque aussi l\'échec réseau et laisse passer l\'annulation', async () => {
    const spy = vi.spyOn(globalThis, 'fetch').mockRejectedValue(new TypeError('Failed to fetch'))
    const err = await fetchOrNetworkFailure('https://exemple.test/a.json').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(NetworkFailure)
    expect(classifyApiError(err)).toBe('transient')
    const abort = new DOMException('aborted', 'AbortError')
    spy.mockRejectedValue(abort)
    expect(await fetchOrNetworkFailure('/x', { signal: new AbortController().signal }).catch((e: unknown) => e)).toBe(abort)
  })

  it('l\'envoi de formulaire marque lui aussi l\'échec réseau', async () => {
    vi.spyOn(globalThis, 'fetch').mockRejectedValue(new TypeError('Load failed'))
    const err = await api.postForm('/x', new FormData()).catch((e: unknown) => e)
    expect(classifyApiError(err)).toBe('transient')
  })

  it('l\'annulation et le délai passent tels quels', async () => {
    const abort = new DOMException('aborted', 'AbortError')
    vi.spyOn(globalThis, 'fetch').mockRejectedValue(abort)
    expect(await api.get('/x').catch((e: unknown) => e)).toBe(abort)
    expect(classifyApiError(abort)).toBe('permanent')
  })
})
