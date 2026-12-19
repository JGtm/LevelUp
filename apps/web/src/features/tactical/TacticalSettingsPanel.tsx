/**
 * TacticalSettingsPanel — LE PANNEAU DES RÉGLAGES DU PLAN : trois rubriques (Lecture, Carte, Calques) en une colonne qui défile, dans
 * la coquille et avec les lignes que partagent tous les panneaux de réglages (`components/settings-panel`) — celui du rejeu est de la
 * même famille. Il remplace les pilules éparpillées du bandeau.
 *
 * RIEN N'EST MASQUÉ : un réglage sans objet reste à sa place, grisé, avec UNE phrase qui dit pourquoi (`tacticalSettings.logic`) ; le
 * curseur d'étage est toujours là. Une seule infobulle, près du mot « Étage », liste les calques que la coupe laisse entiers.
 *
 * LES RÉGLAGES PARTAGÉS AVEC LE REJEU gardent leur clé : le fond (`relief.setStyle`, le style du fond du rejeu) et l'orientation (la
 * préférence par carte du rejeu). Les autres vivent dans l'état de la vue.
 *
 * ON EN SORT PAR ÉCHAP OU PAR LA CROIX, PAS PAR UN CLIC DEHORS : le plan reste utilisable pendant qu'on règle.
 */
import { useEffect, useRef, useState, type ReactNode, type RefObject } from 'react'

import { RELIEF_VIEW_TEXT } from '@/components/map-relief/text'
import { FloorRow } from '@/components/settings-panel/FloorRow'
import { ListRow, RubricHeader, SegmentedRow, SwitchRow, type ChoiceOption } from '@/components/settings-panel/SettingRows'
import { SettingsPanelFooter } from '@/components/settings-panel/SettingsPanelFooter'
import { SettingsPanelShell } from '@/components/settings-panel/SettingsPanelShell'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import { useDismissable } from '@/lib/hooks/useDismissable'
import { useAnchoredPanel } from '@/lib/layout/useAnchoredPanel'
import type { MapBackgroundVariant } from '@/lib/replay/mapBackgroundVariant'
import type { QuarterTurns } from '@/lib/replay/orientation'

import type { ReglagesDuPlan } from './TacticalPlanCard'
import type { TacticalText } from './i18n'
import { LECTURE_REAPPARITIONS } from './reapparitions.logic'
import { noteSansHauteur } from './reliefPlan.logic'
import {
  calquesVisibles,
  contexteDuPanneau,
  ecrireCalque,
  remettreLesReglages,
  type TacticalSettingsProps,
} from './tacticalSettingsModel'
import {
  TACTICAL_LAYERS,
  TACTICAL_RUBRICS,
  TACTICAL_ROWS,
  availability,
  layersMaster,
  optionReason,
  type TacticalLayerId,
  type TacticalPanelContext,
  type TacticalRowDef,
  type TacticalRubricId,
} from './tacticalSettings.logic'
import { VIES_VALEURS } from './vies.logic'

/** La largeur du panneau, en px : la position en a besoin pour le tenir dans la fenêtre. */
const PANEL_WIDTH = 340

export function TacticalSettingsPanel({
  props,
  triggerRef,
  onClose,
}: {
  props: TacticalSettingsProps
  triggerRef: RefObject<HTMLElement | null>
  onClose: () => void
}) {
  const { t } = props
  const s = t.settings
  const panelRef = useRef<HTMLDivElement>(null)
  const pos = useAnchoredPanel(triggerRef, PANEL_WIDTH)
  const [status, setStatus] = useState('')
  // L'INTENTION DE CHANGER DE LECTURE : ouvrir le panneau précharge les lectures que le cache n'a pas, choisir l'une d'elles ensuite est instantané.
  const intent = useRef(props.reglages.onQuestionIntent)
  useEffect(() => {
    intent.current = props.reglages.onQuestionIntent
  })
  useEffect(() => {
    intent.current?.()
  }, [])
  // ÉCHAP FERME ; LE CLIC DEHORS NE FERME PAS : le plan reste utilisable pendant le réglage.
  useDismissable(true, onClose, { ref: panelRef, outside: null })
  const ctx = contexteDuPanneau(props)
  return (
    <SettingsPanelShell
      panelRef={panelRef}
      ariaLabel={s.panelTitle}
      position={pos}
      width={PANEL_WIDTH}
      header={<h2 className="text-[13px] font-semibold">{s.panelTitle}</h2>}
      closeLabel={s.close}
      onClose={onClose}
      status={status}
      footer={
        <SettingsPanelFooter
          text={s.footer}
          onReset={() => remettreLesReglages(props)}
          onDone={() => setStatus(s.statusReset)}
        />
      }
    >
      {TACTICAL_RUBRICS.map((rubric) => (
        <Rubric key={rubric} rubric={rubric} props={props} ctx={ctx} />
      ))}
    </SettingsPanelShell>
  )
}

