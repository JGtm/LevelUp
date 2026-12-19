/**
 * SettingRows — LES LIGNES D'UN PANNEAU DE RÉGLAGES, une par forme de réglage : l'interrupteur, le choix en segmenté, le
 * choix dans une liste, et l'en-tête d'une rubrique avec son interrupteur maître. Ces lignes ne savent RIEN du réglage qu'elles
 * portent : l'appelant (le rejeu, le plan de la Tactique) leur donne le texte, la valeur, le geste et la disponibilité.
 *
 * LA FORME DIT LA NATURE DE LA QUESTION. Un oui/non est un interrupteur (`role="switch"`, annoncé « activé » ou
 * « désactivé ») ; un choix parmi quelques valeurs est un segmenté (`role="radiogroup"`, une option vraie), qui ne promet pas
 * un « tout éteint » ; un choix parmi beaucoup (des zones nommées, des lectures) est une liste.
 *
 * RIEN N'EST MASQUÉ : une ligne indisponible reste à sa place, estompée, ses commandes inertes, et porte la phrase qui dit
 * pourquoi (`tip` : survol, et focus clavier car la ligne se laisse atteindre). Une option indisponible d'un segmenté ou d'une
 * liste reste proposée, grisée, avec sa raison.
 *
 * UNE SEULE RÈGLE POUR TOUT RÉGLAGE ENFANT, quel que soit le parent et la forme : le même retrait (`CHILD_CLASS`), le même
 * bord droit, le même libellé estompé, la même hauteur de ligne et le même gabarit de segmenté sur la largeur qui reste.
 *
 * COULEURS : jetons sémantiques seulement (`primary`, `muted`, `border`, `accent`), le panneau suit le thème.
 */
import { useId, type ReactNode } from 'react'

import { CHILD_CLASS, DISABLED_ROW, inertProps } from './settingRowStyle'
import { Switch } from './Switch'

/** Ce que toute ligne dit d'elle-même : son identifiant, sa disponibilité et l'infobulle d'une phrase. */
export interface RowChrome {
  /** L'identifiant du réglage, posé en `data-setting`. */
  id: string
  /** `false` : la ligne est grisée, ses commandes inertes. */
  active: boolean
  /** L'infobulle : la raison quand la ligne est grisée, sinon l'aide du réglage. */
  tip?: string
  /** Un réglage enfant : le retrait commun (`CHILD_CLASS`) et le libellé estompé. */
  child?: boolean
}

/** Un oui/non : libellé, ce qui s'y ajoute à droite (une punaise), interrupteur. Cliquer le libellé bascule aussi. */
export function SwitchRow({
  id, active, tip, child = false, label, ariaLabel, on, onChange, trailing, note,
}: RowChrome & {
  label: ReactNode
  /** Le nom accessible de l'interrupteur (le libellé en texte). */
  ariaLabel: string
  on: boolean
  onChange: () => void
  trailing?: ReactNode
  /** Une phrase sous la ligne, alignée sur son libellé. */
  note?: string | null
}) {
  return (
    <>
      <div
        data-setting={id}
        title={tip || undefined}
        {...inertProps(active)}
        className={`group flex min-h-7 items-center gap-1.5 rounded px-2 text-xs hover:bg-muted ${child ? CHILD_CLASS : ''} ${active ? '' : DISABLED_ROW}`}
      >
        <span
          onClick={active ? onChange : undefined}
          className={`min-w-0 flex-1 truncate ${active ? 'cursor-default' : 'cursor-not-allowed'} ${on && !child ? '' : 'text-muted-foreground'}`}
        >
          {label}
        </span>
        {trailing}
        <Switch checked={on} label={ariaLabel} onChange={onChange} disabled={!active} />
      </div>
      {note && <p className={`pr-2 text-[11px] text-muted-foreground ${child ? 'ml-6' : 'ml-2'}`}>{note}</p>}
    </>
  )
}

/** Une option d'un choix : sa valeur, son texte, son aide et, si elle ne peut pas être choisie, la phrase qui dit pourquoi. */
export interface ChoiceOption {
  value: string
  label: string
  hint?: string
  /** La raison d'une option indisponible : elle reste proposée, grisée, et la dit au survol et au focus. */
  unavailable?: string
}

