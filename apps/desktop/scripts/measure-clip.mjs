// Harnais de mesure C.1 : rend un clip depuis la scene 3D dans la fenetre de l'application de bureau installee,
// par le port de debogage de WebView2 (protocole CDP), et mesure le rendu.
//
// Lance par measure-clip.ps1, qui demarre l'application et la ferme (arret de la coquille, `clean=true`, aucun WAL).
// Usage direct (application deja lancee avec WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS=--remote-debugging-port=<port>) :
//
//   node apps/desktop/scripts/measure-clip.mjs --port 9333 --player <joueur> --match <match>
//        --start-sec 120 --duration-sec 15 [--fps 60] [--res 1080] [--pov <xuid>] [--rules exact|moment]
//        [--window normal|minimized|offscreen] [--ffprobe <chemin>] [--out-dir <dossier>]
//
// La page de rendu est la page de rejeu du match avec `?clip=render&...` (features/match-replay/export/clipRenderContract.ts).
// Etat lu : l'attribut `data-clip-render` de la racine du document : `loading`, `rendering:<n>/<total>`, `done` ou
// `error:<raison>`. Resultat : `window.__clipRenderResult` (mesures, adresse du fichier) et `window.__clipRenderBlob`
// (le MP4, lu par tranches).
//
// Ce que le harnais releve : temps de rendu et rapport au temps reel, taille du fichier, memoire du processus WebView2
// pendant le rendu (releves), presence de WebCodecs H.264 et AAC, puis, avec le ffprobe livre avec l'application, la
// duree reelle du fichier (egale aux bornes a une image pres), la cadence et les pistes video et audio.
//
// Le code est coupe par role : measure-clip.pure.mjs (logique pure, testee par measure-clip.test.mjs),
// measure-clip.report.mjs (rapport), measure-clip.drive.mjs (pilotage CDP et `run`). Ce fichier garde les options, le
// point d'entree, et reexporte le tout : les tests importent d'ici.

import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { parseArgs } from 'node:util'
import { pathToFileURL } from 'node:url'
import { DEFAULT_TIMEOUT_SEC, MEMORY_SAMPLE_MS } from './measure-clip.pure.mjs'
import { run } from './measure-clip.drive.mjs'

export * from './measure-clip.pure.mjs'
export * from './measure-clip.report.mjs'
export * from './measure-clip.drive.mjs'

// --- Options -------------------------------------------------------------------------------------------------------

export function parseOptions(argv) {
  const { values } = parseArgs({
    args: argv,
    options: {
      port: { type: 'string', default: '9333' },
      player: { type: 'string' },
      match: { type: 'string' },
      title: { type: 'string', default: 'halo_infinite' },
      lang: { type: 'string', default: 'fr' },
      'start-sec': { type: 'string', default: '60' },
      'duration-sec': { type: 'string', default: '15' },
      fps: { type: 'string', default: '60' },
      res: { type: 'string', default: '1080' },
      pov: { type: 'string', default: '' },
      rules: { type: 'string', default: 'exact' },
      acts: { type: 'string', default: '' },
      window: { type: 'string', default: 'normal' },
      timeout: { type: 'string', default: String(DEFAULT_TIMEOUT_SEC) },
      'page-timeout': { type: 'string', default: '240' },
      'app-pid': { type: 'string', default: '' },
      'sample-ms': { type: 'string', default: String(MEMORY_SAMPLE_MS) },
      ffprobe: { type: 'string', default: '' },
      'out-dir': { type: 'string', default: '' },
    },
  })
  if (!values.player || !values.match) throw new Error('--player et --match sont obligatoires')
  const num = (name, v, min = 0) => {
    const n = Number(v)
    if (!Number.isFinite(n) || n < min) throw new Error(`--${name} doit etre un nombre >= ${min} : ${v}`)
    return n
  }
  const fps = num('fps', values.fps)
  if (fps !== 30 && fps !== 60) throw new Error(`--fps vaut 30 ou 60 : ${values.fps}`)
  if (values.res !== '720' && values.res !== '1080') throw new Error(`--res vaut 720 ou 1080 : ${values.res}`)
  if (values.rules !== 'exact' && values.rules !== 'moment') throw new Error(`--rules vaut exact ou moment : ${values.rules}`)
  if (!['normal', 'minimized', 'offscreen'].includes(values.window)) throw new Error(`--window vaut normal, minimized ou offscreen : ${values.window}`)
  const startMs = num('start-sec', values['start-sec']) * 1000
  const durationMs = num('duration-sec', values['duration-sec'], 0.001) * 1000
  const stamp = new Date().toISOString().replace(/[-:]/g, '').replace('T', '-').slice(0, 15)
  return {
    port: num('port', values.port, 1),
    player: values.player,
    match: values.match,
    title: values.title,
    lang: values.lang,
    startMs,
    endMs: startMs + durationMs,
    fps,
    res: values.res,
    pov: values.pov,
    rules: values.rules,
    actsMs: values.acts ? values.acts.split(',').map((s) => Number(s) * 1000).filter(Number.isFinite) : [],
    window: values.window,
    timeoutSec: num('timeout', values.timeout, 1),
    pageTimeoutSec: num('page-timeout', values['page-timeout'], 1),
    appPid: values['app-pid'] ? num('app-pid', values['app-pid'], 1) : 0,
    sampleMs: num('sample-ms', values['sample-ms'], 250),
    ffprobe: values.ffprobe,
    outDir: values['out-dir'] || join(tmpdir(), 'levelup-measure-clip', stamp),
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  let code = 1
  try {
    code = await run(parseOptions(process.argv.slice(2)))
  } catch (err) {
    console.log(`[measure-clip] ECHEC : ${err.message}`)
  }
  process.exitCode = code
  // Filet : si une poignee retient le processus, on sort quand meme apres le rapport.
  setTimeout(() => process.exit(code), 3000).unref()
}
