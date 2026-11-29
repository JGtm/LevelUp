/**
 * ReplayViewPanel — LE PANNEAU DES RÉGLAGES du rejeu : en tête le menu des vues et l'icône de sauvegarde, la recherche, puis
 * cinq rubriques en onglets verticaux (Joueurs, Carte, Objets, Répliques, Son) — ou les réponses de la recherche —, et le
 * pied « Réinitialiser » seul. AUCUN réglage n'est réinventé : chacun garde sa règle, sa clé et son effet — seul change ce
 * qui les commande. Tout se déduit de la table des réglages (`settingsTable`) et du modèle du panneau (`viewPanelModel`).
 *
 * PANNEAU EN SURIMPRESSION, PAS UNE MODALE. Il se pose SUR le rejeu : le canvas ne se retaille pas à l'ouverture, et la carte
 * reste visible et utilisable pendant qu'on règle (`panelPlacement` : au-dessus de la colonne en Standard, sur le bord droit
 * au Cinéma). ON EN SORT PAR ÉCHAP OU PAR LA CROIX, PAS PAR UN CLIC DEHORS : un clic sur la carte ne referme pas le panneau.
 * Le focus entre au panneau à l'ouverture ; ni fond assombri, ni piège de focus, ni lecture suspendue. Échap ferme la couche
 * la plus intérieure d'abord (la liste des vues, le champ de nom, la confirmation de la remise à zéro), le panneau à la frappe
 * suivante.
 *
 * IL SORT DU CADRE : la carte porte `overflow-hidden`, que ne franchit aucun `z-index`. Il se rend en PORTAIL sur `body`, en
 * position fixe. Son corps défile EN INTERNE quand l'écran est bas ; son pied est une rangée à part, jamais posée sur le contenu.
 */
import { useEffect, useRef, useState, type RefObject } from 'react'
import { createPortal } from 'react-dom'

import { useDismissable } from '@/lib/hooks/useDismissable'

import { REPLAY_TEXT } from '../i18n/i18n'
import { RubricTabs } from './ReplayRubricTabs'
import { SettingResults, SettingSearchField } from './ReplaySettingSearch'
import { ViewsControls } from './ReplayViewsMenu'
import { CloseIcon } from './SettingIcons'
import type { SettingDef } from './settingsTable'
import { persistViewTab, readViewTab } from './settingsStore'
import { normalizeQuery } from './settingsSearch'
import { useReplayPanelPlacement } from './useReplayPanelPlacement'
import type { ReplayViewPanelModel } from './viewPanelModel'

/** LA LARGEUR DU PANNEAU, en px et pas en classe : la position en a besoin pour le tenir dans la fenêtre. 104 px d'onglets, 10 px d'écart et le reste à la rubrique. */
const PANEL_WIDTH = 416

interface Props {
  model: ReplayViewPanelModel
  onClose: () => void
  /** Le bouton qui a ouvert le panneau : il fixe le cadre et le haut du panneau, et reprend le focus à la fermeture (côté appelant). */
  triggerRef?: RefObject<HTMLElement | null>
}

const SMALL_BUTTON =
  'inline-flex h-6 cursor-pointer items-center rounded-md border border-border px-2 text-[11.5px] hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40'

/**
 * La confirmation de la remise à zéro : une couche d'Échap (la pile de `useDismissable` la ferme SEULE, le panneau à la
 * frappe suivante). Aucun clic dehors ne la ferme.
 */
function ResetConfirm({ model, onDone, onCancel }: { model: ReplayViewPanelModel; onDone: () => void; onCancel: () => void }) {
  const t = REPLAY_TEXT[model.locale].settings
  const ref = useDismissable<HTMLDivElement>(true, onCancel, { outside: null })
  return (
    <div ref={ref} data-replay-escape-layer="" className="flex flex-1 items-center gap-2">
      <span>{t.resetAsk}</span>
      <span className="flex-1" />
      <button
        type="button"
        autoFocus
        onClick={() => {
          model.views.reset()
          onDone()
        }}
        className={`${SMALL_BUTTON} border-primary bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground`}
      >
        {t.resetConfirm}
      </button>
      <button type="button" onClick={onCancel} className={`${SMALL_BUTTON} border-transparent text-muted-foreground`}>
        {t.cancel}
      </button>
    </div>
  )
}

