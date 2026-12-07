/**
 * Garde-rail — LE PLAFOND DES FICHES NE REDEVIENT PAS UN POURCENTAGE DE LA CARTE.
 *
 * CE QU'IL PROTÈGE, et pourquoi un test plutôt qu'un commentaire. Le bloc des fiches était
 * plafonné à `max-h-[62%]` : 62 % de la rangée, dont la hauteur est celle de la colonne carte.
 * Tant que la carte mesurait 480 px, ce pourcentage valait une promesse stable. Depuis que la
 * carte s'adapte à l'écran (2026-09-02), le même pourcentage vaut 479 px sur un poste et 405 px
 * sur un autre — et à 405, un 4v4 (442 px de fiches) est tronqué.
 *
 * Le piège est qu'un pourcentage se relit très bien : « 62 % de la colonne » a l'air d'une
 * décision de mise en page raisonnable. Rien dans sa forme ne dit qu'il est adossé à une
 * hauteur devenue variable. C'est exactement le genre de valeur qu'une revue future
 * réintroduirait de bonne foi — d'où ce test, qui refuse la FORME et pas seulement la valeur.
 *
 * CE QU'IL N'INTERDIT PAS : les pourcentages ailleurs dans la page, ni `max-h-[60vh]` sur la
 * pile empilée sous `xl` (celle-là se mesure contre la FENÊTRE, pas contre la carte : elle ne
 * bouge pas quand le terrain change de taille).
 */
import { readFileSync } from '@/lib/srcFs.testutil'
import { resolve } from 'node:path'

import { describe, expect, it } from 'vitest'

import { racineWeb } from '../test/featureFiles'

/**
 * Les fichiers qui posent la colonne des équipes et du fil : le Standard, dont la colonne est celle de
 * `COTES_COLONNE_STANDARD`, et le Cinéma / Cinéma, qui gardent le bloc des fiches plafonné à 30 rem.
 */
const STANDARD = resolve(racineWeb(), 'src/features/match-replay/ui/frames/ReplayStandardFrame.tsx')
const CINEMA = resolve(racineWeb(), 'src/features/match-replay/ui/frames/ReplayCinemaFrame.tsx')

describe('garde-rail : la hauteur des fiches ne dépend plus de celle de la carte', () => {
  const standard = readFileSync(STANDARD, 'utf8')
  const src = readFileSync(CINEMA, 'utf8')
  const sources = [standard, src]

  it('aucun plafond exprimé en pourcentage de la rangée sur le bloc des fiches', () => {
    // `@grille-xl/page:max-h-[NN%]` est la forme exacte qui a causé la régression : un pourcentage qui se
    // résout contre la colonne carte, donc contre une hauteur désormais élastique.
    for (const source of sources) expect(source).not.toMatch(/@grille-xl\/page:max-h-\[\d+%\]/)
  })

  it('le plafond borne bien les DEUX cotés : la taille des fiches et la place laissée au fil', () => {
    // Sans le second terme, une colonne courte donnerait tout aux fiches et rien au fil ;
    // sans le premier, un BTB à 24 fiches remplirait toute la colonne.
    expect(src).toContain('@grille-xl/page:max-h-[30rem]')
    // Le plancher du fil vit dans la CELLULE DU FIL (`ReplayFeedOrPanel` : le panneau de joueur y prend la
    // place du fil), que le cadre monte à sa place.
    expect(src).toContain('<ReplayFeedOrPanel')
    expect(readFileSync(resolve(__dirname, 'ReplayFeedOrPanel.tsx'), 'utf8')).toContain('@grille-xl/page:min-h-[12rem]')
  })

  // LA LEÇON DU 2026-09-02, ET ELLE A COÛTÉ UNE LIVRAISON POUR RIEN. La première version de ce
  // plafond s'écrivait `xl:max-h-[min(30rem,calc(100%-12rem))]` — une seule classe qui disait
  // les deux bornes. Elle est passée au typecheck, aux tests, au lint et a été livrée : le test
  // ci-dessus vérifiait la CHAÎNE, et la chaîne était bien là. Mais `calc(100%-12rem)` n'est pas
  // du CSS valide (les opérateurs + et - y exigent des espaces), Tailwind ne produisait donc
  // AUCUNE règle, et les fiches se retrouvaient sans plafond du tout.
  //
  // Un test qui grep une chaîne ne peut pas juger du CSS qu'elle produit. Ce qu'il PEUT faire,
  // c'est interdire la construction qui l'a rendu aveugle.
  it('aucun calc() dans une valeur arbitraire — la syntaxe qui a rendu le grep aveugle', () => {
    for (const source of sources) expect(source).not.toContain('calc(')
  })

  it('sur une colonne courte, c est le PLANCHER du fil qui fait céder les fiches', () => {
    // Les fiches sont rétrécissables (`min-h-0`, plus de `shrink-0`) et le fil porte un
    // plancher : c'est ce couple qui répartit. Avec `shrink-0` sur les fiches, un 4v4 dans une
    // colonne de 400 px prendrait tout et le fil n'aurait rien — le plancher ne servirait
    // alors à rien, puisque rien ne pourrait lui céder la place.
    expect(src).toMatch(/min-h-0[^"]*@grille-xl\/page:max-h-\[30rem\]/)
    expect(src).not.toMatch(/shrink-0[^"]*@grille-xl\/page:max-h-\[30rem\]/)
  })
})

describe('garde-rail : la colonne du Standard n a plus de plafond en rem, ses équipes cèdent devant le fil', () => {
  const source = readFileSync(STANDARD, 'utf8')

  it('aucun plafond de 30 rem : la colonne a la largeur de ses cotes et les équipes ne sont plus bornées à part', () => {
    expect(source).not.toContain('30rem')
    expect(source).not.toMatch(/max-h-\[\d+rem\]/)
  })

  it('le fil a un plancher nommé, lu sur les cotes, jamais un nombre posé dans le JSX', () => {
    expect(source).toContain('minHeightPx={FIL_STANDARD_HAUTEUR_MIN_PX}')
    expect(readFileSync(resolve(__dirname, 'ReplayFeedOrPanel.tsx'), 'utf8')).toContain('minHeight: minHeightPx')
  })

  it('sous le seuil xl la colonne a une HAUTEUR fixe, pas un plafond : le fil ne fait pas grandir la page pendant la lecture', () => {
    // Avec `max-h-[80vh]`, la colonne posée sous la carte prenait la hauteur de son contenu : le fil grandissait
    // à chaque élimination lue, la page avec lui, jusqu'au plafond (constaté le 2026-12-02 sur l'application de bureau).
    for (const colonne of [source, readFileSync(CINEMA, 'utf8')]) {
      expect(colonne).toMatch(/flex h-\[80vh\] flex-col[^"]*@grille-xl\/page:absolute @grille-xl\/page:inset-0 @grille-xl\/page:h-auto/)
      expect(colonne).not.toContain('max-h-[80vh]')
    }
  })

  it('les équipes ne sont pas posées dans un bloc qui ne rétrécit pas : c est leur part qui défile', () => {
    expect(source).not.toMatch(/shrink-0/)
    expect(source).toContain('<ReplayRosterColumn')
    const roster = readFileSync(resolve(__dirname, 'ReplayRosterColumn.tsx'), 'utf8')
    expect(roster).toContain("' min-h-0 overflow-y-auto overflow-x-hidden'")
  })
})
