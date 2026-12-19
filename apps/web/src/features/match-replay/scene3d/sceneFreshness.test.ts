/// <reference types="node" />
// @vitest-environment node
/**
 * Test de fraîcheur : LE PAQUET WEB DE LA SCÈNE ET LE MODULE GO DE LA SCÈNE VIENNENT DU MÊME COMMIT (L4.1).
 *
 * POURQUOI. La scène a deux moitiés bâties du même dépôt : le module Go (`replace` de
 * `github.com/llampwall/infinite-theater-3d` vers le fork dans `apps/go-api/go.mod`) sert les données 3D,
 * le paquet web les dessine. Montées l'une sans l'autre, elles se parlent par un contrat qui a bougé : le
 * rouge arrive à l'écran, pas à la compilation. Ce test compare les COMMITS, pas les numéros.
 *
 * Côté Go : une pseudo-version du `replace` porte les 12 premiers caractères du commit
 * (`v0.0.0-<date>-<commit12>`) ; une étiquette n'en porte aucun, le commit s'écrit alors dans le commentaire
 * de fin de ligne du `replace` (`// commit <commit12>`, 12 caractères hexadécimaux au moins). Côté web : le `package.json` du paquet installé porte `sourceCommit`
 * (le commit complet du fork d'où il est bâti) ; à défaut, le suffixe `-integration.<commit>` de sa version.
 *
 * ROUGE TANT QUE LES DEUX MOITIÉS DIVERGENT : le message dit qu'il faut monter l'une des deux (procédure :
 * `docs/COMMANDS.md`, « Updating the 3D scene »).
 */
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

import { racineDuDepot, racineWeb } from '../test/featureFiles'

const MODULE_SCENE = 'github.com/llampwall/infinite-theater-3d'
const PAQUET = '@jgtm/infinite-theater-3d-scene'
const LONGUEUR_MIN = 7

/** Le commit d'une pseudo-version Go (`v0.0.0-20261130084620-51c26f174223`) ; null pour une version étiquetée. */
function commitDePseudoVersion(version: string): string | null {
  return /^v\d+\.\d+\.\d+(?:-[0-9A-Za-z.]+)?-\d{14}-([0-9a-f]{12,40})$/.exec(version)?.[1] ?? null
}

/** Le commit annoncé par le `package.json` du paquet : `sourceCommit`, sinon le suffixe de sa version. */
function commitDuPaquet(pkg: { version?: string; sourceCommit?: string }): string | null {
  if (pkg.sourceCommit && /^[0-9a-f]{7,40}$/.test(pkg.sourceCommit)) return pkg.sourceCommit
  return /-integration\.([0-9a-f]{7,40})$/.exec(pkg.version ?? '')?.[1] ?? null
}

/** Deux commits abrégés à des longueurs différentes désignent le même si l'un préfixe l'autre. */
function memeCommit(a: string, b: string): boolean {
  return Math.min(a.length, b.length) >= LONGUEUR_MIN && (a.startsWith(b) || b.startsWith(a))
}

/** La version du `replace` du module de la scène et son commentaire de fin de ligne, lus dans `go.mod`. */
function ligneDuReplace(goMod: string): { version: string; commentaire: string | null } | null {
  const module = MODULE_SCENE.replace(/[./-]/g, '\\$&')
  const re = new RegExp(`^replace\\s+${module}\\s+=>\\s+\\S+\\s+(\\S+)(?:\\s*//\\s*(.*?))?\\s*$`, 'm')
  const m = re.exec(goMod)
  return m ? { version: m[1], commentaire: m[2] ?? null } : null
}

type LigneReplace = NonNullable<ReturnType<typeof ligneDuReplace>>

/**
 * Le commit de la moitié WEB que désigne le `replace` : celui de la pseudo-version, sinon celui du commentaire d'une étiquette
 * `// commit <hex>`. Quand une étiquette ne change que le module Go (le paquet web reste celui d'une étiquette plus ancienne),
 * le commentaire le dit : `// commit <hex Go> ; web <hex du paquet web>` ; le paquet web est alors comparé à ce second commit.
 */
