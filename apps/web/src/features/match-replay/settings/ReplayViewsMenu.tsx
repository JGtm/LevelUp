/**
 * ReplayViewsMenu — LE MENU DES VUES, en tête du panneau : un bouton qui nomme la vue active et ouvre la liste des
 * préréglages et de « Mes vues » (jusqu'à trois), et à côté une ICÔNE DE SAUVEGARDE active seulement quand les réglages
 * diffèrent de la vue. Elle met à jour une vue enregistrée, ou demande un nom quand la vue active est un préréglage.
 *
 * LA LISTE. Chaque ligne a son étoile (la vue appliquée à l'ouverture d'un rejeu), son nom, et pour une vue enregistrée un
 * crayon (renommer, rattacher à un mode de jeu) et une corbeille. Choisir une ligne applique la vue : sur la vue active
 * modifiée, la ligne dit « Revenir à ce préréglage » (ou « cette vue »). « Enregistrer sous un nouveau nom… » ouvre le
 * champ de nom ; trois vues au plus. Les réducteurs sont dans `savedViews`, branchés par `useViewsController` : ce composant
 * ne décide de rien.
 *
 * ÉCHAP FERME LA COUCHE LA PLUS INTÉRIEURE d'abord (le champ de nom, puis la liste, puis le panneau) : chacune se signale au
 * mode plein écran. Un clic hors de la liste la ferme ; le panneau, lui, ne se ferme pas au clic dehors.
 */
import { useRef, useState, type ReactNode, type RefObject } from 'react'

import { useDismissable } from '@/lib/hooks/useDismissable'

import { REPLAY_TEXT } from '../i18n/i18n'
import type { SettingsText } from '../i18n/settings.i18n'
import { CheckIcon, ChevronIcon, DiskIcon, PencilIcon, StarIcon, TrashIcon, UndoIcon } from './SettingIcons'
import { MATCH_MODE_KEYS, type MatchModeKey } from './settingsAvailability'
import { VIEW_LIMIT, type SavedView } from './savedViews'
import { activeViewLabel } from './viewLabel'
import type { ReplayViewPanelModel } from './viewPanelModel'
import { PRESET_IDS } from './viewPresets'

interface Props {
  model: ReplayViewPanelModel
  onStatus: (message: string) => void
}

const ICON_BUTTON =
  'flex h-7 w-7 shrink-0 cursor-pointer items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'
const BUTTON =
  'inline-flex h-6 cursor-pointer items-center rounded-md border border-border px-2 text-[11.5px] transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'
const FIELD =
  'h-7 min-w-0 rounded-md border border-input bg-background px-2 text-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'
const SECTION_TITLE = 'text-[10.5px] font-semibold uppercase tracking-[0.08em] text-muted-foreground'

/**
 * Le formulaire de nom d'une vue : une couche d'Échap (la pile de `useDismissable` ferme la plus récente SEULE : le
 * formulaire d'abord, la liste à la frappe suivante). Aucun clic dehors ne le ferme.
 */
function SaveForm({
  name, onName, onSubmit, onCancel, text,
}: {
  name: string
  onName: (value: string) => void
  onSubmit: () => void
  onCancel: () => void
  text: SettingsText
}) {
  const ref = useDismissable<HTMLFormElement>(true, onCancel, { outside: null })
  return (
    <form
      ref={ref}
      // UNE COUCHE QU'ÉCHAP FERME AVANT LA LISTE, et avant le mode plein écran (cf. useReplayFullscreen).
      data-replay-escape-layer=""
      className="flex items-center gap-1.5 px-1 py-1.5"
      onSubmit={(e) => {
        e.preventDefault()
        onSubmit()
      }}
    >
      <label className="sr-only" htmlFor="replay-view-name">{text.viewNameLabel}</label>
      <input
        id="replay-view-name"
        autoFocus
        type="text"
        maxLength={24}
        value={name}
        placeholder={text.viewNameLabel}
        onChange={(e) => onName(e.target.value)}
        className={`${FIELD} flex-1`}
      />
      <button type="submit" className={`${BUTTON} border-primary bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground`}>
        {text.save}
      </button>
      <button type="button" className={`${BUTTON} border-transparent text-muted-foreground`} onClick={onCancel}>
        {text.cancel}
      </button>
    </form>
  )
}

/** La ligne d'une vue enregistrée en cours de modification : son nom et le mode de jeu auquel elle se rattache. */
function EditRow({ view, model, onDone }: { view: SavedView; model: ReplayViewPanelModel; onDone: () => void }) {
  const t = REPLAY_TEXT[model.locale].settings
  const [name, setName] = useState(view.name)
  return (
    <form
      className="flex flex-wrap items-center gap-1.5 rounded-md p-1"
      onSubmit={(e) => {
        e.preventDefault()
        model.views.rename(view.id, name)
        onDone()
      }}
    >
      <input
        type="text"
        maxLength={24}
        autoFocus
        value={name}
        aria-label={t.viewNameLabel}
        onChange={(e) => setName(e.target.value)}
        className={`${FIELD} min-w-[7.5rem] flex-1`}
      />
      <label className="flex items-center gap-1.5 text-[11.5px] text-muted-foreground">
        {t.modeLabel}
        <select
          value={view.mode ?? ''}
          aria-label={t.modeAriaFmt(view.name)}
          onChange={(e) => model.views.attach(view.id, (e.target.value || null) as MatchModeKey | null)}
          className={FIELD}
        >
          <option value="">{t.modeNone}</option>
          {MATCH_MODE_KEYS.map((m) => (
            <option key={m} value={m}>{t.modes[m]}</option>
          ))}
        </select>
      </label>
      <button type="submit" className={BUTTON}>{t.done}</button>
    </form>
  )
}

