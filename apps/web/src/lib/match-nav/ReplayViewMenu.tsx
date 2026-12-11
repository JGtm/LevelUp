/**
 * ReplayViewMenu — le déclencheur d'un rejeu qui s'ouvre en 2D ET en 3D, et son petit menu de choix.
 *
 * Partagé par l'icône de rejeu des listes (`MatchReplayLink`) et par le bouton de l'en-tête de la page match :
 * deux copies du menu divergeraient sur le clavier ou sur la route. L'appelant fournit le contenu du bouton
 * (icône, pastille « 3D ») et ses classes ; ce composant fournit le comportement. Quand seule la 2D existe, il
 * n'est pas utilisé : l'appelant rend un lien direct.
 *
 * LES DEUX CHOIX sont des liens vers la même route de rejeu, qui portent l'instant demandé et la vue choisie :
 * « Rejeu 2D » (premier, le choix léger) `view=2d`, « Rejeu 3D » `view=3d`. La 2D est explicite : sans elle, le rejeu
 * s'ouvrirait dans la vue mémorisée, qui peut être la 3D.
 *
 * DÉCLENCHEUR : un `<button>` (`aria-haspopup="menu"`, `aria-expanded`) ; un second clic referme le menu. Il arrête la
 * propagation du clic : les lignes de tableau et les tuiles qui le portent sont cliquables. Le menu l'arrête aussi,
 * car les événements d'un portail remontent aux ancêtres React : sans cela, choisir une vue activerait la ligne.
 *
 * MENU : rendu en portail sur `body`, en position fixe, bord droit aligné sur le déclencheur, sous lui ou au-dessus
 * quand le bas manque de place ; recalé au défilement (en capture, le conteneur qui défile n'est pas la fenêtre) et au
 * redimensionnement. À l'ouverture le focus va au premier choix ; flèches haut et bas passent d'un choix à l'autre (en
 * boucle) ; Échap ferme et rend le focus au déclencheur ; Tab ferme ; un clic dehors ferme ; choisir ferme et navigue.
 * Pas d'animation. Cibles de 44 px de haut.
 */
import { Link } from '@tanstack/react-router'
import { useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode, type RefObject } from 'react'
import { createPortal } from 'react-dom'

import { tokenCssVar } from '@/lib/accessibility'
import { useDismissable } from '@/lib/hooks/useDismissable'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import type { Locale } from '@/lib/i18n/locale'
import { useTitleSlug } from '@/lib/title-routing'

/** L'instant où ouvrir le rejeu (`?t=&clock=`) et la caméra suivie : ce que le rejeu lit dans l'adresse, hors `view`. */
export interface ReplayInstantSearch {
  t: string
  clock: 'match' | 'film' | 'moment'
  follow?: string
}

/** Largeur minimale du menu, en px (le contenu l'élargit au besoin). */
const MENU_MIN_WIDTH_PX = 230
/** Écart entre le menu et le déclencheur, et marge gardée contre les bords de la fenêtre, en px. */
const GAP_PX = 6
const EDGE_PX = 8

const ITEM_CLASS =
  'flex min-h-11 w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left text-sm text-foreground no-underline transition-colors hover:bg-accent focus:bg-accent focus:outline-none focus-visible:ring-2 focus-visible:ring-ring'
const TAG_CLASS = 'inline-flex h-[18px] w-[26px] shrink-0 items-center justify-center rounded-sm text-[10px] font-bold'

/** Pose le menu (déjà dans le document) sous le déclencheur, ou au-dessus s'il n'y a pas la place en bas. */
function placeMenu(menu: HTMLElement, trigger: HTMLElement) {
  const r = trigger.getBoundingClientRect()
  const w = menu.offsetWidth
  const h = menu.offsetHeight
  const left = Math.min(Math.max(EDGE_PX, r.right - w), Math.max(EDGE_PX, window.innerWidth - w - EDGE_PX))
  let top = r.bottom + GAP_PX
  if (top + h > window.innerHeight - EDGE_PX) top = r.top - h - GAP_PX
  menu.style.left = `${left}px`
  menu.style.top = `${Math.max(EDGE_PX, top)}px`
}

interface MenuProps {
  triggerRef: RefObject<HTMLButtonElement | null>
  menuRef: RefObject<HTMLDivElement | null>
  playerSlug: string
  matchId: string
  search?: ReplayInstantSearch
  locale: Locale
  onChoose: () => void
  onTab: () => void
}

interface ItemProps {
  params: { titleSlug: string; playerSlug: string; matchId: string }
  search: Partial<ReplayInstantSearch> & { view: '2d' | '3d' }
  onChoose: () => void
  tag: ReactNode
  label: string
  hint: string
}

