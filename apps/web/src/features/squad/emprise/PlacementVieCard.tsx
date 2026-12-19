/**
 * PlacementVieCard — « Distance au coéquipier, par vie » (Escouade ›
 * Emprise, bloc « Groupé ou isolé », pleine largeur ; spécification §2.1).
 *
 * Une carte de chaleur : 8 cases de distance (0,25 portée de radar) sur 6 lignes de frags, la
 * valeur d'une case étant sa part des vies de l'escouade ; un gros point par joueur (distance
 * médiane, frags moyens par vie), repère de la portée du radar, frontière « au moins un frag »,
 * quatre quarts nommés (`placementCharts.ts`). Légende ECharts NATIVE en bas, centrée : un clic
 * masque TOUT ce qui appartient au joueur (son gros point et ses vies dans les cases, dont les parts
 * se recalculent sur les joueurs restants). Les noms des quarts s'écrivent dans une bande vide de
 * l'axe, hors des cases : la hauteur en tient compte.
 */
import { useCallback, useMemo, useState } from 'react'

import { ChartCard, type ChartSeries } from '@/components/charts/ChartCard'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import type { SquadEmprisePlacementPlayer } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import { useSquadPlayerPalette } from '../useSquadPlayerPalette'
import {
  buildPlacementLifeOption,
  placementFormats,
  resolvePlacementColors,
  type PlacementBlock,
} from './placementCharts'
import type { PlacementText } from './placementStrings'

/** Hauteur du graphe. */
const LIFE_HEIGHT = 620

export function PlacementVieCard({ placement, locale, t }: { placement: PlacementBlock; locale: Locale; t: PlacementText }) {
  const formats = useMemo(() => placementFormats(locale), [locale])
  const { tokenOf } = useSquadPlayerPalette()
  const series = useMemo<ChartSeries<SquadEmprisePlacementPlayer>[]>(
    () => (placement.players?.length ? [{ key: 'emprise-placement-vie', datapoints: placement.players }] : []),
    [placement.players],
  )
  const [hidden, setHidden] = useState<ReadonlySet<string>>(() => new Set())
  const buildOption = useCallback(
    () => buildPlacementLifeOption(placement, resolvePlacementColors(tokenOf), { t, formats, hiddenPlayers: hidden }),
    [placement, tokenOf, t, formats, hidden],
  )
  // La légende native notifie l'état de chaque joueur : l'option est reconstruite sans les masqués.
  const onEvents = useMemo(
    () => ({
      legendselectchanged: (params: unknown) => {
        const { selected } = params as { selected: Record<string, boolean> }
        setHidden(new Set(Object.keys(selected).filter((name) => selected[name] === false)))
      },
    }),
    [],
  )
  return (
    <div className="min-w-0" data-testid="emprise-placement-vie">
      <ChartCard
        title={
          <span className="flex items-center gap-1.5">
            {t.life.title}
            <InfoTooltip content={t.life.info} />
          </span>
        }
        series={series}
        height={LIFE_HEIGHT}
        buildOption={buildOption}
        onEvents={onEvents}
      />
    </div>
  )
}
