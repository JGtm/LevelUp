/**
 * GameInstallWizardStep — la question de l'installation du jeu dans l'assistant de premier lancement, à côté du
 * choix de l'archive des films. Tant que l'utilisateur n'a pas répondu, la question s'affiche ; ensuite, une
 * ligne rappelle ce qu'il a choisi. Hors de l'application de bureau (capacité `can_use_game_install` fausse),
 * l'étape n'existe pas.
 */
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { GameInstallQuestion } from './GameInstallQuestion'
import { isActive, isQuestionPending } from './replay3dLogic'
import { useReplay3DStatus } from './replay3dQueries'
import { getReplay3DText } from './replay3dText'

export function GameInstallWizardStep() {
  const offered = useDeploymentCapability('can_use_game_install')
  const locale = useAppShellStore((s) => s.locale)
  const t = getReplay3DText(locale)
  const { data: status } = useReplay3DStatus(offered)
  if (!offered || !status) return null
  if (isQuestionPending(status)) return <GameInstallQuestion currentDeploy={status.deploy} />
  return (
    <p className="text-sm text-muted-foreground" role="status">
      {isActive(status) ? t.wizardSummaryOn : t.wizardSummaryOff}
    </p>
  )
}
