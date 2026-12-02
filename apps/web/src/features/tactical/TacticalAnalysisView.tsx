/**
 * TacticalAnalysisView — le centre et la droite du cockpit : la carte du plan de la carte affichée
 * et, à sa droite, le détail de la zone choisie.
 *
 * Lecture / joueurs / réapparition PILOTENT UNE SEULE LECTURE (`useTacticalRaster`), sur le MÊME
 * périmètre que la liste des cartes (`matchIds`, `coequipiers` — résolus et passés par
 * `TacticalPage`, jamais refaits ici : une deuxième résolution du périmètre serait une deuxième
 * vérité). La lecture ne part que pour une carte LUE (`carteLue`) : une carte d'URL hors du filtre
 * ou pas encore jugée n'est jamais lue.
 *
 * L'ÉTAT DES RÉGLAGES VIT EN LOCAL (`useState`), PAS DANS L'URL : `tacticalScope.ts` ne porte que `carte`,
 * et les y ajouter pour des réglages de confort — perdus de toute façon au changement de carte — aurait
 * touché la route sans nécessité. Le panneau (`TacticalSettings`) les lit et les écrit ; le fond et l'orientation,
 * partagés avec le rejeu, gardent leur clé.
 *
 * LA CARTE DU PLAN EST TOUJOURS RENDUE (retours rejeu L2, 2026-09-23) : ce qui se pose sur le fond
 * dépend de l'état du plan (`etatDuPlan`) — premier chargement, relecture estompée sous « Mise à
 * jour… », échec (lecture, périmètre ou composition impossible), carte hors du filtre.
 *
 * LA ZONE LA PLUS CHAUDE EST PRÉSÉLECTIONNÉE (`useZone`) tant que l'utilisateur n'a rien choisi ; son
 * détail (`useTacticalCellule`) part quand la lecture est prête, et nomme la zone sur le plan. Elle
 * s'ÉCARTE par un re-clic sur elle, un clic loin de toute cellule, ou Échap (sans mort choisie) ; elle
 * ne revient alors qu'au changement de carte, de lecture, de joueurs, de réapparition ou de vies.
 */
import { useCallback, useMemo, useRef, useState } from 'react'

import type { TacticalContribution, TacticalMapCard, TacticalRaster } from '@/lib/api/types'
import { useCapability } from '@/lib/capabilities/capabilities'
import { useDismissable } from '@/lib/hooks/useDismissable'
import type { Locale } from '@/lib/i18n/locale'
import { useScopedCut } from '@/lib/replay/useScopedCut'

import { carteLue, type CarteEffective } from './cockpit.logic'
import type { TacticalText } from './i18n'
import { etatDuPlan } from './plan.logic'
import { usePrechargementDesLectures, useTacticalCellule, useTacticalRaster } from './queries'
import { TacticalReapparitionsView } from './TacticalReapparitionsView'
import { TacticalZoneCard } from './TacticalZoneCard'
import { classeRelecture, etatLecture, questionServie } from './tacticalLecture.logic'
import { CorpsDeLaVue } from './TacticalFullFrame'
import { TacticalPlanCard, type ReglagesDuPlan } from './TacticalPlanCard'
import type { MenuDesCartes } from './TacticalMenuDesCartes'
import type { CadreDeLaPage } from './useCadreDeLaPage'
import type { MemoireDuCadrage } from './useCadrageDuPlan'
import { basculerChoix } from './tueurs.logic'
import { trouveCellule, type TacticalQuestion, type TacticalQui } from './tacticalView.logic'
import { VIES_PAR_DEFAUT, viesEffectives, viesPostees, type TacticalVies } from './vies.logic'
import { useVueDeMort } from './useVueDeMort'
import {
  choixApresClic,
  choixDuClic,
  titreDeZone,
  zoneAffichee,
  ZONE_ECARTEE,
  zoneLaPlusChaude,
  type ChoixDeZone,
} from './zone.logic'

