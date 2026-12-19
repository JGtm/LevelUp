/**
 * Client HTTP centralisé — toutes les requêtes vers /api/v1 passent ici.
 *
 * - Base URL configurable via VITE_API_BASE_URL (défaut /api/v1)
 * - Headers communs : Content-Type, Accept
 * - Cookies : credentials: "include" pour la session httpOnly
 * - Erreurs HTTP : transformées en ApiError lisible
 */

import type { Locale } from '@/lib/i18n/locale'
import { serializeBody } from '@/lib/api/periodWire'

import type { components } from '@/lib/api/generated'
export type ApiError = Omit<components['schemas']['ApiError'], 'status'> & {
  status: number
}

export type FieldError = components['schemas']['FieldError']

/**
 * Extrait un message lisible d'une erreur catchée par TanStack Query ou un
 * onError. `ApiError` est un objet plain (pas `instanceof Error`), donc le
 * pattern usuel `err instanceof Error ? err.message : undefined` perd toujours
 * le message backend. Cette helper accepte `ApiError`, `Error` et `unknown`.
 */
export function apiErrorMessage(err: unknown): string | undefined {
  if (!err) return undefined
  if (typeof err === 'object' && err !== null && 'message' in err) {
    const m = (err as { message?: unknown }).message
    if (typeof m === 'string' && m.length > 0) return m
  }
  if (err instanceof Error) return err.message
  return undefined
}

/**
 * Extrait le code machine d'une `ApiError` (ex: "match_not_participant",
 * "player_forbidden", "session_not_found"). Permet aux pages de distinguer les
 * cas d'accès (ADR 0029) sans matcher fragilement sur le message HTTP.
 */
export function apiErrorCode(err: unknown): string | undefined {
  if (err && typeof err === 'object' && 'code' in err) {
    const c = (err as { code?: unknown }).code
    if (typeof c === 'string' && c.length > 0) return c
  }
  return undefined
}

/**
 * Échec réseau d'un appel `fetch` (réseau coupé, serveur injoignable, connexion réinitialisée) : le seul
 * échec que `classifyApiError` (`dbBusy.ts`) range en panne passagère sans statut HTTP. Le marquage se fait
 * ICI, au point du `fetch`, et non en lisant le texte du message (« Failed to fetch », « Load failed »,
 * « NetworkError when attempting… » varient selon le navigateur) : une `TypeError` levée ailleurs par le code
 * de l'application est un défaut de programmation et reste une erreur permanente. Reste une `TypeError`
 * (les lecteurs qui testent `instanceof TypeError` continuent de la reconnaître) ; l'erreur d'origine est dans `cause`.
 */
export class NetworkFailure extends TypeError {
  constructor(message: string, cause?: unknown) {
    super(message, { cause })
    this.name = 'NetworkFailure'
  }
}

/**
 * `fetch` du client : un rejet `TypeError` (la seule forme que `fetch` donne à un échec réseau) devient une
 * `NetworkFailure`. Exporté pour les appels hors API LevelUp (fichiers statiques, tiers) qui n'ont pas besoin du reste du client : sans lui, leur
 * échec réseau ne serait pas classé passager. L'annulation (`AbortError`) et le délai (`TimeoutError`) sont des `DOMException` : ils passent tels quels.
 */
export async function fetchOrNetworkFailure(url: string, init?: RequestInit): Promise<Response> {
  try {
    return await fetch(url, init)
  } catch (err) {
    if (err instanceof TypeError) throw new NetworkFailure(err.message, err)
    throw err
  }
}

const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? '/api/v1'

/** Base URL pour navigation plein-page (OAuth redirects). Exposée pour XboxLoginPage. */
export const API_BASE_URL = BASE_URL