/** Un choix du menu : un lien vers la route du rejeu, avec sa vignette, son libellé et son sous-titre. */
function ReplayViewItem({ params, search, onChoose, tag, label, hint }: ItemProps) {
  return (
    <Link
      to="/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId/replay"
      params={params}
      search={search}
      role="menuitem"
      onClick={onChoose}
      className={ITEM_CLASS}
    >
      {tag}
      <span>
        <span className="block font-medium">{label}</span>
        <span className="block text-xs text-muted-foreground">{hint}</span>
      </span>
    </Link>
  )
}

/** La liste des deux choix, en portail. */
function ReplayViewMenuList({ triggerRef, menuRef, playerSlug, matchId, search, locale, onChoose, onTab }: MenuProps) {
  const titleSlug = useTitleSlug()
  const params = { titleSlug, playerSlug, matchId }
  const msg = (key: keyof typeof commonManifest & string) => formatMessage(commonManifest, key, locale)

  useLayoutEffect(() => {
    const menu = menuRef.current
    const trigger = triggerRef.current
    if (!menu || !trigger) return
    const place = () => placeMenu(menu, trigger)
    place()
    menu.querySelector<HTMLElement>('[role="menuitem"]')?.focus()
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place, true)
    return () => {
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place, true)
    }
  }, [menuRef, triggerRef])

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    if (e.key === 'Tab') {
      onTab()
      return
    }
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    e.preventDefault()
    e.stopPropagation()
    const items = Array.from(menuRef.current?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])
    const at = items.indexOf(document.activeElement as HTMLElement)
    const step = e.key === 'ArrowDown' ? 1 : -1
    items[(at + step + items.length) % items.length]?.focus()
  }

  return createPortal(
    <div
      ref={menuRef}
      role="menu"
      aria-label={msg('common.replay3d.open')}
      onKeyDown={onKeyDown}
      // Les événements d'un portail remontent aux ancêtres React (ligne de tableau, tuile) : on les arrête ici.
      onClick={(e) => e.stopPropagation()}
      style={{ minWidth: MENU_MIN_WIDTH_PX }}
      className="fixed left-0 top-0 z-50 max-w-[calc(100vw-1rem)] rounded-lg border border-border bg-popover p-1 text-popover-foreground shadow-xl"
    >
      <ReplayViewItem
        params={params}
        search={{ ...search, view: '2d' as const }}
        onChoose={onChoose}
        tag={
          <span aria-hidden className={`${TAG_CLASS} border border-border text-muted-foreground`}>
            {msg('common.replay3d.tag_2d')}
          </span>
        }
        label={msg('common.replay3d.menu_2d')}
        hint={msg('common.replay3d.menu_2d_hint')}
      />
      <ReplayViewItem
        params={params}
        search={{ ...search, view: '3d' as const }}
        onChoose={onChoose}
        tag={
          <span
            aria-hidden
            className={TAG_CLASS}
            style={{ backgroundColor: tokenCssVar('replay-3d'), color: tokenCssVar('replay-3d-text') }}
          >
            {msg('common.replay3d.badge')}
          </span>
        }
        label={msg('common.replay3d.menu_3d')}
        hint={msg('common.replay3d.menu_3d_hint')}
      />
    </div>,
    document.body,
  )
}

interface ReplayViewMenuProps {
  playerSlug: string
  matchId: string
  /** L'instant et la caméra à porter dans les deux liens ; absent : le rejeu s'ouvre au début. */
  search?: ReplayInstantSearch
  locale: Locale
  /** Classes du bouton déclencheur (l'aspect propre à chaque présentation). */
  triggerClassName: string
  /** Contenu du bouton : l'icône et la pastille « 3D ». */
  children: ReactNode
}

export function ReplayViewMenu({ playerSlug, matchId, search, locale, triggerClassName, children }: ReplayViewMenuProps) {
  const [open, setOpen] = useState(false)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const name = formatMessage(commonManifest, 'common.replay3d.open', locale)

  // Échap rend le focus au déclencheur ; le clic dehors le laisse où l'on a cliqué. Le déclencheur est ignoré :
  // son propre clic referme le menu (second clic), il ne doit pas le fermer puis le rouvrir.
  useDismissable(
    open,
    (reason) => {
      setOpen(false)
      if (reason === 'escape') triggerRef.current?.focus()
    },
    { ref: menuRef, outside: 'pointerdown', ignore: triggerRef },
  )

  return (
    <>
      <button
        ref={triggerRef}
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label={name}
        title={name}
        onClick={(e) => {
          e.stopPropagation()
          setOpen((v) => !v)
        }}
        className={`${triggerClassName} cursor-pointer`}
      >
        {children}
      </button>
      {open && (
        <ReplayViewMenuList
          triggerRef={triggerRef}
          menuRef={menuRef}
          playerSlug={playerSlug}
          matchId={matchId}
          search={search}
          locale={locale}
          onChoose={() => setOpen(false)}
          onTab={() => {
            triggerRef.current?.focus()
            setOpen(false)
          }}
        />
      )}
    </>
  )
}