export interface TacticalAnalysisViewProps {
  playerSlug: string
  /** La carte affichée et d'où elle vient (`carteEffective`) ; `mapId` vide tant qu'aucune n'est connue. */
  carte: CarteEffective
  /** Nom affichable de la carte (celui que la liste des cartes connaît), '' sans carte. */
  mapName: string
  locale: Locale
  t: TacticalText
  /** Périmètre résolu par la barre L2 — même source que la liste des cartes. `null` = pas encore résolu. */
  matchIds: string[] | null
  /** Xuids de la composition choisie — même restriction que la liste des cartes. */
  coequipiers: string[]
  /** Le périmètre affiché est l'ANCIEN (un nouveau filtre est en cours de résolution). */
  perimetreEnRelecture?: boolean
  /** La résolution du périmètre a ÉCHOUÉ : la lecture, suspendue, ne répondra pas. */
  perimetreEnEchec?: boolean
  /** Les coéquipiers INTROUVABLES quand la composition est impossible, `null` sinon. */
  coequipiersInconnus?: string[] | null
  /**
   * L'angle « Escouade » est demandé sans composition (`true`) ou quitté pour un autre angle (`false`) : la page amène au sélecteur de
   * composition de la barre.
   */
  onDemandeComposition?: (enCours: boolean) => void
  /** Le plein cadre et la colonne d'analyse repliable, tenus par la page (la vue est recréée à chaque carte). */
  cadre: CadreDeLaPage
  /** Les cartes jouées (celles de la colonne des cartes) et le geste qui en choisit une : le nom de la carte les propose au plein cadre. */
  cartes: readonly TacticalMapCard[]
  onCarte: (mapId: string) => void
}

export function TacticalAnalysisView({
  playerSlug,
  carte,
  mapName,
  locale,
  t,
  matchIds,
  coequipiers,
  perimetreEnRelecture = false,
  perimetreEnEchec = false,
  coequipiersInconnus = null,
  onDemandeComposition,
  cadre,
  cartes,
  onCarte,
}: TacticalAnalysisViewProps) {
  const menuCartes = useMemo<MenuDesCartes>(() => ({ cartes, carteActive: carte.mapId, onSelect: onCarte }), [cartes, carte.mapId, onCarte])
  const reglages = useReglages(coequipiers, onDemandeComposition, carte.mapId)
  const { question, qui, spawn } = reglages
  const spawnForecast = useCapability('spawn_forecast')
  // Un titre sans `spawn_forecast` ne demande jamais « Toutes les vies » (le serveur la refuserait).
  const vies = viesEffectives(reglages.vies, spawnForecast)
  // LA LECTURE « RÉAPPARITIONS ADVERSES » remplace le plan et la colonne de zone ; elle n'existe que pour un
  // titre qui déclare `spawn_forecast` (même capability que « Vies »).
  const [reapparitions, setReapparitions] = useState(false)
  const reapparitionsActives = reapparitions && spawnForecast

  const params = useMemo(
    () => ({
      match_ids: carteLue(carte) ? matchIds : null,
      coequipiers,
      question,
      qui,
      spawn: spawn || undefined,
      vies: viesPostees(vies),
    }),
    [carte, matchIds, coequipiers, question, qui, spawn, vies],
  )
  const { etat, lecture, questionLue } = useLecturePlan(playerSlug, carte.mapId, params, question, {
    enRelecture: perimetreEnRelecture,
    enEchec: perimetreEnEchec || coequipiersInconnus !== null,
  })
  const etatPlan = etatDuPlan(carte.origine, etat)
  const lectureAffichee = etatPlan === 'pret' || etatPlan === 'relecture' ? lecture : undefined
  // L'INTENTION DE CHANGER DE LECTURE (le panneau des réglages s'ouvre) précharge les lectures
  // que le cache n'a pas : choisir l'une d'elles ensuite est instantané.
  const precharger = usePrechargementDesLectures(
    playerSlug,
    carte.mapId,
    params,
    t.analysisQuestions.map((q) => q.id),
  )
  const zone = useZone({
    playerSlug,
    mapId: carte.mapId,
    cle: `${carte.mapId}:${question}:${qui}:${spawn}:${vies}`,
    lecture: lectureAffichee,
    pret: etatPlan === 'pret' && !reapparitionsActives,
    params,
  })
  // La contribution mise en avant, partagée par la tuile et le plan ; remise à zéro avec la zone.
  const { survol, setSurvol, choisie, choisir, fermer } = useContributionChoisie(zone.cle)
  // ÉCHAP, UNE COUCHE PAR FRAPPE : au plein cadre, la zone affichée reste (Échap y quitte le cadre) ; hors plein cadre, il l'écarte.
  useEchapEcarteLaZone(zone.selected !== null && choisie === null && !cadre.plein, zone.ecarter)
  // La mort choisie se referme AVANT le plein cadre, qu'elle ait été choisie avant ou après son ouverture.
  useDismissable(cadre.plein, () => (choisie !== null ? fermer() : cadre.quitter()), { outside: null })
  const { vue, etatSequence } = useVueDeMort(playerSlug, carte.mapId, zone.contributions, choisie)
  const reglagesDuPlan = {
    ...reglages,
    onQuestionChange: (q: TacticalQuestion) => {
      reglages.onQuestionChange(q)
      setReapparitions(false)
    },
    onQuestionIntent: etatPlan === 'pret' ? precharger : undefined,
    reapparitionsDisponibles: spawnForecast,
    onReapparitions: () => setReapparitions(true),
    onReset: () => {
      reglages.onReset()
      setReapparitions(false)
    },
  }

  if (reapparitionsActives) {
    return (
      <TacticalReapparitionsView
        playerSlug={playerSlug}
        carte={carte}
        mapName={mapName}
        locale={locale}
        t={t}
        matchIds={matchIds}
        coequipiers={coequipiers}
        lecture={lectureAffichee}
        etat={etatPlan}
        inconnus={coequipiersInconnus}
        reglages={{ ...reglagesDuPlan, grappes: lectureAffichee?.grappes ?? [] }}
        cadre={cadre}
        menuCartes={menuCartes}
      />
    )
  }

  return (
    <CorpsDeLaVue
      t={t}
      cadre={cadre}
      occupe={etatPlan === 'attente' || etatPlan === 'relecture'}
      // LA COLONNE PREND LA HAUTEUR DE LA CARTE DU PLAN (trois colonnes) : `contain: size` l'empêche
      // de peser sur la rangée, l'étirement lui donne la hauteur du plan, et sa liste défile.
      classeColonne="min-h-0 @grille-lg/page:self-stretch @grille-lg/page:[contain:size]"
      estompe={classeRelecture(etatPlan === 'relecture')}
      plan={
        <TacticalPlanCard
          t={t}
          locale={locale}
          playerSlug={playerSlug}
          mapId={carte.mapId}
          titre={mapName}
          question={questionLue}
          lecture={lecture}
          etat={etatPlan}
          inconnus={coequipiersInconnus}
          etiquette={zone.cellule && zone.detail.data ? titreDeZone(t, true, zone.detail.data) : null}
          reglages={{ ...reglagesDuPlan, grappes: lectureAffichee?.grappes ?? [] }}
          selected={zone.selected}
          onPointSelect={zone.choisir}
          contributions={zone.contributions}
          survol={survol}
          onSurvol={setSurvol}
          choisie={choisie}
          onChoisir={choisir}
          vue={vue}
          etatSequence={etatSequence}
          cadre={cadre}
          menuCartes={menuCartes}
        />
      }
      colonne={
        <TacticalZoneCard
          t={t}
          locale={locale}
          playerSlug={playerSlug}
          question={questionLue}
          signee={lectureAffichee?.echelle.symetrique ?? false}
          pasM={lectureAffichee?.pas_m ?? 0}
          cellule={zone.cellule}
          detail={zone.detail}
          survol={survol}
          onSurvol={setSurvol}
          choisie={choisie}
          onChoisir={choisir}
          bilan={zone.detail.data?.bilan}
          vue={vue}
        />
      }
    />
  )
}