function Rubric({ rubric, props, ctx }: { rubric: TacticalRubricId; props: TacticalSettingsProps; ctx: TacticalPanelContext }) {
  const s = props.t.settings
  const text = s.rubrics[rubric]
  const master = rubric === 'layers' ? layersMaster(ctx, calquesVisibles(props.reglages)) : null
  return (
    <section aria-label={text.label} className="mb-2 min-w-0">
      <RubricHeader
        title={text.label}
        hint={text.hint}
        master={
          master && master.total > 0
            ? {
                state: master.state,
                countText: s.count(master.on, master.total),
                label: s.master(text.label),
                onChange: () => {
                  const target = master.state !== 'all'
                  for (const id of TACTICAL_LAYERS) if (availability(id, ctx).active) ecrireCalque(props.reglages, id, target)
                },
              }
            : undefined
        }
      />
      {TACTICAL_ROWS.filter((row) => row.rubric === rubric).map((row) => (
        <Row key={row.id} row={row} props={props} ctx={ctx} />
      ))}
    </section>
  )
}

/** Ce que toute ligne dit d'elle-même : son identifiant, sa disponibilité, et l'infobulle (la raison quand elle est grisée, sinon l'aide). */
function chrome(row: TacticalRowDef, props: TacticalSettingsProps, ctx: TacticalPanelContext) {
  const a = availability(row.id, ctx)
  const s = props.t.settings
  return { id: row.id, active: a.active, tip: a.reason ? s.reasons[a.reason] : s.hints[row.id], child: row.child === true }
}

function Row({ row, props, ctx }: { row: TacticalRowDef; props: TacticalSettingsProps; ctx: TacticalPanelContext }): ReactNode {
  const { t, reglages } = props
  const base = chrome(row, props, ctx)
  switch (row.id) {
    case 'reading':
      return (
        <ListRow
          {...base}
          label={t.pillReading}
          value={props.lecture}
          options={[
            ...t.analysisQuestions.map((q) => ({ value: q.id as string, label: q.label })),
            { value: LECTURE_REAPPARITIONS, label: t.reappQuestion, unavailable: optionRaison(t, 'reading', LECTURE_REAPPARITIONS, ctx) },
          ]}
          onChange={(value) =>
            value === LECTURE_REAPPARITIONS ? reglages.onReapparitions?.() : reglages.onQuestionChange(value as ReglagesDuPlan['question'])
          }
        />
      )
    case 'held':
      return <HeldRow base={base} props={props} />
    case 'who':
      return (
        <SegmentedRow
          {...base}
          label={t.pillPlayers}
          ariaLabel={t.pillPlayers}
          value={reglages.qui}
          options={(['moi', 'escouade', 'adv'] as const).map((value) => ({
            value,
            label: { moi: t.whoMe, escouade: t.whoSquad, adv: t.whoOpponents }[value],
            // « Escouade » sans composition reste cliquable : le clic ouvre le sélecteur de la barre, et l'infobulle dit pourquoi.
            hint: value === 'escouade' && !ctx.squad ? t.settings.reasons.noSquad : t.settings.whoHints[value],
          }))}
          note={reglages.escouadeEnAttente ? t.planSquadPending : null}
          onChange={(value) => reglages.onQuiChange(value as ReglagesDuPlan['qui'])}
        />
      )
    case 'lives':
      return (
        <SegmentedRow
          {...base}
          label={t.pillLives}
          ariaLabel={t.pillLives}
          value={reglages.vies}
          options={VIES_VALEURS.map((value) => ({
            value,
            label: value === 'depart' ? t.livesStart : t.livesAll,
            hint: t.settings.livesHints[value],
          }))}
          onChange={(value) => reglages.onViesChange(value as ReglagesDuPlan['vies'])}
        />
      )
    case 'respawn':
      return (
        <ListRow
          {...base}
          label={t.pillRespawn}
          value={reglages.spawn}
          options={[{ value: '', label: t.pillRespawnAll }, ...reglages.grappes.map((g) => ({ value: g.id, label: g.nom }))]}
          onChange={reglages.onSpawnChange}
        />
      )
    case 'background':
      return <BackgroundRow base={base} props={props} ctx={ctx} />
    case 'floor':
      return <FloorSettingRow base={base} props={props} />
    case 'orient':
      return <OrientRow base={base} props={props} />
    default:
      return <LayerRow row={row} base={base} props={props} />
  }
}

type Chrome = ReturnType<typeof chrome>

function optionRaison(t: TacticalText, id: 'reading' | 'background', value: string, ctx: TacticalPanelContext): string | undefined {
  const reason = optionReason(id, value, ctx)
  return reason ? t.settings.reasons[reason] : undefined
}