/**
 * Titre courant pour les requêtes API (header X-LevelUp-Title). TROIS sources,
 * par ordre d'établissement (chantier D7 — titre dans l'URL) :
 *  1. SEGMENT D'URL de forme /t/{slug}/… — affirmé SYNCHRONEMENT au boot par
 *     initTitleFromLocation (module title-routing, D-9) AVANT la première requête,
 *     quand la page est title-scoped (routes déplacées en Phase 2). Le titre est
 *     alors déterministe dès le premier fetch — plus de fenêtre de course « titre
 *     implicite » (ex. useFiltersResolve, `enabled` dès le playerSlug d'URL).
 *  2. HYDRATATION bootstrap (hydrateFromBootstrap) puis chaque bascule
 *     (applyActiveTitle) : un slug non vide est affirmé sur CHAQUE requête, défaut
 *     halo_infinite compris (title-agnostic — aucun cas spécial, D-9). Sans header,
 *     une session périmée sur un autre titre ferait fuiter ses données (fuite
 *     H5→Infinite).
 *  3. `null` au boot d'une page AGNOSTIQUE (pas de segment) : aucun header → le
 *     backend résout via la SESSION serveur (resolveTitleSlug : header > session >
 *     défaut). Comportement sûr : une requête title-scoped partie avant hydratation
 *     ne force PAS un titre et ne pollue pas une clé de cache sans titre.
 * La session est l'autorité au boot des pages agnostiques ; le header (segment
 * d'URL, puis store) fait foi partout ailleurs.
 */
let _currentTitleSlug: string | null = null

/**
 * Appelé par le store pour mettre à jour le titre courant. `null` ramène le
 * client à l'état de boot (session serveur autoritaire) — utilisé pour le reset
 * des tests ; les appelants applicatifs (hydrateFromBootstrap, applyActiveTitle)
 * passent toujours un slug non vide.
 */
export function setApiTitleSlug(slug: string | null): void {
  _currentTitleSlug = slug
}

/**
 * Titre courant tel que vu par le client API. Exposé pour que les stores de
 * filtres estampillent le titre actif dans le deep-link `?f=` (share-link), afin
 * qu'un filtre ne se réapplique qu'au titre pour lequel il a été généré.
 * Contrairement au header (null au boot → session autoritaire), l'estampille du
 * share-link exige un slug concret : on retombe donc sur le défaut applicatif
 * avant hydratation (comportement inchangé — le module valait déjà halo_infinite
 * au boot). L'encodage `?f=` ne survient de toute façon qu'après hydratation.
 */
export function getApiTitleSlug(): string {
  return _currentTitleSlug ?? 'halo_infinite'
}

/**
 * Code d'erreur ApiError émis par la garde anti-fuite cross-titre (V72-29) quand
 * une réponse porte un titre résolu divergent du titre actif du client.
 */
export const TITLE_MISMATCH_CODE = 'title_mismatch'

/** Header de réponse par lequel le serveur échoie le titre qu'il a résolu. */
const RESOLVED_TITLE_HEADER = 'X-LevelUp-Title-Resolved'

/**
 * Méthodes dont la réponse ALIMENTE le cache TanStack — les seules que la garde
 * anti-fuite peut rejeter sans casser une écriture déjà appliquée (cf.
 * guardResolvedTitle).
 */
const CACHE_FEEDING_METHODS = new Set(['GET', 'HEAD'])

/**
 * Garde anti-fuite cross-titre (V72-29) — défense en profondeur décisive. Le serveur
 * échoie le titre résolu dans `X-LevelUp-Title-Resolved` (middleware TitleExtractor).
 * On REJETTE toute réponse de LECTURE dont ce titre résolu diverge du titre que le
 * client considère ACTIF à l'instant où la réponse arrive : c'est le cas d'une requête
 * partie avec l'ancien titre (course de bascule) puis revenue APRÈS que le client a
 * basculé — sans ce rejet, sa donnée (d'un autre titre) se rangerait sous la clé de
 * cache du titre courant et y resterait poisonnée (le `queryClient.clear()` du switch
 * a déjà eu lieu). Ainsi AUCUNE réponse d'un autre titre ne peut entrer dans le cache
 * TanStack, quelle que soit la course.
 *
 * Ne s'applique QUE si CE client a affirmé un titre (`sentTitle` non nul) : les flux
 * sans header (boot d'une page agnostique, CLI, callbacks SSO) laissent la session
 * serveur autoritaire et ne sont pas gardés ici. On compare au titre courant LIVE (et
 * non au header figé qu'on a envoyé) : le serveur HONORANT le header (header > session
 * > défaut), le titre résolu ÉGALE toujours le header envoyé — une comparaison figée
 * serait un no-op contre la course même qu'on doit fermer. C'est la divergence entre
 * le titre résolu de la réponse et le titre ACTIF du client qui trahit une réponse
 * périmée.
 *
 * MUTATIONS (POST/PATCH/PUT/DELETE, y compris postForm) : la garde N'ÉCHOUE PAS, elle
 * se contente d'un `console.warn` structuré. Une mutation part avec le header du titre
 * courant au moment du clic — c'est l'INTENTION de l'utilisateur — et le serveur l'a
 * DÉJÀ appliquée à ce titre-là quand la réponse revient. Rejeter parce que
 * l'utilisateur a basculé de jeu pendant le vol rapporterait un échec sur une écriture
 * réussie : toast d'erreur trompeur, et surtout re-soumission (manuelle ou par le
 * retry TanStack, la garde étant `retryable`) donc DOUBLE écriture. La garde ne protège
 * que le CACHE des queries ; une écriture n'y entre pas.
 */
