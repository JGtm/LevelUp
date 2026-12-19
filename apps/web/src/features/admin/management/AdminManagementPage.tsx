/**
 * AdminManagementPage — onglet Gestion : administration (DC-8/A3.4).
 * Regroupe les ex-onglets Accès (comptes utilisateurs) et Titres (registre
 * multi-titres + diagnostic par titre). Composants existants composés tels
 * quels. La valeur opérationnelle résiduelle du Lab supprimé (diagnostic par
 * titre) vit dans la section Titres (DC-9).
 */
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { useAdminT } from '../useAdminText'
import { IdentitiesSection } from '../sections/IdentitiesSection'
import { UsersSection } from '../sections/UsersSection'
import { InvitesSection } from '../sections/InvitesSection'
import { AdminTitlesPage } from '../titles/AdminTitlesPage'

export function AdminManagementPage() {
  const currentUsername = useAppShellStore((s) => s.currentUsername)
  const tA = useAdminT()
  // Ce que l'instance offre (ADR 0044) : sans comptes (bureau), ni liste d'utilisateurs ni
  // invitations ; jamais un test sur le nom du profil.
  const canUseAccounts = useDeploymentCapability('can_use_accounts')
  const canUseInvitations = useDeploymentCapability('can_use_invitations')
  return (
    <div className="space-y-10">
      {/* Identités AVANT les comptes : c'est la vue d'ensemble (les quatre
          registres réunis par xuid, ADR 0035), dont les comptes ne sont qu'un
          sous-ensemble — et c'est là que se voit ce qui manque. */}
      <section className="space-y-4">
        <h2 className="border-b pb-2 text-base font-semibold text-foreground">
          {tA('admin.identities.section')}
        </h2>
        <IdentitiesSection />
      </section>

      {canUseAccounts && (
        <section className="space-y-4">
          <h2 className="border-b pb-2 text-base font-semibold text-foreground">
            {tA('admin.management.section_users')}
          </h2>
          <UsersSection currentUsername={currentUsername} />
        </section>
      )}

      {canUseInvitations && (
        <section className="space-y-4">
          <h2 className="border-b pb-2 text-base font-semibold text-foreground">
            {tA('admin.management.section_invites')}
          </h2>
          <InvitesSection />
        </section>
      )}

      <section className="space-y-4">
        <h2 className="border-b pb-2 text-base font-semibold text-foreground">
          {tA('admin.management.section_titles')}
        </h2>
        <AdminTitlesPage />
      </section>
    </div>
  )
}
