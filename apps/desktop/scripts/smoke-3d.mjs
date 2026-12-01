// Sonde de l'essai smoke-3d : ouvre un rejeu en 3D dans la fenetre de l'application de bureau, par le
// port de debogage de WebView2 (protocole CDP), et rend un verdict sur le chargement de la scene.
//
// Lancee par smoke-3d.ps1, qui demarre l'application et la ferme. Usage direct (application deja lancee
// avec WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=<port>) :
//
//   node apps/desktop/scripts/smoke-3d.mjs --port 9333 --player <joueur> --match <match> [--title halo_infinite]
//        [--lang fr] [--timeout 180] [--page-timeout 240] [--strict-network] [--app-pid <pid>]
//
// Etat lu : l'attribut `data-it3d-scene-load` de la racine du document, que la scene pose :
// `loading:<phase>`, `ready`, `error`, `error:stalled:<phase>`. Code de sortie 0 (reussi) ou 1.
//
// La logique pure (classement des messages CDP, temps par phase, verdict, rapport) est exportee et testee par
// smoke-3d.test.mjs sans lancer l'application.

import { parseArgs } from 'node:util'
import { pathToFileURL } from 'node:url'

export const SCENE_ATTRIBUTE = 'data-it3d-scene-load'
/** Pas de lecture de l'etat de la scene, en millisecondes. */
export const POLL_MS = 500
/** Attente apres l'etat final, pour recueillir les exceptions tardives, en millisecondes. */
export const SETTLE_MS = 2000

// --- Pur : etat de la scene -------------------------------------------------------------------------------

/** `ready` ou tout etat `error*` : la scene n'evoluera plus. */
export function isTerminalState(state) {
  return state === 'ready' || state === 'error' || state.startsWith('error:')
}

/** Valeur de l'attribut absente (la scene n'a pas encore monte). */
export const NO_STATE = '-'

/**
 * Releves {t, state} dans l'ordre -> une ligne par etat (hors absence), dans l'ordre de premiere apparition :
 * `firstMs` = premier instant vu, `totalMs` = temps cumule passe dans cet etat (jusqu'au releve suivant d'un
 * autre etat, ou jusqu'a `endMs` pour le dernier).
 */
export function phaseTimeline(samples, endMs) {
  const rows = new Map()
  for (let i = 0; i < samples.length; i++) {
    const { t, state } = samples[i]
    if (state === NO_STATE) continue
    const next = i + 1 < samples.length ? samples[i + 1].t : endMs
    const row = rows.get(state) ?? { state, firstMs: t, totalMs: 0 }
    row.totalMs += Math.max(0, next - t)
    rows.set(state, row)
  }
  return [...rows.values()]
}

// --- Pur : classement des messages CDP --------------------------------------------------------------------

function argText(arg) {
  if (arg.value !== undefined) return String(arg.value)
  return arg.description ?? arg.type ?? ''
}

function exceptionText(details) {
  const text = details.exception?.description ?? details.text ?? 'exception sans texte'
  const frames = details.stackTrace?.callFrames ?? []
  if (details.exception?.description || frames.length === 0) return text
  const pile = frames.map((f) => `    at ${f.functionName || '<anonyme>'} (${f.url}:${f.lineNumber + 1}:${f.columnNumber + 1})`)
  return [text, ...pile].join('\n')
}

/**
 * Un message CDP {method, params} -> un evenement classe, ou null s'il n'en est pas un.
 *  - `exception`    : Runtime.exceptionThrown                       (bloquant)
 *  - `console-error`: console.error, ou entree de journal d'erreur  (bloquant)
 *  - `http`         : reponse HTTP >= 400                           (avertissement)
 *  - `network`      : requete echouee, hors annulation             (avertissement)
 * Une entree de journal `network` n'est pas comptee : la meme panne arrive par Network.*, classee en
 * avertissement (sans cela, tout 404 d'une police deviendrait une erreur de console).
 * `urlOf(requestId)` rend l'adresse d'une requete deja vue (ou une chaine vide).
 */