function guardResolvedTitle(
  response: Response,
  sentTitle: string | null,
  path: string,
  method: string,
): void {
  if (sentTitle === null) return
  const resolved = response.headers.get(RESOLVED_TITLE_HEADER)
  if (!resolved) return
  const active = _currentTitleSlug
  if (active === null || resolved === active) return

  if (!CACHE_FEEDING_METHODS.has(method.toUpperCase())) {
    // Non gardé en DEV seulement : c'est l'UNIQUE trace d'une bascule de titre
    // pendant une écriture en vol (diagnostic d'un « j'ai cliqué sur le mauvais
    // jeu »), elle doit rester visible en production.
    console.warn('[title-guard] mutation appliquée à un autre titre que le titre actif', {
      path,
      method,
      resolved,
      active,
      sent: sentTitle,
    })
    return
  }

  if (import.meta.env.DEV) {
    console.warn('[title-guard] réponse rejetée : titre résolu divergent', {
      path,
      resolved,
      active,
      sent: sentTitle,
    })
  }
  const err: ApiError = {
    code: TITLE_MISMATCH_CODE,
    message: `Réponse d'un autre titre rejetée (résolu « ${resolved} », attendu « ${active} »)`,
    // Retryable (status 503-like) : TanStack Query re-tente → la requête repart avec
    // le header du titre courant et converge sur la bonne donnée.
    retryable: true,
    status: 503,
    details: { path, resolved, active, sent: sentTitle },
  }
  throw err
}

function getTitleHeader(): Record<string, string> {
  // Affirmer le titre dès qu'il est connu — segment d'URL posé au boot
  // (initTitleFromLocation) OU hydratation/bascule du store — pour TOUS les titres,
  // défaut halo_infinite compris (title-agnostic, D-9 : aucun cas spécial). Au boot
  // d'une page AGNOSTIQUE (_currentTitleSlug === null), aucun header : la session
  // serveur reste autoritaire (resolveTitleSlug : header > session > défaut).
  if (_currentTitleSlug) {
    return { 'X-LevelUp-Title': _currentTitleSlug }
  }
  return {}
}

/**
 * Locale courante pour les réponses API. Mis à jour par appShellStore.
 * Le backend lit ce header en priorité (fallback sur app_settings.lang) pour
 * sélectionner les labels FR/EN dans les payloads (map names, mode names…).
 */
let _currentLocale: Locale = 'fr'

/** Appelé par le store pour mettre à jour la locale courante. */
export function setApiLocale(locale: Locale): void {
  _currentLocale = locale
}

/** Locale courante des réponses API, telle que posée par le store (lien de partage, exports). */
export function getApiLocale(): Locale {
  return _currentLocale
}

function getLocaleHeader(): Record<string, string> {
  return { 'X-LevelUp-Locale': _currentLocale }
}

interface RequestOptions {
  body?: unknown
  /** Corps BINAIRE envoyé tel quel (pas de JSON) ; son type MIME part en `Content-Type` (celui du blob, ou celui passé à `api.putBlob`). */
  rawBody?: Blob
  headers?: Record<string, string>
  /**
   * `keepalive` fetch : la requête survit à la fermeture / au rechargement de
   * l'onglet (flush best-effort au unload). Voir `api.postKeepalive`.
   */
  keepalive?: boolean
  /**
   * Signal d'annulation transmis à `fetch`. TanStack Query l'abandonne quand la requête
   * devient inutile (clé remplacée, composant démonté) : la connexion se ferme et le
   * serveur arrête son calcul (contexte Go annulé → 499 `client_closed`).
   */
  signal?: AbortSignal
  /**
   * `path` part de la racine du site (fichier statique servi par l'application), pas du préfixe de l'API.
   * Voir `api.getStatic`.
   */
  absolute?: boolean
}

/**
 * Options d'appel de `api.get` / `api.post` (plan perf 2026-09-23, D3.3) : les hooks de
 * page y passent le `signal` que TanStack Query fournit à leur `queryFn`.
 */
