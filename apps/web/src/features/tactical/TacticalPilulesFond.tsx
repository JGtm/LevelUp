/**
 * TacticalPilulesFond — LES DEUX COMMANDES DU FOND du bandeau du plan : la pilule « Fond » (Plan, Rendu, Relief) et la
 * pilule « Étage ». La première lit ET écrit le réglage du rejeu 2D (le style du fond, une seule clé) : choisir le relief ici le choisit au rejeu, et inversement ; la coupe
 * par étage, elle, est propre à ce plan.
 *
 * Chaque commande n'est posée que si elle commande quelque chose : la pilule « Fond » exige au moins deux fonds
 * (un plan ou un relief en plus du rendu), l'étage exige un maillage (D-7).
 */
import { ReliefBackgroundPill, ReliefFloorPill } from '@/components/map-relief/ReliefPills'
import { RELIEF_VIEW_TEXT } from '@/components/map-relief/text'
import type { Locale } from '@/lib/i18n/locale'

import type { TacticalRelief } from './useTacticalRelief'

export function TacticalPilulesFond({ locale, relief }: { locale: Locale; relief: TacticalRelief }) {
  const text = RELIEF_VIEW_TEXT[locale]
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
      <ReliefFloorPill text={text} floor={relief.floor} testId="tactical-plan-etage" />
    </>
  )
}
