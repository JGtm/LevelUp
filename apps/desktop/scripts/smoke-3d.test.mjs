// smoke-3d.test.mjs - tests de la logique pure de la sonde smoke-3d (aucune application lancee). Lancer :
//   node --test apps/desktop/scripts/smoke-3d.test.mjs
//
// Tous les noms, adresses et identifiants ci-dessous sont INVENTES.

import assert from 'node:assert/strict'
import test from 'node:test'
import {
  buildReplayUrl,
  classifyMessage,
  computeVerdict,
  createRecorder,
  formatReport,
  groupEvents,
  isTerminalState,
  parseOptions,
  phaseTimeline,
  pickPage,
} from './smoke-3d.mjs'

const empty = () => ({ exception: [], 'console-error': [], http: [], network: [] })
const withEvents = (patch) => ({ ...empty(), ...patch })
const evt = (text, tMs = 0) => ({ text, tMs })

test('etats terminaux : ready et error*, pas loading ni absence', () => {
  assert.equal(isTerminalState('ready'), true)
  assert.equal(isTerminalState('error'), true)
  assert.equal(isTerminalState('error:stalled:meshes'), true)
  assert.equal(isTerminalState('loading:meshes'), false)
  assert.equal(isTerminalState('-'), false)
  assert.equal(isTerminalState('errorish'), false)
})

test('temps par phase : premiere apparition et temps cumule, absence ignoree', () => {
  const samples = [
    { t: 0, state: '-' },
    { t: 500, state: 'loading:map' },
    { t: 1000, state: 'loading:map' },
    { t: 1500, state: 'loading:meshes' },
    { t: 4500, state: 'loading:map' },
    { t: 5000, state: 'ready' },
  ]
  const rows = phaseTimeline(samples, 7000)
  assert.deepEqual(rows, [
    { state: 'loading:map', firstMs: 500, totalMs: 500 + 500 + 500 },
    { state: 'loading:meshes', firstMs: 1500, totalMs: 3000 },
    { state: 'ready', firstMs: 5000, totalMs: 2000 },
  ])
  assert.deepEqual(phaseTimeline([], 100), [])
  assert.deepEqual(phaseTimeline([{ t: 0, state: '-' }], 100), [])
})

test('classement : exception avec sa pile', () => {
  const e = classifyMessage({
    method: 'Runtime.exceptionThrown',
    params: { exceptionDetails: { text: 'Uncaught', exception: { description: 'TypeError: x\n    at f (a.js:1:2)' } } },
  })
  assert.equal(e.kind, 'exception')
  assert.match(e.text, /TypeError: x\n {4}at f/)
})

test('classement : exception sans description, pile des cadres', () => {
  const e = classifyMessage({
    method: 'Runtime.exceptionThrown',
    params: {
      exceptionDetails: { text: 'Uncaught', stackTrace: { callFrames: [{ functionName: '', url: 'a.js', lineNumber: 0, columnNumber: 4 }] } },
    },
  })
  assert.equal(e.kind, 'exception')
  assert.match(e.text, /^Uncaught\n {4}at <anonyme> \(a\.js:1:5\)$/)
})

test('classement : console.error oui, console.log et warn non', () => {
  const call = (type) =>
    classifyMessage({ method: 'Runtime.consoleAPICalled', params: { type, args: [{ value: 'a' }, { description: 'Error: b' }, { type: 'object' }] } })
  assert.deepEqual(call('error'), { kind: 'console-error', text: 'a Error: b object' })
  assert.equal(call('log'), null)
  assert.equal(call('warning'), null)
})

test('classement : journal Log.entryAdded, erreur hors reseau seulement', () => {
  const entry = (level, source) => classifyMessage({ method: 'Log.entryAdded', params: { entry: { level, source, text: 'boom', url: 'http://x/y.js' } } })
  assert.deepEqual(entry('error', 'javascript'), { kind: 'console-error', text: 'boom http://x/y.js' })
  assert.equal(entry('error', 'network'), null)
  assert.equal(entry('warning', 'javascript'), null)
})

