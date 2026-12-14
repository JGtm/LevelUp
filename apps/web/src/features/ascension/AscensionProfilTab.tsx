/**
 * AscensionProfilTab — onglet « Profil » : comment le joueur joue, mesuré sur les matchs d'une période
 * et comparé aux autres joueurs des mêmes matchs. Le serveur sert tout dans une réponse
 * (`GET /players/{slug}/ascension/profile`) ; la période (`fenetre`) et le périmètre de matchs (`perimetre`) sont portés par l'adresse.
 *
 * Ordre des blocs : profil en bref, six dimensions, évolution des dimensions, détail d'une dimension, cartes de preuve des points
 * forts et à travailler, palier suivant, cartes et modes, niveau au fil d'une session.
 */
import { useNavigate, useSearch } from '@tanstack/react-router'
import { Notice } from '@/components/ui/notice'
import { useAppShellStore } from '@/stores/appShellStore'
import { ProfilBrief, ProfilPickers } from './profil/ProfilBrief'
import { ChartCard } from '@/components/ui/chart-card'
import { ProfilContexts } from './profil/ProfilContexts'
import { ProfilDetail } from './profil/ProfilDetail'
import { ProfilDimensions } from './profil/ProfilDimensions'
import { ProfilHistory } from './profil/ProfilHistory'
import { ProfilProofCards } from './profil/ProfilProofCards'
import { ProfilSession } from './profil/ProfilSession'
import { ProfilTier } from './profil/ProfilTier'
import { dimensionsOf, profilePhase, rankedTierAsTier, resolveWindow, type WindowKey } from './profil/profil_logic'
import { titleServesFilmMeasures } from './profil/history_logic'
import { useAscensionProfile } from './profil/queries'
import { resolveScope, type ScopeKey } from './profil/scope_logic'
import { useProfilI18n } from './profil/useProfilI18n'

export function AscensionProfilTab() {
  const playerSlug = useAppShellStore((s) => s.currentPlayer?.player_slug ?? '')
  const { t } = useProfilI18n()
  const route = '/{-$lang}/t/$titleSlug/players/$playerSlug/ascension/'
  const search = useSearch({ from: route })
  const navigate = useNavigate({ from: route })
  const window = resolveWindow(search.fenetre)
  const scope = resolveScope(search.perimetre)
  const { data: profile, isLoading, isError } = useAscensionProfile(playerSlug, window, scope)

  const changeWindow = (next: WindowKey) => {
    void navigate({ search: (prev) => ({ ...prev, fenetre: next }), replace: true })
  }

  const changeScope = (next: ScopeKey) => {
    void navigate({ search: (prev) => ({ ...prev, perimetre: next }), replace: true })
  }

  if (!playerSlug) {
    return <p className="p-6 text-sm text-muted-foreground">{t('ascension_profil.state.no_player')}</p>
  }

  if (isLoading || isError || !profile) {
    return (
      <div className="space-y-6">
        <ChartCard
          testId="profil-state"
          title={t('ascension_profil.brief.title')}
          trailing={
            <ProfilPickers window={window} onWindowChange={changeWindow} scope={scope} onScopeChange={changeScope} />
          }
        >
          {isError ? (
            <Notice tone="error" title={t('ascension_profil.state.error_title')}>
              {t('ascension_profil.state.error_description')}
            </Notice>
          ) : (
            <p className="text-sm text-muted-foreground">{t('ascension_profil.state.loading')}</p>
          )}
        </ChartCard>
      </div>
    )
  }

  const phase = profilePhase(profile)
  const dimensions = dimensionsOf(profile)
  return (
    <div className="space-y-6">
      <ProfilBrief
        profile={profile}
        window={window}
        onWindowChange={changeWindow}
        scope={scope}
        onScopeChange={changeScope}
        phase={phase}
      />
      {phase === 'ready' && (
        <>
          <ProfilDimensions dimensions={dimensions} />
          <ProfilHistory history={profile.dimension_history} />
          <ProfilDetail
            dimensions={dimensions}
            weaponRanges={profile.weapon_ranges}
            hasFilmMeasures={titleServesFilmMeasures(profile)}
          />
          <ProfilProofCards profile={profile} />
          <div className="grid gap-4 @grille-md/page:grid-cols-2">
            <ProfilTier tier={profile.next_tier} />
            <ProfilContexts contexts={profile.contexts} />
            <ProfilTier tier={profile.next_tier_ranked ? rankedTierAsTier(profile.next_tier_ranked) : undefined} ranked />
            <ProfilSession curve={profile.session_curve} />
          </div>
        </>
      )}
    </div>
  )
}
