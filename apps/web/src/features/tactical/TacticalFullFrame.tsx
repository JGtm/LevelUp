/**
 * TacticalFullFrame — LE PLEIN CADRE de la page Tactique : le corps de la vue (plan et colonne d'analyse), les boutons qui y entrent
 * et en sortent, et le rail du bouton de repli de la colonne. La mise en page en nombres est dans `pleinCadre.logic`.
 *
 * UN SEUL CORPS POUR LES DEUX MODES, ET LES MÊMES NŒUDS : le corps change de classe, jamais de place dans l'arbre. Entrer au plein
 * cadre ne remonte donc ni le plan ni la colonne : la lecture, la zone choisie, le zoom et l'orientation restent ceux d'avant. Hors
 * plein cadre : la grille « plan | colonne » de la page. Au plein cadre : un cadre fixe sur toute la fenêtre (comme le Cinéma du
 * rejeu), où le plan prend toute la place, suivi du rail puis de la colonne.
 *
 * LA COLONNE REPLIABLE POUSSE LE PLAN : ouverte, elle réduit le plan, qui se redessine à sa nouvelle taille. Son bouton de repli est
 * dans le RAIL, une bande de largeur fixe réservée à la frontière entre le plan et la colonne, colonne ouverte comme repliée : il ne
 * se pose sur rien de ce que porte le plan (légende de la chaleur, pavé de zoom, bouton des réglages).
 *
 * ÉCHAP quitte le plein cadre, une couche à la fois (`useDismissable`, la pile des couches : menu des réglages, infobulle, mort
 * choisie d'abord ; la vue pose la couche). Les chaînes viennent de `tactical.frame.*`.
 */
import { useEffect, type ReactNode } from 'react'

import type { TacticalText } from './i18n'
import { LARGEUR_COLONNE_PX, LARGEUR_RAIL_PX, HAUTEUR_POIGNEE_PX, RETRAIT_POIGNEE_PX } from './pleinCadre.logic'
import type { CadreDeLaPage } from './useCadreDeLaPage'

/** L'identifiant de la colonne d'analyse : ce que ses boutons de repli commandent (`aria-controls`). */
const ID_COLONNE = 'tactical-colonne-analyse'

const CORPS_STANDARD = 'grid min-w-0 grid-cols-1 items-start gap-3 lg:grid-cols-[minmax(0,1fr)_var(--tac-zone-l)]'
const CORPS_PLEIN = 'fixed inset-0 z-40 flex min-h-0 overflow-hidden overscroll-contain bg-background p-3'
const COLONNE_PLEIN = 'min-h-0 flex-none self-stretch [contain:size]'

const BOUTON =
  'inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-md border border-border bg-background px-2.5 text-[11.5px] font-normal leading-none text-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'

function Fleche({ sortante = false }: { sortante?: boolean }) {
  return (
    <svg viewBox="0 0 16 16" width={13} height={13} fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={sortante ? 'M6 2v4H2M10 14v-4h4M6 6L2 2M10 10l4 4' : 'M2 6V2h4M14 10v4h-4M2 2l4 4M14 14l-4-4'} />
    </svg>
  )
}

/** Le bouton « Plein cadre », ou, au plein cadre, « Analyse » (la colonne) et « Quitter le plein cadre ». */
export function BoutonsDuCadre({ t, cadre }: { t: TacticalText; cadre: CadreDeLaPage }) {
  const f = t.frame
  if (!cadre.plein) {
    return (
      <button type="button" onClick={cadre.entrer} title={f.enter} className={BOUTON} data-testid="tactical-plein-cadre">
        <Fleche />
        {f.enter}
      </button>
    )
  }
  return (
    <>
      <button
        type="button"
        onClick={cadre.basculerColonne}
        aria-expanded={cadre.colonneOuverte}
        aria-controls={ID_COLONNE}
        title={cadre.colonneOuverte ? f.analysisClose : f.analysisOpen}
        className={BOUTON}
        data-testid="tactical-analyse"
      >
        {f.analysis}
      </button>
      <button type="button" onClick={cadre.quitter} title={f.exit} className={BOUTON} data-testid="tactical-quitter-plein-cadre">
        <Fleche sortante />
        {f.exit}
        <kbd className="rounded border border-border px-1 text-[10px] text-muted-foreground">{f.exitKey}</kbd>
      </button>
    </>
  )
}

/** Le rail : une bande de largeur fixe réservée au bouton de repli, qui se tient à la hauteur du bandeau du plan. */
function RailDeLaColonne({ t, cadre }: { t: TacticalText; cadre: CadreDeLaPage }) {
  const f = t.frame
  const libelle = cadre.colonneOuverte ? f.analysisClose : f.analysisOpen
  return (
    <div className="flex flex-none justify-center" style={{ width: LARGEUR_RAIL_PX, paddingTop: RETRAIT_POIGNEE_PX }} data-testid="tactical-rail">
      <button
        type="button"
        onClick={cadre.basculerColonne}
        aria-expanded={cadre.colonneOuverte}
        aria-controls={ID_COLONNE}
        aria-label={libelle}
        title={libelle}
        style={{ height: HAUTEUR_POIGNEE_PX }}
        className="flex w-full cursor-pointer items-center justify-center rounded-md border border-border bg-card text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
        data-testid="tactical-colonne-poignee"
      >
        <svg viewBox="0 0 16 16" width={12} height={12} fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" className={cadre.colonneOuverte ? '' : 'rotate-180'}>
          <path d="M6 3l5 5-5 5" />
        </svg>
      </button>
    </div>
  )
}

/**
 * Le corps de la vue : le plan, puis (au plein cadre) le rail, puis la colonne d'analyse.
 *
 * @param classeColonne  la classe de la colonne HORS plein cadre (elle est alors l'élément de la grille de la page).
 */
export function CorpsDeLaVue({
  t, cadre, plan, colonne, classeColonne, estompe, occupe,
}: {
  t: TacticalText
  cadre: CadreDeLaPage
  plan: ReactNode
  colonne: ReactNode
  classeColonne: string
  /** L'estompage d'une relecture : sur la colonne, dans les deux modes (`''` sans relecture). */
  estompe: string
  /** Une lecture, un fond ou un étage se recalcule : le corps est annoncé occupé. */
  occupe: boolean
}) {
  const ouverte = cadre.plein && cadre.colonneOuverte
  // Entrer au plein cadre, en sortir, ouvrir ou replier la colonne redimensionnent le plan et déplacent le bouton des réglages sans que la
  // fenêtre change : on l'annonce, comme le rejeu à chaque bascule de cadre (le panneau ancré se recale, les mesures du plan se refont).
  useEffect(() => {
    window.dispatchEvent(new Event('resize'))
  }, [cadre.plein, ouverte])
  let classe = classeColonne
  if (cadre.plein) classe = ouverte ? COLONNE_PLEIN : 'hidden'
  return (
    <div
      className={cadre.plein ? CORPS_PLEIN : CORPS_STANDARD}
      aria-busy={occupe}
      data-plein-cadre={cadre.plein ? '' : undefined}
      data-testid="tactical-analysis-body"
    >
      {plan}
      {cadre.plein && <RailDeLaColonne t={t} cadre={cadre} />}
      <div id={ID_COLONNE} className={`${classe} ${estompe}`.trim()} style={ouverte ? { width: LARGEUR_COLONNE_PX } : undefined}>
        {colonne}
      </div>
    </div>
  )
}
