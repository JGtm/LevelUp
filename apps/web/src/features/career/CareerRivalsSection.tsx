/**
 * CareerRivalsSection — « Rivalités » : le graphe en papillon des némésis (à gauche) et des
 * souffre-douleur (à droite), dans une carte de section au titre neutre, l'aide en ⓘ.
 *
 *  - Gauche (morts) : les adversaires qui ont le plus éliminé le joueur, triés par morts décroissantes ;
 *  - Droite (frags) : les adversaires le plus souvent éliminés par le joueur, triés par frags décroissants.
 * Les deux listes restent indépendantes : seul le rang les met en regard. Le rang est posé sur la
 * ligne d'axe, sur le fond de la carte. Clic sur un gamertag : Explorer en mode joueur.
 */
import { useNavigate, useParams } from '@tanstack/react-router'
import { useTitleSlug } from '@/lib/title-routing'
import { ratioColorGuarded } from '@/lib/colors/outcomePalette'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { SectionCard } from '@/components/ui/section-card'
import { Spinner } from '@/components/ui/spinner'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { useCareerRivals } from './queries'
import { careerManifest } from '@/lib/i18n/generated/career'
import type { ManifestLocale } from '@/lib/i18n/format'
import { useAppShellStore } from '@/stores/appShellStore'
import { tokenCssVar } from '@/lib/accessibility'
import type { CareerRival } from '@/lib/api/types'
import { formatRatio } from '@/lib/formatters'

function ratioText(r: number, locale: ManifestLocale): string {
  if (!Number.isFinite(r)) return '∞'
  return formatRatio(r, locale)
}

const PLAYER_BUTTON = 'shrink-0 whitespace-nowrap text-xs font-semibold leading-none text-info hover:underline'
const EMPTY_HALF = <span className="text-xs leading-none text-muted-foreground">—</span>

/** Barre horizontale d'un côté du papillon : longueur proportionnelle au maximum du côté. */
function Bar({ pct, token, align }: { pct: number; token: 'stat-deaths' | 'stat-kills'; align: 'end' | 'start' }) {
  return (
    <div className={`flex h-3 min-w-8 flex-1 items-center ${align === 'end' ? 'justify-end' : 'justify-start'}`}>
      <div
        style={{
          width: `${pct}%`,
          height: '100%',
          backgroundColor: tokenCssVar(token),
          minWidth: pct > 0 ? '3px' : '0',
        }}
      />
    </div>
  )
}

interface HalfProps {
  rival: CareerRival | undefined
  max: number
  onPlayerClick: (gamertag: string) => void
}

/** Moitié gauche : ratio · morts · matchs, gamertag, barre vers le centre. */
function NemesisHalf({ rival, max, onPlayerClick }: HalfProps) {
  const locale = useAppShellStore((s) => s.locale)
  if (!rival) return EMPTY_HALF
  return (
    <>
      <span
        className="shrink-0 font-mono text-xs font-bold leading-none tabular-nums"
        style={{ color: ratioColorGuarded(rival.deaths, rival.ratio) }}
      >
        {ratioText(rival.ratio, locale)}
      </span>
      <span className="shrink-0 text-xs leading-none text-muted-foreground">·</span>
      <span className="shrink-0 whitespace-nowrap font-mono text-xs leading-none">
        <span style={{ color: tokenCssVar('stat-deaths') }}>{rival.deaths}</span>
        <span className="text-muted-foreground"> · {rival.match_count}</span>
      </span>
      <button type="button" className={PLAYER_BUTTON} onClick={() => onPlayerClick(rival.gamertag)}>
        {rival.gamertag}
      </button>
      <Bar pct={(rival.deaths / max) * 100} token="stat-deaths" align="end" />
    </>
  )
}

/** Moitié droite : barre depuis le centre, gamertag, matchs · frags, ratio. */
function VictimHalf({ rival, max, onPlayerClick }: HalfProps) {
  const locale = useAppShellStore((s) => s.locale)
  if (!rival) return EMPTY_HALF
  return (
    <>
      <Bar pct={(rival.frags / max) * 100} token="stat-kills" align="start" />
      <button type="button" className={PLAYER_BUTTON} onClick={() => onPlayerClick(rival.gamertag)}>
        {rival.gamertag}
      </button>
      <span className="shrink-0 whitespace-nowrap font-mono text-xs leading-none">
        <span className="text-muted-foreground">{rival.match_count} · </span>
        <span style={{ color: tokenCssVar('stat-kills') }}>{rival.frags}</span>
      </span>
      <span className="shrink-0 text-xs leading-none text-muted-foreground">·</span>
      <span
        className="shrink-0 font-mono text-xs font-bold leading-none tabular-nums"
        style={{ color: ratioColorGuarded(rival.deaths, rival.ratio) }}
      >
        {ratioText(rival.ratio, locale)}
      </span>
    </>
  )
}

