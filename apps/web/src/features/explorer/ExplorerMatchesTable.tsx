/**
 * ExplorerMatchesTable — tableau historique mode "Matchs" de l'Explorer.
 *
 * Pattern visuel STRICTEMENT aligné sur features/squad/SquadSynergyHistoryTable.tsx :
 *  - thead : `bg-muted border-b`, th `px-3 py-2 text-left whitespace-nowrap
 *    text-xs font-medium text-muted-foreground border-r border-border last:border-r-0`
 *  - tbody : row `transition-colors hover:bg-primary/10` (pas d'onClick ni
 *    role="button" : ouverture du match exclusivement via l'icône de la
 *    1re colonne pour éviter les ouvertures accidentelles).
 *  - td : `px-3 py-2 whitespace-nowrap border-r border-border last:border-r-0`
 *  - outcome rendu en texte coloré via getOutcomeColor (pas de Badge, pas de tinting)
 *  - bouton "Ouvrir" en début de ligne — seul déclencheur de navigation
 *  - formatDate + formatDurationMMSS pour les colonnes formatées (`.columns.tsx`)
 *  - libellés de carte et de playlist résolus par les mappings (`useFieldMappings`,
 *    dans `.hooks.ts`)
 *  - Carte, Playlist et Mode tronqués à 12 caractères (truncateName) avec tooltip natif
 *    sur le label complet via attribut HTML `title`.
 *
 * Colonnes, dans l'ordre : Ouvrir | Waypoint | Rejeu | Date | Carte | Playlist | Mode |
 *            Contexte | Résultat | Placement | Dominance | F | D | A | FDA | Score |
 *            Score personnel | Durée | Perf | ΔPerf | Note | Rang | MMR équipe | MMR adv. | ΔMMR
 *
 * Colonne « Waypoint » (I19) : lien externe vers la page de détail du match sur
 * Halo Waypoint, gatée par la capability `waypoint_match_url` (déclarée par les
 * DEUX titres depuis le 2026-07-24) ET par la préférence locale
 * `localUiPrefs.showWaypointColumn` (Settings → Apparence, défaut ON).
 *
 * Colonne « Rejeu » : lien interne vers la page de rejeu 2D, via le composant partagé
 * `lib/match-nav/MatchReplayLink`. DEUX PORTES depuis le 2026-09-05 (registre L5) : la
 * capability `replay` du TITRE masque la colonne entière (un titre sans décodeur de film
 * n'aura jamais d'artefact — la colonne serait vide à perpétuité), et la donnée
 * `has_replay` décide LIGNE PAR LIGNE si l'icône est rendue.
 *
 * Ce fichier ne garde que l'assemblage. Le reste vit à côté : props et types publics
 * (`.types.ts`), logique pure (`.logic.ts`), colonnes (`.columns.tsx`), cellules
 * (`.cells.tsx`), en-tête, corps et pied (`.sections.tsx`), état du tableau (`.hooks.ts`).
 */
import { useMemo } from 'react'

import { useAppShellStore } from '@/stores/appShellStore'
import { intlLocale as toIntlLocale } from '@/lib/formatters'
import { formatMessage } from '@/lib/i18n/format'
import { explorerManifest, type ExplorerManifestKey } from '@/lib/i18n/generated/explorer'
import { matchViewManifest, type MatchViewManifestKey } from '@/lib/i18n/generated/match_view'
import { computeColumnDeciles } from './ExplorerMatchesTable.highlight'
import { useExplorerMatchesColumns, useExplorerMatchesReactTable } from './ExplorerMatchesTable.hooks'
import { shouldShowPagination } from './ExplorerMatchesTable.logic'
import { MatchesTableBody, MatchesTableFooter, MatchesTableHead } from './ExplorerMatchesTable.sections'
import type { ExplorerMatchesTableProps } from './ExplorerMatchesTable.types'

export type { ExplorerServerList, TeamBanner } from './ExplorerMatchesTable.types'

export function ExplorerMatchesTable(props: ExplorerMatchesTableProps) {
  const { rows, teamBanner, alwaysShowPagination, rowClassName, footerLeadingSlot, server } = props
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: ExplorerManifestKey, values?: Record<string, string | number>) =>
    formatMessage(explorerManifest, key, locale, values)
  const tMV = (key: MatchViewManifestKey, values?: Record<string, string | number>) =>
    formatMessage(matchViewManifest, key, locale, values)
  const intlLocale = toIntlLocale(locale)

  // Seuils de décile (p10/p90) MVP/LVP par colonne, calculés sur TOUT le scope
  // chargé (`rows`, pas la page visible) → indépendants du tri et de la
  // pagination (DEC-DECILE). Mémoïsés.
  const highlightDeciles = useMemo(() => computeColumnDeciles(server ? [] : rows), [rows, server])
  const columns = useExplorerMatchesColumns(props, { t, tMV, locale, intlLocale })
  const table = useExplorerMatchesReactTable(rows, columns, props)

  if (rows.length === 0) {
    return (
      <div className="rounded-md border border-border bg-card px-4 py-8 text-center text-muted-foreground">
        {t('explorer.matches.empty_row')}
      </div>
    )
  }

  const showPagination = shouldShowPagination(rows.length, alwaysShowPagination, server)

  return (
    <div className="space-y-2" data-testid="explorer-matches-table">
      <div className="overflow-x-auto rounded-md border border-border">
        <table className="w-full text-xs">
          <MatchesTableHead table={table} teamBanner={teamBanner} t={t} />
          <MatchesTableBody table={table} rowClassName={rowClassName} highlightDeciles={highlightDeciles} />
        </table>
      </div>
      {(showPagination || footerLeadingSlot != null) && (
        <MatchesTableFooter
          table={table}
          rowCount={rows.length}
          showPagination={showPagination}
          footerLeadingSlot={footerLeadingSlot}
          t={t}
        />
      )}
    </div>
  )
}
