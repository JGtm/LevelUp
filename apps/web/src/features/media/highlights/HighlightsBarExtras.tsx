/**
 * HighlightsBarExtras — les deux contrôles que la barre de filtres partagée (`useLocalFilterBar`) ne porte pas
 * pour l'onglet « Temps forts » : la composition (le joueur actif fixe et ses coéquipiers) et les sessions.
 *
 * Ce sont les composants réels de la barre de l'Escouade : `SquadCompositionPicker` (joueur actif en pastille
 * de tête, escouades et groupes enregistrés) et `SessionMultiSelect`. Composition et sessions s'appliquent EN
 * DIRECT, la période et la cascade au clic sur « Analyser » — le partage de la barre de l'Escouade.
 *
 * Le sélecteur ne propose que ce que la page sait traduire en xuids (profils suivis et liste proposée) :
 * accepter un nom libre reviendrait à le refuser une seconde plus tard.
 */
import { useMemo } from 'react'

import type { GamertagSuggestionSource } from '@/components/ui/GamertagCombobox'
import { SessionMultiSelect } from '@/components/ui/SessionMultiSelect'
import { lignesDeLaComposition } from '@/features/_shared/compositionResolve'
import { MAX_SELECTION } from '@/features/squad/colors'
import { SquadCompositionPicker } from '@/features/squad/SquadCompositionPicker'
import type { CompositionOptions } from '@/features/squad/useCompositionOptions'
import type { SessionLabelEntry } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'

import type { HighlightsText } from './i18n'

/** Les sources que cette page sait traduire en xuid : les profils suivis et la liste proposée. */
const SOURCES_COEQUIPIERS: readonly GamertagSuggestionSource[] = ['configured', 'frequent']

/** Le style des déclencheurs de la barre de l'Escouade (une seule apparence pour tous les sélecteurs). */
const DECLENCHEUR_CLASS =
  'flex items-center gap-1.5 rounded-md border border-input bg-background px-2.5 py-1 text-xs font-medium hover:bg-muted whitespace-nowrap transition-colors'

export interface HighlightsBarExtrasProps {
  playerSlug: string
  locale: Locale
  t: HighlightsText
  /** Sessions solo proposées, comptes de matchs sous les filtres courants compris. */
  sessions: readonly SessionLabelEntry[]
  sessionMatchCounts: ReadonlyMap<string, number>
  pickedSessions: string[]
  onSessionsChange: (labels: string[]) => void
  teammates: string[]
  onTeammatesChange: (gamertags: string[]) => void
  /** Liste du sélecteur, annuaire des xuids et xuid du joueur actif. */
  composition: Pick<CompositionOptions, 'options' | 'annuaire' | 'joueurXuid'>
}

export function HighlightsBarExtras({
  playerSlug,
  locale,
  t,
  sessions,
  sessionMatchCounts,
  pickedSessions,
  onSessionsChange,
  teammates,
  onTeammatesChange,
  composition,
}: HighlightsBarExtrasProps) {
  const lignes = useMemo(
    () => lignesDeLaComposition(teammates, composition.annuaire),
    [teammates, composition.annuaire],
  )
  return (
    <>
      <SquadCompositionPicker
        playerSlug={playerSlug}
        locale={locale}
        selected={teammates}
        onChange={(gamertags) => onTeammatesChange(gamertags.slice(0, MAX_SELECTION))}
        options={composition.options}
        selectedRows={lignes}
        currentPlayerXuid={composition.joueurXuid}
        sources={SOURCES_COEQUIPIERS}
        allowFreeInput={false}
      />
      {sessions.length > 0 && (
        <SessionMultiSelect
          sessions={[...sessions]}
          selected={pickedSessions}
          onChange={onSessionsChange}
          locale={locale}
          placeholder={t.sessions}
          getMatchCount={(label) => sessionMatchCounts.get(label)}
          triggerClassName={DECLENCHEUR_CLASS}
        />
      )}
    </>
  )
}