export function classifyMessage(message, urlOf = () => '') {
  const p = message.params ?? {}
  switch (message.method) {
    case 'Runtime.exceptionThrown':
      return { kind: 'exception', text: exceptionText(p.exceptionDetails ?? {}) }
    case 'Runtime.consoleAPICalled':
      if (p.type !== 'error') return null
      return { kind: 'console-error', text: (p.args ?? []).map(argText).join(' ') }
    case 'Log.entryAdded': {
      const entry = p.entry ?? {}
      if (entry.level !== 'error' || entry.source === 'network') return null
      return { kind: 'console-error', text: `${entry.text ?? ''} ${entry.url ?? ''}`.trim() }
    }
    case 'Network.responseReceived': {
      const status = p.response?.status ?? 0
      if (status < 400) return null
      return { kind: 'http', text: `HTTP ${status} ${p.response.url ?? ''}`.trim() }
    }
    case 'Network.loadingFailed':
      if (p.canceled) return null
      return { kind: 'network', text: `${p.errorText ?? 'echec'} ${urlOf(p.requestId)}`.trim() }
    default:
      return null
  }
}

/** Accumule les evenements classes ; garde l'adresse des requetes pour nommer celles qui echouent. */
export function createRecorder() {
  const urls = new Map()
  const events = { exception: [], 'console-error': [], http: [], network: [] }
  return {
    events,
    /** Oublie ce qui a ete vu (appele juste avant la navigation de l'essai). */
    reset() {
      urls.clear()
      for (const list of Object.values(events)) list.length = 0
    },
    feed(message, tMs) {
      if (message.method === 'Network.requestWillBeSent') {
        urls.set(message.params.requestId, message.params.request?.url ?? '')
        return null
      }
      const event = classifyMessage(message, (id) => urls.get(id) ?? '')
      if (event) events[event.kind].push({ ...event, tMs })
      return event
    },
  }
}

// --- Pur : choix de la page, adresse, verdict -------------------------------------------------------------

/**
 * Dans la liste `/json` du port de debogage, la page de l'application : de type `page`, servie par 127.0.0.1,
 * hors `/desktop/enter` (l'entree qui pose le cookie, avant sa redirection). Rend {page, origin} ou null.
 */
export function pickPage(list) {
  for (const page of list) {
    if (page.type !== 'page') continue
    let url
    try {
      url = new URL(page.url)
    } catch {
      continue
    }
    if (url.protocol !== 'http:' || url.hostname !== '127.0.0.1') continue
    if (url.pathname.startsWith('/desktop/enter')) continue
    return { page, origin: url.origin }
  }
  return null
}

/** Adresse du rejeu en 3D. */
export function buildReplayUrl(origin, { lang, title, player, match }) {
  const seg = (s) => encodeURIComponent(s)
  return `${origin}/${seg(lang)}/t/${seg(title)}/players/${seg(player)}/matches/${seg(match)}/replay?view=3d`
}

/**
 * Verdict. ECHEC si l'etat final n'est pas `ready`, ou si une exception ou un console.error est survenu ;
 * les avertissements reseau ne comptent qu'avec `strictNetwork`.
 * `lostReason` : la connexion ou l'application a disparu avant la fin.
 */
export function computeVerdict({ finalState, timedOut = false, lostReason = '', events, strictNetwork = false }) {
  const reasons = []
  if (lostReason) reasons.push(lostReason)
  if (finalState !== 'ready') {
    if (timedOut) reasons.push(`delai depasse, dernier etat de la scene : ${finalState}`)
    else if (!lostReason) reasons.push(`etat final de la scene : ${finalState} (attendu : ready)`)
  }
  if (events.exception.length > 0) reasons.push(`${events.exception.length} exception(s)`)
  if (events['console-error'].length > 0) reasons.push(`${events['console-error'].length} console.error`)
  if (strictNetwork) {
    const n = events.http.length + events.network.length
    if (n > 0) reasons.push(`${n} avertissement(s) reseau (-StrictNetwork)`)
  }
  return { ok: reasons.length === 0, reasons }
}

// --- Pur : rapport ----------------------------------------------------------------------------------------

const seconds = (ms) => (ms / 1000).toFixed(1)

/** Regroupe les textes identiques : [{text, count, tMs}] dans l'ordre de premiere apparition. */
export function groupEvents(list) {
  const groups = new Map()
  for (const e of list) {
    const g = groups.get(e.text)
    if (g) g.count++
    else groups.set(e.text, { text: e.text, count: 1, tMs: e.tMs })
  }
  return [...groups.values()]
}

