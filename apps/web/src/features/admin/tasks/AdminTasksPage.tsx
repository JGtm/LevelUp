/**
 * AdminTasksPage — l'onglet Tâches : le suivi et la gestion des tâches de fond du poste (D-37), une section par type
 * de tâche. Aujourd'hui, la préparation des rejeux 3D, présente seulement quand le profil de déploiement offre
 * l'installation du jeu (`can_use_game_install`) ; sans elle, l'onglet dit qu'aucune tâche de fond n'est suivie ici.
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'

import { useAdminT } from '../useAdminText'
import { Replay3DJobsSection } from './Replay3DJobsSection'

export function AdminTasksPage() {
  const tA = useAdminT()
  const replay3dOffered = useDeploymentCapability('can_use_game_install')
  if (!replay3dOffered) {
    return <EmptyStateNotice title={tA('admin.tasks.empty_title')} description={tA('admin.tasks.empty_desc')} />
  }
  return (
    <div className="space-y-8">
      <Replay3DJobsSection />
    </div>
  )
}