/** Le début de toute ligne de vue : l'étoile de la vue d'ouverture, le nom qui l'applique, la coche ou le retour de la vue courante. */
function ViewRow({
  id, label, sub, model, onPick, children,
}: {
  id: string
  label: string
  sub: string
  model: ReplayViewPanelModel
  onPick: (id: string, label: string) => void
  children?: ReactNode
}) {
  const t = REPLAY_TEXT[model.locale].settings
  const { state } = model.views
  const active = state.activeId === id
  const modified = model.views.changed.length > 0
  const isOpening = state.defaultId === id
  return (
    <div className={`flex min-h-10 items-center gap-0.5 rounded-md hover:bg-muted ${active ? 'bg-accent/55' : ''}`}>
      <button
        type="button"
        aria-pressed={isOpening}
        aria-label={t.defaultViewAriaFmt(label)}
        title={isOpening ? t.openingOnHint : t.openingOffHint}
        onClick={() => model.views.setDefault(isOpening ? null : id)}
        className={`${ICON_BUTTON} aria-pressed:text-foreground`}
      >
        <StarIcon filled={isOpening} />
      </button>
      <button
        type="button"
        aria-current={active ? 'true' : undefined}
        onClick={() => onPick(id, label)}
        className="flex min-w-0 flex-1 cursor-pointer flex-col items-start rounded-md px-1.5 py-1 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
      >
        <span className="text-[12.5px] font-semibold">{label}</span>
        {sub && <span className="max-w-full truncate text-[11px] text-muted-foreground">{sub}</span>}
      </button>
      {active && <span aria-hidden className="px-1 text-muted-foreground">{modified ? <UndoIcon /> : <CheckIcon />}</span>}
      {children}
    </div>
  )
}

/** Les préréglages, puis « Mes vues » : chaque vue enregistrée avec son crayon et sa corbeille, ou son formulaire de modification. */
function ViewLines({
  model, editing, onEdit, onPick, onStatus,
}: {
  model: ReplayViewPanelModel
  editing: string | null
  onEdit: (id: string | null) => void
  onPick: (id: string, label: string) => void
  onStatus: (message: string) => void
}) {
  const t = REPLAY_TEXT[model.locale].settings
  const { views } = model
  const { state } = views
  const modified = views.changed.length > 0
  return (
    <>
      <div className={`px-1.5 pb-0.5 pt-1 ${SECTION_TITLE}`}>{t.presetsTitle}</div>
      {PRESET_IDS.map((id) => {
        const sub = state.activeId === id && modified ? t.revertPreset : t.presets[id].hint
        return <ViewRow key={id} id={id} label={t.presets[id].label} sub={sub} model={model} onPick={onPick} />
      })}
      <div className={`flex justify-between px-1.5 pb-0.5 pt-2 ${SECTION_TITLE}`}>
        <span>{t.myViewsTitle}</span>
        <span className="tabular-nums">{t.countFmt(state.views.length, VIEW_LIMIT)}</span>
      </div>
      {state.views.length === 0 && <p className="px-2 py-1 text-[11px] text-muted-foreground">{t.noViews}</p>}
      {state.views.map((v) => {
        if (editing === v.id) return <EditRow key={v.id} view={v} model={model} onDone={() => onEdit(null)} />
        const sub = v.mode ? t.matchesOfFmt(t.modes[v.mode]) : state.activeId === v.id && modified ? t.revertView : ''
        return (
          <ViewRow key={v.id} id={v.id} label={v.name} sub={sub} model={model} onPick={onPick}>
            <button type="button" aria-label={t.renameAriaFmt(v.name)} title={t.renameHint} onClick={() => onEdit(v.id)} className={ICON_BUTTON}>
              <PencilIcon />
            </button>
            <button
              type="button"
              aria-label={t.deleteAriaFmt(v.name)}
              title={t.deleteHint}
              onClick={() => {
                views.remove(v.id)
                onStatus(t.statusDeletedFmt(v.name))
              }}
              className={ICON_BUTTON}
            >
              <TrashIcon />
            </button>
          </ViewRow>
        )
      })}
    </>
  )
}

