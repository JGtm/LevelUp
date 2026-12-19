/**
 * AdminTasksPage — l'onglet Tâches : le suivi et la gestion des tâches de fond du poste (D-37), une section par type
 * de tâche. La préparation des rejeux 3D est présente quand le profil de déploiement offre l'installation du jeu
 * (`can_use_game_install`), les clips des temps forts quand il offre leur rendu (`can_render_clips`) ; sans l'un ni
 * l'autre, l'onglet dit qu'aucune tâche de fond n'est suivie ici.
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'

import { useAdminT } from '../useAdminText'
import { ClipJobsSection } from './ClipJobsSection'
import { Replay3DJobsSection } from './Replay3DJobsSection'

export function AdminTasksPage() {
  const tA = useAdminT()
  const replay3dOffered = useDeploymentCapability('can_use_game_install')
  const clipsOffered = useDeploymentCapability('can_render_clips')
  if (!replay3dOffered && !clipsOffered) {
    return <EmptyStateNotice title={tA('admin.tasks.empty_title')} description={tA('admin.tasks.empty_desc')} />
  }
  return (
    <div className="space-y-8">
      {replay3dOffered && <Replay3DJobsSection />}
      {clipsOffered && <ClipJobsSection />}
    </div>
  )
}
