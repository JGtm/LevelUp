/**
 * AscensionProgresserTab — onglet « Progresser » : sur quoi le joueur travaille. Le serveur sert tout dans
 * une réponse (`GET /players/{slug}/ascension/progress`). Ordre des blocs : cap du moment, objectifs en
 * cours, suggestions du coach, arc en cours.
 *
 * Le paramètre d'adresse `selectedObjectiveId` (notification « objectif attribué ») désigne un objectif en cours :
 * sa ligne est mise en évidence et amenée à l'écran.
 */
import { useSearch } from '@tanstack/react-router'
import { Notice } from '@/components/ui/notice'
import { useCanWritePlayer } from '@/lib/players/playerWriteAccess'
import { useAppShellStore } from '@/stores/appShellStore'
import { ProgresserArc } from './progresser/ProgresserArc'
import { ProgresserFocus } from './progresser/ProgresserFocus'
import { ProgresserObjectives } from './progresser/ProgresserObjectives'
import { ProgresserSuggestions } from './progresser/ProgresserSuggestions'
import { useAscensionProgress } from './progresser/queries'
import { useProgresserI18n } from './progresser/useProgresserI18n'

export function AscensionProgresserTab() {
  const playerSlug = useAppShellStore((s) => s.currentPlayer?.player_slug ?? '')
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const { t } = useProgresserI18n()
  const { selectedObjectiveId } = useSearch({ strict: false }) as { selectedObjectiveId?: string }
  const { data, isLoading, isError } = useAscensionProgress(playerSlug)
  // Profil d'un ami (lecture seule) : tout se lit, rien ne s'accepte, ne se crée ni ne se clôt.
  const readOnly = !useCanWritePlayer(playerSlug)

  if (!playerSlug) {
    return <p className="p-6 text-sm text-muted-foreground">{t('ascension_progresser.state.no_player')}</p>
  }
  if (isError) {
    return (
      <Notice tone="error" title={t('ascension_progresser.state.error_title')}>
        {t('ascension_progresser.state.error_description')}
      </Notice>
    )
  }
  if (isLoading || !data) {
    return <p className="text-sm text-muted-foreground">{t('ascension_progresser.state.loading')}</p>
  }
  return (
    <div className="space-y-6">
      <ProgresserFocus playerSlug={playerSlug} focus={data.focus} readOnly={readOnly} />
      <ProgresserObjectives
        playerSlug={playerSlug}
        titleSlug={titleSlug}
        objectives={data.objectives ?? []}
        targetId={selectedObjectiveId}
        readOnly={readOnly}
      />
      <ProgresserSuggestions playerSlug={playerSlug} proposals={data.proposals ?? []} readOnly={readOnly} />
      <ProgresserArc playerSlug={playerSlug} titleSlug={titleSlug} arc={data.arc} readOnly={readOnly} />
    </div>
  )
}
