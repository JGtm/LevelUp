/**
 * GameInstallHomeCard — la carte d'accueil qui pose la question de l'installation du jeu, tant que l'utilisateur
 * n'y a pas répondu (état `non_demande` : application de bureau mise à jour, ou installation neuve passée sans
 * l'assistant). Elle disparaît dès la réponse ; « Pas maintenant » la retire pour de bon (état `refuse`), et
 * l'activation reste possible dans les réglages, onglet Jeux.
 *
 * Rien n'est lu sur le disque tant que la carte n'a pas reçu de réponse. Hors de l'application de bureau, ou sur un
 * titre sans rejeu 3D (capacité `can_ask_game_install` fausse), la carte n'existe pas et la lecture du réglage ne part
 * pas.
 */
import { Card, CardContent } from '@/components/ui/card'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { GameInstallQuestion } from './GameInstallQuestion'
import { isQuestionPending } from './replay3dLogic'
import { useReplay3DStatus } from './replay3dQueries'

export function GameInstallHomeCard() {
  // La capacité du titre courant (bureau ET titre capable), jamais un slug : Halo 5 n'a pas de rejeu 3D.
  const offered = useDeploymentCapability('can_ask_game_install')
  const { data: status } = useReplay3DStatus(offered)
  if (!offered || !isQuestionPending(status)) return null
  return (
    <Card data-testid="game-install-home-card">
      <CardContent className="pt-6">
        <GameInstallQuestion currentDeploy={status?.deploy} />
      </CardContent>
    </Card>
  )
}
