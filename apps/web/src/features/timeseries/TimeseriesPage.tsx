/**
 * TimeseriesPage — page Séries temporelles (4 onglets).
 *
 * Orchestrateur slim. Chaque onglet est un sous-composant dans son propre fichier
 * (voir audit #6 god-file split) :
 *   - TimeseriesPage.summary.tsx       (onglet "summary")
 *   - TimeseriesPage.distributions.tsx (onglet "distributions")
 *   - TimeseriesPage.progression.tsx   (onglet "progression")
 *   - TimeseriesPage.usages.tsx        (onglet "usages", 2026-09-22)
 *
 * UN AXE DE LECTURE PAR ONGLET. « Usages » réunit tout ce qui vient du film décodé
 * (portée des engagements, usages d'équipement, formes retenues) : ces trois sections
 * vivaient en queue de Synthèse et de Progression, où elles rompaient l'axe de leur
 * onglet hôte.
 *
 * Phase 2 P2.E : migration partielle Plotly → ECharts pour les charts qui ont
 * un wrapper ECharts disponible (TimeseriesLineChart, Heatmap2DChart). Les
 * histogrammes, scatters, KDA bars et combat-yield restent sur Plotly en
 * attendant des wrappers ECharts dédiés (différé Phase 3). i18n via
 * `timeseriesManifest` + `formatMessage`.
 */
import { useMemo, useRef } from 'react'
import { useParams, useSearch, useNavigate } from '@tanstack/react-router'
import { Card, CardContent } from '@/components/ui/card'
import { StickyTabBar } from '@/components/foundations/StickyTabBar'
import { useStickyTopBelowFilters } from '@/components/shell/useStickyTopBelowFilters'
import { EmptyStateCard } from '@/components/ui/empty-state'
import { DataUpdating } from '@/components/ui/data-updating'
import { useDbBusyView } from '@/lib/api/useDbBusy'
import { useTimeseriesPage } from './queries'
import { useSoloFilterStore } from '@/stores/soloFilterStore'
import { useExplorerMatches } from '@/features/explorer/queries'
import { normalizeExplorerTableRows } from '@/features/explorer/explorerTableRows'
import { formatMessage } from '@/lib/i18n/format'
import {
  timeseriesManifest,
  type TimeseriesManifestKey,
} from '@/lib/i18n/generated/timeseries'
import { useAppShellStore } from '@/stores/appShellStore'
import { useFieldMappings } from '@/lib/i18n/fieldMappings'
import { SessionBriefing } from '@/features/_shared/SessionBriefing'

import { TimeseriesSummaryTab, type OutcomeLabels } from './TimeseriesPage.summary'
import { TimeseriesDistributionsTabView } from './TimeseriesPage.distributions'
import { TimeseriesProgressionTab } from './TimeseriesPage.progression'
import { TimeseriesUsagesTab } from './TimeseriesPage.usages'

type TabId = 'summary' | 'distributions' | 'progression' | 'usages'

const TAB_KEYS: { id: TabId; key: TimeseriesManifestKey }[] = [
  { id: 'summary', key: 'timeseries.tabs.summary' },
  { id: 'distributions', key: 'timeseries.tabs.distributions' },
  { id: 'progression', key: 'timeseries.tabs.progression' },
  { id: 'usages', key: 'timeseries.tabs.usages' },
]