/** La zone tenue : « Aucune », puis les zones proposées ; sous une coupe, une zone retirée du plan se dit « hors de l'étage affiché ». */
function HeldRow({ base, props }: { base: Chrome; props: TacticalSettingsProps }) {
  const { t, tenue } = props
  const options: ChoiceOption[] = [
    { value: '', label: t.reappHeldNone },
    ...(tenue?.zones ?? []).map((zone) => ({
      value: String(zone.volumeIndex),
      label: tenue?.horsCoupe.has(zone.volumeIndex) ? t.reappHeldOffFloor(zone.nom) : zone.nom,
    })),
  ]
  const choisie = tenue?.choisie ?? null
  const horsCoupe = choisie !== null && (tenue?.horsCoupe.has(choisie) ?? false)
  return (
    <ListRow
      {...base}
      tip={base.active && horsCoupe ? t.reappHeldOffFloorHint : base.tip}
      label={t.reappPillHeld}
      value={choisie === null ? '' : String(choisie)}
      options={options}
      onChange={(value) => tenue?.onChoisir(value === '' ? null : Number(value))}
    />
  )
}

/** Le fond : Plan, Rendu (ou Satellite à sa place quand le calage l'annonce), Relief, retenu pour toutes les cartes et partagé avec le rejeu (une seule clé lue et écrite des deux côtés). */
function BackgroundRow({ base, props, ctx }: { base: Chrome; props: TacticalSettingsProps; ctx: TacticalPanelContext }) {
  const { t, locale, relief } = props
  const text = RELIEF_VIEW_TEXT[locale]
  const names: Record<MapBackgroundVariant, string> = { plan: text.plan, rendu: text.render, relief: text.relief, vue3d: text.vue3d }
  const hints: Record<MapBackgroundVariant, string> = {
    plan: t.settings.backgroundHints.plan,
    rendu: t.settings.backgroundHints.rendu,
    relief: text.reliefHint + (relief.meshPercent === null ? '' : ` ${text.reliefMeshFmt(relief.meshPercent)}`),
    vue3d: text.vue3dHint,
  }
  // Rendu et Satellite occupent une seule place : le Satellite annoncé par le calage servi prend celle du Rendu.
  const place = relief.vue3dOffered ? 'vue3d' : 'rendu'
  return (
    <SegmentedRow
      {...base}
      label={text.backgroundLabel}
      ariaLabel={text.backgroundLabel}
      value={relief.selected}
      options={(['plan', place, 'relief'] as const).map((value) => ({
        value,
        label: names[value],
        hint: hints[value],
        unavailable: optionRaison(t, 'background', value, ctx),
      }))}
      onChange={(value) => relief.setStyle(value as MapBackgroundVariant)}
    />
  )
}

/** L'étage : la coupe et son curseur (la ligne commune), et UNE infobulle près du mot « Étage » qui liste les calques que la coupe laisse entiers. */
function FloorSettingRow({ base, props }: { base: Chrome; props: TacticalSettingsProps }) {
  const { t, locale, relief, calquesSansHauteur } = props
  const text = RELIEF_VIEW_TEXT[locale]
  const note = noteSansHauteur(t, calquesSansHauteur)
  return (
    <FloorRow
      id={base.id}
      active={base.active}
      tip={base.tip}
      floor={relief.floor}
      label={
        <span className="inline-flex items-center gap-1" data-testid="tactical-plan-sans-hauteur-ligne">
          {text.floorLabel}
          {note && (
            <span data-testid="tactical-plan-sans-hauteur" className="inline-flex items-center">
              <InfoTooltip content={note} iconClass="w-3.5 h-3.5" />
            </span>
          )}
        </span>
      }
      text={{
        title: text.floorLabel,
        all: text.floorAll,
        allHint: text.floorAllHint,
        rankFmt: text.floorRankFmt,
        height: text.floorHeight,
        heightAria: text.floorHeightAria,
        heightNeedsCut: text.floorHeightNeedsCut,
      }}
    />
  )
}

/** L'orientation : Auto ou un quart de tour, la MÊME préférence par carte que le rejeu. */
function OrientRow({ base, props }: { base: Chrome; props: TacticalSettingsProps }) {
  const { t, orientation } = props
  const s = t.settings
  const options: ChoiceOption[] = [
    { value: 'auto', label: s.orientAuto, hint: s.orientAutoHint },
    ...([0, 1, 2, 3] as const).map((turns) => ({ value: String(turns), label: `${turns * 90}°`, hint: s.orientHints[turns] })),
  ]
  return (
    <SegmentedRow
      {...base}
      label={s.labels.orient}
      ariaLabel={s.labels.orient}
      value={orientation.retained === null ? 'auto' : String(orientation.retained)}
      options={options}
      onChange={(value) => orientation.setTurns(value === 'auto' ? null : (Number(value) as QuarterTurns))}
    />
  )
}

/** Un calque : un interrupteur, allumé par défaut. */
function LayerRow({ row, base, props }: { row: TacticalRowDef; base: Chrome; props: TacticalSettingsProps }) {
  const { t, reglages } = props
  const id = row.id as TacticalLayerId
  const label = id === 'zones' ? t.pillZones : t.settings.labels[id]
  const on = calquesVisibles(reglages)[id]
  return <SwitchRow {...base} label={label} ariaLabel={label} on={on} onChange={() => ecrireCalque(reglages, id, !on)} />
}
