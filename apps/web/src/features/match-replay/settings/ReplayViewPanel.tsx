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
import { useRef, useState, type RefObject } from 'react'

import { SettingsPanelFooter } from '@/components/settings-panel/SettingsPanelFooter'
import { SettingsPanelShell } from '@/components/settings-panel/SettingsPanelShell'
import { useDismissable } from '@/lib/hooks/useDismissable'

import { REPLAY_TEXT } from '../i18n/i18n'
import { RubricTabs } from './ReplayRubricTabs'
import { SettingResults, SettingSearchField } from './ReplaySettingSearch'
import { ViewsControls } from './ReplayViewsMenu'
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

export function ReplayViewPanel({ model, onClose, triggerRef }: Props) {
  const t = REPLAY_TEXT[model.locale]
  const panelRef = useRef<HTMLDivElement>(null)
  const [tab, setTab] = useState(readViewTab)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const pos = useReplayPanelPlacement(triggerRef, PANEL_WIDTH)

  // ÉCHAP FERME ; LE CLIC DEHORS NE FERME PLUS : la carte reste utilisable pendant le réglage.
  useDismissable(true, onClose, { ref: panelRef, outside: null })

  function onPin(def: SettingDef) {
    if (model.views.pin(def.id) === 'full') setStatus(t.settings.statusPinFull)
  }

  return (
    <SettingsPanelShell
      panelRef={panelRef}
      // UNE COUCHE QU'ÉCHAP FERME AVANT LE MODE PLEIN ÉCRAN (cf. useReplayFullscreen).
      data-replay-escape-layer=""
      ariaLabel={t.settings.panelTitle}
      position={pos}
      width={PANEL_WIDTH}
      header={<ViewsControls model={model} onStatus={setStatus} />}
      toolbar={
        <div className="shrink-0 px-3 pb-1.5">
          <SettingSearchField model={model} query={query} onQuery={setQuery} />
        </div>
      }
      closeLabel={t.viewClose}
      onClose={onClose}
      status={status}
      footer={
        <SettingsPanelFooter
          data-replay-escape-layer=""
          text={{
            reset: t.settings.reset,
            resetHint: t.settings.resetHint,
            resetAsk: t.settings.resetAsk,
            resetConfirm: t.settings.resetConfirm,
            cancel: t.settings.cancel,
          }}
          onReset={model.views.reset}
          onDone={() => setStatus(t.settings.statusReset)}
        />
      }
    >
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
    </SettingsPanelShell>
  )
}