function listSection(lines, heading, list, indent = '  ') {
  if (list.length === 0) return
  lines.push(heading)
  for (const g of groupEvents(list)) {
    const [first, ...rest] = g.text.split('\n')
    lines.push(`${indent}[${seconds(g.tMs).padStart(6)} s]${g.count > 1 ? ` (x${g.count})` : ''} ${first}`)
    for (const line of rest) lines.push(`${indent}    ${line.trim()}`)
  }
}

/** Le rapport lisible : phases, exceptions et erreurs avec leur pile, avertissements, verdict. */
export function formatReport({ timeline, events, verdict, finalState, location = '' }) {
  const lines = []
  lines.push('Phases de chargement (temps depuis la navigation) :')
  if (timeline.length === 0) lines.push('  aucune : la scene n\'a jamais pose son etat')
  for (const row of timeline) {
    lines.push(`  ${row.state.padEnd(36)} vue a ${seconds(row.firstMs).padStart(6)} s, ${seconds(row.totalMs).padStart(6)} s dans l'etat`)
  }
  lines.push(`Etat final : ${finalState}${location ? ` (page ${location})` : ''}`)
  listSection(lines, `Exceptions (${events.exception.length}) :`, events.exception)
  listSection(lines, `console.error (${events['console-error'].length}) :`, events['console-error'])
  const warnings = [...events.http, ...events.network].sort((a, b) => a.tMs - b.tMs)
  listSection(lines, `AVERTISSEMENTS reseau (${warnings.length}) :`, warnings)
  lines.push(verdict.ok ? 'VERDICT : REUSSI' : `VERDICT : ECHEC - ${verdict.reasons.join(' ; ')}`)
  return lines.join('\n')
}

// --- Branchement CDP (non teste : demande l'application) ---------------------------------------------------

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))

function appAlive(pid) {
  if (!pid) return true
  try {
    process.kill(pid, 0)
    return true
  } catch (err) {
    return err.code === 'EPERM'
  }
}

async function waitForPage(port, timeoutMs, pid) {
  const deadline = Date.now() + timeoutMs
  let lastError = 'aucune reponse'
  while (Date.now() < deadline) {
    if (!appAlive(pid)) throw new Error('l\'application s\'est arretee avant d\'avoir ouvert sa fenetre')
    try {
      const list = await (await fetch(`http://127.0.0.1:${port}/json`)).json()
      const found = pickPage(list)
      if (found) return found
      lastError = 'aucune page servie par 127.0.0.1'
    } catch (err) {
      lastError = String(err.cause?.code ?? err.cause?.errors?.[0]?.code ?? err.message)
    }
    await sleep(POLL_MS)
  }
  throw new Error(`delai depasse (${Math.round(timeoutMs / 1000)} s) : page de l'application introuvable sur le port ${port} (${lastError})`)
}

function openCdp(url, onMessage) {
  const ws = new WebSocket(url)
  const pending = new Map()
  let nextId = 0
  let closedReason = ''
  const failPending = (reason) => {
    closedReason = reason
    for (const { reject } of pending.values()) reject(new Error(reason))
    pending.clear()
  }
  ws.onmessage = (ev) => {
    const m = JSON.parse(ev.data)
    if (m.id && pending.has(m.id)) {
      const { resolve, reject } = pending.get(m.id)
      pending.delete(m.id)
      if (m.error) reject(new Error(`${m.error.message ?? 'erreur CDP'}`))
      else resolve(m.result ?? {})
      return
    }
    onMessage(m)
  }
  const opened = new Promise((resolve, reject) => {
    ws.onopen = resolve
    ws.onerror = () => {
      failPending('connexion au port de debogage impossible ou perdue')
      reject(new Error(closedReason))
    }
  })
  ws.onclose = () => failPending('connexion au port de debogage perdue (application fermee ?)')
  return {
    opened,
    ws,
    get closedReason() {
      return closedReason
    },
    send(method, params = {}) {
      if (closedReason) return Promise.reject(new Error(closedReason))
      return new Promise((resolve, reject) => {
        const id = ++nextId
        pending.set(id, { resolve, reject })
        ws.send(JSON.stringify({ id, method, params }))
      })
    },
  }
}

const READ_STATE = `document.location.pathname + '|' + (document.documentElement.getAttribute('${SCENE_ATTRIBUTE}') || '${NO_STATE}')`

