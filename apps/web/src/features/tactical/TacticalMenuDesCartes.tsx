/**
 * TacticalMenuDesCartes — LE NOM DE LA CARTE QUI OUVRE LA LISTE DES CARTES JOUÉES, au plein cadre : la colonne « Cartes jouées » y est
 * masquée, et changer de carte ne demande plus d'en sortir. Les MÊMES cartes dans le MÊME ordre que la colonne (`colonneDesCartes` :
 * les ouvrables, de la plus jouée à la moins jouée), avec leur résumé (« 54 · 30 V / 24 D »).
 *
 * AU CLAVIER : Entrée, Espace ou la flèche du bas ouvrent la liste, le focus entre sur la carte affichée ; les flèches, Début et Fin
 * parcourent, Entrée choisit. Échap la ferme (`useDismissable` : une couche, avant le plein cadre) et rend le focus au nom ; un clic hors de
 * la liste la ferme aussi. Sans autre carte à proposer, le nom reste un simple titre.
 */
import { useEffect, useMemo, useRef, useState, type KeyboardEvent, type MutableRefObject } from 'react'

import type { TacticalMapCard } from '@/lib/api/types'
import { useDismissable } from '@/lib/hooks/useDismissable'

import { colonneDesCartes } from './cockpit.logic'
import type { TacticalText } from './i18n'
import { nomCarte } from './tacticalLogic'

/** Ce que le plan sait des cartes jouées : la liste servie à la page, la carte affichée, et le geste qui en choisit une. */
export interface MenuDesCartes {
  cartes: readonly TacticalMapCard[]
  carteActive: string
  onSelect: (mapId: string) => void
}

type Options = MutableRefObject<Map<string, HTMLButtonElement>>

export function TacticalMenuDesCartes({ t, titre, menu }: { t: TacticalText; titre: string; menu: MenuDesCartes }) {
  const [ouvert, setOuvert] = useState(false)
  const racineRef = useRef<HTMLSpanElement>(null)
  const boutonRef = useRef<HTMLButtonElement>(null)
  const liste = useMemo(() => colonneDesCartes(menu.cartes, '').ouvrables, [menu.cartes])
  const options = useRef(new Map<string, HTMLButtonElement>())

  useDismissable(
    ouvert,
    (raison) => {
      setOuvert(false)
      if (raison === 'escape') boutonRef.current?.focus()
    },
    { ref: racineRef },
  )
  // Le focus entre sur la carte affichée (la première à défaut) à l'ouverture.
  useEffect(() => {
    if (!ouvert) return
    const cible = options.current.get(menu.carteActive) ?? options.current.values().next().value
    cible?.focus()
  }, [ouvert, menu.carteActive])

  if (liste.length === 0) return <>{titre}</>

  return (
    <span ref={racineRef} className="relative inline-flex" data-testid="tactical-menu-cartes">
      <button
        ref={boutonRef}
        type="button"
        aria-haspopup="listbox"
        aria-expanded={ouvert}
        title={t.frame.mapMenu}
        onClick={() => setOuvert((v) => !v)}
        onKeyDown={(event) => {
          if (event.key === 'ArrowDown' && !ouvert) {
            event.preventDefault()
            setOuvert(true)
          }
        }}
        className="inline-flex cursor-pointer items-center gap-1 rounded-md px-1 text-left hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
      >
        {titre}
        <svg viewBox="0 0 16 16" width={11} height={11} fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M4 6l4 4 4-4" />
        </svg>
      </button>
      {ouvert && <ListeDesCartes t={t} liste={liste} menu={menu} options={options} onChoisi={() => setOuvert(false)} />}
    </span>
  )
}

/** Le focus d'une liste d'options au clavier : les flèches en boucle, Début et Fin. */
function parcourir(event: KeyboardEvent<HTMLUListElement>, boutons: readonly (HTMLButtonElement | undefined)[]) {
  const presents = boutons.filter((b): b is HTMLButtonElement => !!b)
  const at = presents.findIndex((b) => b === document.activeElement)
  let suivant: number | null = null
  if (event.key === 'ArrowDown') suivant = (at + 1) % presents.length
  else if (event.key === 'ArrowUp') suivant = (at - 1 + presents.length) % presents.length
  else if (event.key === 'Home') suivant = 0
  else if (event.key === 'End') suivant = presents.length - 1
  if (suivant === null) return
  event.preventDefault()
  presents[suivant]?.focus()
}

/** La liste des cartes ouvrables : une option par carte. */
function ListeDesCartes({
  t, liste, menu, options, onChoisi,
}: {
  t: TacticalText
  liste: readonly TacticalMapCard[]
  menu: MenuDesCartes
  options: Options
  onChoisi: () => void
}) {
  return (
    <ul
      role="listbox"
      aria-label={t.mapsTitle}
      onKeyDown={(event) => parcourir(event, liste.map((c) => options.current.get(c.map_id)))}
      className="absolute left-0 top-full z-50 mt-1.5 max-h-[340px] w-72 max-w-[calc(100vw-2rem)] overflow-y-auto rounded-lg border border-border bg-popover p-1.5 text-xs font-normal text-popover-foreground shadow-lg"
    >
      {liste.map((c) => (
        <li key={c.map_id} role="presentation">
          <button
            ref={(el) => {
              if (el) options.current.set(c.map_id, el)
              else options.current.delete(c.map_id)
            }}
            type="button"
            role="option"
            aria-selected={c.map_id === menu.carteActive}
            onClick={() => {
              onChoisi()
              menu.onSelect(c.map_id)
            }}
            className="flex min-h-8 w-full cursor-pointer items-center justify-between gap-3 rounded-md px-2 py-1 text-left hover:bg-accent hover:text-accent-foreground focus-visible:bg-accent focus-visible:outline-none aria-selected:bg-accent aria-selected:text-accent-foreground"
          >
            <span className="min-w-0 truncate">{nomCarte(c)}</span>
            <span className="flex-none tabular-nums text-muted-foreground">{t.tileSummary(c.matchs, c.victoires, c.defaites)}</span>
          </button>
        </li>
      ))}
    </ul>
  )
}
