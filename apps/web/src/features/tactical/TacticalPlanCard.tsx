/**
 * TacticalPlanCard — la carte du plan de l'écran unique : bandeau (nom de la carte, aide ⓘ, trois
 * réglages en pilules), bandeau d'état des lectures d'artefact, puis le fond de la carte, le calque
 * de la lecture par-dessus, la commande de zoom dans l'angle bas-droit et la rampe verticale de la
 * légende au bord droit.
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

import { heatmapRampTokens } from '@/components/charts/heatmapColors'
import { SectionCard } from '@/components/ui/section-card'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { ReplayZoomControl } from '@/features/match-replay/ui/ReplayZoomControl'
import { resolveToken } from '@/lib/accessibility/resolveToken'
import { useColorPaletteVersion } from '@/lib/accessibility/useColorPaletteVersion'
import type { TacticalContribution, TacticalGrappe, TacticalRaster } from '@/lib/api/types'
import { intlLocale } from '@/lib/formatters'
import type { Locale } from '@/lib/i18n/locale'
import { normalizeCalloutZones, type CalloutZoneReady } from '@/lib/replay/calloutsPaint'
import { heatRamp, heatRampDivergent } from '@/lib/replay/heatPaint'

import { RAMPE_HAUTEUR_PX } from './cockpit.logic'
import type { TacticalText } from './i18n'
import {
  cadrageDuFond,
  infoDuPlan,
  legendeDuPlan,
  MARGE_LEGENDE,
  rampeVerticale,
  type BornesDeLegende,
  type EtatDuPlan,
} from './plan.logic'
import { useTacticalMapBackgroundFrame, useTacticalMapBackgroundPlan } from './queries'
import { aspectDuPlan, dimensionsDuPlan, ESTOMPE } from './tacticalLecture.logic'
import { AvisSurLeFond, IndicateurDeLecture } from './TacticalPlanAvis'
import { CalqueDuPlan, EtiquetteDeZone } from './TacticalPlanCalque'
import { TacticalPlanFond } from './TacticalPlanFond'
import { CoucheDesCoequipiers, PiedDuPlan, type LectureDeLaToile } from './TacticalPlanCoequipiers'
import { CoucheDesTueurs } from './TacticalPlanTueurs'
import {
  grilleDuPlan,
  planEmptyReason,
  titreDuPlanVide,
  repereDuPlan,
  statusMessages,
  unitForQuestion,
  type RepereTactique,
  type TacticalQuestion,
  type TacticalQui,
} from './tacticalView.logic'
import { pointsDeLaCouche, rolesPresents } from './tueurs.logic'
import type { EtatDeLaSequence } from './sequenceCause.logic'
import { isWallPlanDrawn } from '@/lib/replay/mapBackgroundVariant'
import { zonesInCut } from '@/lib/replay/reliefViewLogic'
import { useCadrageDuPlan } from './useCadrageDuPlan'
import { useOrientationDuPlan } from './useOrientationDuPlan'
import { useTacticalRelief, type TacticalRelief } from './useTacticalRelief'
import { SCENE_VIDE } from './mort.logic'
import { ETIQUETTE, PILULE } from './pilules'
import { LECTURE_REAPPARITIONS } from './reapparitions.logic'
import { TacticalPilulesFond } from './TacticalPilulesFond'
import { calquesSansHauteur, type CalqueSansHauteur } from './reliefPlan.logic'
import { PiluleLecture } from './TacticalPiluleLecture'
import { PilulesDeReapparition } from './TacticalPlanVies'
import type { TacticalVies } from './vies.logic'
import { sceneDeLaVue, type VueDeMort } from './vueDeMort'

/** Les trois réglages du bandeau (état local de la vue). */
export interface ReglagesDuPlan {
  question: TacticalQuestion
  onQuestionChange: (question: TacticalQuestion) => void
  /** La pilule « Lecture » est survolée ou prend le focus : l'intention de changer de lecture. */
  onQuestionIntent?: () => void
  qui: TacticalQui
  onQuiChange: (qui: TacticalQui) => void
  escouadeDisponible: boolean
  /** « Escouade » demandé sans composition : la lecture reste sur « Moi » et le bandeau le dit. */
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
  /** « Réapparitions adverses » est proposée dans la pilule « Lecture » (capability `spawn_forecast` du titre). */
  reapparitionsDisponibles?: boolean
  /** « Réapparitions adverses » est choisie dans la pilule : la vue d'analyse change de lecture. */
  onReapparitions?: () => void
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
}: TacticalPlanCardProps) {
  // LE CADRE DU FOND EST LE REPÈRE, quand il existe. Sans lecture, il donne encore le rapport.
  const cadreFond = useTacticalMapBackgroundFrame(playerSlug, mapId)
  const lue = etat === 'pret' || etat === 'relecture' ? lecture : undefined
  const carteRef = useRef<HTMLDivElement>(null)
  const cadreRef = useRef<HTMLDivElement>(null)
  // L'ORIENTATION ET LE PLAN DES MURS SONT CEUX DU REJEU 2D (mêmes préférences, lues seulement) : une carte
  // tournée dans le rejeu l'est ici, et son plan des murs s'y allume et s'éteint avec lui. Sans choix retenu
  // (Auto), la règle du rejeu s'applique à la zone de CE plan (`useOrientationDuPlan`).
  const { turns, showWallPlan, hauteurMax, zoneRef } = useOrientationDuPlan(
    mapId,
    dimensionsDuPlan(cadreFond, lue?.bornes),
    carteRef,
    cadreRef,
  )
  const planDesMurs = useTacticalMapBackgroundPlan(playerSlug, mapId)
  // LE RELIEF, SES TRAITS ET LA COUPE PAR ÉTAGE. Le fond posé (`relief.drawn`) décide des murs : en mode plan ils sont
  // déjà dans l'image du fond, le calque des murs se retire.
  const relief = useTacticalRelief(playerSlug, mapId, turns)
  const coupe = relief.floor.cut
  const repere = useMemo(
    () => (lue ? repereDuPlan(cadreFond, lue.bornes, lue.pas_m, turns) : null),
    [cadreFond, lue, turns],
  )
  const { scene, zoom, fenetre } = useCadrageDuPlan(repere, cadreFond, turns)
  const peinture = usePeinture(t, locale, question, lue, repere)
  const zones = useMemo(() => normalizeCalloutZones(lue?.zones), [lue?.zones])
  // Les zones nommées portent une hauteur : la coupe les filtre (liste fermée, `reliefPlan.logic`).
  const zonesCoupees = useMemo(() => zonesInCut(zones, coupe), [zones, coupe])
  const zonesPeintes = reglages.zonesVisibles ? zonesCoupees : AUCUNE_ZONE
  const estompe = etat === 'relecture' ? ` ${ESTOMPE}` : ''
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
  const murs = isWallPlanDrawn(showWallPlan, relief.drawn) && planDesMurs !== null
  const mentions = calquesSansHauteur(coupe, {
    chaleur: !!lue && raisonVide === null,
    murs,
    tueurs: pointsTueurs.length > 0,
    coequipiers: sceneMort.marques.length > 0 || sceneMort.cercle !== null,
  })
  const sequenceLue = vue?.sequence ?? null
  const lectureDeVue = vue?.lecture ?? null
  const enSequence = vue?.etape !== null && vue?.etape !== undefined
  const lectureDeLaToile = useMemo<LectureDeLaToile | null>(
    () => (sequenceLue && lectureDeVue && enSequence ? { sequence: sequenceLue, lecture: lectureDeVue } : null),
    [sequenceLue, lectureDeVue, enSequence],
  )

  return (
    <div ref={carteRef} className="min-w-0">
      <SectionCard
        title={titre}
        label={titre || undefined}
        titleAdornment={titleWithInfo(lue ? infoDuPlan(t, locale, question, lue, peintes) : null, {
          trailing: <ReglagesEnPilules t={t} zonesDisponibles={zones.length > 0} locale={locale} relief={relief} calquesSansHauteur={mentions} {...reglages} />,
          testId: 'tactical-plan-title',
        })}
      >
        {messages.length > 0 && (
          <div role="status" className={`px-3 pt-1.5 text-xs text-warning${estompe}`} data-testid="tactical-plan-status">
            {messages.map((msg) => (
              <p key={msg}>{msg}</p>
            ))}
          </div>
        )}
        <div ref={zoneRef} className="relative mx-3 mb-3 mt-2.5 flex justify-center" style={{ paddingRight: MARGE_LEGENDE }}>
          <TacticalPlanFond
            playerSlug={playerSlug}
            mapId={mapId}
            aspect={aspectDuPlan(cadreFond, repere, turns)}
            hauteurMax={hauteurMax}
            cadreRef={cadreRef}
            cadrage={cadrageDuFond(scene, fenetre, turns)}
            surface={relief.surface}
          >
            {lue && raisonVide === null && (
              <CalqueDuPlan
                grid={peinture.grid}
                repere={repere}
                fenetre={fenetre}
                zoom={zoom}
                ramp={peinture.ramp}
                zones={zonesPeintes}
                plan={murs ? planDesMurs : null}
                reliefLines={relief.linesLayer}
                locale={locale}
                selected={selected}
                onPointSelect={onPointSelect}
                estompe={estompe}
              />
            )}
            {repere && pointsTueurs.length > 0 && (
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
            {repere && (sceneMort.marques.length > 0 || sceneMort.cercle !== null) && (
              <CoucheDesCoequipiers repere={repere} fenetre={fenetre} scene={sceneMort} estompe={estompe} lecture={lectureDeLaToile} />
            )}
            {repere && selected && etiquette && !mortSelectionnee && (
              <EtiquetteDeZone selected={selected} repere={repere} fenetre={fenetre} texte={etiquette} estompe={estompe} />
            )}
            <AvisSurLeFond t={t} etat={etat} inconnus={inconnus} estompe={estompe}>
              {lue && raisonVide ? titreDuPlanVide(t, raisonVide) : null}
            </AvisSurLeFond>
            <IndicateurDeLecture t={t} etat={etat} />
            {mapId && <ReplayZoomControl zoom={zoom} locale={locale} />}
          </TacticalPlanFond>
          <RampeVerticale
            t={t}
            legende={lue && raisonVide === null ? peinture.legende : null}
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

const QUI_VALEURS: readonly TacticalQui[] = ['moi', 'escouade', 'adv']

/**
 * ReglagesEnPilules — « Lecture », « Joueurs », puis « Réapparition » et « Vies » (`PilulesDeReapparition`),
 * chacun en pilule (étiquette atténuée + valeur). « Escouade » reste CLIQUABLE sans composition : le clic ouvre le sélecteur de
 * composition de la barre (`onQuiChange`, cf. `useReglages`), la valeur reste atténuée et un texte
 * visible dit qu'aucune composition n'est choisie — la lecture, elle, reste sur « Moi ».
 */
function ReglagesEnPilules({
  t,
  question,
  onQuestionChange,
  onQuestionIntent,
  qui,
  onQuiChange,
  escouadeDisponible,
  escouadeEnAttente,
  spawn,
  onSpawnChange,
  vies,
  onViesChange,
  grappes,
  zonesVisibles,
  onZonesVisiblesChange,
  reapparitionsDisponibles = false,
  onReapparitions,
  zonesDisponibles,
  locale,
  relief,
  calquesSansHauteur,
}: ReglagesDuPlan & {
  t: TacticalText
  zonesDisponibles: boolean
  locale: Locale
  relief: TacticalRelief
  calquesSansHauteur: readonly CalqueSansHauteur[]
}) {
  const libelleQui: Record<TacticalQui, string> = { moi: t.whoMe, escouade: t.whoSquad, adv: t.whoOpponents }
  return (
    <span className="flex flex-wrap items-center gap-2" data-testid="tactical-plan-pills">
      <PiluleLecture
        t={t}
        valeur={question}
        onChange={(lecture) => (lecture === LECTURE_REAPPARITIONS ? onReapparitions?.() : onQuestionChange(lecture))}
        onIntent={onQuestionIntent}
        avecReapparitions={reapparitionsDisponibles}
      />
      <span role="group" aria-label={t.pillPlayers} className={PILULE}>
        <span className={ETIQUETTE}>{t.pillPlayers}</span>
        {QUI_VALEURS.map((valeur, i) => {
          const sansComposition = valeur === 'escouade' && !escouadeDisponible
          return (
            <button
              key={valeur}
              type="button"
              aria-pressed={qui === valeur}
              onClick={() => onQuiChange(valeur)}
              className={`px-[7px] aria-pressed:bg-primary aria-pressed:font-medium aria-pressed:text-primary-foreground ${sansComposition ? 'text-muted-foreground' : 'text-foreground'}${i > 0 ? ' border-l border-input' : ''}`}
            >
              {libelleQui[valeur]}
            </button>
          )
        })}
      </span>
      {escouadeEnAttente && (
        <span role="status" className="text-xs text-muted-foreground" data-testid="tactical-escouade-attente">
          {t.planSquadPending}
        </span>
      )}
      <PilulesDeReapparition
        t={t}
        spawn={spawn}
        onSpawnChange={onSpawnChange}
        grappes={grappes}
        vies={vies}
        onViesChange={onViesChange}
      />
      <TacticalPilulesFond locale={locale} relief={relief} note={{ t, calques: calquesSansHauteur }} />
      {zonesDisponibles && (
        <button
          type="button"
          aria-pressed={zonesVisibles}
          onClick={() => onZonesVisiblesChange(!zonesVisibles)}
          className="inline-flex h-7 items-center justify-center rounded-md border border-input bg-background px-2.5 text-[11.5px] font-normal leading-none text-muted-foreground aria-pressed:bg-primary aria-pressed:font-medium aria-pressed:text-primary-foreground"
        >
          {t.pillZones}
        </button>
      )}
    </span>
  )
}

/**
 * usePeinture — la légende, la rampe et la grille de peinture d'une lecture. La rampe est résolue
 * une fois par changement de palette d'accessibilité, jamais par cellule ; la légende la prélève.
 */
function usePeinture(
  t: TacticalText,
  locale: Locale,
  question: TacticalQuestion,
  lecture: TacticalRaster | undefined,
  repere: RepereTactique | null,
) {
  const paletteVersion = useColorPaletteVersion()
  const numFmt = useMemo(() => new Intl.NumberFormat(intlLocale(locale), { maximumFractionDigits: 2 }), [locale])
  const legende = lecture ? legendeDuPlan(lecture.echelle, unitForQuestion(t, question), (n) => numFmt.format(n)) : null
  const modeRampe = legende?.mode ?? 'intensity'
  const ramp = useMemo(() => {
    void paletteVersion
    const tokens = heatmapRampTokens(modeRampe).map(resolveToken)
    return modeRampe === 'divergent' ? heatRampDivergent(tokens) : heatRamp(tokens)
  }, [paletteVersion, modeRampe])
  const grid = useMemo(
    () => (lecture && repere ? grilleDuPlan(lecture.cellules ?? [], repere, lecture.echelle) : null),
    [lecture, repere],
  )
  return { legende, ramp, grid }
}

/**
 * RampeVerticale — la légende au bord droit, indépendante du fond : la rampe peinte en hauteur fixe,
 * la borne haute et l'unité en haut, la borne basse en bas. Sans lecture à décrire, la rampe
 * atténuée et l'unité seules.
 */
function RampeVerticale({
  t,
  legende,
  ramp,
  unite,
  estompe,
}: {
  t: TacticalText
  legende: BornesDeLegende | null
  ramp: readonly string[]
  unite: string
  estompe: string
}) {
  return (
    <div
      className={`pointer-events-none absolute right-0 top-1/2 w-[82px] -translate-y-1/2 text-[11px] leading-[14px] tabular-nums text-muted-foreground${estompe}`}
      style={{ height: RAMPE_HAUTEUR_PX }}
      data-testid="tactical-plan-legend"
    >
      {legende ? (
        <span
          role="img"
          aria-label={t.planLegendLabel(legende.lo, legende.hi)}
          data-mode={legende.mode}
          className="absolute bottom-0 left-0 top-0 w-2 rounded-full"
          style={{ background: rampeVerticale(ramp) }}
        />
      ) : (
        <span className="absolute bottom-0 left-0 top-0 w-2 rounded-full opacity-35" style={{ background: rampeVerticale(ramp) }} />
      )}
      <span className="absolute left-3.5 right-0 top-0">
        {legende && <b className="block font-medium text-foreground">{legende.hiNombre}</b>}
        {unite}
      </span>
      <span className="absolute bottom-0 left-3.5 right-0">
        <b className="block font-medium text-foreground">{legende ? legende.lo : '—'}</b>
      </span>
    </div>
  )
}