/** Un choix exclusif : le libellé au-dessus, les options en segmenté sur toute la largeur qui reste. */
export function SegmentedRow({
  id, active, tip, child = false, label, ariaLabel, options, value, onChange, note,
}: RowChrome & {
  label: ReactNode
  ariaLabel: string
  options: readonly ChoiceOption[]
  value: string
  onChange: (value: string) => void
  /** Une phrase sous les options (un état en attente : « Aucune composition choisie ») ; annoncée poliment. */
  note?: string | null
}) {
  return (
    <div
      data-setting={id}
      title={tip || undefined}
      {...inertProps(active)}
      className={`flex flex-col gap-0.5 rounded px-2 pb-1.5 pt-0.5 text-xs ${child ? CHILD_CLASS : ''} ${active ? '' : DISABLED_ROW}`}
    >
      <div className="text-muted-foreground">{label}</div>
      <div role="radiogroup" aria-label={ariaLabel} className="flex rounded-md border border-border p-px">
        {options.map((option) => {
          const selected = value === option.value
          const unavailable = option.unavailable !== undefined
          return (
            <button
              key={option.value}
              type="button"
              role="radio"
              aria-checked={selected}
              aria-disabled={unavailable || undefined}
              disabled={!active}
              title={active ? (option.unavailable ?? option.hint) || undefined : undefined}
              onClick={() => !unavailable && onChange(option.value)}
              className={`flex min-h-6 flex-1 cursor-pointer items-center justify-center rounded-[5px] px-1.5 py-0.5 text-center text-[11px] font-medium leading-tight transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:cursor-not-allowed ${
                selected ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground disabled:hover:bg-transparent'
              } ${unavailable && !selected ? 'cursor-not-allowed opacity-50' : ''}`}
            >
              {option.label}
            </button>
          )
        })}
      </div>
      {note && (
        <p role="status" className="text-[11px] text-muted-foreground">
          {note}
        </p>
      )}
    </div>
  )
}

/** Un choix dans une liste : le libellé au-dessus, la liste sur toute la largeur qui reste. */
export function ListRow({
  id, active, tip, child = false, label, options, value, onChange,
}: RowChrome & {
  label: string
  options: readonly ChoiceOption[]
  value: string
  onChange: (value: string) => void
}) {
  const selectId = useId()
  return (
    <div
      data-setting={id}
      title={tip || undefined}
      {...inertProps(active)}
      className={`flex flex-col gap-0.5 rounded px-2 pb-1.5 pt-0.5 text-xs ${child ? CHILD_CLASS : ''} ${active ? '' : DISABLED_ROW}`}
    >
      <label htmlFor={selectId} className="text-muted-foreground">{label}</label>
      <select
        id={selectId}
        value={value}
        disabled={!active}
        onChange={(event) => onChange(event.target.value)}
        className="h-7 w-full min-w-0 cursor-pointer rounded-md border border-input bg-background px-1.5 text-[11.5px] text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:cursor-not-allowed"
      >
        {options.map((option) => (
          <option key={option.value} value={option.value} disabled={option.unavailable !== undefined} title={option.unavailable}>
            {option.label}
          </option>
        ))}
      </select>
    </div>
  )
}

/** L'état d'un maître : tout allumé, une partie, rien. */
export type MasterState = 'all' | 'some' | 'none'

/** L'interrupteur maître d'une rubrique, avec son compte « N sur M » déjà écrit. */
export interface RubricMaster {
  state: MasterState
  /** Le compte, écrit dans la langue de la page (« 2 sur 4 »). */
  countText: string
  /** Le nom accessible (et l'infobulle) de l'interrupteur. */
  label: string
  onChange: () => void
}

/** L'en-tête d'une rubrique : son titre, l'interrupteur maître à trois états (quand elle en a un) et la phrase qui la décrit. */
export function RubricHeader({ title, hint, master }: { title: string; hint: string; master?: RubricMaster }) {
  return (
    <>
      <div className="mb-0.5 flex items-center gap-2">
        <h3 className="flex-1 text-[13px] font-semibold">{title}</h3>
        {master && (
          <>
            <span className="text-[11px] tabular-nums text-muted-foreground">{master.countText}</span>
            <Switch
              checked={master.state === 'all' ? true : master.state === 'some' ? 'mixed' : false}
              label={master.label}
              title={master.label}
              onChange={master.onChange}
            />
          </>
        )}
      </div>
      <p className="mb-1.5 text-[11px] text-muted-foreground">{hint}</p>
    </>
  )
}
