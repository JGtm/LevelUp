/**
 * ReplayRubricTabs — LES CINQ RUBRIQUES du panneau des réglages (Joueurs, Carte, Objets, Répliques, Son) en onglets
 * verticaux : une rubrique visible à la fois, avec son interrupteur maître à trois états (tout, une partie, rien) et son
 * compte « N sur M ». Tout se déduit de la table des réglages : les lignes d'une rubrique, leur ordre, leurs sous-titres,
 * leurs dépendances, ce que le match propose.
 *
 * RIEN N'EST MASQUÉ : les cinq onglets et toutes les lignes de chaque rubrique sont toujours là ; un réglage sans objet est
 * grisé à sa place (`ReplaySettingRows`) et ne compte pas dans le « N sur M » du maître.
 *
 * ACCESSIBILITÉ DES ONGLETS : `role="tablist"` vertical, un onglet sélectionné qui porte seul le focus de tabulation
 * (les autres s'atteignent aux flèches), Début et Fin, et le panneau d'onglet relié à son onglet.
 */
import { useRef, type KeyboardEvent } from 'react'

import { REPLAY_TEXT } from '../i18n/i18n'
import { SettingRow, Switch } from './ReplaySettingRows'
import { masterState, masterWrites } from './settingsAvailability'
import { defsOfRubric, RUBRIC_IDS, type RubricId, type SettingDef } from './settingsTable'
import type { ReplayViewPanelModel } from './viewPanelModel'

const tabId = (r: RubricId) => `replay-view-tab-${r}`
const PANEL_ID = 'replay-view-tabpanel'

interface Env {
  model: ReplayViewPanelModel
  onPin: (def: SettingDef) => void
}

function RubricContent({ rubric, model, onPin }: Env & { rubric: RubricId }) {
  const t = REPLAY_TEXT[model.locale].settings
  const { ctx, values } = model
  const rows = defsOfRubric(rubric)
  const master = masterState(rubric, ctx, values)
  const text = t.rubrics[rubric]
  return (
    <div role="tabpanel" id={PANEL_ID} aria-labelledby={tabId(rubric)} className="min-w-0">
      <div className="mb-0.5 flex items-center gap-2">
        <h3 className="flex-1 text-[13px] font-semibold">{text.label}</h3>
        {master.total > 0 && (
          <>
            <span className="text-[11px] tabular-nums text-muted-foreground">{t.countFmt(master.on, master.total)}</span>
            <Switch
              checked={master.state === 'all' ? true : master.state === 'some' ? 'mixed' : false}
              label={t.masterAriaFmt(text.label)}
              title={t.masterAriaFmt(text.label)}
              onChange={() => {
                for (const [id, value] of masterWrites(rubric, ctx, master.state !== 'all')) model.set(id, value)
              }}
            />
          </>
        )}
      </div>
      <p className="mb-1.5 text-[11px] text-muted-foreground">{text.hint}</p>
      {rows.map((def, at) => {
        // Le sous-titre s'écrit une fois, avant la première ligne de sa pile.
        const sub = def.sub !== undefined && def.sub !== rows[at - 1]?.sub ? def.sub : null
        return (
          <div key={def.id}>
            {sub && (
              <div className="mb-0.5 mt-2 px-2 text-[11px] font-medium uppercase tracking-[0.06em] text-muted-foreground/70">
                {t.subs[sub]}
              </div>
            )}
            <SettingRow def={def} model={model} onPin={onPin} />
          </div>
        )
      })}
    </div>
  )
}

export function RubricTabs({ model, tab, onTab, onPin }: Env & { tab: RubricId; onTab: (r: RubricId) => void }) {
  const t = REPLAY_TEXT[model.locale].settings
  const refs = useRef(new Map<RubricId, HTMLButtonElement>())

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    const at = RUBRIC_IDS.indexOf(tab)
    const step: Record<string, number | undefined> = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }
    let next: number | null = null
    if (e.key === 'Home') next = 0
    else if (e.key === 'End') next = RUBRIC_IDS.length - 1
    else if (step[e.key] !== undefined) next = (at + (step[e.key] as number) + RUBRIC_IDS.length) % RUBRIC_IDS.length
    if (next === null) return
    e.preventDefault()
    const target = RUBRIC_IDS[next]
    onTab(target)
    refs.current.get(target)?.focus()
  }

  return (
    <div className="grid min-h-[300px] grid-cols-[104px_minmax(0,1fr)] gap-2.5">
      <div role="tablist" aria-orientation="vertical" aria-label={t.rubricsAria} onKeyDown={onKeyDown} className="flex flex-col gap-0.5">
        {RUBRIC_IDS.map((r) => {
          const m = masterState(r, model.ctx, model.values)
          return (
            <button
              key={r}
              ref={(el) => {
                if (el) refs.current.set(r, el)
                else refs.current.delete(r)
              }}
              type="button"
              role="tab"
              id={tabId(r)}
              aria-selected={r === tab}
              aria-controls={PANEL_ID}
              tabIndex={r === tab ? 0 : -1}
              onClick={() => onTab(r)}
              className="flex cursor-pointer flex-col items-start rounded-md px-2 py-1.5 text-left text-[12.5px] font-medium text-muted-foreground transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 aria-selected:bg-accent aria-selected:text-accent-foreground"
            >
              {t.rubrics[r].label}
              {m.total > 0 && <small className="text-[10.5px] font-normal tabular-nums">{t.countFmt(m.on, m.total)}</small>}
            </button>
          )
        })}
      </div>
      <RubricContent rubric={tab} model={model} onPin={onPin} />
    </div>
  )
}