function commitDuReplace(ligne: LigneReplace): string | null {
  const pseudo = commitDePseudoVersion(ligne.version)
  if (pseudo) return pseudo
  const commentaire = ligne.commentaire ?? ''
  const web = /;\s*web\s+([0-9a-f]{7,40})/.exec(commentaire)?.[1]
  return web ?? /^commit\s+([0-9a-f]{7,40})/.exec(commentaire)?.[1] ?? null
}

describe('fraîcheur : la scène web et la scène Go viennent du même commit', () => {
  it("le commit du paquet web est celui du replace de go.mod (pseudo-version ou commentaire d'étiquette)", () => {
    const goMod = readFileSync(resolve(racineDuDepot(), 'apps/go-api/go.mod'), 'utf8')
    const ligne = ligneDuReplace(goMod)
    expect(ligne, 'go.mod ne porte plus de replace pour le module de la scène').not.toBeNull()
    const commitGo = ligne ? commitDuReplace(ligne) : null
    expect(
      commitGo,
      `le replace de la scène est l'étiquette ${ligne?.version} sans commit : ajouter en fin de ligne « // commit <7 caractères hexadécimaux au moins du commit de l'étiquette> »`,
    ).not.toBeNull()

    const pkg = JSON.parse(readFileSync(resolve(racineWeb(), 'node_modules', PAQUET, 'package.json'), 'utf8')) as {
      version?: string
      sourceCommit?: string
    }
    const commitWeb = commitDuPaquet(pkg)
    expect(commitWeb, `le paquet ${pkg.version} n'annonce pas son commit (sourceCommit ou -integration.<commit>)`).not.toBeNull()

    expect(
      memeCommit(commitWeb ?? '', commitGo ?? ''),
      `paquet web au commit ${commitWeb}, module Go au commit ${commitGo} : monter l'un des deux (docs/COMMANDS.md, « Updating the 3D scene »)`,
    ).toBe(true)
  })

  it('auto-preuve : les lecteurs de commit et la comparaison', () => {
    expect(commitDePseudoVersion('v0.0.0-20261130084620-51c26f174223')).toBe('51c26f174223')
    expect(commitDePseudoVersion('v1.2.0')).toBeNull()
    expect(commitDuPaquet({ version: '0.0.0-integration.896ebd28' })).toBe('896ebd28')
    expect(commitDuPaquet({ version: '1.2.0', sourceCommit: '896ebd28ccdd86b78155c2be766401619e50cfe9' })).toBe(
      '896ebd28ccdd86b78155c2be766401619e50cfe9',
    )
    expect(commitDuPaquet({ version: '1.2.0' })).toBeNull()
    expect(memeCommit('896ebd28', '896ebd28ccdd')).toBe(true)
    expect(memeCommit('896ebd28', '51c26f174223')).toBe(false)
    expect(memeCommit('896e', '896ebd28ccdd')).toBe(false)
  })

  it('auto-preuve : le replace se lit dans go.mod', () => {
    const goMod = `module x\n\nreplace ${MODULE_SCENE} => github.com/JGtm/installation-08 v0.0.0-20261130084620-51c26f174223\n`
    expect(ligneDuReplace(goMod)).toEqual({ version: 'v0.0.0-20261130084620-51c26f174223', commentaire: null })
    expect(ligneDuReplace('module x\n')).toBeNull()
  })

  it('auto-preuve : une étiquette se lit par son commentaire, sans commentaire elle échoue', () => {
    const base = `module x\n\nreplace ${MODULE_SCENE} => github.com/JGtm/installation-08 v0.1.2-levelup.1`
    const avec = ligneDuReplace(`${base} // commit 1b9bd9e6e8c6\n`)
    expect(avec).toEqual({ version: 'v0.1.2-levelup.1', commentaire: 'commit 1b9bd9e6e8c6' })
    expect(avec && commitDuReplace(avec)).toBe('1b9bd9e6e8c6')
    const sans = ligneDuReplace(`${base}\n`)
    expect(sans && commitDuReplace(sans)).toBeNull()
    expect(commitDuReplace({ version: 'v0.1.2-levelup.1', commentaire: 'commit 1b9bd9' })).toBeNull()
    expect(commitDuReplace({ version: 'v0.0.0-20261130084620-51c26f174223', commentaire: null })).toBe('51c26f174223')
  })
})
