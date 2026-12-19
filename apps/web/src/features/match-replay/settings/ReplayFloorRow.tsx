/**
 * ReplayFloorRow — LA COUPE PAR ÉTAGE dans la rubrique « Carte » du panneau du rejeu : la ligne commune des panneaux
 * (`components/settings-panel/FloorRow`) à laquelle le rejeu ajoute ce qui lui est propre.
 *
 * L'infobulle d'un étage dit combien d'anneaux porte un pion à cet étage — le langage d'étage des marqueurs. Le suivi de la fiche
 * ouverte règle la coupe à chaque image : le curseur n'y peut rien tant qu'il est allumé. « Étage de la fiche ouverte » est une
 * ligne à part (`SwitchRow`, fille de celle-ci) ; la note qui l'explique se compose dans `settingsText` (`followNote`).
 *
 * LA COUPE NE MASQUE AUCUN JOUEUR : le fond, ses traits et le relief suivent la coupe, les marqueurs restent tous affichés.
 */
import { FloorRow } from '@/components/settings-panel/FloorRow'

import { REPLAY_TEXT } from '../i18n/i18n'
import { SettingLabel } from './ReplaySettingLabel'
import { useRowState } from './useRowState'
import { defOf } from './settingsTable'
import type { ReplayViewPanelModel } from './viewPanelModel'

export function ReplayFloorRow({ model, query }: { model: ReplayViewPanelModel; query?: string }) {
  const t = REPLAY_TEXT[model.locale].relief
  const { floor } = model
  const { label, active, tip } = useRowState(defOf('floor'), model)
  const following = floor.follow.on && floor.follow.available
  return (
    <FloorRow
      id="floor"
      label={<SettingLabel text={label} query={query} />}
      floor={floor}
      text={{
        title: t.floorTitle,
        all: t.floorAll,
        allHint: t.floorAllHint,
        rankFmt: t.floorRankFmt,
        height: t.floorHeight,
        heightAria: t.floorHeightAria,
        heightNeedsCut: t.floorHeightNeedsCut,
      }}
      active={active}
      tip={tip}
      sliderLock={following ? t.floorHeightFollowing : undefined}
      chipHint={(chip, rank) => t.floorChipHintFmt(rank, chip.rings)}
    />
  )
}