/** Les calques allumés d'origine : tous. */
const CALQUES_D_ORIGINE = { zones: true, chaleur: true, tueurs: true, coequipiers: true }

/**
 * useReglages — l'état des réglages du plan que la vue tient : ce qui doit survivre au remplacement de la carte du plan quand la lecture
 * change (le panneau ouvert, la coupe par étage, le cadrage) autant que les réglages eux-mêmes. Le fond et l'orientation, partagés avec le
 * rejeu, ne sont pas ici.
 *
 * « Escouade » SANS COMPOSITION (rien de choisi, ou composition vidée dans la barre) : la lecture reste sur « Moi » plutôt que d'envoyer un
 * axe que le serveur refuse (arbitrage du 2026-09-06 : l'angle Escouade est la composition choisie, jamais les coéquipiers de chaque
 * match). Le clic est retenu et signalé (`onDemandeComposition`) : la page ouvre le sélecteur, et l'angle s'applique dès qu'une composition
 * est choisie.
 */
function useReglages(
  coequipiers: readonly string[],
  onDemandeComposition: ((enCours: boolean) => void) | undefined,
  mapId: string,
): Omit<ReglagesDuPlan, 'grappes'> {
  const [question, setQuestion] = useState<TacticalQuestion>('morts')
  const [qui, setQui] = useState<TacticalQui>('moi')
  const [spawn, setSpawn] = useState('')
  const [vies, setVies] = useState<TacticalVies>(VIES_PAR_DEFAUT)
  const [calques, setCalques] = useState(CALQUES_D_ORIGINE)
  const [panneauOuvert, setPanneauOuvert] = useState(false)
  const [coupe, setCoupe] = useScopedCut(mapId)
  const memoireDuCadrage = useRef<MemoireDuCadrage['current']>(null)
  const escouadeDisponible = coequipiers.length > 0
  const escouadeEnAttente = qui === 'escouade' && !escouadeDisponible
  return {
    question,
    onQuestionChange: setQuestion,
    qui: escouadeEnAttente ? 'moi' : qui,
    onQuiChange: (valeur) => {
      setQui(valeur)
      onDemandeComposition?.(valeur === 'escouade' && !escouadeDisponible)
    },
    escouadeDisponible,
    escouadeEnAttente,
    spawn,
    onSpawnChange: setSpawn,
    vies,
    // L'identifiant d'une grappe se calcule sur les apparitions retenues : celui d'une valeur de `vies`
    // n'existe pas dans l'autre, le filtre revient donc à « Toutes ».
    onViesChange: (valeur) => {
      if (valeur === vies) return
      setVies(valeur)
      setSpawn('')
    },
    zonesVisibles: calques.zones,
    onZonesVisiblesChange: (visible) => setCalques((c) => ({ ...c, zones: visible })),
    chaleurVisible: calques.chaleur,
    tueursVisibles: calques.tueurs,
    coequipiersVisibles: calques.coequipiers,
    onCalqueChange: (calque, visible) => setCalques((c) => ({ ...c, [calque]: visible })),
    panneauOuvert,
    onPanneauOuvert: setPanneauOuvert,
    coupe,
    onCoupe: setCoupe,
    memoireDuCadrage,
    onReset: () => {
      setQuestion('morts')
      setQui('moi')
      setSpawn('')
      setVies(VIES_PAR_DEFAUT)
      setCalques(CALQUES_D_ORIGINE)
      onDemandeComposition?.(false)
    },
  }
}

