/**
 * clipColumns — LES COLONNES DES CLIPS du tableau des temps forts de Médias : la case à cocher AVANT « Rejeu » (avec la
 * case « tout cocher » de la page dans son en-tête), la colonne « État » du clip AVANT « Joueur », et la teinte de la ligne
 * cochée. Rien de cela n'existe quand l'instance ne rend pas de clips (l'état), ni quand générer n'est pas permis (les cases) :
 * jamais une case ou un état pour une action impossible.
 */
import type { ColumnDef } from '@tanstack/react-table'

import type { PickedMoment } from '@/features/_shared/clips/clipSelectionStore'
import { isSelectable, momentKey } from '@/features/_shared/clips/clipStateLogic'
import { ClipPickAllBox, ClipPickBox } from '@/features/_shared/clips/ClipPickBoxes'
import { ClipMomentStateCell } from '@/features/_shared/clips/ClipStateCell'
import type { ClipsText } from '@/features/_shared/clips/i18n'
import type { ClipSupport } from '@/features/_shared/clips/useClips'
import type { ExplorerMatchRow } from '@/lib/api/types'
import { formatClock } from '@/lib/replay/replayLogic'

import { momentClockMs, momentOf } from './highlightsLogic'

/** Le moment d'une ligne, sous la forme que la sélection garde ; `undefined` pour une ligne sans moment. */
export function pickedMomentOf(row: ExplorerMatchRow): PickedMoment | undefined {
  const moment = momentOf(row)
  if (!moment) return undefined
  return {
    key: momentKey(row.match_id, moment.id),
    matchId: row.match_id,
    momentId: moment.id,
    durationS: moment.clip_duration_s,
  }
}

/**
 * La case à cocher de chaque ligne, et « tout cocher » (les moments de la page) dans l'en-tête. Les cellules lisent elles-mêmes
 * la sélection : les colonnes ne changent qu'avec la page, jamais à chaque case cochée.
 */
export function buildClipLeadingColumns(canGenerate: boolean, pageMoments: readonly PickedMoment[]): ColumnDef<ExplorerMatchRow>[] {
  if (!canGenerate) return []
  return [
    {
      id: 'clip_pick',
      enableSorting: false,
      header: () => <ClipPickAllBox moments={pageMoments} />,
      cell: (ctx) => {
        const row = ctx.row.original
        const picked = pickedMomentOf(row)
        const moment = momentOf(row)
        if (!picked || !moment) return null
        const clock = momentClockMs(moment)
        const name = clock === null ? moment.kind_label : `${moment.kind_label} ${formatClock(clock)}`
        return <ClipPickBox moment={picked} name={name} />
      },
    },
  ]
}

/** La colonne « État » du clip de chaque moment. */
export function buildClipStateColumns(available: boolean, t: ClipsText): ColumnDef<ExplorerMatchRow>[] {
  if (!available) return []
  return [
    {
      id: 'clip_state',
      // Le serveur ne trie pas par état de clip : l'en-tête est passif.
      enableSorting: false,
      header: t.stateHeader,
      meta: { headerTooltip: t.stateHelp },
      cell: (ctx) => {
        const picked = pickedMomentOf(ctx.row.original)
        return picked ? <ClipMomentStateCell matchId={picked.matchId} momentId={picked.momentId} /> : '-'
      },
    },
  ]
}

/** Le fond teinté d'une ligne cochée : celle dont la case est cochée et dont le moment se génère encore. */
export function clipRowClassName(support: ClipSupport): (row: ExplorerMatchRow) => string | undefined {
  return (row) => {
    if (!support.canGenerate) return undefined
    const picked = pickedMomentOf(row)
    if (!picked || !(picked.key in support.picked)) return undefined
    return isSelectable(support.stateOf(picked.matchId, picked.momentId)) ? 'bg-primary/20!' : undefined
  }
}
