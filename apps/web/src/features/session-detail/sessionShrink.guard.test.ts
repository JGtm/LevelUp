/**
 * Garde-rail — LA COLONNE DE GAUCHE DOIT SUIVRE SA COLONNE, DRAWER DE COMPARAISON OUVERT.
 *
 * LE BUG QUE CE TEST VERROUILLE (rapporté le 2026-09-22, deux fois). Drawer ouvert, les
 * blocs et les graphes de la colonne de gauche gardaient leur largeur de pleine page et
 * passaient sous le drawer, alors que « avant, ça réduisait bien ».
 *
 * DEUX CAUSES SUPERPOSÉES, et la seconde est la vraie.
 *
 * 1. `min-width: auto`. L'ouverture du drawer fait passer la colonne principale de BLOC à
 *    GRILLE (`grid` + `grid-rows-subgrid`). Un enfant de bloc a `min-width: 0` et suit son
 *    parent ; un ÉLÉMENT DE GRILLE (ou de flex) a `min-width: auto` et refuse de descendre sous
 *    la largeur intrinsèque de son contenu. Entre la grille racine et une carte de graphe, TOUT
 *    maillon qui est un élément de grille ou de flex doit donc porter `min-width: 0` — un seul
 *    maillon manquant fige la chaîne entière.
 *
 * 2. LE NOMBRE DE COLONNES SE LIT SUR LA FENÊTRE, PAS SUR LA LARGEUR DE LA COLONNE. Un palier
 *    de fenêtre (`xl:grid-cols-2`) reste vrai tant que la fenêtre est large, que la colonne soit
 *    pleine page ou divisée par le drawer : deux pistes étroites pour des cartes dessinées pleine
 *    page. Une grille de cette page décide donc sur la largeur de la boîte de contenu (la grille
 *    racine : `@grille-xl/page:`) ou sur sa propre largeur (la rangée de deux graphes :
 *    `auto-fit` sur une piste minimale), jamais sur un palier de fenêtre.
 *
 * CE QUE CE TEST SURVEILLE, ET SEULEMENT ÇA : le gabarit des rangées de graphes (aucun palier de
 * fenêtre, une piste minimale) et la présence des classes qui rendent la chaîne rétrécissable. Il
 * ne juge ni la mise en page ni l'espacement (aucun moteur de rendu ici : jsdom ne calcule pas de
 * largeurs).
 */
import { describe, it, expect } from 'vitest'

import { PAIR_GRID_CLASS } from './_chartSections'

// import.meta.glob (Vite) charge chaque source comme chaîne brute — même mécanique que
// detail-section.guard.test.ts / section-card.guard.test.ts, pas de dépendance à node:fs.
const sources = import.meta.glob(
  ['/src/features/session-detail/*.tsx', '/src/components/ui/section-card.tsx'],
  { query: '?raw', import: 'default', eager: true },
) as Record<string, string>

function source(path: string): string {
  const code = sources[path]
  expect(code, `source introuvable : ${path} (chemin déplacé ? mettre à jour ce garde-rail)`).toBeTypeOf(
    'string',
  )
  return code
}

