/**
 * AppShell — enveloppe principale de l'application.
 *
 * Deux dispositions, choisies par la capacité `can_use_compact_chrome` de /bootstrap (ADR 0044 :
 * jamais le nom du profil) :
 * - site : NavL1 (barre haute, h-12) au-dessus de la zone de contenu, pied de page dans le flux ;
 * - application de bureau : barre latérale (SidebarNav) à gauche, zone de contenu au centre, volet
 *   des référentiels à droite, sans pied de page (la fenêtre « À propos » en porte le contenu). Le volet
 *   est toujours monté dans la rangée : épinglé, sa fente prend sa largeur et pousse le contenu ;
 *   sinon la fente reste vide et le volet se superpose à la page sous un voile.
 *
 * L'en-tête de page (SectionHeader), les filtres Stats (SoloFiltersBar) et la KPIBar sont gérés
 * au niveau du layout joueur ($playerSlug.tsx).
 */
import { Outlet, useMatches } from '@tanstack/react-router'
import { Toaster } from 'sonner'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { NavL1 } from './NavL1'
import { SidebarNav } from './SidebarNav'
import { ReauthBanner } from './ReauthBanner'
import { OAuthRefusalBanner } from './OAuthRefusalBanner'
import { PoolSharingBanner } from './PoolSharingBanner'
import { TopProgressBar } from './TopProgressBar'
import { ErrorBoundary } from './ErrorBoundary'
import { AppFooter } from './AppFooter'
import { gabaritDeLaRoute, piedDePageAffiche, type Gabarit } from './piedDePage'
import { NotificationsToastBridge } from '@/features/notifications/toastBridge'
import { AssetDockedPanel, AssetDrawer, useDockedPanelInset } from '@/features/asset-drawer'
import { FeedbackDrawer } from '@/features/feedback-drawer'
import { ClipRenderEngine } from '@/features/_shared/clips/engine/ClipRenderEngine'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

/** Bandeaux d'état de la session, au-dessus du contenu. */
function SessionBanners() {
  return (
    <>
      {/* Bannière reconnexion Xbox (refresh_token mort) — PR-B */}
      <ReauthBanner />
      {/* Motif du refus d'une reconnexion Xbox (retour de /login?oauth_error=) */}
      <OAuthRefusalBanner />
      {/* Question de consentement : mise en commun du jeton (première connexion Xbox) */}
      <PoolSharingBanner />
    </>
  )
}

/** Marge des toasts contre le bord de la colonne du contenu (px). */
const TOAST_EDGE_PX = 16

/** Position de la barre de progression dans la colonne du contenu (bureau) : contre son bord haut. */
const COMPACT_PROGRESS_PLACEMENT = 'absolute inset-x-0 top-0'

/** Éléments hors flux : toasts, tiroirs (et barre de progression du site). `compact` : disposition de l'application de bureau. */
function ShellOverlays({ compact }: { compact: boolean }) {
  // Lie le thème Sonner au thème app pour que les toasts respectent dark/light.
  const theme = useSettingsDraftStore((s) => s.localUiPrefs.theme)
  const locale = useAppShellStore((s) => s.locale)
  // Volet des référentiels ancré ET épinglé (bureau) : les toasts, posés par rapport à la fenêtre, se
  // décalent de sa largeur pour rester dans la colonne du contenu. Superposé, il ne prend aucune place.
  const dockedInset = useDockedPanelInset()
  return (
    <>
      {/* Barre de progression du site — flottante, hors du flux, collée sous NavL1. En bureau elle est
          rendue DANS la colonne du contenu (voir AppShell), qui la borne. */}
      {!compact && <TopProgressBar />}

      {/* Toasts globaux (Sonner) — décalés sous la NavL1 (h-12 = 48px + 8px marge) sur le site ; en bureau
          contre le bord haut et à gauche du volet épinglé. theme={theme} synchronise les toasts avec le thème. */}
      <Toaster
        position="top-right"
        offset={compact ? { top: TOAST_EDGE_PX, right: TOAST_EDGE_PX + dockedInset } : 56}
        theme={theme}
        containerAriaLabel={formatMessage(commonManifest, 'common.notifications.container_aria', locale)}
        toastOptions={{
          classNames: {
            toast:
              'bg-popover text-popover-foreground border border-border shadow-lg rounded-md',
            description: 'text-muted-foreground',
            actionButton: 'bg-primary text-primary-foreground rounded px-2 py-1',
          },
        }}
      />

      {/* Bridge invisible : observe la query unread et déclenche les toasts */}
      <NotificationsToastBridge />

      {/* Référentiels du site : panneau latéral fixe, toujours monté, état géré par le store. Le bureau
          a son volet ancré (rendu par la disposition), pas ce panneau superposé. */}
      {!compact && <AssetDrawer />}

      {/* Feedback Drawer — second panneau latéral sous AssetDrawer (mini-tab + form) */}
      <FeedbackDrawer />

      {/* Moteur de rendu des clips : invisible, monté seulement quand l'instance rend des clips (can_render_clips) */}
      <ClipRenderEngine />
    </>
  )
}

