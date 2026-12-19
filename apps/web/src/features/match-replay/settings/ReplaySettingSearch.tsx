/**
 * ReplaySettingSearch — LA RECHERCHE EN TÊTE DU PANNEAU : un champ qui filtre les réglages par leur nom, à travers toutes
 * les rubriques (`settingsSearch`), et la liste des réponses, chacune sous son chemin (« Joueurs · Vies »). Une réponse est
 * la ligne du réglage elle-même (même commande, même disponibilité, même épingle) : on règle sans quitter la recherche.
 */
import { useDismissable } from '@/lib/hooks/useDismissable'

import { REPLAY_TEXT } from '../i18n/i18n'
import { SettingRow } from './ReplaySettingRows'
import { searchSettings } from './settingsSearch'
import type { SettingDef } from './settingsTable'
import type { ReplayViewPanelModel } from './viewPanelModel'

/** Le champ de recherche : une loupe, une saisie, aucune validation. */
export function SettingSearchField({
  model, query, onQuery,
}: {
  model: ReplayViewPanelModel
  query: string
  onQuery: (value: string) => void
}) {
  const label = REPLAY_TEXT[model.locale].settings.searchLabel
  // Une saisie en cours est une couche d'Échap : la touche la vide d'abord, le panneau se ferme à la frappe suivante.
  const ref = useDismissable<HTMLLabelElement>(query !== '', () => onQuery(''), { outside: null })
  return (
    <label ref={ref} data-replay-escape-layer={query !== '' ? '' : undefined} className="flex h-[30px] items-center gap-1.5 rounded-md border border-input bg-background px-2 text-muted-foreground focus-within:ring-2 focus-within:ring-ring/40">
      <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" aria-hidden="true" className="shrink-0">
        <circle cx="7" cy="7" r="4.5" />
        <path d="M10.5 10.5L14 14" />
      </svg>
      <input
        type="search"
        value={query}
        placeholder={label}
        aria-label={label}
        onChange={(e) => onQuery(e.target.value)}
        className="min-w-0 flex-1 bg-transparent text-[12.5px] text-foreground outline-none placeholder:text-muted-foreground"
      />
    </label>
  )
}

/** Les réglages qui répondent à la requête, rangés sous leur chemin. */
export function SettingResults({
  model, query, onPin,
}: {
  model: ReplayViewPanelModel
  query: string
  onPin: (def: SettingDef) => void
}) {
  const t = REPLAY_TEXT[model.locale].settings
  const hits = searchSettings(query, model.locale)
  if (hits.length === 0) {
    return <p className="mx-2 my-1 rounded-md border border-dashed border-placeholder-border p-2 text-[11.5px] text-muted-foreground">{t.noResult}</p>
  }
  return (
    <div>
      <p role="status" className="px-2 pb-0.5 text-[11px] tabular-nums text-muted-foreground">{t.resultsFmt(hits.length)}</p>
      {hits.map((hit, at) => {
        // Le chemin s'écrit une fois, avant la première réponse qui le porte.
        const heading = hit.path !== hits[at - 1]?.path ? hit.path : null
        return (
          <div key={hit.def.id}>
            {heading && (
              <div className="mb-0.5 mt-2.5 px-2 text-[11px] font-medium uppercase tracking-[0.06em] text-muted-foreground/70">{heading}</div>
            )}
            <SettingRow def={hit.def} model={model} onPin={onPin} query={query} />
          </div>
        )
      })}
    </div>
  )
}