describe('garde-rail rétrécissement de la colonne de session (drawer de comparaison)', () => {
  it('le glob ne perd pas ses sources à scanner', () => {
    // Un glob qui ne matche plus rien rendrait le test vert pour de mauvaises raisons.
    expect(Object.keys(sources).length).toBeGreaterThan(30)
  })

  it('une rangée de deux graphes décide sur sa propre largeur, jamais sur un palier de fenêtre', () => {
    // Une piste minimale : deux colonnes seulement quand la rangée en loge deux, une seule sinon,
    // dans la colonne pleine page comme dans chaque moitié de la comparaison.
    expect(PAIR_GRID_CLASS).toContain('repeat(auto-fit,minmax(min(100%,22rem),1fr))')
    expect(PAIR_GRID_CLASS).not.toMatch(/(?:^|[\s:])(?:sm|md|lg|xl|2xl):/)
    expect(PAIR_GRID_CLASS).not.toContain('grid-cols-2')
  })

  it('la rangée de deux graphes laisse rétrécir la rangée ET les cartes', () => {
    expect(PAIR_GRID_CLASS).toContain('min-w-0')
    // `[&>*]:min-w-0` : les cartes sont les ÉLÉMENTS de cette grille — c'est sur elles que
    // `min-width: auto` mord, pas sur la rangée.
    expect(PAIR_GRID_CLASS).toContain('[&>*]:min-w-0')
  })

  it('aucune rangée de deux graphes ne réécrit le littéral hors du gabarit', () => {
    const code = source('/src/features/session-detail/_chartSections.tsx')
    // Le littéral d'origine, celui qui manquait les `min-w-0` ET se réglait sur la fenêtre.
    expect(code).not.toMatch(/className="grid gap-6 xl:grid-cols-2"/)
    // Toute grille à deux colonnes de ce module passe par `PAIR_GRID_CLASS`.
    const inlineGrids = code.match(/className="[^"]*\bgrid-cols-2\b[^"]*"/g) ?? []
    expect(
      inlineGrids,
      `Rangée de deux graphes écrite à la main : passer par PAIR_GRID_CLASS (_chartSections.tsx).`,
    ).toEqual([])
  })

  it('la colonne principale remet à zéro le min-width de ses enfants quand elle devient une grille', () => {
    const code = source('/src/features/session-detail/SessionDetailPage.tsx')
    // La branche `drawerOpen` de la colonne principale : c'est elle qui pose `grid`,
    // donc c'est elle qui doit poser la remise à zéro et le filet de débordement.
    const branch = code.match(
      /'overflow-x-clip[^']*@grille-xl\/page:grid @grille-xl\/page:grid-rows-subgrid[^']*'/,
    )
    expect(
      branch,
      "La branche drawerOpen de la colonne principale a changé : vérifier qu'elle porte toujours [&>*]:min-w-0 et overflow-x-clip",
    ).not.toBeNull()
    expect(branch?.[0]).toContain('[&>*]:min-w-0')
    // `clip` et NON `hidden` : `hidden` établirait un conteneur de scroll qui casserait le
    // `position: sticky` du header L3 (même raisonnement que la piste du drawer).
    expect(branch?.[0]).toContain('overflow-x-clip')
    expect(branch?.[0]).not.toContain('overflow-hidden')
  })

  it('les paires de cartes de « Frags et usages » passent par le gabarit', () => {
    // Les paires A|B, C|D, G|H décident leur nombre de colonnes par `PAIR_GRID_CLASS` — jamais par
    // un littéral de grille. « Appui reçu » est seule, sur toute la largeur : aucune grille à deux
    // colonnes non plus.
    expect(source('/src/features/session-detail/SessionColumnBody.tsx')).toMatch(/className=\{PAIR_GRID_CLASS\}/)
    for (const path of [
      '/src/features/session-detail/SessionColumnBody.tsx',
      '/src/features/session-detail/SessionCoordinationSection.tsx',
    ]) {
      const code = source(path)
      expect(code.match(/className="[^"]*\bgrid-cols-2\b[^"]*"/g) ?? [], path).toEqual([])
    }
  })

  it('chaque rangée partagée de la comparaison peut rétrécir', () => {
    const code = source('/src/features/session-detail/SessionColumnBody.tsx')
    const row = code.match(/data-session-section=\{key\}[\s\S]{0,200}?className="([^"]*)"/)
    expect(row, 'La rangée partagée de la comparaison a changé de forme').not.toBeNull()
    expect(row?.[1]).toContain('min-w-0')
  })

  it('la carte d’une rangée partagée s’étire sous les titres, jamais sur toute la rangée', () => {
    // Une carte `h-full` posée sous un titre de groupe ou de sous-groupe valait 100 % de la RANGÉE
    // et débordait de la hauteur du titre sur la rangée suivante. La rangée est une colonne
    // flexible ; la case du contenu (`flex-1`) porte l'étirement de la carte.
    const code = source('/src/features/session-detail/SessionColumnBody.tsx')
    const row = code.match(/data-session-section=\{key\} className="([^"]*)"/)
    expect(row, 'La rangée partagée de la comparaison a changé de forme').not.toBeNull()
    expect(row?.[1]).toContain('flex-col')
    expect(row?.[1]).not.toContain('h-full')
    expect(code).toMatch(/className="[^"]*\bflex-1\b[^"]*\[&>\*:only-child\]:h-full[^"]*"/)
  })

  it('la carte de section partagée porte min-w-0', () => {
    // SectionCard est un ÉLÉMENT de grille dans les rangées à deux cartes des sections
    // Usages / Coordination : sans `min-width: 0` elle refuse de suivre sa piste.
    expect(source('/src/components/ui/section-card.tsx')).toMatch(/relative flex min-w-0 flex-col/)
  })

  it('aucune section de la colonne ne décide son nombre de colonnes sur la fenêtre', () => {
    // Le défaut de fond : UNE section qui garde un palier de fenêtre suffit à faire déborder la
    // colonne, puisque ce palier reste vrai quand le drawer la coupe en deux.
    const fautifs: string[] = []
    for (const [path, code] of Object.entries(sources)) {
      if (!path.startsWith('/src/features/session-detail/')) continue
      for (const m of code.match(/className=\{?["'`][^"'`]*\b(?:sm|md|lg|xl|2xl):grid-cols-[^"'`]*["'`]/g) ?? []) {
        fautifs.push(`${path} → ${m}`)
      }
    }
    expect(
      fautifs,
      'Palier de fenêtre figé dans une section de la colonne : le nombre de colonnes se décide sur la largeur de la boîte de contenu (@grille-…/page:) ou sur celle de la rangée (PAIR_GRID_CLASS).',
    ).toEqual([])
  })
})
