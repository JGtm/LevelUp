/**
 * GameInstallQuestion — « Où est installé Halo Infinite ? » : la question qui précède l'activation du rejeu 3D
 * (application de bureau, capacité `can_use_game_install`). Trois réponses : une boutique (Steam ou Xbox), dont
 * la recherche ne part qu'au clic, un dossier choisi avec « Parcourir », ou « Pas maintenant ».
 *
 * Aucun disque n'est lu avant une réponse. La recherche rend les installations vérifiées ; en choisir une, ou
 * choisir un dossier avec « Parcourir », enregistre le jeu et active le rejeu 3D dans le même PATCH /settings
 * (le serveur vérifie le dossier et refuse, dans la langue de la requête, ce qui n'est pas le jeu : le refus
 * s'affiche tel quel). « Pas maintenant » enregistre l'état `refuse` : la question ne revient pas d'elle-même.
 *
 * Le composant n'est monté que par des surfaces qui connaissent l'état du réglage (assistant, carte d'accueil,
 * onglet Jeux) ; `onAnswered` les prévient d'une réponse enregistrée.
 */
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { FolderPickButton } from '@/components/ui/FolderPickButton'
import { apiErrorMessage } from '@/lib/api/client'
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { getReplay3DText } from './replay3dText'
import { useGameInstallSearch, useReplay3DUpdate, type GameStore } from './replay3dQueries'

interface GameInstallQuestionProps {
  /** Dossier du jeu déjà enregistré : d'où la boîte « Parcourir » part. */
  currentDeploy?: string
  /** Appelé quand une réponse a été enregistrée (jeu choisi ou « Pas maintenant »). */
  onAnswered?: () => void
}

export function GameInstallQuestion({ currentDeploy = '', onAnswered }: GameInstallQuestionProps) {
  const locale = useAppShellStore((s) => s.locale)
  const t = getReplay3DText(locale)
  const frozen = !useDeploymentCapability('can_edit_settings')
  const search = useGameInstallSearch()
  const update = useReplay3DUpdate()
  const [searched, setSearched] = useState<GameStore | null>(null)
  const [error, setError] = useState<string | null>(null)

  function runSearch(store: GameStore) {
    setError(null)
    setSearched(store)
    search.mutate(store, { onError: (err) => setError(apiErrorMessage(err) ?? t.searchFailed) })
  }

  function answer(req: Parameters<typeof update.mutate>[0]) {
    setError(null)
    update.mutate(req, {
      onSuccess: () => onAnswered?.(),
      onError: (err) => setError(apiErrorMessage(err) ?? t.saveFailed),
    })
  }

  const busy = search.isPending || update.isPending || frozen
  const candidates = searched && search.isSuccess ? search.data.candidates : null

  return (
    <div className="space-y-3">
      <div className="space-y-1">
        <h3 className="text-sm font-semibold text-foreground">{t.questionTitle}</h3>
        <p className="text-sm text-muted-foreground">{t.questionIntro}</p>
      </div>
      <div className="flex flex-wrap gap-2">
        <Button size="sm" variant="outline" disabled={busy} onClick={() => runSearch('steam')}>
          {t.storeSteam}
        </Button>
        <Button size="sm" variant="outline" disabled={busy} onClick={() => runSearch('xbox')}>
          {t.storeXbox}
        </Button>
        <FolderPickButton
          value={currentDeploy}
          disabled={busy}
          onPick={(path) => answer({ etat: 'actif', deploy: path })}
        />
        <Button
          size="sm"
          variant="ghost"
          disabled={busy}
          onClick={() => answer({ etat: 'refuse' })}
        >
          {t.later}
        </Button>
      </div>
      {search.isPending && <p className="text-xs text-muted-foreground">{t.searching}</p>}
      {candidates && searched && (
        <Candidates
          candidates={candidates}
          store={searched}
          busy={busy}
          onUse={(path) => answer({ etat: 'actif', deploy: path })}
        />
      )}
      {error && (
        <p role="alert" className="text-xs text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}

interface CandidatesProps {
  candidates: string[]
  store: GameStore
  busy: boolean
  onUse: (path: string) => void
}

function Candidates({ candidates, store, busy, onUse }: CandidatesProps) {
  const locale = useAppShellStore((s) => s.locale)
  const t = getReplay3DText(locale)
  if (candidates.length === 0) {
    const name = store === 'steam' ? t.storeSteam : t.storeXbox
    return <p className="text-sm text-muted-foreground">{t.noneFound.replace('{store}', name)}</p>
  }
  const heading =
    candidates.length === 1 ? t.foundOne : t.foundMany.replace('{n}', String(candidates.length))
  return (
    <div className="space-y-2">
      <p className="text-sm text-foreground">{heading}</p>
      <ul className="space-y-2">
        {candidates.map((path) => (
          <li key={path} className="flex flex-wrap items-center gap-2">
            <code className="min-w-0 flex-1 break-all rounded bg-muted px-2 py-1 text-xs text-foreground">
              {path}
            </code>
            <Button size="sm" variant="outline" disabled={busy} onClick={() => onUse(path)}>
              {t.useFolder}
            </Button>
          </li>
        ))}
      </ul>
    </div>
  )
}