/** Le pied de la liste : le champ de nom ou le bouton qui l'ouvre (grisé à trois vues), puis la note de l'étoile. */
function ListFooter({
  model, saving, onSaving, name, onName, onSubmit,
}: {
  model: ReplayViewPanelModel
  saving: boolean
  onSaving: (saving: boolean) => void
  name: string
  onName: (name: string) => void
  onSubmit: () => void
}) {
  const t = REPLAY_TEXT[model.locale].settings
  const full = model.views.state.views.length >= VIEW_LIMIT
  return (
    <>
      {saving ? (
        full ? (
          <p className="px-2 py-1 text-[11px] text-muted-foreground">{t.viewLimit}</p>
        ) : (
          <SaveForm name={name} onName={onName} onSubmit={onSubmit} onCancel={() => onSaving(false)} text={t} />
        )
      ) : (
        <button
          type="button"
          aria-disabled={full ? true : undefined}
          title={full ? t.viewLimit : undefined}
          onClick={() => !full && onSaving(true)}
          className={`mt-1 h-[30px] w-full rounded-md border border-dashed border-placeholder-border text-center text-xs text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 ${
            full ? 'cursor-not-allowed opacity-50' : 'cursor-pointer hover:bg-accent hover:text-accent-foreground'
          }`}
        >
          {t.saveNew}
        </button>
      )}
      <p className="px-2 pb-0.5 pt-1.5 text-[11px] text-muted-foreground">{t.openingNote}</p>
    </>
  )
}

/** La liste des vues : portée par sa propre couche d'Échap et son clic dehors ; le bouton qui l'ouvre n'en est pas « dehors ». */
function ViewsList({
  model, buttonRef, saving, onSaving, onClose, onStatus,
}: {
  model: ReplayViewPanelModel
  buttonRef: RefObject<HTMLButtonElement | null>
  saving: boolean
  onSaving: (saving: boolean) => void
  onClose: () => void
  onStatus: (message: string) => void
}) {
  const t = REPLAY_TEXT[model.locale].settings
  const [editing, setEditing] = useState<string | null>(null)
  const [name, setName] = useState('')
  const listRef = useDismissable<HTMLDivElement>(
    true,
    (reason) => {
      onClose()
      if (reason === 'escape') buttonRef.current?.focus()
    },
    { outside: 'pointerdown', ignore: buttonRef },
  )

  function pick(id: string, label: string) {
    model.views.apply(id)
    onStatus(t.statusRevertedFmt(label))
    onClose()
  }

  function submit() {
    if (model.views.saveAs(name) !== 'ok') return
    onStatus(t.statusSavedFmt(name.trim()))
    setName('')
    onSaving(false)
    onClose()
  }

  return (
    <div
      ref={listRef}
      role="group"
      aria-label={t.viewsMenuAria}
      // UNE COUCHE QU'ÉCHAP FERME AVANT LE PANNEAU, et avant le mode plein écran (cf. useReplayFullscreen).
      data-replay-escape-layer=""
      className="absolute left-0 top-[calc(100%+6px)] z-10 max-h-[26rem] w-[21rem] max-w-[calc(100vw-2rem)] overflow-y-auto rounded-lg border border-border bg-popover p-1.5 text-left shadow-xl"
    >
      <ViewLines model={model} editing={editing} onEdit={setEditing} onPick={pick} onStatus={onStatus} />
      <ListFooter model={model} saving={saving} onSaving={onSaving} name={name} onName={setName} onSubmit={submit} />
    </div>
  )
}

export function ViewsControls({ model, onStatus }: Props) {
  const t = REPLAY_TEXT[model.locale].settings
  const { views } = model
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const { name: activeName, modified } = activeViewLabel(t, views)
  const close = () => {
    setOpen(false)
    setSaving(false)
  }

  // La sauvegarde : met à jour la vue enregistrée, ou ouvre la liste sur le champ de nom quand la vue active est un préréglage.
  function onSave() {
    if (!modified) return
    if (views.activeUser) {
      views.updateActive()
      onStatus(t.statusUpdatedFmt(views.activeUser.name))
      return
    }
    setOpen(true)
    setSaving(true)
  }

  const saveTip = !modified ? t.saveDisabledHint : views.activeUser ? t.saveUpdateFmt(views.activeUser.name) : t.saveAsHint
  return (
    <div className="relative flex min-w-0 items-center gap-1">
      <button
        ref={buttonRef}
        type="button"
        aria-haspopup="true"
        aria-expanded={open}
        aria-label={`${t.viewsMenuAria} : ${activeName}`}
        title={t.viewsMenuAria}
        onClick={() => (open ? close() : setOpen(true))}
        className="inline-flex h-7 min-w-0 cursor-pointer items-center gap-1.5 rounded-md border border-border bg-card px-2 text-[12.5px] font-semibold transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 aria-expanded:bg-accent"
      >
        <span className="max-w-[9.5rem] truncate">{activeName}</span>
        <ChevronIcon />
      </button>
      <button
        type="button"
        aria-label={t.saveAria}
        aria-disabled={modified ? undefined : true}
        title={saveTip}
        onClick={onSave}
        className={`${ICON_BUTTON} border border-border ${
          modified ? 'border-primary bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground' : 'cursor-not-allowed opacity-40 hover:bg-transparent hover:text-muted-foreground'
        }`}
      >
        <DiskIcon />
      </button>
      {open && <ViewsList model={model} buttonRef={buttonRef} saving={saving} onSaving={setSaving} onClose={close} onStatus={onStatus} />}
    </div>
  )
}
