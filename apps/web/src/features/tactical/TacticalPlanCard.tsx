/**
 * TacticalPlanCard — la carte du plan de l'écran unique : bandeau (nom de la carte, aide ⓘ, résumé de ce qui est dessiné, bouton des
 * réglages), bandeau d'état des lectures d'artefact, puis le fond de la carte, le calque de la lecture par-dessus, la commande de zoom
 * dans l'angle bas-droit et la rampe verticale de la légende au bord droit. Les réglages sont UN panneau (`TacticalSettings`).
 *
 * ─── LE FOND NE BOUGE JAMAIS (retours rejeu L2, 2026-09-23) ──────────────────────────────────
 *
 * La carte est TOUJOURS rendue dès qu'une carte est connue, et le cadre + le fond vivent dans
 * `TacticalPlanFond`, qui ne reçoit que la carte, le calage, la hauteur et le cadrage. Ce qui se
 * pose PAR-DESSUS dépend de l'état du plan (`etatDuPlan`, `plan.logic.ts`) :
 *   - `attente`    : l'indicateur de chargement, sur le cadre déjà posé (au rapport par défaut tant
 *                    qu'aucune carte n'est connue) ;
 *   - `relecture`  : l'ancien calque, sa légende et ses messages d'état ESTOMPÉS sous « Mise à
 *                    jour… » (décision Q26) ;
 *   - `echec`      : le message (panne de la lecture ou de son périmètre, composition impossible),
 *                    le fond reste ;
 *   - `hors_filtre`: « Aucun match sur cette carte dans le filtre », sans lecture ;
 *   - `sans_carte` : rien (la colonne des cartes dit pourquoi) ;
 *   - `pret`       : le calque, ou l'état vide du plan (un titre seul).
 *
 * ─── LE REPÈRE EST LE CADRE DU FOND, LA VUE EST SA FENÊTRE ───────────────────────────────────
 *
 * Le calque projette sur le CALAGE publié avec chaque fond (`useTacticalMapBackgroundFrame`),
 * exactement comme « Occupation du terrain » de la vue match et le rejeu 2D ; une carte sans fond
 * figé retombe sur ses propres bornes. Le zoom (`useCadrageDuPlan`, les gestes du rejeu 2D) en tire
 * la FENÊTRE visible, sur laquelle se projettent l'image du fond, la chaleur, les zones nommées
 * (peintre du rejeu, `planPaint.ts`), la sélection et l'étiquette. La boîte prend la hauteur que la
 * fenêtre du navigateur lui laisse (`useHauteurDuPlan`), au rapport du fond.
 *
 * COULEURS : rampe d'INTENSITÉ pour les grandeurs neutres (des morts, des frags, du temps) ; rampe
 * DIVERGENTE pour les lectures SIGNÉES (« victoires − défaites », « solde ») — leur zéro a deux
 * côtés, et la rampe d'intensité effacerait tout le côté négatif. Unité, source et rampe viennent de
 * la question À LAQUELLE LA LECTURE RÉPOND (`questionServie`), jamais de la question demandée.
 */
import { useMemo, useRef } from 'react'

import { RELIEF_VIEW_TEXT } from '@/components/map-relief/text'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { ReplayZoomControl } from '@/features/match-replay/ui/ReplayZoomControl'
import type { TacticalContribution, TacticalGrappe, TacticalRaster } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import { normalizeCalloutZones, type CalloutZoneReady } from '@/lib/replay/calloutsPaint'