test('classement : HTTP >= 400 en avertissement, 200 et 304 ignores', () => {
  const resp = (status) => classifyMessage({ method: 'Network.responseReceived', params: { response: { status, url: 'http://127.0.0.1:1/f.woff2' } } })
  assert.deepEqual(resp(404), { kind: 'http', text: 'HTTP 404 http://127.0.0.1:1/f.woff2' })
  assert.equal(resp(500).kind, 'http')
  assert.equal(resp(200), null)
  assert.equal(resp(304), null)
})

test('classement : echec reseau nomme par l\'adresse, annulation ignoree', () => {
  const fail = (canceled) =>
    classifyMessage({ method: 'Network.loadingFailed', params: { requestId: 'r1', errorText: 'net::ERR_FAILED', canceled } }, () => 'http://127.0.0.1:1/a.bin')
  assert.deepEqual(fail(false), { kind: 'network', text: 'net::ERR_FAILED http://127.0.0.1:1/a.bin' })
  assert.equal(fail(true), null)
  assert.equal(classifyMessage({ method: 'Page.loadEventFired', params: {} }), null)
})

test('enregistreur : adresses retenues, reset efface tout', () => {
  const rec = createRecorder()
  rec.feed({ method: 'Network.requestWillBeSent', params: { requestId: 'r9', request: { url: 'http://127.0.0.1:1/z.bin' } } }, 10)
  rec.feed({ method: 'Network.loadingFailed', params: { requestId: 'r9', errorText: 'net::ERR_ABORTED', canceled: false } }, 20)
  rec.feed({ method: 'Runtime.consoleAPICalled', params: { type: 'error', args: [{ value: 'e' }] } }, 30)
  assert.equal(rec.events.network[0].text, 'net::ERR_ABORTED http://127.0.0.1:1/z.bin')
  assert.equal(rec.events.network[0].tMs, 20)
  assert.equal(rec.events['console-error'].length, 1)
  rec.reset()
  assert.deepEqual(rec.events, empty())
})

test('choix de la page : type page, 127.0.0.1, hors /desktop/enter', () => {
  const list = [
    { type: 'service_worker', url: 'http://127.0.0.1:5000/sw.js' },
    { type: 'page', url: 'tauri://localhost/' },
    { type: 'page', url: 'http://127.0.0.1:5000/desktop/enter?secret=abc' },
    { type: 'page', url: 'http://localhost:5000/' },
    { type: 'page', url: 'pas une adresse' },
    { type: 'page', url: 'http://127.0.0.1:5123/fr/', id: 'bonne' },
  ]
  const found = pickPage(list)
  assert.equal(found.page.id, 'bonne')
  assert.equal(found.origin, 'http://127.0.0.1:5123')
  assert.equal(pickPage(list.slice(0, 5)), null)
  assert.equal(pickPage([]), null)
})

test('adresse du rejeu : segments encodes, vue 3D', () => {
  assert.equal(
    buildReplayUrl('http://127.0.0.1:5123', { lang: 'fr', title: 'halo_infinite', player: 'joueur a/b', match: 'match-1' }),
    'http://127.0.0.1:5123/fr/t/halo_infinite/players/joueur%20a%2Fb/matches/match-1/replay?view=3d',
  )
})

test('verdict : ready sans rien = reussi, avertissements reseau tolerees', () => {
  const events = withEvents({ http: [evt('HTTP 404 police')], network: [evt('net::ERR_FAILED x')] })
  assert.deepEqual(computeVerdict({ finalState: 'ready', events }), { ok: true, reasons: [] })
})

test('verdict : -StrictNetwork rend les avertissements bloquants', () => {
  const events = withEvents({ http: [evt('HTTP 404 police')], network: [evt('net::ERR_FAILED x')] })
  const v = computeVerdict({ finalState: 'ready', events, strictNetwork: true })
  assert.equal(v.ok, false)
  assert.match(v.reasons[0], /2 avertissement\(s\) reseau/)
})

