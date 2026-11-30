/**
 * ReplayFeedFilterMenu — LE TITRE DU FIL DEVIENT UN MENU DE CASES À COCHER : le bandeau HUD en tête du fil est le bouton qui
 * ouvre la liste des catégories (Éliminations, Objectifs, Armes et bonus, Véhicules, Médailles, Assistances, Répliques), et
 * dit ce qui est coché (« Tout », « Aucune » ou « n sur m »). Chaque case dit son nombre de lignes dans tout le match ; on
 * choisit « tout sauf une catégorie », ou plusieurs à la fois, et la liste reste ouverte entre deux cases. « Répliques » est
 * le réglage « Lignes dans le fil » du panneau : même état, deux commandes. Une catégorie sans ligne dans le match
 * (Objectifs sur un Assassin, Répliques sans réplique) reste à sa place, grisée, et dit pourquoi.
 *
 * CLAVIER ET ARIA : le déclencheur annonce `aria-haspopup="menu"` et `aria-expanded` ; la liste est un `role="menu"` de
 * `menuitemcheckbox` (`aria-checked`) et de deux raccourcis `menuitem` (Tout, Aucune). Flèche bas ouvre depuis le
 * déclencheur ; à l'ouverture le focus va à la première case ; flèches haut et bas, Début et Fin déplacent le focus (en
 * boucle) ; Entrée et Espace cochent ; Échap et Tab ferment, et Échap rend le focus au déclencheur. Échap et le clic dehors
 * sont ceux de `useDismissable` (au `pointerdown`, comme le menu de vitesse). La couche se signale au mode plein écran
 * (`data-replay-escape-layer`) : Échap ferme le menu AVANT de quitter le mode. Menu ouvert, AUCUNE touche ne traverse vers le
 * clavier du lecteur (`useReplayShortcuts`) : ni les flèches gauche et droite, ni J, L, F, M, R. La navigation au clavier
 * est dans `useFeedFilterMenuKeys`.
 *
 * LA LISTE SORT DU CADRE : le fil vit dans un conteneur qui découpe son contenu (la colonne, le cadre de la carte) ; la liste
 * est donc rendue en portail sur `body`, en position fixe sous le déclencheur (`useAnchoredPanel`, comme le panneau des
 * réglages autrefois). Hors de la zone du déclencheur, elle est désignée à `useDismissable` par `ignore` : un geste sur une
 * case ne ferme pas le menu avant le clic qui la coche.
 */
import { useId, useRef, useState, type KeyboardEvent, type RefObject } from 'react'
import { createPortal } from 'react-dom'

import { useDismissable } from '@/lib/hooks/useDismissable'
import { useAnchoredPanel } from '@/lib/layout/useAnchoredPanel'

import { useFeedFilterMenuKeys } from '../hooks/useFeedFilterMenuKeys'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import type { FeedCategories, FeedCategoriesSummary, FeedCategoryId, FeedCategoryOption } from '../model/feedFilterLogic'
import { FEED_FILTER_GLYPH } from '../model/feedGlyphs'
import { HUD_BAND_CLASS, hudBandStyle } from '../model/hudBand'
import { EventGlyph } from './ReplayEventGlyph'

/** Largeur de la liste, en px : l'ancrage la connaît pour la ramener dans la fenêtre. */
const LIST_WIDTH_PX = 240

interface Props {
  options: readonly FeedCategoryOption[]
  categories: FeedCategories
  summary: FeedCategoriesSummary
  onToggle: (id: FeedCategoryId) => void
  /** Coche (ou décoche) toutes les catégories proposées. */
  onSetAll: (on: boolean) => void
  locale: ReplayLocale
}

/** Ce que dit le titre : « Fil · Tout », « Fil · Aucune » ou « Fil · 3 sur 6 ». */
function stateWord(t: (typeof REPLAY_TEXT)[ReplayLocale], summary: FeedCategoriesSummary): string {
  if (summary.kind === 'all') return t.feedFilterAll
  if (summary.kind === 'none') return t.feedFilterNone
  return t.feedFilterSomeFmt(summary.on, summary.total)
}