/** Le pied : « Réinitialiser » seul, et sa confirmation, qui garde Mes vues, la vue d'ouverture et les épingles. */
function PanelFooter({ model, onStatus }: { model: ReplayViewPanelModel; onStatus: (m: string) => void }) {
  const t = REPLAY_TEXT[model.locale].settings
  const [confirming, setConfirming] = useState(false)
  return (
    <div className="flex min-h-[30px] shrink-0 items-center gap-2 border-t border-border px-3 pb-2 pt-1 text-xs">
      {confirming ? (
        <ResetConfirm
          model={model}
          onDone={() => {
            setConfirming(false)
            onStatus(t.statusReset)
          }}
          onCancel={() => setConfirming(false)}
        />
      ) : (
        <button type="button" title={t.resetHint} onClick={() => setConfirming(true)} className={SMALL_BUTTON}>
          {t.reset}
        </button>
      )}
    </div>
  )
}

export function ReplayViewPanel({ model, onClose, triggerRef }: Props) {
  const t = REPLAY_TEXT[model.locale]
  const panelRef = useRef<HTMLDivElement>(null)
  const [tab, setTab] = useState(readViewTab)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const pos = useReplayPanelPlacement(triggerRef, PANEL_WIDTH)

  // LE FOCUS ENTRE À L'OUVERTURE : le panneau se pose SUR la carte ; sans cela un lecteur au clavier resterait derrière lui.
  useEffect(() => {
    panelRef.current?.focus({ preventScroll: true })
  }, [])
  // ÉCHAP FERME ; LE CLIC DEHORS NE FERME PLUS : la carte reste utilisable pendant le réglage.
  useDismissable(true, onClose, { ref: panelRef, outside: null })

  function onPin(def: SettingDef) {
    if (model.views.pin(def.id) === 'full') setStatus(t.settings.statusPinFull)
  }

  // LE PORTAIL EST LA CONDITION, PAS UN DÉTAIL D'IMPLÉMENTATION : aucun `z-index` ne fait sortir un enfant d'un ancêtre qui découpe.
  return createPortal(
    <div
      ref={panelRef}
      tabIndex={-1}
      role="dialog"
      // UNE COUCHE QU'ÉCHAP FERME AVANT LE MODE PLEIN ÉCRAN (cf. useReplayFullscreen).
      data-replay-escape-layer=""
      aria-label={t.settings.panelTitle}
      style={{ left: pos.left, top: pos.top, width: PANEL_WIDTH, maxHeight: pos.maxHeight }}
      className="fixed z-50 flex max-w-[calc(100vw-1rem)] flex-col rounded-lg border border-border bg-card text-sm shadow-xl outline-none"
    >
      <div className="relative flex shrink-0 items-center gap-1.5 px-3 pb-1.5 pt-2.5">
        <ViewsControls model={model} onStatus={setStatus} />
        <span className="flex-1" />
        <button
          type="button"
          onClick={onClose}
          title={t.viewClose}
          aria-label={t.viewClose}
          className="flex h-6 w-6 cursor-pointer items-center justify-center rounded text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
        >
          <CloseIcon />
        </button>
      </div>
      <div className="shrink-0 px-3 pb-1.5">
        <SettingSearchField model={model} query={query} onQuery={setQuery} />
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-3 pb-2">
        {normalizeQuery(query) !== '' ? (
          <SettingResults model={model} query={query} onPin={onPin} />
        ) : (
          <RubricTabs
            model={model}
            tab={tab}
            onTab={(r) => {
              setTab(r)
              persistViewTab(r)
            }}
            onPin={onPin}
          />
        )}
      </div>
      <p role="status" aria-live="polite" className={status ? 'shrink-0 px-3 pb-1 text-[11px] text-muted-foreground' : 'sr-only'}>{status}</p>
      <PanelFooter model={model} onStatus={setStatus} />
    </div>,
    document.body,
  )
}