interface CallOptions {
  signal?: AbortSignal
}

/**
 * sendRequest fait l'appel et rend la RÉPONSE BRUTE, une fois les erreurs mappées et la
 * garde anti-fuite cross-titre passée.
 *
 * POURQUOI CETTE COUCHE EXISTE. Toutes les réponses de l'API ne sont pas du JSON : le fond
 * de carte du rejeu 2D est un PNG. Le décodage est donc la SEULE chose qui change entre un
 * appel JSON et un appel binaire — tout le reste (URL, en-têtes de titre et de locale,
 * cookies, mapping d'erreurs, événement `auth-required`, garde cross-titre) doit rester
 * commun, sans quoi une seconde porte d'entrée finirait par en oublier un morceau.
 */
async function sendRequest(
  method: string,
  path: string,
  options?: RequestOptions,
): Promise<Response> {
  const url = options?.absolute ? path : `${BASE_URL}${path}`
  // Titre affirmé sur CETTE requête (peut être nul : page agnostique au boot). Capturé
  // avant le fetch pour la garde anti-fuite cross-titre (guardResolvedTitle).
  const sentTitle = _currentTitleSlug
  const response = await fetchOrNetworkFailure(url, {
    method,
    credentials: 'include', // cookies httpOnly (session)
    keepalive: options?.keepalive,
    signal: options?.signal,
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
      ...getTitleHeader(),
      ...getLocaleHeader(),
      ...(options?.rawBody ? { 'Content-Type': options.rawBody.type || 'application/octet-stream' } : {}),
      ...options?.headers,
    },
    body: options?.rawBody ?? (options?.body != null ? serializeBody(options.body) : undefined),
  })

  if (!response.ok) {
    let errorBody: Partial<ApiError> = {}
    try {
      errorBody = await response.json()
    } catch {
      // body non-JSON, on laisse errorBody vide
    }
    const err: ApiError = {
      code: errorBody.code ?? 'unknown_error',
      message: errorBody.message ?? `Erreur HTTP ${response.status}`,
      retryable: errorBody.retryable ?? response.status >= 500,
      details: errorBody.details,
      field_errors: errorBody.field_errors,
      status: response.status,
    }
    // Session expirée en cours de navigation → signal au RootLayout
    if (response.status === 401 && errorBody.code === 'auth_required' && !path.includes('/bootstrap')) {
      window.dispatchEvent(new CustomEvent('levelup:auth-required'))
    }
    throw err
  }

  // Anti-fuite cross-titre (V72-29) : rejette une LECTURE d'un autre titre AVANT
  // qu'elle ne serve de donnée (et donc n'entre dans le cache TanStack) ; une
  // mutation est seulement tracée (cf. guardResolvedTitle).
  guardResolvedTitle(response, sentTitle, path, method)
  return response
}

async function request<T>(method: string, path: string, options?: RequestOptions): Promise<T> {
  const response = await sendRequest(method, path, options)
  if (response.status === 204) {
    return undefined as unknown as T
  }
  return response.json() as Promise<T>
}