/**
 * Contenu principal scrollable — protégé contre les crashs de composants.
 *
 * Deux conteneurs de requêtes (`styles/globals.css`) : `main` est `coquille`, d'où la coquille tire
 * la marge et le plafond du gabarit de la route (identiques au bureau et sur le site) ; la boîte de
 * contenu est `page`, que les grilles de page lisent. Le pied de page est une seconde boîte au même
 * gabarit, hors de `page` : sa marge se lit aussi sur `coquille`.
 */
function ShellMain({ footer, gabarit }: { footer: boolean; gabarit: Gabarit }) {
  return (
    <ErrorBoundary>
      <main className="coquille flex-1 overflow-y-auto">
        {/* Colonne pleine hauteur : le contenu prend au MINIMUM la hauteur visible
            (`flex-1`), ce qui pousse le pied de page sous la ligne de flottaison.
            Sans cela (retour utilisateur 2026-09-09), une page dont le contenu se
            charge encore ne rend qu'un placeholder d'une ligne : le pied de page
            remontait alors en haut de l'écran, seul visible, puis se faisait
            repousser à l'arrivée des données — un saut de mise en page à chaque
            navigation. */}
        <div className="flex min-h-full w-full flex-col">
          <div data-gabarit={gabarit} className="gabarit-boite gabarit-contenu flex-1">
            <Outlet />
          </div>
          {/* Pied de page — dans le flux scrollable, jamais fixé : la hauteur
              verticale est comptée pour les tableaux denses. */}
          {footer && (
            <div data-gabarit={gabarit} className="gabarit-boite">
              <AppFooter />
            </div>
          )}
        </div>
      </main>
    </ErrorBoundary>
  )
}

export function AppShell() {
  const compact = useDeploymentCapability('can_use_compact_chrome')
  // Une vue « cockpit » (onglet Tactique) tient dans l'écran : pas de pied de page sous elle.
  const avecPiedDePage = useMatches({ select: (matches) => piedDePageAffiche(matches) })
  const gabarit = useMatches({ select: (matches) => gabaritDeLaRoute(matches) })

  if (compact) {
    return (
      <div className="flex h-screen flex-row overflow-hidden bg-background text-foreground">
        <SidebarNav />
        <div className="relative flex min-w-0 flex-1 flex-col gap-3 overflow-hidden">
          <TopProgressBar placement={COMPACT_PROGRESS_PLACEMENT} />
          <div className="shrink-0 empty:hidden">
            <SessionBanners />
          </div>
          <ShellMain footer={false} gabarit={gabarit} />
        </div>
        <AssetDockedPanel />
        <ShellOverlays compact />
      </div>
    )
  }

  return (
    <div className="flex h-screen flex-col gap-3 overflow-hidden bg-background text-foreground sm:gap-4">
      {/* Barre de navigation L1 (fixe en haut) */}
      <div className="shrink-0">
        <NavL1 />
        <SessionBanners />
      </div>
      <ShellOverlays compact={false} />
      <ShellMain footer={avecPiedDePage} gabarit={gabarit} />
    </div>
  )
}