export function ReplayFeedFilterMenu({ options, categories, summary, onToggle, onSetAll, locale }: Props) {
  const t = REPLAY_TEXT[locale]
  const [open, setOpen] = useState(false)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const listRef = useRef<HTMLDivElement>(null)
  const menuId = useId()
  const state = stateWord(t, summary)

  // Échap et clic dehors : le menu part au geste (`pointerdown`), pas au relâché ; Échap rend le
  // focus au déclencheur, le clic dehors le laisse où l'on a cliqué. La liste, en portail, est hors
  // de la zone du déclencheur : `ignore` la tient pour « dedans ».
  const wrapRef = useDismissable(
    open,
    (reason) => {
      setOpen(false)
      if (reason === 'escape') triggerRef.current?.focus()
    },
    { outside: 'pointerdown', ignore: listRef },
  )

  const { onMenuKeyDown, onTriggerKeyDown } = useFeedFilterMenuKeys({ open, setOpen, menuRef: listRef, triggerRef })

  return (
    <div ref={wrapRef}>
      <div className={`${HUD_BAND_CLASS} text-foreground`} style={hudBandStyle(null)}>
        <button
          ref={triggerRef}
          type="button"
          aria-haspopup="menu"
          aria-expanded={open}
          aria-controls={open ? menuId : undefined}
          aria-label={`${t.feedFilterMenuLabel} : ${state}`}
          onClick={() => setOpen((v) => !v)}
          onKeyDown={onTriggerKeyDown}
          className="flex cursor-pointer items-center gap-1.5 uppercase tracking-[.16em]"
        >
          <EventGlyph glyph="all" size={12} />
          {`${t.feedFilterTitle} · ${state}`}
          <svg width="9" height="6" viewBox="0 0 9 6" aria-hidden="true" className="shrink-0">
            <path d="M1 1l3.5 4L8 1" stroke="currentColor" strokeWidth="1.5" fill="none" />
          </svg>
        </button>
      </div>
      {open && (
        <FeedCategoryList
          id={menuId}
          listRef={listRef}
          triggerRef={triggerRef}
          options={options}
          categories={categories}
          onToggle={onToggle}
          onSetAll={onSetAll}
          onKeyDown={onMenuKeyDown}
          locale={locale}
        />
      )}
    </div>
  )
}

interface FeedCategoryListProps {
  id: string
  listRef: RefObject<HTMLDivElement | null>
  /** Le déclencheur sous lequel la liste s'ancre. */
  triggerRef: RefObject<HTMLElement | null>
  options: readonly FeedCategoryOption[]
  categories: FeedCategories
  onToggle: (id: FeedCategoryId) => void
  onSetAll: (on: boolean) => void
  onKeyDown: (e: KeyboardEvent<HTMLElement>) => void
  locale: ReplayLocale
}

const QUICK_BUTTON =
  'h-[22px] cursor-pointer rounded px-1.5 text-[11px] normal-case tracking-normal text-muted-foreground hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'

/** La liste des catégories : un en-tête avec ses deux raccourcis, puis une case par catégorie. */
function FeedCategoryList({ id, listRef, triggerRef, options, categories, onToggle, onSetAll, onKeyDown, locale }: FeedCategoryListProps) {
  const t = REPLAY_TEXT[locale]
  const pos = useAnchoredPanel(triggerRef, LIST_WIDTH_PX, { align: 'start' })
  // LE PORTAIL EST LA CONDITION, PAS UN DÉTAIL : aucun `z-index` ne fait sortir un enfant d'un ancêtre qui découpe.
  return createPortal(
    <div
      ref={listRef}
      id={id}
      role="menu"
      aria-label={t.feedFilterMenuLabel}
      // UNE COUCHE QU'ÉCHAP FERME AVANT LE MODE PLEIN ÉCRAN (cf. useReplayFullscreen).
      data-replay-escape-layer=""
      onKeyDown={onKeyDown}
      style={{ left: pos.left, top: pos.top, width: LIST_WIDTH_PX, maxHeight: pos.maxHeight }}
      className="fixed z-50 max-w-[calc(100vw-1rem)] overflow-y-auto rounded-lg border border-border bg-popover p-1 shadow-xl"
    >
      <div className="flex items-center justify-between px-2 pb-1.5 pt-1 text-3xs uppercase tracking-wider text-muted-foreground">
        <span>{t.feedFilterHeading}</span>
        <span className="flex gap-0.5">
          <button type="button" role="menuitem" onClick={() => onSetAll(true)} className={QUICK_BUTTON}>{t.feedFilterAll}</button>
          <button type="button" role="menuitem" onClick={() => onSetAll(false)} className={QUICK_BUTTON}>{t.feedFilterNone}</button>
        </span>
      </div>
      {options.map((o) => {
        const on = o.available && categories[o.id]
        const reason = o.available ? undefined : t.feedFilterUnavailable[o.id as 'objectives' | 'replies']
        return (
          <button
            key={o.id}
            type="button"
            role="menuitemcheckbox"
            aria-checked={on}
            aria-disabled={o.available ? undefined : true}
            title={reason}
            onClick={() => o.available && onToggle(o.id)}
            className={`flex h-7 w-full items-center gap-2 rounded px-2 text-left text-xs transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 ${
              o.available ? 'cursor-pointer hover:bg-accent' : 'cursor-not-allowed opacity-50'
            }`}
          >
            <span
              aria-hidden
              className={`flex h-[15px] w-[15px] shrink-0 items-center justify-center rounded border ${on ? 'border-primary bg-primary text-primary-foreground' : 'border-input'}`}
            >
              {on && (
                <svg width="10" height="10" viewBox="0 0 12 12" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M2.5 6.5l2.5 2.5L9.5 3.5" />
                </svg>
              )}
            </span>
            <EventGlyph glyph={FEED_FILTER_GLYPH[o.id]} />
            {t.feedFilterLabel[o.id]}
            <span className="ml-auto tabular-nums text-muted-foreground">{o.count}</span>
          </button>
        )
      })}
    </div>,
    document.body,
  )
}