import type { TacticalText } from './i18n'
import { cadrageDuFond, infoDuPlan, MARGE_LEGENDE, type EtatDuPlan } from './plan.logic'
import { useTacticalMapBackgroundFrame } from './queries'
import { aspectDuPlan, dimensionsDuPlan, ESTOMPE } from './tacticalLecture.logic'
import { AvisSurLeFond, IndicateurDeLecture, PastilleDEtage } from './TacticalPlanAvis'
import { CalqueDuPlan, EtiquetteDeZone } from './TacticalPlanCalque'
import { TacticalPlanFond } from './TacticalPlanFond'
import { CoucheDesCoequipiers, PiedDuPlan, type LectureDeLaToile } from './TacticalPlanCoequipiers'
import { CoucheDesTueurs } from './TacticalPlanTueurs'
import {
  planEmptyReason,
  titreDuPlanVide,
  repereDuPlan,
  statusMessages,
  unitForQuestion,
  type TacticalQuestion,
  type TacticalQui,
} from './tacticalView.logic'
import { pointsDeLaCouche, rolesPresents } from './tueurs.logic'
import type { EtatDeLaSequence } from './sequenceCause.logic'
import { zonesInCut } from '@/lib/replay/reliefViewLogic'
import { useCadrageDuPlan, useMemoireDuCadrage, type MemoireDuCadrage } from './useCadrageDuPlan'
import { useOrientationDuPlan } from './useOrientationDuPlan'
import { useRognageDesZones } from './useRognageDesZones'
import { useTacticalRelief } from './useTacticalRelief'
import { SCENE_VIDE } from './mort.logic'
import { calquesSansHauteur, nomDeLEtage } from './reliefPlan.logic'
import { BoutonsDuCadre } from './TacticalFullFrame'
import { TacticalMenuDesCartes, type MenuDesCartes } from './TacticalMenuDesCartes'
import { TacticalSettings } from './TacticalSettings'
import type { CadreDeLaPage } from './useCadreDeLaPage'
import { usePeinture } from './usePeinture'
import { RampeVerticale } from './TacticalPlanLegende'
import type { TacticalVies } from './vies.logic'
import { sceneDeLaVue, type VueDeMort } from './vueDeMort'

/** Les calques de la vue que le panneau allume et éteint (les zones nommées ont leur propre champ). */
type CalqueDeLaVue = 'chaleur' | 'tueurs' | 'coequipiers'

/** Les réglages du plan que la vue tient (état local, jamais dans l'URL) et que le panneau lit et écrit. */
export interface ReglagesDuPlan {
  question: TacticalQuestion
  onQuestionChange: (question: TacticalQuestion) => void
  /** Le panneau s'ouvre : l'intention de changer de lecture, qui précharge celles que le cache n'a pas. */
  onQuestionIntent?: () => void
  qui: TacticalQui
  onQuiChange: (qui: TacticalQui) => void
  /** Une composition d'escouade est choisie dans la barre de filtres. */
  escouadeDisponible: boolean
  /** « Escouade » est demandé sans composition : la lecture reste sur « Moi », la ligne le dit et le sélecteur de la barre s'ouvre. */
  escouadeEnAttente: boolean
  spawn: string
  onSpawnChange: (spawn: string) => void
  /** Les apparitions qui forment les grappes ; changer de valeur remet le filtre de grappe à « Toutes ». */
  vies: TacticalVies
  onViesChange: (vies: TacticalVies) => void
  grappes: readonly TacticalGrappe[]
  /** Les contours et noms des zones nommées sont peints sur le plan. */
  zonesVisibles: boolean
  onZonesVisiblesChange: (visibles: boolean) => void
  /** La chaleur, la couche des tueurs et victimes et la scène des coéquipiers sont peintes (tous allumés d'origine). */
  chaleurVisible: boolean
  tueursVisibles: boolean
  coequipiersVisibles: boolean
  onCalqueChange: (calque: CalqueDeLaVue, visible: boolean) => void
  /** « Réapparitions adverses » est proposée dans la liste « Lecture » (capability `spawn_forecast` du titre). */
  reapparitionsDisponibles?: boolean
  /** « Réapparitions adverses » est choisie dans la liste : la vue d'analyse change de lecture. */
  onReapparitions?: () => void
  /** Le panneau des réglages est ouvert. Il vit dans la vue, pas dans la carte : changer de lecture remplace la carte du plan, pas le panneau. */
  panneauOuvert: boolean
  onPanneauOuvert: (ouvert: boolean) => void
  /** La coupe par étage (`null` = « Tout »), tenue par la vue pour la même raison ; une autre carte repart de « Tout ». */
  coupe: number | null
  onCoupe: (z: number | null) => void
  /** Le cadrage du plan de placement (zoom, centre) quand on le quitte pour une autre lecture : il le retrouve au retour. */
  memoireDuCadrage: MemoireDuCadrage
  /** Remet les réglages de la vue à leur état d'origine (le fond et l'orientation, partagés avec le rejeu, le sont par le panneau). */
  onReset: () => void
}

