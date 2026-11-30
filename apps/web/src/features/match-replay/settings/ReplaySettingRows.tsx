/**
 * ReplaySettingRows — LES LIGNES DU PANNEAU DES RÉGLAGES DU REJEU : la ligne commune des panneaux (`components/settings-panel`)
 * qui convient à la forme du réglage (interrupteur, choix en segmenté, coupe d'étage), choisie par la table des réglages
 * (`SettingDef.control`). Une ligne ne sait rien du réglage qu'elle porte : son texte vient de `settingText`, sa valeur et son
 * geste du modèle du panneau, sa disponibilité de `availability`.
 *
 * Ce que le rejeu ajoute aux lignes communes : la punaise des interrupteurs épinglables (visible au survol, au focus et quand le
 * réglage est épinglé), le surlignage de la recherche dans le libellé, et la note du suivi de la fiche ouverte.
 */
import { SegmentedRow, SwitchRow, type ChoiceOption } from '@/components/settings-panel/SettingRows'

import { REPLAY_TEXT } from '../i18n/i18n'
import { ReplayFloorRow } from './ReplayFloorRow'
import { PinIcon } from './SettingIcons'
import { SettingLabel } from './ReplaySettingLabel'
import { useRowState } from './useRowState'
import { optionsOf } from './settingsAvailability'
import type { SettingDef } from './settingsTable'
import { choiceText, followNote, settingText } from './settingsText'
import type { ReplayViewPanelModel } from './viewPanelModel'

export interface RowProps {
  def: SettingDef
  model: ReplayViewPanelModel
  /** Épingler ou retirer ce réglage ; le panneau dit la suite (cinq places, par exemple). */
  onPin: (def: SettingDef) => void
  /** La recherche en cours : le libellé surligne ce qu'elle y trouve. */
  query?: string
}

function PinButton({ def, model, onPin }: RowProps) {
  const t = REPLAY_TEXT[model.locale].settings
  const label = settingText(model.locale, def.id).label
  const pinned = model.views.pins.includes(def.id)
  return (
    <button
      type="button"
      aria-pressed={pinned}
      aria-label={pinned ? t.pinRemoveFmt(label) : t.pinAddFmt(label)}
      title={pinned ? t.pinRemoveHint : t.pinAddHint}
      onClick={() => onPin(def)}
      className="flex h-5 w-5 shrink-0 cursor-pointer items-center justify-center rounded text-muted-foreground opacity-0 transition-opacity hover:bg-accent hover:text-accent-foreground focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 group-focus-within:opacity-100 group-hover:opacity-100 aria-pressed:bg-accent aria-pressed:text-foreground aria-pressed:opacity-100"
    >
      <PinIcon />
    </button>
  )
}

/** Un oui/non : libellé, punaise si le réglage s'épingle, interrupteur. Cliquer le libellé bascule aussi. */
function ToggleRow({ def, model, onPin, query }: RowProps) {
  const { label, active, tip } = useRowState(def, model)
  const on = model.values[def.id] === true
  const note = def.id === 'floorFollow' && active ? followNote(REPLAY_TEXT[model.locale].relief, model.floor) : null
  return (
    <SwitchRow
      id={def.id}
      label={<SettingLabel text={label} query={query} />}
      ariaLabel={label}
      on={on}
      active={active}
      tip={tip}
      child={def.parent !== undefined}
      onChange={() => model.set(def.id, !on)}
      trailing={def.pinnable && active ? <PinButton def={def} model={model} onPin={onPin} /> : undefined}
      note={note}
    />
  )
}

/** Un choix exclusif : le libellé au-dessus, les options en segmenté sur toute la largeur qui reste. */
function ChoiceRow({ def, model, query }: RowProps) {
  const { label, active, tip } = useRowState(def, model)
  const options: ChoiceOption[] = optionsOf(def.id, model.ctx).map((option) => {
    const text = choiceText(model.locale, def.id, option, model.meshPercent)
    return { value: option, label: text.label, hint: text.hint || undefined }
  })
  return (
    <SegmentedRow
      id={def.id}
      label={<SettingLabel text={label} query={query} />}
      ariaLabel={label}
      options={options}
      value={String(model.values[def.id])}
      active={active}
      tip={tip}
      child={def.parent !== undefined}
      onChange={(value) => model.set(def.id, value)}
    />
  )
}

/** Une ligne de réglage, de la forme que dit la table. */
export function SettingRow(props: RowProps) {
  switch (props.def.control) {
    case 'toggle': return <ToggleRow {...props} />
    case 'choice': return <ChoiceRow {...props} />
    case 'floor': return <ReplayFloorRow model={props.model} query={props.query} />
  }
}
