/**
 * matchClipColumns — LES COLONNES DES CLIPS du tableau des temps forts d'UN MATCH : la case à cocher en tête (avec « tout
 * cocher » dans l'en-tête) et la colonne « État » du clip avant « Joueur », posées par `extraColumns` du tableau. Même
 * règle que la liste de Médias : l'état n'existe que sur une instance qui rend des clips, les cases que là où générer est
 * permis ; jamais une case ou un état pour une action impossible.
 *
 * Les cellules lisent elles-mêmes la sélection et la file : les colonnes ne changent qu'avec la liste des moments.
 */
import type { PickedMoment } from '@/features/_shared/clips/clipSelectionStore'
import { momentKey } from '@/features/_shared/clips/clipStateLogic'
import { ClipPickAllBox, ClipPickBox } from '@/features/_shared/clips/ClipPickBoxes'
import { ClipMomentStateCell } from '@/features/_shared/clips/ClipStateCell'
import type { ClipsText } from '@/features/_shared/clips/i18n'
import type { HighlightMoment } from '@/lib/api/types'
import { clipSecondsOf } from '@/lib/highlights/clipDuration'
import { momentClockMs } from '@/lib/highlights/highlightsLogic'
import { formatClock } from '@/lib/replay/replayLogic'

import type { HighlightExtraColumn } from './highlightsTable.logic'

/** Le moment d'un match sous la forme que la sélection garde. */
export function pickedMomentOfMatch(matchId: string, moment: HighlightMoment): PickedMoment {
  return { key: momentKey(matchId, moment.id), matchId, momentId: moment.id, durationS: clipSecondsOf(moment) }
}

export interface MatchClipColumnsInput {
  matchId: string
  moments: readonly HighlightMoment[]
  /** Les clips se rendent ici : la colonne d'état existe. */
  available: boolean
  /** Générer est permis : les cases existent. */
  canGenerate: boolean
  t: ClipsText
}

export function buildMatchClipColumns({ matchId, moments, available, canGenerate, t }: MatchClipColumnsInput): HighlightExtraColumn[] {
  const columns: HighlightExtraColumn[] = []
  if (canGenerate) {
    const page = moments.map((m) => pickedMomentOfMatch(matchId, m))
    columns.push({
      id: 'clip_pick',
      after: 'start',
      header: <ClipPickAllBox moments={page} />,
      cell: (m) => (
        <ClipPickBox moment={pickedMomentOfMatch(matchId, m)} name={`${m.kind_label} ${formatClock(momentClockMs(m))}`} />
      ),
    })
  }
  if (available) {
    columns.push({
      id: 'clip_state',
      after: 'kind',
      header: <span title={t.stateHelp}>{t.stateHeader}</span>,
      cell: (m) => <ClipMomentStateCell matchId={matchId} momentId={m.id} />,
    })
  }
  return columns
}