/**
 * useZoneChoisie — la cellule choisie sur le plan, remise à zéro quand la lecture change de forme
 * (`cle`). Ajustée PENDANT LE RENDU (patron React « adjusting state when a prop changes »), pas dans
 * un effet : un effet ferait clignoter l'ancienne cellule un rendu de plus.
 */
function useZoneChoisie(cle: string) {
  const [choix, setChoix] = useState<ChoixDeZone>(null)
  const [cleAnterieure, setCleAnterieure] = useState(cle)
  if (cle !== cleAnterieure) {
    setCleAnterieure(cle)
    if (choix !== null) setChoix(null)
  }
  return [choix, setChoix] as const
}

/** Le focus est-il dans un champ de saisie (ou un élément éditable) ? Échap y appartient au champ. */
function champDeSaisieActif(): boolean {
  const el = document.activeElement
  return el instanceof HTMLElement && (el.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName))
}

/**
 * useEchapEcarteLaZone — Échap écarte la zone affichée (`actif`), UNE COUCHE PAR FRAPPE (la pile de `useDismissable`) : le panneau
 * des réglages, une infobulle ou une mort choisie, ouverts après elle, se ferment d'abord. Inactif tant qu'une mort est choisie, et
 * au plein cadre (Échap y quitte le cadre). Il ne prend pas la touche d'un champ de saisie.
 */
function useEchapEcarteLaZone(actif: boolean, ecarter: () => void) {
  useDismissable(
    actif,
    () => {
      if (!champDeSaisieActif()) ecarter()
    },
    { outside: null },
  )
}

/** Aucune contribution : une référence stable, pour que les mémos de la couche ne se recalculent pas. */
const AUCUNE_CONTRIBUTION: TacticalContribution[] = []

/**
 * useContributionChoisie — la contribution survolée et la contribution CHOISIE (clic sur sa tuile ou
 * son point), partagées par la liste et le plan. Le choix tient jusqu'à un re-clic ou Échap, et se
 * remet à zéro avec la zone, la lecture, les joueurs et la réapparition (`cle`) — ajusté pendant le
 * rendu, comme `useZoneChoisie`. C'est l'état qui ouvre la vue d'une mort (l'étape de la séquence et sa
 * lecture vivent dans `useVueDeMort` : une autre mort, ou un re-clic, repart du début de sa séquence).
 */
