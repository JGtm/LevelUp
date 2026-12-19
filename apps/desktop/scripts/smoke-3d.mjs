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
// Le code est coupe par role : smoke-3d.pure.mjs (logique pure, testee par smoke-3d.test.mjs), smoke-3d.report.mjs
// (rapport), smoke-3d.drive.mjs (pilotage CDP et `run`). Ce fichier garde les options, le point d'entree, et reexporte
// le tout : les tests et measure-clip.mjs importent d'ici.

import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { parseArgs } from 'node:util'
import { pathToFileURL } from 'node:url'

import { run } from './smoke-3d.drive.mjs'

export * from './smoke-3d.pure.mjs'
export * from './smoke-3d.report.mjs'
export * from './smoke-3d.drive.mjs'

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
      'play-sec': { type: 'string', default: '15' },
      'shot-every-sec': { type: 'string', default: '3' },
      'out-dir': { type: 'string', default: '' },
    },
  })
  if (!values.player || !values.match) throw new Error('--player et --match sont obligatoires')
  const num = (name, v) => {
    const n = Number(v)
    if (!Number.isFinite(n) || n <= 0) throw new Error(`--${name} doit etre un nombre positif : ${v}`)
    return n
  }
  const stamp = new Date().toISOString().replace(/[-:]/g, '').replace('T', '-').slice(0, 15)
  const playSec = Number(values['play-sec'])
  if (!Number.isFinite(playSec) || playSec < 0) throw new Error('--play-sec doit etre un nombre positif ou nul : ' + values['play-sec'])
  return {
    playSec,
    shotEverySec: num('shot-every-sec', values['shot-every-sec']),
    outDir: values['out-dir'] || join(tmpdir(), 'levelup-smoke-3d', stamp),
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