export const api = {
  get: <T>(path: string, headers?: Record<string, string>, options?: CallOptions) =>
    request<T>('GET', path, { headers, signal: options?.signal }),

  /**
   * GET d'une ressource TEXTE (non JSON) de l'API, ex. le brouillon TOML d'un titre. Même client que
   * `get` : mêmes en-têtes de titre et de locale, mêmes cookies, même mapping d'erreurs ; seul
   * `Accept` change.
   */
  getText: async (path: string, headers?: Record<string, string>): Promise<string> =>
    (await sendRequest('GET', path, { headers: { Accept: 'text/plain', ...headers } })).text(),

  /**
   * GET JSON d'un fichier STATIQUE du site (même origine, hors préfixe de l'API), ex. un catalogue publié
   * avec l'application. `path` commence par `/`. Une réponse en erreur lève une `ApiError`, comme pour
   * un appel d'API.
   */
  getStatic: <T>(path: string, options?: CallOptions) =>
    request<T>('GET', path, { absolute: true, signal: options?.signal }),

  /**
   * GET d'une ressource BINAIRE (image, export). Même client que `get` — donc mêmes
   * en-têtes de titre et de locale, mêmes cookies, même mapping d'erreurs.
   *
   * POURQUOI PAS UN `<img src>` DIRECT : une balise `img` n'emporte pas l'en-tête
   * `X-LevelUp-Title`, et l'API résoudrait le titre de la session au lieu de celui de la
   * page. Le blob passe ensuite par `URL.createObjectURL`.
   */
  getBlob: async (path: string, headers?: Record<string, string>): Promise<Blob> =>
    (await sendRequest('GET', path, { headers })).blob(),

  /**
   * GET JSON + des en-têtes de réponse choisis. Réservé aux endpoints qui publient une MÉTA
   * HTTP hors du corps JSON (ex : `X-Replay-Latest-Schema-Version` et `X-Replay-Cadence-Stale`,
   * cf. `internal/api/handlers/replay.go` côté Go — la méta voyage en en-tête pour ne jamais
   * toucher la forme de fil du document, verrouillée par `replayview/parity_test.go`).
   * Chaque valeur de `responseHeaders` rend `null` quand l'en-tête est absent de la réponse —
   * jamais une erreur : une méta optionnelle qui manque n'est pas un échec de requête.
   */
  getWithHeaders: async <T>(
    path: string,
    names: readonly string[],
    headers?: Record<string, string>,
  ): Promise<{ data: T; responseHeaders: Record<string, string | null> }> => {
    const response = await sendRequest('GET', path, { headers })
    const data = (await response.json()) as T
    const responseHeaders: Record<string, string | null> = {}
    for (const name of names) responseHeaders[name] = response.headers.get(name)
    return { data, responseHeaders }
  },

  post: <T>(path: string, body?: unknown, headers?: Record<string, string>, options?: CallOptions) =>
    request<T>('POST', path, { body, headers, signal: options?.signal }),

  /**
   * POST « keepalive » : la requête survit à la fermeture / au rechargement de
   * l'onglet (fetch `keepalive`). MÊME client que `post` (URL, headers titre /
   * locale, credentials, mapping d'erreurs) — aucune duplication. Usage : flush
   * best-effort déclenché sur `visibilitychange`/`pagehide` (ADR/plan E, W5).
   */
  postKeepalive: <T>(path: string, body?: unknown, headers?: Record<string, string>) =>
    request<T>('POST', path, { body, headers, keepalive: true }),

  patch: <T>(path: string, body?: unknown, headers?: Record<string, string>) =>
    request<T>('PATCH', path, { body, headers }),

  put: <T>(path: string, body?: unknown, headers?: Record<string, string>) =>
    request<T>('PUT', path, { body, headers }),

  /**
   * PUT d'un corps BINAIRE (image, vidéo) : le blob part tel quel, avec son type MIME en `Content-Type` (celui du blob, ou
   * `contentType` s'il est donné). Même client que `put` : mêmes en-têtes de titre et de locale, mêmes cookies, même
   * mapping d'erreurs. Usages : l'image du fond « Vue 3D », le MP4 d'un clip rendu.
   */
  putBlob: <T = void>(path: string, blob: Blob, contentType?: string) =>
    request<T>('PUT', path, { rawBody: blob, headers: contentType ? { 'Content-Type': contentType } : undefined }),

  delete: <T>(path: string, headers?: Record<string, string>) =>
    request<T>('DELETE', path, { headers }),

  /**
   * Envoie un FormData en multipart/form-data.
   * Ne pose PAS Content-Type : le browser calcule automatiquement le boundary.
   */
  postForm: async <T>(path: string, form: FormData): Promise<T> => {
    const url = `${BASE_URL}${path}`
    const sentTitle = _currentTitleSlug
    const response = await fetchOrNetworkFailure(url, {
      method: 'POST',
      credentials: 'include',
      headers: {
        Accept: 'application/json',
        ...getTitleHeader(),
        ...getLocaleHeader(),
        // Content-Type intentionnellement absent → boundary auto
      },
      body: form,
    })

    if (!response.ok) {
      let errorBody: Partial<ApiError> = {}
      try {
        errorBody = await response.json()
      } catch { /* body non-JSON */ }
      const err: ApiError = {
        code: errorBody.code ?? 'upload_error',
        message: errorBody.message ?? `Erreur HTTP ${response.status}`,
        retryable: errorBody.retryable ?? response.status >= 500,
        details: errorBody.details,
        field_errors: errorBody.field_errors,
        status: response.status,
      }
      throw err
    }

    // Anti-fuite cross-titre (V72-29) — même garde que request() : upload = mutation,
    // donc trace sans rejet (l'upload a déjà été appliqué au titre du header envoyé).
    guardResolvedTitle(response, sentTitle, path, 'POST')

    return response.json() as Promise<T>
  },
}