export interface TacticalPlanCardProps {
  t: TacticalText
  locale: Locale
  playerSlug: string
  /** La carte affichée ; '' = aucune encore (le cadre garde le rapport par défaut). */
  mapId: string
  /** Le nom de la carte affichée ; '' = aucun titre. */
  titre: string
  /** La question À LAQUELLE `lecture` RÉPOND (`questionServie`). */
  question: TacticalQuestion
  /** La lecture AFFICHÉE : la courante, ou la précédente pendant une relecture. */
  lecture: TacticalRaster | undefined
  etat: EtatDuPlan
  /** En échec : les coéquipiers introuvables (composition impossible), `null` pour une panne. */
  inconnus: string[] | null
  /** Le nom de la zone choisie, posé à côté de sa cellule sur le plan ; `null` tant qu'il n'est pas connu. */
  etiquette: string | null
  reglages: ReglagesDuPlan
  /** La cellule choisie, entourée sur le plan — `null` tant que rien n'est cliqué. */
  selected: { col: number; row: number } | null
  /** Le point MONDE d'un clic sur le plan ; la vue retient la cellule servie qu'il vise. */
  onPointSelect: (point: { x: number; y: number }) => void
  /** Les contributions de la zone choisie ([] sans zone) : la couche « autre joueur » en tire ses traits et points. */
  contributions: readonly TacticalContribution[]
  /** L'index de la contribution mise en avant (tuile ou point survolé), `null` sinon. */
  survol: number | null
  onSurvol: (index: number | null) => void
  /** L'index de la contribution choisie (clic sur une tuile ou un point), `null` sinon. */
  choisie: number | null
  onChoisir: (index: number) => void
  /** La vue de la mort choisie (instantané, séquence) ; `null` = vue de la zone. */
  vue?: VueDeMort | null
  /** L'état de la zone « séquence » du pied du plan pour la contribution choisie ; `null` = aucune zone. */
  etatSequence?: EtatDeLaSequence | null
  /** Le plein cadre et la colonne repliable, tenus par la page : au plein cadre, le plan prend toute la place que la page lui laisse. */
  cadre: CadreDeLaPage
  /** Les cartes jouées : au plein cadre, le nom de la carte les propose (la colonne des cartes y est masquée). */
  menuCartes: MenuDesCartes
}