interface ButterflyRowProps {
  rank: number
  nemesis: CareerRival | undefined
  victim: CareerRival | undefined
  maxDeaths: number
  maxFrags: number
  onPlayerClick: (gamertag: string) => void
}

function ButterflyRow({ rank, nemesis, victim, maxDeaths, maxFrags, onPlayerClick }: ButterflyRowProps) {
  return (
    <div className="flex h-8 items-center">
      <div className="flex h-full min-w-0 flex-1 items-center gap-2">
        <NemesisHalf rival={nemesis} max={maxDeaths} onPlayerClick={onPlayerClick} />
      </div>

      {/* Centre : le rang est posé sur la ligne d'axe, sur le fond de la carte. */}
      <div className="relative flex w-8 shrink-0 items-center justify-center self-stretch">
        <div className="absolute inset-y-0 left-1/2 w-px -translate-x-1/2 bg-border/60" />
        <span className="relative z-10 bg-card px-px font-mono text-xs leading-none text-muted-foreground">
          {rank}
        </span>
      </div>

      <div className="flex h-full min-w-0 flex-1 items-center gap-2">
        <VictimHalf rival={victim} max={maxFrags} onPlayerClick={onPlayerClick} />
      </div>
    </div>
  )
}

interface ColLabels {
  rank: string
  frags: string
  deaths: string
  ratio: string
  matches: string
}

const TH = 'shrink-0 whitespace-nowrap text-2xs font-semibold uppercase leading-none tracking-wide text-muted-foreground'

function ButterflyColHeader({ colLabels }: { colLabels: ColLabels }) {
  return (
    <div className="flex h-6 items-center border-b border-border">
      <div className="flex min-w-0 flex-1 items-center gap-2">
        <span className={TH}>{colLabels.ratio}</span>
        <span className={TH}>
          {colLabels.deaths} · {colLabels.matches}
        </span>
        <div className="flex-1" />
      </div>
      <div className="flex w-8 shrink-0 items-center justify-center">
        <span className={TH}>{colLabels.rank}</span>
      </div>
      <div className="flex min-w-0 flex-1 items-center gap-2">
        <div className="flex-1" />
        <span className={TH}>
          {colLabels.matches} · {colLabels.frags}
        </span>
        <span className={TH}>{colLabels.ratio}</span>
      </div>
    </div>
  )
}

interface RivalsButterflyChartProps {
  nemeses: readonly CareerRival[]
  victims: readonly CareerRival[]
  nemesisLabel: string
  victimLabel: string
  colLabels: ColLabels
  onPlayerClick: (gamertag: string) => void
}

function RivalsButterflyChart({
  nemeses,
  victims,
  nemesisLabel,
  victimLabel,
  colLabels,
  onPlayerClick,
}: RivalsButterflyChartProps) {
  const maxDeaths = Math.max(...nemeses.map((n) => n.deaths), 1)
  const maxFrags = Math.max(...victims.map((v) => v.frags), 1)
  const rowCount = Math.max(nemeses.length, victims.length)

  return (
    <div className="space-y-1 p-3" data-testid="career-rivals-butterfly">
      <div className="mb-2 flex select-none items-center text-xs font-semibold uppercase tracking-wide">
        <div className="flex-1 pr-10 text-right" data-testid="career-rivals-nemeses-title">
          <span style={{ color: tokenCssVar('stat-deaths') }}>← {nemesisLabel}</span>
        </div>
        <div className="w-8 shrink-0" />
        <div className="flex-1 pl-10" data-testid="career-rivals-victims-title">
          <span style={{ color: tokenCssVar('stat-kills') }}>{victimLabel} →</span>
        </div>
      </div>
      <ButterflyColHeader colLabels={colLabels} />
      <div className="divide-y divide-border/30">
        {Array.from({ length: rowCount }, (_, i) => (
          <ButterflyRow
            key={i}
            rank={i + 1}
            nemesis={nemeses[i]}
            victim={victims[i]}
            maxDeaths={maxDeaths}
            maxFrags={maxFrags}
            onPlayerClick={onPlayerClick}
          />
        ))}
      </div>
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

  const colLabels: ColLabels = {
    rank: t('career.rivals.col_rank'),
    frags: t('career.rivals.col_frags'),
    deaths: t('career.rivals.col_deaths'),
    ratio: t('career.rivals.col_ratio'),
    matches: t('career.rivals.col_matches'),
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
        <RivalsButterflyChart
          nemeses={nemeses}
          victims={victims}
          nemesisLabel={t('career.rivals.nemesis_title')}
          victimLabel={t('career.rivals.victims_title')}
          colLabels={colLabels}
          onPlayerClick={onPlayerClick}
        />
      )}
    </SectionCard>
  )
}
