/**
 * ReplaySettingRows — LES LIGNES DU PANNEAU DES RÉGLAGES : une commande par forme de réglage (interrupteur, choix en
 * segmenté, coupe d'étage), choisie par la table des réglages (`SettingDef.control`). Une ligne ne sait rien du réglage
 * qu'elle porte : son texte vient de `settingText`, sa valeur et son geste du modèle du panneau, sa disponibilité de
 * `availability`.
 *
 * LA FORME DIT LA NATURE DE LA QUESTION. Un oui/non est un interrupteur (`role="switch"`, annoncé « activé » ou
 * « désactivé ») ; un choix parmi N est un segmenté (`role="radiogroup"`, une option vraie), qui ne promet pas un
 * « tout éteint ».
 *
 * RIEN N'EST MASQUÉ : une ligne indisponible reste à sa place, estompée, ses commandes inertes, et porte la phrase qui dit
 * pourquoi (`title` : survol, et focus clavier car la ligne se laisse atteindre). Une ligne disponible porte son infobulle
 * d'une phrase.
 *
 * UNE SEULE RÈGLE POUR TOUT RÉGLAGE ENFANT (`SettingDef.parent`), quel que soit le parent et la forme : le même retrait
 * (`CHILD_CLASS`), le même bord droit, le même libellé estompé, la même hauteur de ligne et le même gabarit de segmenté sur
 * la largeur qui reste. Les interrupteurs épinglables portent une punaise, visible au survol, au focus et quand le
 * réglage est épinglé.
 *
 * COULEURS : jetons sémantiques seulement (`primary`, `muted`, `border`, `accent`), le panneau suit le thème.
 */
import { REPLAY_TEXT } from '../i18n/i18n'
import { FloorRow } from './ReplayFloorRow'
import { PinIcon } from './SettingIcons'
import { SettingLabel } from './ReplaySettingLabel'
import { CHILD_CLASS, DISABLED_ROW, inertProps, useRowState } from './settingRowStyle'
import { optionsOf } from './settingsAvailability'
import type { SettingDef } from './settingsTable'
import { choiceText, followNote, settingText } from './settingsText'
import type { ReplayViewPanelModel } from './viewPanelModel'

/** L'interrupteur : un rail et sa pastille. `mixed` est l'état d'un maître dont une partie seulement est allumée. */
export function Switch({
  checked, label, onChange, disabled = false, title,
}: {
  checked: boolean | 'mixed'
  label: string
  onChange: () => void
  disabled?: boolean
  title?: string
}) {
  const on = checked === true
  const mixed = checked === 'mixed'
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      title={title}
      disabled={disabled}
      onClick={onChange}
      className={`flex h-4 w-7 shrink-0 cursor-pointer items-center rounded-full border px-[2px] transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:cursor-not-allowed ${
        on ? 'border-primary bg-primary' : mixed ? 'border-primary bg-primary/45' : 'border-border bg-muted'
      }`}
    >
      {/* LA COURSE EST CALCULÉE : 28 px de rail, 2 px de bordure et 4 px de retrait, soit 22 px utiles ; la pastille
          en prend 12 et en parcourt 10 (ou 5, à mi-course, pour l'état mixte). */}
      <span
        aria-hidden
        className={`h-3 w-3 rounded-full transition-transform duration-150 ${
          on ? 'translate-x-[10px] bg-primary-foreground' : mixed ? 'translate-x-[5px] bg-primary' : 'translate-x-0 bg-muted-foreground'
        }`}
      />
    </button>
  )
}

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
export function ToggleRow({ def, model, onPin, query }: RowProps) {
  const { label, active, tip } = useRowState(def, model)
  const on = model.values[def.id] === true
  const child = def.parent !== undefined
  const change = () => model.set(def.id, !on)
  const note = def.id === 'floorFollow' && active ? followNote(REPLAY_TEXT[model.locale].relief, model.floor) : null
  return (
    <>
      <div
        data-setting={def.id}
        title={tip || undefined}
        {...inertProps(active)}
        className={`group flex min-h-7 items-center gap-1.5 rounded px-2 text-xs hover:bg-muted ${child ? CHILD_CLASS : ''} ${active ? '' : DISABLED_ROW}`}
      >
        <span
          onClick={active ? change : undefined}
          className={`min-w-0 flex-1 truncate ${active ? 'cursor-default' : 'cursor-not-allowed'} ${on && !child ? '' : 'text-muted-foreground'}`}
        >
          <SettingLabel text={label} query={query} />
        </span>
        {def.pinnable && active && <PinButton def={def} model={model} onPin={onPin} />}
        <Switch checked={on} label={label} onChange={change} disabled={!active} />
      </div>
      {note && <p className={`pr-2 text-[11px] text-muted-foreground ${child ? 'ml-6' : 'ml-2'}`}>{note}</p>}
    </>
  )
}

/** Un choix exclusif : le libellé au-dessus, les options en segmenté sur toute la largeur qui reste. */
export function ChoiceRow({ def, model, query }: RowProps) {
  const { label, active, tip } = useRowState(def, model)
  const options = optionsOf(def.id, model.ctx)
  const value = String(model.values[def.id])
  const child = def.parent !== undefined
  return (
    <div
      data-setting={def.id}
      title={tip || undefined}
      {...inertProps(active)}
      className={`flex flex-col gap-0.5 rounded px-2 pb-1.5 pt-0.5 text-xs ${child ? CHILD_CLASS : ''} ${active ? '' : DISABLED_ROW}`}
    >
      <div className="text-muted-foreground"><SettingLabel text={label} query={query} /></div>
      <div role="radiogroup" aria-label={label} className="flex rounded-md border border-border p-px">
        {options.map((option) => {
          const text = choiceText(model.locale, def.id, option, model.meshPercent)
          const selected = value === option
          return (
            <button
              key={option}
              type="button"
              role="radio"
              aria-checked={selected}
              disabled={!active}
              title={active ? text.hint || undefined : undefined}
              onClick={() => model.set(def.id, option)}
              className={`flex min-h-6 flex-1 cursor-pointer items-center justify-center rounded-[5px] px-1.5 py-0.5 text-center text-[11px] font-medium leading-tight transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:cursor-not-allowed ${
                selected ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground disabled:hover:bg-transparent'
              }`}
            >
              {text.label}
            </button>
          )
        })}
      </div>
    </div>
  )
}

/** Une ligne de réglage, de la forme que dit la table. */
export function SettingRow(props: RowProps) {
  switch (props.def.control) {
    case 'toggle': return <ToggleRow {...props} />
    case 'choice': return <ChoiceRow {...props} />
    case 'floor': return <FloorRow model={props.model} query={props.query} />
  }
}
