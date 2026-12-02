/**
 * TacticalReapparitionsView — le centre et la droite du cockpit pour la lecture « Réapparitions adverses » :
 * le plan annoté (zones teintées selon la part des réapparitions adverses, zone tenue hachurée) et, à
 * sa droite, les barres comparées. Elle remplace `TacticalPlanCard` + `TacticalZoneCard` tant que la liste
 * « Lecture » du panneau des réglages est sur cette lecture.
 *
 * LA LECTURE DE PLACEMENT RESTE LA SOURCE DU CATALOGUE : les zones nommées, les bornes et le calage viennent
 * de `useTacticalRaster` (déjà servie par la vue d'analyse, sur le même périmètre). La lecture des
 * réapparitions n'y ajoute qu'une requête, par zone tenue (`useReapparitionsAdverses`).
 *
 * LA ZONE TENUE se choisit d'un clic sur le plan ou dans le panneau des réglages ; un re-clic la retire. Tant qu'aucune
 * n'est choisie, la répartition sans condition se lit par une zone de SONDE (`volumeDeSonde`) : la référence
 * ne dépend pas de la zone, et le plan montre déjà où l'adversaire réapparaît.
 */
import { useMemo, useState } from 'react'

import type { TacticalRaster } from '@/lib/api/types'
import { useDismissable } from '@/lib/hooks/useDismissable'
import type { Locale } from '@/lib/i18n/locale'
import { normalizeCalloutZones } from '@/lib/replay/calloutsPaint'

import { carteLue, type CarteEffective } from './cockpit.logic'
import type { TacticalText } from './i18n'
import type { EtatDuPlan } from './plan.logic'
import { usePlanDuRognage, useReapparitionsAdverses } from './queriesReapparitions'
import { construireLaLecture, volumeDeSonde, zonesProposees } from './reapparitions.logic'
import { TacticalReapparitionsColonne } from './TacticalReapparitionsColonne'
import { TacticalReapparitionsPlan } from './TacticalReapparitionsPlan'
import { ESTOMPE } from './tacticalLecture.logic'
import { CorpsDeLaVue } from './TacticalFullFrame'
import type { ReglagesDuPlan } from './TacticalPlanCard'
import type { MenuDesCartes } from './TacticalMenuDesCartes'
import type { CadreDeLaPage } from './useCadreDeLaPage'

export interface TacticalReapparitionsViewProps {
  playerSlug: string
  carte: CarteEffective
  mapName: string
  locale: Locale
  t: TacticalText
  /** Périmètre résolu par la barre L2 — le même que celui de la lecture de placement. `null` = pas encore. */
  matchIds: string[] | null
  coequipiers: string[]
  /** La lecture de placement affichée (zones, bornes) et l'état du plan qui en découle. */
  lecture: TacticalRaster | undefined
  etat: EtatDuPlan
  inconnus: string[] | null
  /** Les réglages du plan, tenus par la vue d'analyse (une seule liste de lectures, un seul panneau). */
  reglages: ReglagesDuPlan
  /** Le plein cadre et la colonne repliable, tenus par la page. */
  cadre: CadreDeLaPage
  /** Les cartes jouées, pour le menu du nom de la carte au plein cadre. */
  menuCartes: MenuDesCartes
}

export function TacticalReapparitionsView({
  playerSlug,
  carte,
  mapName,
  locale,
  t,
  matchIds,
  coequipiers,
  lecture,
  etat,
  inconnus,
  reglages,
  cadre,
  menuCartes,
}: TacticalReapparitionsViewProps) {
  const [choisie, setChoisie] = useState<number | null>(null)
  const lue = etat === 'pret' || etat === 'relecture' ? lecture : undefined
  const zones = useMemo(() => normalizeCalloutZones(lue?.zones), [lue?.zones])
  const propositions = useMemo(() => zonesProposees(zones, locale), [zones, locale])
  const sonde = volumeDeSonde(zones)
  const volume = choisie ?? sonde
  const requete = useReapparitionsAdverses(playerSlug, carte.mapId, {
    match_ids: carteLue(carte) ? matchIds : null,
    coequipiers,
    volume_index: volume,
  })
  const modele = useMemo(() => construireLaLecture(requete.data, choisie), [requete.data, choisie])
  const plan = usePlanDuRognage(playerSlug, carte.mapId)
  const estompe = etat === 'relecture' ? ` ${ESTOMPE}` : ''
  const sansZones = etat === 'pret' && sonde === null
  // Échap quitte le plein cadre, après les couches ouvertes dans le plan (le panneau des réglages, une infobulle).
  useDismissable(cadre.plein, cadre.quitter, { outside: null })

  return (
    <CorpsDeLaVue
      t={t}
      cadre={cadre}
      occupe={etat === 'attente' || etat === 'relecture'}
      classeColonne="min-h-0 @grille-lg/page:self-stretch @grille-lg/page:[contain:size]"
      estompe=""
      plan={
        <TacticalReapparitionsPlan
          t={t}
          locale={locale}
          playerSlug={playerSlug}
          mapId={carte.mapId}
          titre={mapName}
          lecture={lecture}
          etat={etat}
          inconnus={inconnus}
          modele={modele}
          zones={zones}
          reglages={reglages}
          zonesProposees={propositions}
          choisie={choisie}
          onChoisir={setChoisie}
          plan={plan}
          cadrePage={cadre}
          menuCartes={menuCartes}
        />
      }
      colonne={
        <TacticalReapparitionsColonne
          t={t}
          locale={locale}
          modele={modele}
          enAttente={volume !== null ? requete.isPending : etat === 'attente'}
          enErreur={requete.isError}
          sansZones={sansZones}
          estompe={estompe}
        />
      }
    />
  )
}
