/**
 * CareerRivalsSection — « Rivalités » : les némésis (adversaires qui ont le plus éliminé le joueur)
 * et les souffre-douleur (adversaires le plus souvent éliminés par le joueur), en deux tableaux
 * pleine largeur dans une carte de section.
 *
 * Norme des tableaux de l'application : titre neutre, aide en ⓘ, en-têtes triables par clic
 * (`useColumnSort`), aucun titre de groupe au-dessus des colonnes, survol par fond teinté. Le rang
 * est celui de la liste servie (frags ou morts décroissants) et reste attaché à sa ligne quand le tri
 * change. Clic sur un gamertag : Explorer en mode joueur.
 */
import { useMemo } from 'react'
import { useNavigate, useParams } from '@tanstack/react-router'
import { useTitleSlug } from '@/lib/title-routing'
import { ratioColorGuarded } from '@/lib/colors/outcomePalette'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { SectionCard } from '@/components/ui/section-card'
import { SortableTh } from '@/components/ui/sortable-th'
import { Spinner } from '@/components/ui/spinner'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { useColumnSort, type SortColumn } from '@/lib/table/useColumnSort'
import { useCareerRivals } from './queries'
import { careerManifest } from '@/lib/i18n/generated/career'
import type { ManifestLocale } from '@/lib/i18n/format'
import { useAppShellStore } from '@/stores/appShellStore'
import { tokenCssVar } from '@/lib/accessibility'
import type { CareerRival } from '@/lib/api/types'

/** Un rival avec son rang dans la liste servie (le tri ne le renumérote pas). */
interface RankedRival extends CareerRival {
  rank: number
}

type RivalSortKey = 'rank' | 'gamertag' | 'match_count' | 'deaths' | 'frags' | 'ratio'

// Le gamertag se trie sans la casse, en ordre alphabétique au premier clic ; un ratio infini passe en tête.
const SORT_COLUMNS: Record<RivalSortKey, SortColumn<RankedRival>> = {
  rank: { value: (r) => r.rank, firstDir: 'asc' },
  gamertag: { value: (r) => r.gamertag.toLowerCase(), firstDir: 'asc' },
  match_count: { value: (r) => r.match_count },
  deaths: { value: (r) => r.deaths },
  frags: { value: (r) => r.frags },
  ratio: { value: (r) => (Number.isFinite(r.ratio) ? r.ratio : Number.POSITIVE_INFINITY) },
}

function formatRatio(r: number): string {
  if (!Number.isFinite(r)) return '∞'
  return r.toFixed(2)
}

interface RivalsTableProps {
  rivals: readonly CareerRival[]
  /** En-tête de la colonne joueur : dit de quelle liste il s'agit. */
  playerLabel: string
  labels: { rank: string; matches: string; deaths: string; frags: string; ratio: string }
  onPlayerClick: (gamertag: string) => void
  testId: string
}

const TH = 'px-2 py-1.5 text-2xs font-semibold uppercase tracking-wide text-muted-foreground'
const TD_NUM = 'px-2 py-1.5 text-right font-mono text-xs tabular-nums'

function RivalsTable({ rivals, playerLabel, labels, onPlayerClick, testId }: RivalsTableProps) {
  const ranked = useMemo<RankedRival[]>(() => rivals.map((r, i) => ({ ...r, rank: i + 1 })), [rivals])
  const sort = useColumnSort(ranked, SORT_COLUMNS)
  return (
    <div className="overflow-x-auto" data-testid={testId}>
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border">
            <SortableTh label={labels.rank} {...sort.header('rank')} className={`${TH} w-10 text-center`} />
            <SortableTh label={playerLabel} {...sort.header('gamertag')} className={`${TH} text-left`} />
            <SortableTh label={labels.matches} {...sort.header('match_count')} className={`${TH} text-right`} />
            <SortableTh label={labels.deaths} {...sort.header('deaths')} className={`${TH} text-right`} />
            <SortableTh label={labels.frags} {...sort.header('frags')} className={`${TH} text-right`} />
            <SortableTh label={labels.ratio} {...sort.header('ratio')} className={`${TH} text-right`} />
          </tr>
        </thead>
        <tbody>
          {sort.rows.map((r) => (
            <tr key={r.gamertag} className="border-b border-border/30 transition-colors last:border-0 hover:bg-accent/40">
              <td className="px-2 py-1.5 text-center font-mono text-xs text-muted-foreground">{r.rank}</td>
              <td className="px-2 py-1.5">
                <button
                  type="button"
                  className="text-xs font-semibold text-info hover:underline"
                  onClick={() => onPlayerClick(r.gamertag)}
                >
                  {r.gamertag}
                </button>
              </td>
              <td className={TD_NUM}>{r.match_count}</td>
              <td className={TD_NUM} style={{ color: tokenCssVar('stat-deaths') }}>
                {r.deaths}
              </td>
              <td className={TD_NUM} style={{ color: tokenCssVar('stat-kills') }}>
                {r.frags}
              </td>
              <td className={`${TD_NUM} font-bold`} style={{ color: ratioColorGuarded(r.deaths, r.ratio) }}>
                {formatRatio(r.ratio)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function CareerRivalsSection() {
  const { playerSlug } = useParams({ strict: false }) as { playerSlug: string }
  const locale = useAppShellStore((s) => s.locale) as ManifestLocale
  const t = (key: keyof typeof careerManifest) => careerManifest[key][locale]
  const navigate = useNavigate()
  const titleSlug = useTitleSlug()

  const { data, isLoading, isError } = useCareerRivals(playerSlug)

  const onPlayerClick = (gamertag: string) => {
    void navigate({
      to: '/{-$lang}/t/$titleSlug/players/$playerSlug/explorer',
      params: { titleSlug, playerSlug },
      search: { mode: 'player', target: gamertag },
    })
  }

  const labels = {
    rank: t('career.rivals.col_rank'),
    matches: t('career.rivals.col_matches'),
    deaths: t('career.rivals.col_deaths'),
    frags: t('career.rivals.col_frags'),
    ratio: t('career.rivals.col_ratio'),
  }
  const nemeses = data?.nemeses ?? []
  const victims = data?.victims ?? []
  const vide = nemeses.length === 0 && victims.length === 0

  return (
    <SectionCard
      title={t('career.rivals.section_title')}
      label={t('career.rivals.section_title')}
      titleAdornment={titleWithInfo(t('career.rivals.info'))}
    >
      {isLoading && (
        <div className="flex h-24 items-center justify-center">
          <Spinner size="md" />
        </div>
      )}
      {isError && <p className="p-3 text-sm text-destructive">{t('career.errors.load_progression_failed')}</p>}
      {!isLoading && !isError && vide && (
        <EmptyStateNotice className="m-3" title={t('career.rivals.empty_title')} description={t('career.rivals.empty')} />
      )}
      {!isLoading && !isError && !vide && (
        <div className="space-y-4 p-3">
          {nemeses.length > 0 && (
            <RivalsTable
              rivals={nemeses}
              playerLabel={t('career.rivals.nemesis_title')}
              labels={labels}
              onPlayerClick={onPlayerClick}
              testId="career-rivals-nemeses"
            />
          )}
          {victims.length > 0 && (
            <RivalsTable
              rivals={victims}
              playerLabel={t('career.rivals.victims_title')}
              labels={labels}
              onPlayerClick={onPlayerClick}
              testId="career-rivals-victims"
            />
          )}
        </div>
      )}
    </SectionCard>
  )
}
