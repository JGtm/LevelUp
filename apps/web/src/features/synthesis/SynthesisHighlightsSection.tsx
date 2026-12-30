/**
 * SynthesisHighlightsSection — Sprint 55 D5.
 * Affiche les meilleurs et pires matchs du scope courant.
 */
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import type { SynthesisHighlightsPreview, SynthesisMatchHighlight } from '@/lib/api/types'
import { useNavigateToMatch } from '@/lib/match-nav/useNavigateToMatch'
import { formatMessage } from '@/lib/i18n/format'
import { synthesisManifest, type SynthesisManifestKey } from '@/lib/i18n/generated/synthesis'
import { useAppShellStore } from '@/stores/appShellStore'
import { formatNumber } from '@/lib/formatters'

interface HighlightRowProps {
  item: SynthesisMatchHighlight
  playerSlug: string
  groupMatchIds: string[]
}

function HighlightRow({ item, playerSlug, groupMatchIds }: HighlightRowProps) {
  const locale = useAppShellStore((s) => s.locale)
  const isWin = item.outcome === 2
  const kda = item.kda != null ? formatNumber(item.kda, locale, 2) : '—'
  const perf = item.perf_score != null ? item.perf_score.toFixed(0) : null
  const navigateToMatch = useNavigateToMatch(playerSlug)

  return (
    <div className="flex items-center justify-between gap-3 border-b last:border-0 px-4 py-3">
      <div className="flex items-center gap-3 min-w-0">
        <Badge variant={isWin ? 'success' : 'destructive'} className="shrink-0">
          {isWin ? 'V' : 'D'}
        </Badge>
        <button
          type="button"
          onClick={() =>
            navigateToMatch(item.match_id, {
              source: 'home_recent',
              matchIds: groupMatchIds,
              contextDescriptor: { kind: 'recent' },
            })
          }
          className="text-sm font-mono text-muted-foreground hover:text-foreground truncate bg-transparent border-none p-0 cursor-pointer"
        >
          {item.match_id.slice(0, 12)}…
        </button>
      </div>
      <div className="flex items-center gap-4 shrink-0 text-sm">
        <span className="text-muted-foreground">
          <span className="text-info font-semibold">{item.kills}</span>K{' '}
          <span className="text-destructive">{item.deaths}</span>D
        </span>
        <span className="text-muted-foreground">K/D : <strong className="text-foreground">{kda}</strong></span>
        {perf != null && (
          <span className="text-muted-foreground">
            Perf : <strong className="text-foreground">{perf}</strong>
          </span>
        )}
      </div>
    </div>
  )
}

interface SynthesisHighlightsSectionProps {
  highlights: SynthesisHighlightsPreview
  playerSlug: string
}

export function SynthesisHighlightsSection({ highlights, playerSlug }: SynthesisHighlightsSectionProps) {
  // Le contrat autorise ces listes à être null (Go peut renvoyer null) → gardes.
  const topByKills = highlights.top_by_kills ?? []
  const best = topByKills.length > 0
    ? topByKills
    : highlights.top_by_kda ?? []

  const worst = highlights.worst_by_deaths ?? []
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: SynthesisManifestKey) => formatMessage(synthesisManifest, key, locale)

  const hasData = best.length > 0 || worst.length > 0

  if (!hasData) {
    return (
      <Card>
        <CardHeader><CardTitle>{t('synthesis.highlights.section_title')}</CardTitle></CardHeader>
        <CardContent>
          <EmptyStateNotice
            title={t('synthesis.highlights.no_remarkable_match')}
            description="Pas de données de performance pour le scope et la période sélectionnés."
          />
        </CardContent>
      </Card>
    )
  }

  const bestIds = best.map((m) => m.match_id)
  const worstIds = worst.map((m) => m.match_id)

  return (
    <div className="grid grid-cols-1 @grille-md/page:grid-cols-2 gap-4">
      {best.length > 0 && (
        <Card>
          <CardHeader><CardTitle>{t('synthesis.highlights.best_matches')}</CardTitle></CardHeader>
          <CardContent className="p-0">
            {best.map((item) => (
              <HighlightRow
                key={item.match_id}
                item={item}
                playerSlug={playerSlug}
                groupMatchIds={bestIds}
              />
            ))}
          </CardContent>
        </Card>
      )}
      {worst.length > 0 && (
        <Card>
          <CardHeader><CardTitle>{t('synthesis.highlights.tough_matches')}</CardTitle></CardHeader>
          <CardContent className="p-0">
            {worst.map((item) => (
              <HighlightRow
                key={item.match_id}
                item={item}
                playerSlug={playerSlug}
                groupMatchIds={worstIds}
              />
            ))}
          </CardContent>
        </Card>
      )}
    </div>
  )
}
