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
  type HistoryLimitDraft,
  type HistoryLimitIssue,
} from '@/features/_shared/historyLimit/historyLimit.logic'
import { getHistoryLimitText } from '@/features/_shared/historyLimit/historyLimitText'
import { formatMessage } from '@/lib/i18n/format'
import type { HistoryLimit } from '@/lib/api/types'
import type { Locale } from '@/lib/i18n/locale'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { getApiErrorMessage } from './_helpers'
import { useCreatePlayer } from './queries'

/** Valide la saisie de chaque titre : les refus par titre, et les limites dans l'ordre des titres choisis. */
function validateLimits(slugs: string[], drafts: Record<string, HistoryLimitDraft>) {
  const found: Record<string, HistoryLimitIssue> = {}
  const limits = slugs.map((slug) => {
    const parsed = limitFromDraft(drafts[slug] ?? ALL_HISTORY_DRAFT)
    if (!parsed.ok) found[slug] = parsed.issue
    return parsed.ok ? parsed.limit : null
  })
  return { found, limits }
}

interface TitleDepthBlockProps {
  slug: string
  title: string
  draft: HistoryLimitDraft
  issue: HistoryLimitIssue | undefined
  disabled: boolean
  locale: Locale
  onChange: (next: HistoryLimitDraft) => void
}

/** Le choix de profondeur d'un titre suivi. */
function TitleDepthBlock({ slug, title, draft, issue, disabled, locale, onChange }: TitleDepthBlockProps) {
  return (
    <div className="space-y-2 rounded-lg border border-border p-3">
      <p className="text-sm font-medium">{title}</p>
      <HistoryLimitField
        value={draft}
        onChange={onChange}
        locale={locale}
        idPrefix={slug}
        disabled={disabled}
        issue={issue}
      />
    </div>
  )
}

/**
 * La création des profils, un par titre choisi, l'un après l'autre, avec leur limite : état d'attente et
 * message d'échec compris. Une fois tout créé, « Personnalisation » prend la suite.
 */
function useCreateProfiles() {
  const linkedHaloIdentity = useAppShellStore((s) => s.linkedHaloIdentity)
  const slugs = useSetupFlowStore((s) => s.selectedTitleSlugs)
  const maxByTitle = useSetupFlowStore((s) => s.maxMatchesByTitle)
  const typedGamertag = useSetupFlowStore((s) => s.profileDraft.gamertag)
  const setHistoryDepthOpen = useSetupFlowStore((s) => s.setHistoryDepthOpen)
  const setPersonalisationPending = useSetupFlowStore((s) => s.setPersonalisationPending)
  const locale = useAppShellStore((s) => s.locale)
  const queryClient = useQueryClient()
  const createPlayer = useCreatePlayer()
  const [creating, setCreating] = useState(false)
  const [createError, setCreateError] = useState<string | null>(null)
  const gamertag = (linkedHaloIdentity?.gamertag ?? typedGamertag).trim()

  async function createAll(limits: Array<HistoryLimit | null>) {
    if (creating) return
    setCreating(true)
    setCreateError(null)
    try {
      for (const [i, slug] of slugs.entries()) {
        await createPlayer.mutateAsync({
          gamertag,
          xuid: linkedHaloIdentity?.xuid ?? undefined,
          title_slug: slug,
          initial_max_matches: maxByTitle[slug],
          history_limit: limits[i] ?? undefined,
        })
      }
      // « Personnalisation » prend la suite : posé avant la relecture du bootstrap, qui dit « prêt ».
      setPersonalisationPending(true)
      setHistoryDepthOpen(false)
      await queryClient.invalidateQueries({ queryKey: queryKeys.bootstrap })
    } catch (e) {
      const fallback = formatMessage(commonManifest, 'common.setup.create_profile_error', locale)
      setCreateError(getApiErrorMessage(e, fallback))
    } finally {
      setCreating(false)
    }
  }

  return { creating, createError, createAll }
}

export function StepHistoryDepth() {
  const locale = useAppShellStore((s) => s.locale)
  const availableTitles = useAppShellStore((s) => s.availableTitles)
  const slugs = useSetupFlowStore((s) => s.selectedTitleSlugs)
  const drafts = useSetupFlowStore((s) => s.historyDrafts)
  const setHistoryDraft = useSetupFlowStore((s) => s.setHistoryDraft)
  const setHistoryDepthOpen = useSetupFlowStore((s) => s.setHistoryDepthOpen)
  const { creating, createError, createAll } = useCreateProfiles()
  const [issues, setIssues] = useState<Record<string, HistoryLimitIssue>>({})
  const text = getHistoryLimitText(locale)
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)

  async function handleContinue() {
    if (creating) return
    // Toutes les saisies se valident avant la première création : rien ne part tant qu'une est refusée.
    const { found, limits } = validateLimits(slugs, drafts)
    setIssues(found)
    if (Object.keys(found).length > 0) return
    await createAll(limits)
  }

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-semibold">{text.setupTitle}</h2>
      <p className="text-sm text-muted-foreground">{text.setupHint}</p>

      {slugs.map((slug) => (
        <TitleDepthBlock
          key={slug}
          slug={slug}
          title={availableTitles.find((x) => x.slug === slug)?.name ?? slug}
          draft={drafts[slug] ?? ALL_HISTORY_DRAFT}
          issue={issues[slug]}
          disabled={creating}
          locale={locale}
          onChange={(next) => {
            setHistoryDraft(slug, next)
            setIssues((prev) => Object.fromEntries(Object.entries(prev).filter(([s]) => s !== slug)))
          }}
        />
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
