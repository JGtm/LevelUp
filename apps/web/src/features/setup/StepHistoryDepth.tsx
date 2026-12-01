/**
 * StepHistoryDepth — écran de profondeur de l'historique de l'assistant, entre le profil et
 * « Personnalisation » : un choix par titre suivi (tout l'historique par défaut, depuis une date, ou les
 * N derniers matchs).
 *
 * Le profil n'est créé qu'ici : « Continuer » valide d'abord toutes les saisies (`limitFromDraft`, rien
 * n'est envoyé tant qu'une est refusée), puis crée un profil par titre, l'un après l'autre, avec la
 * limite dans la même requête, toujours envoyée, « tout l'historique » compris : le serveur la valide et la
 * range, si bien qu'une fiche limitée par un essai précédent repasse à tout l'historique. La création est
 * « créer ou mettre à jour » : un nouvel essai après un échec partiel est sans danger. Une
 * fois tout créé, « Personnalisation » prend la suite avant que le bootstrap soit relu, une seule fois.
 * « Retour » rouvre l'écran du profil sans rien envoyer ; les saisies des deux écrans sont gardées.
 */
import { useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { HistoryLimitField } from '@/features/_shared/historyLimit/HistoryLimitField'
import {
  ALL_HISTORY_DRAFT,
  limitFromDraft,
  type HistoryLimitIssue,
} from '@/features/_shared/historyLimit/historyLimit.logic'
import { getHistoryLimitText } from '@/features/_shared/historyLimit/historyLimitText'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { getApiErrorMessage } from './_helpers'
import { useCreatePlayer } from './queries'

export function StepHistoryDepth() {
  const locale = useAppShellStore((s) => s.locale)
  const availableTitles = useAppShellStore((s) => s.availableTitles)
  const linkedHaloIdentity = useAppShellStore((s) => s.linkedHaloIdentity)
  const slugs = useSetupFlowStore((s) => s.selectedTitleSlugs)
  const maxByTitle = useSetupFlowStore((s) => s.maxMatchesByTitle)
  const drafts = useSetupFlowStore((s) => s.historyDrafts)
  const typedGamertag = useSetupFlowStore((s) => s.profileDraft.gamertag)
  const setHistoryDraft = useSetupFlowStore((s) => s.setHistoryDraft)
  const setHistoryDepthOpen = useSetupFlowStore((s) => s.setHistoryDepthOpen)
  const setPersonalisationPending = useSetupFlowStore((s) => s.setPersonalisationPending)
  const queryClient = useQueryClient()
  const createPlayer = useCreatePlayer()
  const [issues, setIssues] = useState<Record<string, HistoryLimitIssue>>({})
  const [creating, setCreating] = useState(false)
  const [createError, setCreateError] = useState<string | null>(null)
  const text = getHistoryLimitText(locale)
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)
  const gamertag = (linkedHaloIdentity?.gamertag ?? typedGamertag).trim()

  async function handleContinue() {
    if (creating) return
    // Toutes les saisies se valident avant la première création : rien ne part tant qu'une est refusée.
    const found: Record<string, HistoryLimitIssue> = {}
    const limits = slugs.map((slug) => {
      const parsed = limitFromDraft(drafts[slug] ?? ALL_HISTORY_DRAFT)
      if (!parsed.ok) found[slug] = parsed.issue
      return parsed.ok ? parsed.limit : null
    })
    setIssues(found)
    if (Object.keys(found).length > 0) return

    setCreating(true)
    setCreateError(null)
    try {
      for (const [i, slug] of slugs.entries()) {
        const limit = limits[i]
        await createPlayer.mutateAsync({
          gamertag,
          xuid: linkedHaloIdentity?.xuid ?? undefined,
          title_slug: slug,
          initial_max_matches: maxByTitle[slug],
          history_limit: limit ?? undefined,
        })
      }
      // « Personnalisation » prend la suite : posé avant la relecture du bootstrap, qui dit « prêt ».
      setPersonalisationPending(true)
      setHistoryDepthOpen(false)
      await queryClient.invalidateQueries({ queryKey: queryKeys.bootstrap })
    } catch (e) {
      setCreateError(getApiErrorMessage(e, t('common.setup.create_profile_error')))
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-semibold">{text.setupTitle}</h2>
      <p className="text-sm text-muted-foreground">{text.setupHint}</p>

      {slugs.map((slug) => (
        <div key={slug} className="space-y-2 rounded-lg border border-border p-3">
          <p className="text-sm font-medium">{availableTitles.find((x) => x.slug === slug)?.name ?? slug}</p>
          <HistoryLimitField
            value={drafts[slug] ?? ALL_HISTORY_DRAFT}
            onChange={(next) => {
              setHistoryDraft(slug, next)
              setIssues((prev) => Object.fromEntries(Object.entries(prev).filter(([s]) => s !== slug)))
            }}
            locale={locale}
            idPrefix={slug}
            disabled={creating}
            issue={issues[slug]}
          />
        </div>
      ))}

      {createError && (
        <p role="alert" className="text-sm text-destructive">
          {createError}
        </p>
      )}

      <div className="flex gap-2">
        <Button variant="outline" disabled={creating} onClick={() => setHistoryDepthOpen(false)}>
          {t('common.setup.back')}
        </Button>
        <Button disabled={creating || slugs.length === 0} onClick={() => void handleContinue()}>
          {creating ? t('common.setup.creating_ellipsis') : t('common.setup.continue')}
        </Button>
      </div>
    </div>
  )
}
