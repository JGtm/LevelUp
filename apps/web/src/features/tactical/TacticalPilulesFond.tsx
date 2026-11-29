/**
 * TacticalPilulesFond — LES TROIS COMMANDES DU FOND du bandeau du plan : la pilule « Fond » (Plan, Rendu, Relief), le
 * bouton « Traits du relief » et la pilule « Étage ». Elles lisent ET écrivent les réglages du rejeu 2D (le style
 * du fond et les traits, une seule clé chacun) : choisir le relief ici le choisit au rejeu, et inversement ; la coupe
 * par étage, elle, est propre à ce plan.
 *
 * Chaque commande n'est posée que si elle commande quelque chose : la pilule « Fond » exige au moins deux fonds
 * (un plan ou un relief en plus du rendu), les traits exigent un relief lu, l'étage exige un maillage (D-7).
 *
 * Sous une coupe, une infobulle posée juste après la pilule « Étage » liste les calques que la coupe laisse entiers.
 */
import { ReliefBackgroundPill, ReliefFloorPill, ReliefLinesButton } from '@/components/map-relief/ReliefPills'
import { RELIEF_VIEW_TEXT } from '@/components/map-relief/text'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import type { Locale } from '@/lib/i18n/locale'

import type { TacticalText } from './i18n'
import { noteSansHauteur, type CalqueSansHauteur } from './reliefPlan.logic'
import type { TacticalRelief } from './useTacticalRelief'

export interface TacticalPilulesFondProps {
  locale: Locale
  relief: TacticalRelief
  /** Pour l'infobulle des calques sans hauteur ; absents, aucune infobulle (plan sans calque à nommer). */
  note?: { t: TacticalText; calques: readonly CalqueSansHauteur[] }
}

export function TacticalPilulesFond({ locale, relief, note }: TacticalPilulesFondProps) {
  const text = RELIEF_VIEW_TEXT[locale]
  const noteEtage = note ? noteSansHauteur(note.t, note.calques) : null
  return (
    <>
      <ReliefBackgroundPill
        text={text}
        options={relief.options}
        selected={relief.selected}
        onSelect={relief.setStyle}
        meshPercent={relief.meshPercent}
        testId="tactical-plan-fond-pilule"
      />
      <ReliefLinesButton
        text={text}
        available={relief.linesAvailable}
        show={relief.linesOn}
        onToggle={relief.toggleLines}
        testId="tactical-plan-traits"
      />
      <ReliefFloorPill text={text} floor={relief.floor} testId="tactical-plan-etage" />
      {noteEtage && (
        <span data-testid="tactical-plan-sans-hauteur" className="inline-flex items-center">
          <InfoTooltip content={noteEtage} iconClass="w-3.5 h-3.5" />
        </span>
      )}
    </>
  )
}