function useContributionChoisie(cle: string) {
  const [survol, setSurvol] = useState<number | null>(null)
  const [choisie, setChoisie] = useState<number | null>(null)
  const [cleAnterieure, setCleAnterieure] = useState(cle)
  if (cle !== cleAnterieure) {
    setCleAnterieure(cle)
    if (survol !== null) setSurvol(null)
    if (choisie !== null) setChoisie(null)
  }
  // ÉCHAP REFERME LA MORT CHOISIE : une couche de la pile, fermée avant la zone et avant le plein cadre.
  useDismissable(choisie !== null, () => setChoisie(null), { outside: null })
  return {
    survol,
    setSurvol,
    choisie,
    choisir: (index: number) => {
      setChoisie((courante) => basculerChoix(courante, index))
    },
    fermer: () => setChoisie(null),
  }
}

type ParamsLecture = Parameters<typeof useTacticalRaster>[2]

/**
 * useLecturePlan — la lecture du plan, son ÉTAT (`etatLecture`) et la question À LAQUELLE elle
 * répond.
 *
 * LA LECTURE AFFICHÉE est la réponse courante, ou la PRÉCÉDENTE pendant une relecture
 * (`placeholderData`) ; une lecture en échec — la sienne ou celle de son PÉRIMÈTRE — n'affiche rien
 * de périmé comme courant. Unité, légende et source se calculent sur `questionLue`.
 */
function useLecturePlan(
  playerSlug: string,
  mapId: string,
  params: ParamsLecture,
  question: TacticalQuestion,
  perimetre: { enRelecture: boolean; enEchec: boolean },
) {
  const raster = useTacticalRaster(playerSlug, mapId, params)
  const etat = etatLecture({
    aDesDonnees: raster.data !== undefined,
    enEchec: raster.isError || perimetre.enEchec,
    surPlaceholder: raster.isPlaceholderData,
    perimetreEnRelecture: perimetre.enRelecture,
  })
  const lecture = etat === 'echec' ? undefined : raster.data
  const questionLue = lecture ? questionServie(lecture.question, question) : question
  return { etat, lecture, questionLue }
}

/**
 * useZone — la zone affichée par la colonne de droite et son DÉTAIL.
 *
 * LA ZONE LA PLUS CHAUDE EST PRÉSÉLECTIONNÉE (D10) tant que l'utilisateur n'a rien choisi ; son choix
 * est remis à zéro quand la lecture change de forme (`cle` : carte, lecture, joueurs, réapparition).
 * Le détail (`useTacticalCellule`) porte le MÊME périmètre que le raster, plus l'adresse ; il attend
 * la fin d'une relecture (`pret`) : le `pas_m` d'une réponse PRÉCÉDENTE n'adresse pas forcément la
 * même cellule dans la nouvelle.
 */
function useZone({
  playerSlug,
  mapId,
  cle,
  lecture,
  pret,
  params,
}: {
  playerSlug: string
  mapId: string
  cle: string
  /** La lecture AFFICHÉE (courante ou en relecture), `undefined` sinon. */
  lecture: TacticalRaster | undefined
  pret: boolean
  params: ParamsLecture
}) {
  const [choix, setChoix] = useZoneChoisie(cle)
  const chaude = lecture ? zoneLaPlusChaude(lecture.cellules ?? [], lecture.echelle.symetrique) : null
  const selected = zoneAffichee(choix, chaude ? { col: chaude.col, row: chaude.lig } : null)
  const ecarter = useCallback(() => setChoix(ZONE_ECARTEE), [setChoix])
  const cellule = selected && lecture ? trouveCellule(lecture.cellules ?? [], selected.col, selected.row) : null
  const requete = useTacticalCellule(
    playerSlug,
    mapId,
    selected && lecture && pret ? { col: selected.col, lig: selected.row, pas_m: lecture.pas_m } : null,
    params,
  )
  return {
    selected,
    // L'identité de la zone et de ses contributions : le survol qui en dépend ne survit pas à un changement.
    cle: `${cle}:${selected?.col}:${selected?.row}`,
    contributions: selected ? (requete.data?.contributions ?? AUCUNE_CONTRIBUTION) : AUCUNE_CONTRIBUTION,
    // Un clic sur la zone affichée, ou loin de toute cellule servie, l'écarte (choixApresClic).
    choisir: (point: { x: number; y: number }) => {
      const cliquee = lecture ? choixDuClic(lecture.cellules ?? [], point, lecture.pas_m) : null
      setChoix(choixApresClic(selected, cliquee))
    },
    ecarter,
    cellule,
    detail: {
      data: requete.data,
      isPending: requete.isPending && selected !== null,
      isError: requete.isError && selected !== null,
    },
  }
}