export function TimeseriesPage() {
  const { playerSlug } = useParams({ strict: false }) as { playerSlug: string }
  const filterContext = useSoloFilterStore((s) => s.filterContext)
  const filterContextHash = useSoloFilterStore((s) => s.filterContextHash)
  const { tab } = useSearch({
    from: '/{-$lang}/t/$titleSlug/players/$playerSlug/stats/timeseries',
  })
  const activeTab: TabId = tab ?? 'summary'
  const navigate = useNavigate({ from: '/{-$lang}/t/$titleSlug/players/$playerSlug/stats/timeseries' })
  const setActiveTab = (next: TabId) => {
    navigate({ search: (prev) => ({ ...prev, tab: next }), replace: true }).catch(() => {})
  }
  // La ligne d'onglets colle sous les onglets de section ET le bandeau des filtres (trois lignes collantes).
  const rootRef = useRef<HTMLDivElement>(null)
  const tabsTop = useStickyTopBelowFilters(rootRef)
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: TimeseriesManifestKey) => formatMessage(timeseriesManifest, key, locale)
  const { data: fieldMappings } = useFieldMappings()
  const outcomeLabels: OutcomeLabels = {
    win: fieldMappings?.outcomes?.win?.label ?? t('timeseries.distributions.outcome_win_fallback'),
    loss:
      fieldMappings?.outcomes?.loss?.label ??
      t('timeseries.distributions.outcome_loss_fallback'),
    tie: fieldMappings?.outcomes?.tie?.label ?? t('timeseries.distributions.outcome_tie_fallback'),
    dnf: fieldMappings?.outcomes?.dnf?.label ?? t('timeseries.distributions.outcome_dnf_fallback'),
    unknown:
      fieldMappings?.fields['outcome_unknown']?.label ??
      t('timeseries.distributions.outcome_unknown_fallback'),
  }
  // Resolver de label de carte aligné sur la page Escouade.
  const mapAssets = fieldMappings?.assets?.['map']
  const mapLabelOf = (mapUI: string) => mapAssets?.[mapUI]?.label ?? mapUI

  // Injecter match_context='solo' : cette page n'affiche que les matchs solo.
  const soloFilterContext = useMemo(
    () => ({ ...filterContext, match_context: 'solo' as const }),
    [filterContext],
  )

  const timeseriesQuery = useTimeseriesPage(
    playerSlug,
    { filters: soloFilterContext },
    filterContextHash,
  )
  const { data, isLoading, isError, refetch } = timeseriesQuery
  const busyView = useDbBusyView(timeseriesQuery)

  // Tableau historique de matchs (reproduit l'Explorer mode "Matchs") affiché
  // en bas de l'onglet Progression. Suit le scope du filtre global solo pour
  // matcher les matchs des charts. Pas de filtres avancés (perf/skill/etc.).
  const explorerMatchesQuery = useExplorerMatches(
    playerSlug,
    {
      filters: soloFilterContext,
      pagination: { page: 1, page_size: 10000 },
      sort_field: 'start_time',
      // ASC pour matcher l'ordre chronologique des charts de progression
      // au-dessus (oldest -> newest). La page Explorer générique reste DESC.
      sort_dir: 'asc',
    },
    filterContextHash,
    activeTab === 'progression',
  )

  if (busyView === 'blocking') {
    // Base occupée (503 db_busy) sans donnée : la page se relance seule toutes les 5 s (défaut du queryClient) et
    // le message tient entre deux essais, avant la branche de chargement.
    return (
      <div className="p-6">
        <DataUpdating testId="timeseries-data-updating" />
      </div>
    )
  }

  if (isLoading) return null

  if (isError && busyView !== 'banner') {
    return (
      <div className="p-6">
        <Card>
          <CardContent className="py-8 text-center">
            <p className="font-medium text-destructive">{t('timeseries.errors.load_failed')}</p>
            <button onClick={() => refetch()} className="mt-2 text-sm text-primary underline">
              {t('timeseries.errors.retry')}
            </button>
          </CardContent>
        </Card>
      </div>
    )
  }

  if (!data) {
    return (
      <div className="p-6">
        <EmptyStateCard
          title={t('timeseries.empty.page_title')}
          description={t('timeseries.empty.page_description')}
          actionLabel={t('timeseries.errors.retry')}
          onAction={() => refetch()}
        />
      </div>
    )
  }

  return (
    <div ref={rootRef} className="flex flex-col">
      {busyView === 'banner' && (
        <div className="px-6 pt-6">
          <DataUpdating testId="timeseries-data-updating" error={timeseriesQuery.error} />
        </div>
      )}

      {/* Briefing — KPI bar mode solo (rail + grid 7 cards, pas de verdict) */}
      {data.briefing_kpis && (
        <div className="px-6 pt-6 pb-6">
          <SessionBriefing kpis={data.briefing_kpis} />
        </div>
      )}

      {/* Onglets : collés sous les onglets de section et le bandeau des filtres ; le briefing défile. */}
      <StickyTabBar
        tabs={TAB_KEYS.map((tab) => ({ id: tab.id, label: t(tab.key) }))}
        active={activeTab}
        onChange={setActiveTab}
        ariaLabel={t('timeseries.tabs.aria')}
        top={tabsTop}
      />

      <div className="p-6 space-y-6">
        {activeTab === 'summary' && (
          <TimeseriesSummaryTab
            data={data}
            t={t}
            fieldMappings={fieldMappings}
            outcomeLabels={outcomeLabels}
            mapLabelOf={mapLabelOf}
            precisionSource={{ playerSlug, filters: soloFilterContext, filterHash: filterContextHash }}
          />
        )}

        {activeTab === 'distributions' && (
          <TimeseriesDistributionsTabView
            distributions_tab={data.distributions_tab}
            t={t}
            fieldMappings={fieldMappings}
            outcomeLabels={outcomeLabels}
          />
        )}

        {activeTab === 'progression' && (
          <TimeseriesProgressionTab
            data={data}
            playerSlug={playerSlug}
            locale={locale}
            t={t}
            fieldMappings={fieldMappings}
            soloFilterContext={soloFilterContext}
            filterContextHash={filterContextHash}
            explorerMatchRows={normalizeExplorerTableRows(explorerMatchesQuery.data?.table?.items ?? null)}
          />
        )}

        {activeTab === 'usages' && <TimeseriesUsagesTab data={data} locale={locale} t={t} />}
      </div>
    </div>
  )
}
