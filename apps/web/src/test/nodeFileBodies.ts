/**
 * Corps `FormData` fidèles dans l'environnement jsdom de Vitest.
 *
 * Le `fetch` de Node construit et relit les parts d'un formulaire avec la classe `File` globale au moment de l'appel.
 * Vitest y met celle de jsdom, que Node refuse : la part part vide, ou `formData()` ne rend jamais la main. Le `File`
 * de Node est donc remis en place le temps de ces deux appels.
 *
 * RETRAIT : quand Vitest corrige https://github.com/vitest-dev/vitest/issues/11587 ; `fileUploadBody.test.ts` reste
 * vert sans ce fichier.
 */
import { File as NodeFile } from 'node:buffer'

function withNodeFile<T>(run: () => T): T {
  const envFile = globalThis.File
  const restore = () => { globalThis.File = envFile }
  globalThis.File = NodeFile as unknown as typeof File
  let result: T
  try {
    result = run()
  } catch (err) {
    restore()
    throw err
  }
  if (result instanceof Promise) return result.finally(restore) as T
  restore()
  return result
}

/** Sans effet dans l'environnement `node` : la classe `File` globale y est déjà celle de Node. */
export function installNodeFileBodies(): void {
  if (typeof window === 'undefined') return
  globalThis.Request = new Proxy(globalThis.Request, {
    construct: (target, args) => withNodeFile(() => Reflect.construct(target, args) as object),
  })
  const proto = Object.getPrototypeOf(globalThis.Request.prototype) as Request
  const readFormData = proto.formData
  proto.formData = function formData(this: Request) {
    return withNodeFile(() => readFormData.call(this))
  }
}