test('verdict : exception ou console.error font echouer meme avec ready', () => {
  const a = computeVerdict({ finalState: 'ready', events: withEvents({ exception: [evt('x')] }) })
  assert.equal(a.ok, false)
  assert.match(a.reasons.join(), /1 exception/)
  const b = computeVerdict({ finalState: 'ready', events: withEvents({ 'console-error': [evt('x'), evt('y')] }) })
  assert.equal(b.ok, false)
  assert.match(b.reasons.join(), /2 console\.error/)
})

test('verdict : etat final autre que ready, delai, connexion perdue', () => {
  const err = computeVerdict({ finalState: 'error:stalled:meshes', events: empty() })
  assert.equal(err.ok, false)
  assert.match(err.reasons[0], /error:stalled:meshes/)
  const late = computeVerdict({ finalState: 'loading:meshes', timedOut: true, events: empty() })
  assert.match(late.reasons[0], /delai depasse.*loading:meshes/)
  const lost = computeVerdict({ finalState: 'loading:map', lostReason: 'connexion perdue', events: empty() })
  assert.deepEqual(lost.reasons, ['connexion perdue'])
  const none = computeVerdict({ finalState: '-', events: empty() })
  assert.equal(none.ok, false)
})

test('regroupement des messages identiques', () => {
  const groups = groupEvents([evt('a', 1), evt('b', 2), evt('a', 3)])
  assert.deepEqual(groups, [
    { text: 'a', count: 2, tMs: 1 },
    { text: 'b', count: 1, tMs: 2 },
  ])
})

test('rapport : phases, pile, avertissements et verdict', () => {
  const events = withEvents({ exception: [evt('TypeError: x\n    at f (a.js:1:2)', 1500)], http: [evt('HTTP 404 police', 800), evt('HTTP 404 police', 900)] })
  const verdict = computeVerdict({ finalState: 'error', events })
  const text = formatReport({
    timeline: phaseTimeline([{ t: 500, state: 'loading:map' }, { t: 1500, state: 'error' }], 2500),
    events,
    verdict,
    finalState: 'error',
    location: '/fr/t/x/replay',
  })
  assert.match(text, /loading:map\s+vue a\s+0\.5 s,\s+1\.0 s dans l'etat/)
  assert.match(text, /Etat final : error \(page \/fr\/t\/x\/replay\)/)
  assert.match(text, /Exceptions \(1\) :\n {2}\[\s+1\.5 s\] TypeError: x\n {6}at f \(a\.js:1:2\)/)
  assert.match(text, /AVERTISSEMENTS reseau \(2\) :\n {2}\[\s+0\.8 s\] \(x2\) HTTP 404 police/)
  assert.match(text, /VERDICT : ECHEC - etat final de la scene : error/)
  const ok = formatReport({ timeline: [], events: empty(), verdict: { ok: true, reasons: [] }, finalState: 'ready' })
  assert.match(ok, /aucune : la scene/)
  assert.match(ok, /VERDICT : REUSSI$/)
})

test('options : defauts, obligatoires, nombres', () => {
  const o = parseOptions(['--player', 'p', '--match', 'm'])
  assert.equal(o.port, 9333)
  assert.equal(o.title, 'halo_infinite')
  assert.equal(o.lang, 'fr')
  assert.equal(o.timeoutSec, 180)
  assert.equal(o.strictNetwork, false)
  assert.equal(o.appPid, 0)
  assert.equal(parseOptions(['--player', 'p', '--match', 'm', '--strict-network', '--app-pid', '42']).appPid, 42)
  assert.throws(() => parseOptions(['--match', 'm']), /obligatoires/)
  assert.throws(() => parseOptions(['--player', 'p', '--match', 'm', '--timeout', 'abc']), /nombre positif/)
})
