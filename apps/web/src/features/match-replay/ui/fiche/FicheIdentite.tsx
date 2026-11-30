/**
 * FicheIdentite — LA RANGÉE D'IDENTITÉ DU JOUEUR, collée en haut de la fiche dans les deux cadres, et qui porte le
 * SÉLECTEUR DE JOUEURS : le nom (pastille de camp, nom, camp), qui ouvre la liste des deux équipes ; ses frags / morts /
 * assistances aux couleurs des petites fiches (ceux du film à l'instant lu, à défaut les totaux de la feuille) ; les flèches
 * joueur précédent / suivant ; puis ce que la surface pose à droite (la croix de la fenêtre). Le sélecteur est dans
 * `FicheSelecteur`, la liste ordonnée par `model/pickerOrder`.
 *
 * Aucune bordure colorée : le camp se dit par la pastille et par son nom. Le rendu ne lit rien : tout est donné par props.
 *
 * LA RANGÉE RESTE EN HAUT : dans la colonne du Standard (`surface: 'outer'`), toute la fiche défile avec elle ; la rangée se colle
 * alors au haut de la zone qui défile, sur le fond de la colonne, et recouvre l'écart qui la sépare de ce qui suit pour que rien ne se lise entre les
 * deux. Dans la fenêtre du Cinéma, la rangée est hors de la région qui défile, sur le fond de la fenêtre. Dans les deux cas, un
 * filet apparaît sous elle dès que le corps a défilé (`scrolled`, tenu par le conteneur qui défile).
 */
import { useMemo, useRef, useState, type ReactNode } from 'react'

import { REPLAY_TEXT, type ReplayLocale } from '../../i18n/i18n'
import { COTES_FICHE_INSTANT, type FicheSurface } from '../../model/cotesFicheInstant'
import { focusSelecteurSoon } from '../../model/pickerFocus'
import { pickerGroups, pickerOrder, pickerStep } from '../../model/pickerOrder'
import type { IdentityCounters } from '../../model/playerInstantView'
import { SelecteurDeclencheur, SelecteurFleches, SelecteurListe, type FichePicker } from './FicheSelecteur'
import { FicheTriplet } from './FicheTriplet'

const C = COTES_FICHE_INSTANT.identite

/** La rangée collée en haut de la zone qui défile (colonne du Standard), au-dessus de ce qui défile dessous. */
const PINNED_CLASS = 'sticky top-0 z-10 bg-card'

/** L'écart sous la rangée collée : la rangée le couvre (marge négative égale à sa marge basse). */
const PINNED_COVER_PX = COTES_FICHE_INSTANT.ecartSectionsPx.outer

/** Le fond de la rangée : celui de la surface qui la porte (la colonne, ou la fenêtre). */
const ROW_BACKGROUND: Record<FicheSurface, string> = { outer: 'bg-card', internal: 'bg-popover' }

/** Le filet sous la rangée, une fois le corps défilé : la bordure du thème. */
const ROW_RULE = '0 1px 0 var(--border)'

export interface FicheIdentiteProps {
  name: string
  /** Le nom du camp du joueur dans le film ; `null` quand le film ne l'écrit pas. */
  camp: string | null
  /** L'encre de la pastille : celle du camp (`campInk`). */
  ink: string
  counters: IdentityCounters | null
  surface: FicheSurface
  locale: ReplayLocale
  /** Ce que le sélecteur lit de la page. */
  picker: FichePicker
  /** Vrai quand le corps de la fiche a défilé : le filet apparaît sous la rangée. */
  scrolled: boolean
  /** Ce que la surface pose à droite de l'identité (la croix de la fenêtre). */
  headEnd?: ReactNode
}

export function FicheIdentite({ name, camp, ink, counters, surface, locale, picker, scrolled, headEnd }: FicheIdentiteProps) {
  const t = REPLAY_TEXT[locale]
  const pinned = surface === 'outer'
  const [open, setOpen] = useState(false)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const groups = useMemo(() => pickerGroups(picker.players, picker.allegiance, t), [picker.players, picker.allegiance, t])
  const order = useMemo(() => pickerOrder(groups), [groups])

  function step(by: -1 | 1) {
    const target = pickerStep(order, picker.selectedXuid, by)
    if (!target || target.xuid === picker.selectedXuid) return
    picker.onCard(target.xuid)
    focusSelecteurSoon(by < 0 ? 'previous' : 'next')
  }

  return (
    <div
      className={pinned ? PINNED_CLASS : undefined}
      style={pinned ? { paddingBottom: PINNED_COVER_PX, marginBottom: -PINNED_COVER_PX } : undefined}
      data-fiche-identite=""
    >
      <div
        className={`relative flex items-center transition-shadow motion-reduce:transition-none ${ROW_BACKGROUND[surface]}`}
        style={{ height: C.hauteurPx, gap: C.ecartPx, boxShadow: scrolled ? ROW_RULE : undefined }}
        data-fiche-identite-rangee=""
        data-scrolled={scrolled ? 'true' : undefined}
      >
        <SelecteurDeclencheur name={name} camp={camp} ink={ink} open={open} onToggle={() => setOpen((v) => !v)} locale={locale} innerRef={triggerRef} />
        {counters && (
          <span className="ml-auto shrink-0" title={counters.fromFilm ? t.countersLive : t.countersMatch}>
            <FicheTriplet values={counters} fontPx={C.triplePx} separatorMarginPx={C.separateurMargePx} />
          </span>
        )}
        <span className={counters ? 'flex shrink-0 items-center' : 'ml-auto flex shrink-0 items-center'} style={{ gap: C.ecartPx }}>
          <SelecteurFleches locale={locale} onStep={step} />
          {headEnd}
        </span>
        {open && (
          <SelecteurListe
            groups={groups}
            picker={picker}
            locale={locale}
            triggerRef={triggerRef}
            onClose={(reason) => {
              setOpen(false)
              if (reason === 'escape') triggerRef.current?.focus({ preventScroll: true })
              else if (reason === 'choice') focusSelecteurSoon('name')
            }}
          />
        )}
      </div>
    </div>
  )
}