export function TacticalPlanCard({
  t,
  locale,
  playerSlug,
  mapId,
  titre,
  question,
  lecture,
  etat,
  inconnus,
  etiquette,
  reglages,
  selected,
  onPointSelect,
  contributions,
  survol,
  onSurvol,
  choisie,
  onChoisir,
  vue = null,
  etatSequence = null,
  cadre,
  menuCartes,
}: TacticalPlanCardProps) {
  // LE CADRE DU FOND EST LE REPÈRE, quand il existe. Sans lecture, il donne encore le rapport.
  const cadreFond = useTacticalMapBackgroundFrame(playerSlug, mapId)
  const lue = etat === 'pret' || etat === 'relecture' ? lecture : undefined
  const carteRef = useRef<HTMLDivElement>(null)
  const cadreRef = useRef<HTMLDivElement>(null)
  // L'ORIENTATION EST CELLE DU REJEU 2D (même préférence, lue et écrite) : une carte
  // tournée dans le rejeu l'est ici, et inversement. Sans choix retenu
  // (Auto), la règle du rejeu s'applique à la zone de CE plan (`useOrientationDuPlan`).
  const { turns, hauteurMax, zoneRef, orientation } = useOrientationDuPlan(
    mapId,
    dimensionsDuPlan(cadreFond, lue?.bornes),
    carteRef,
    cadreRef,
    cadre.plein,
  )
  // LE RELIEF, SES TRAITS ET LA COUPE PAR ÉTAGE.
  const relief = useTacticalRelief(playerSlug, mapId, turns, reglages.coupe, reglages.onCoupe)
  const coupe = relief.floor.cut
  const repere = useMemo(
    () => (lue ? repereDuPlan(cadreFond, lue.bornes, lue.pas_m, turns) : null),
    [cadreFond, lue, turns],
  )
  const { scene, zoom, fenetre } = useCadrageDuPlan(repere, cadreFond, turns)
  useMemoireDuCadrage(zoom, repere !== null, reglages.memoireDuCadrage)
  const peinture = usePeinture(t, locale, question, lue, repere)
  const zones = useMemo(() => normalizeCalloutZones(lue?.zones), [lue?.zones])
  // Les zones nommées portent une hauteur : la coupe les filtre (liste fermée, `reliefPlan.logic`).
  const zonesCoupees = useMemo(() => zonesInCut(zones, coupe), [zones, coupe])
  const { pret: rognagePret, rognage } = useRognageDesZones(playerSlug, mapId, cadreFond)
  const zonesPeintes = reglages.zonesVisibles && rognagePret ? zonesCoupees : AUCUNE_ZONE
  // Une relecture, ou un fond / un étage qui se prépare : le plan précédent reste posé, atténué, sous « Mise à jour… ».
  const enMiseAJour = etat === 'relecture' || relief.pending
  const estompe = enMiseAJour ? ` ${ESTOMPE}` : ''
  const peintes = peinture.grid?.filled ?? 0
  const raisonVide = lue ? planEmptyReason(peintes, lue.matchs_retenus, lue.matchs_filtres) : null
  const messages = lue ? statusMessages(t, lue.matchs_en_attente ?? 0) : []
  // La couche n'existe que tant qu'une zone est choisie et que le plan est peint. Pendant une étape de la
  // séquence, le tueur est peint à sa position de l'instant par la couche des coéquipiers : celle des
  // tueurs se retire.
  const sequenceAffichee = vue?.sequence != null && vue.etape !== null
  const pointsTueurs = useMemo(
    () => (selected && lue && raisonVide === null && !sequenceAffichee ? pointsDeLaCouche(contributions) : []),
    [selected, lue, raisonVide, contributions, sequenceAffichee],
  )
  const sceneMort = useMemo(
    () => (selected && lue && raisonVide === null ? sceneDeLaVue(contributions, vue) : SCENE_VIDE),
    [selected, lue, raisonVide, contributions, vue],
  )
  // Une mort choisie (`vue`) : le nom de la zone (déjà en tête de la colonne de droite) se retire du plan.
  const mortSelectionnee = vue !== null
  // La toile suit la tête de lecture tant qu'une étape de la séquence est affichée (et non l'instantané).
  // Les calques que la coupe laisse entiers, listés dans l'infobulle du choix d'étage quand une coupe est choisie.
  const mentions = calquesSansHauteur(coupe, {
    chaleur: !!lue && raisonVide === null && reglages.chaleurVisible,
    tueurs: pointsTueurs.length > 0 && reglages.tueursVisibles,
    coequipiers: (sceneMort.marques.length > 0 || sceneMort.cercle !== null) && reglages.coequipiersVisibles,
  })
  const sequenceLue = vue?.sequence ?? null
  const lectureDeVue = vue?.lecture ?? null
  const enSequence = vue?.etape !== null && vue?.etape !== undefined
  const lectureDeLaToile = useMemo<LectureDeLaToile | null>(
    () => (sequenceLue && lectureDeVue && enSequence ? { sequence: sequenceLue, lecture: lectureDeVue } : null),
    [sequenceLue, lectureDeVue, enSequence],
  )

  return (
    <div ref={carteRef} className={cadre.plein ? 'flex min-h-0 min-w-0 flex-1 flex-col' : 'min-w-0'} aria-busy={enMiseAJour}>
      <SectionCard
        className={cadre.plein ? 'min-h-0 flex-1' : undefined}
        title={titre}
        label={titre || undefined}
        titleAdornment={titleWithInfo(lue ? infoDuPlan(t, locale, question, lue, peintes) : null, {
          trailing: (
            <span className="flex items-center gap-2">
              <span className="text-[11.5px] font-normal text-muted-foreground" data-testid="tactical-plan-resume">
                {resumeDuPlan(t, reglages)}
              </span>
              <TacticalSettings
                t={t}
                locale={locale}
                reglages={reglages}
                lecture={reglages.question}
                relief={relief}
                orientation={orientation}
                zonesDisponibles={zones.length > 0}
                zoneChoisie={selected !== null}
                calquesSansHauteur={mentions}
              />
              <BoutonsDuCadre t={t} cadre={cadre} />
            </span>
          ),
          testId: 'tactical-plan-title',
          labelNode: cadre.plein ? <TacticalMenuDesCartes t={t} titre={titre} menu={menuCartes} /> : undefined,
        })}
      >
        {messages.length > 0 && (
          <div role="status" className={`px-3 pt-1.5 text-xs text-warning${estompe}`} data-testid="tactical-plan-status">
            {messages.map((msg) => (
              <p key={msg}>{msg}</p>
            ))}
          </div>
        )}
        <div
          ref={zoneRef}
          className={`relative mx-3 mb-3 mt-2.5 flex justify-center${cadre.plein ? ' min-h-0 flex-1 items-center' : ''}`}
          style={{ paddingRight: MARGE_LEGENDE }}
        >
          <TacticalPlanFond
            playerSlug={playerSlug}
            mapId={mapId}
            aspect={aspectDuPlan(cadreFond, repere, turns)}
            hauteurMax={hauteurMax}
            cadreRef={cadreRef}
            cadrage={cadrageDuFond(scene, fenetre, turns)}
            surface={relief.surface}
            enAttente={relief.pending}
          >
            {lue && raisonVide === null && (
              <CalqueDuPlan
                grid={peinture.grid}
                chaleur={reglages.chaleurVisible}
                repere={repere}
                fenetre={fenetre}
                zoom={zoom}
                ramp={peinture.ramp}
                zones={zonesPeintes}
                rognage={rognage}
                reliefLines={relief.linesLayer}
                locale={locale}
                selected={selected}
                onPointSelect={onPointSelect}
                estompe={estompe}
              />
            )}
            {repere && pointsTueurs.length > 0 && reglages.tueursVisibles && (
              <CoucheDesTueurs
                t={t}
                locale={locale}
                repere={repere}
                fenetre={fenetre}
                contributions={contributions}
                points={pointsTueurs}
                survol={survol}
                onSurvol={onSurvol}
                choisie={choisie}
                onChoisir={onChoisir}
                estompe={estompe}
              />
            )}
            {repere && reglages.coequipiersVisibles && (sceneMort.marques.length > 0 || sceneMort.cercle !== null) && (
              <CoucheDesCoequipiers repere={repere} fenetre={fenetre} scene={sceneMort} estompe={estompe} lecture={lectureDeLaToile} />
            )}
            {repere && selected && etiquette && !mortSelectionnee && (
              <EtiquetteDeZone selected={selected} repere={repere} fenetre={fenetre} texte={etiquette} estompe={estompe} />
            )}
            <AvisSurLeFond t={t} etat={etat} inconnus={inconnus} estompe={estompe}>
              {lue && raisonVide ? titreDuPlanVide(t, raisonVide) : null}
            </AvisSurLeFond>
            <IndicateurDeLecture t={t} etat={etat} fondEnAttente={relief.pending} />
            <PastilleDEtage t={t} etage={nomDeLEtage(relief.floor, RELIEF_VIEW_TEXT[locale].floorRankFmt)} />
            {mapId && <ReplayZoomControl zoom={zoom} locale={locale} />}
          </TacticalPlanFond>
          <RampeVerticale
            t={t}
            legende={lue && raisonVide === null && reglages.chaleurVisible ? peinture.legende : null}
            ramp={peinture.ramp}
            unite={unitForQuestion(t, question)}
            estompe={estompe}
          />
        </div>
        <PiedDuPlan t={t} locale={locale} scene={sceneMort} vue={vue} roles={rolesPresents(pointsTueurs)} etatSequence={etatSequence} />
      </SectionCard>
    </div>
  )
}

const AUCUNE_ZONE: readonly CalloutZoneReady[] = []

/** Ce que le plan dessine, en quelques mots : « Morts · Moi ». */
function resumeDuPlan(t: TacticalText, reglages: ReglagesDuPlan): string {
  const lecture = t.analysisQuestions.find((q) => q.id === reglages.question)?.label ?? ''
  const joueurs = { moi: t.whoMe, escouade: t.whoSquad, adv: t.whoOpponents }[reglages.qui]
  return `${lecture} · ${joueurs}`
}