export async function run(options) {
  const { port, timeoutSec, pageTimeoutSec, strictNetwork, appPid } = options
  const recorder = createRecorder()
  const t0 = { value: Date.now() }
  const now = () => Date.now() - t0.value

  console.log(`[smoke-3d] attente de la fenetre de l'application (port de debogage ${port})`)
  const { page, origin } = await waitForPage(port, pageTimeoutSec * 1000, appPid)
  console.log(`[smoke-3d] application trouvee : ${origin}`)

  const cdp = openCdp(page.webSocketDebuggerUrl, (m) => recorder.feed(m, now()))
  await cdp.opened
  for (const domain of ['Runtime', 'Log', 'Network', 'Page']) await cdp.send(`${domain}.enable`)

  const target = buildReplayUrl(origin, options)
  const targetPath = new URL(target).pathname
  console.log(`[smoke-3d] navigation vers ${targetPath}?view=3d (delai ${timeoutSec} s)`)
  recorder.reset()
  t0.value = Date.now()
  const samples = []
  let finalState = NO_STATE
  let location = ''
  let timedOut = false
  let lostReason = ''
  try {
    const nav = await cdp.send('Page.navigate', { url: target })
    if (nav.errorText) throw new Error(`navigation refusee : ${nav.errorText}`)
    const deadline = Date.now() + timeoutSec * 1000
    let last = ''
    for (;;) {
      if (Date.now() >= deadline) {
        timedOut = true
        break
      }
      await sleep(POLL_MS)
      if (!appAlive(appPid)) throw new Error('l\'application s\'est arretee pendant l\'essai')
      const r = await cdp.send('Runtime.evaluate', { expression: READ_STATE, returnByValue: true })
      const [path, state] = String(r.result?.value ?? `|${NO_STATE}`).split('|')
      location = path
      // Tant que le document est encore l'ancien (avant la navigation), son etat ne compte pas.
      if (path !== targetPath) continue
      samples.push({ t: now(), state })
      finalState = state
      if (state !== last) {
        console.log(`[smoke-3d] ${seconds(now()).padStart(6)} s  ${state}`)
        last = state
      }
      if (isTerminalState(state)) {
        await sleep(SETTLE_MS)
        break
      }
    }
  } catch (err) {
    lostReason = err.message
  }
  const endMs = now()
  try {
    cdp.ws.close()
  } catch {
    // connexion deja fermee
  }

  const verdict = computeVerdict({ finalState, timedOut, lostReason, events: recorder.events, strictNetwork })
  console.log('')
  console.log(formatReport({ timeline: phaseTimeline(samples, endMs), events: recorder.events, verdict, finalState, location }))
  return verdict.ok ? 0 : 1
}

export function parseOptions(argv) {
  const { values } = parseArgs({
    args: argv,
    options: {
      port: { type: 'string', default: '9333' },
      player: { type: 'string' },
      match: { type: 'string' },
      title: { type: 'string', default: 'halo_infinite' },
      lang: { type: 'string', default: 'fr' },
      timeout: { type: 'string', default: '180' },
      'page-timeout': { type: 'string', default: '240' },
      'strict-network': { type: 'boolean', default: false },
      'app-pid': { type: 'string', default: '' },
    },
  })
  if (!values.player || !values.match) throw new Error('--player et --match sont obligatoires')
  const num = (name, v) => {
    const n = Number(v)
    if (!Number.isFinite(n) || n <= 0) throw new Error(`--${name} doit etre un nombre positif : ${v}`)
    return n
  }
  return {
    port: num('port', values.port),
    player: values.player,
    match: values.match,
    title: values.title,
    lang: values.lang,
    timeoutSec: num('timeout', values.timeout),
    pageTimeoutSec: num('page-timeout', values['page-timeout']),
    strictNetwork: values['strict-network'],
    appPid: values['app-pid'] ? num('app-pid', values['app-pid']) : 0,
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  let code = 1
  try {
    code = await run(parseOptions(process.argv.slice(2)))
  } catch (err) {
    console.log(`[smoke-3d] ECHEC : ${err.message}`)
  }
  process.exitCode = code
  // Filet : si une poignee retient le processus, on sort quand meme apres le rapport.
  setTimeout(() => process.exit(code), 3000).unref()
}
