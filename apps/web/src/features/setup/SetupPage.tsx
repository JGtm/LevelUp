/**
 * SetupPage — wizard de configuration initiale piloté par ``setupState``.
 *
 * Machine d'état (source : GET /bootstrap, champ setup_state) :
 *   no_halo_link            → StepDeviceCode
 *   halo_linked_no_profile  → StepPlayer (carte de confirmation si linkedHaloIdentity), puis
 *                             StepHistoryDepth (le profil n'est créé qu'à sa validation)
 *   profile_ready_no_sync   → StepInitialSync
 *   ready                   → redirect vers /
 *
 * Une fois le profil créé, l'état d'instance dit « prêt » mais l'écran « Personnalisation »
 * (StepPersonalisation) reste affiché, retenu par le drapeau local `personalisationPending` : la sortie
 * se fait au clic sur « Ouvrir l'application », jamais par une relecture du bootstrap.
 *
 * ADR 0035 D3 (2026-09-15) : ces états décrivent l'INSTANCE. Un utilisateur
 * connecté qui n'a AUCUN profil à lui sur une instance déjà peuplée passe avant
 * eux — il va à l'étape « profil » et ne sort pas du wizard tant qu'il n'en a pas
 * déclaré un. La décision est pure et vit dans setupRouting.ts.
 *
 * P8.4 (revue 2026-04-29) : les 3 Step* ont été extraits dans des fichiers
 * dédiés ; ce fichier ne porte plus que l'orchestrateur (~50L vs ~484L).
 */
import { useEffect } from 'react'
import { useNavigate } from '@tanstack/react-router'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Spinner } from '@/components/ui/spinner'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { SetupLanguageSwitch } from './SetupLanguageSwitch'
import { StepDeviceCode } from './StepDeviceCode'
import { StepPlayer } from './StepPlayer'
import { StepHistoryDepth } from './StepHistoryDepth'
import { StepInitialSync } from './StepInitialSync'
import { StepPersonalisation } from './StepPersonalisation'
import { localeStorage, needsOwnProfile, resolveSetupStep, shouldLeaveSetup } from './setupRouting'
import { useSetupAudience } from './useSetupAudience'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'

export function SetupPage() {
  const navigate = useNavigate()
  const setupState = useAppShellStore((s) => s.setupState)
  const isBootstrapped = useAppShellStore((s) => s.isBootstrapped)
  const currentPlayer = useAppShellStore((s) => s.currentPlayer)
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)

  const setupRequired = useAppShellStore((s) => s.setupRequired)
  const linkedHaloIdentity = useAppShellStore((s) => s.linkedHaloIdentity)
  const audience = useSetupAudience()
  const personalisationPending = useSetupFlowStore((s) => s.personalisationPending)
  const historyDepth = useSetupFlowStore((s) => s.historyDepthOpen)

  const needsOwn = needsOwnProfile(audience)
  const step = resolveSetupStep(setupState, needsOwn, !!linkedHaloIdentity, {
    personalisationPending,
    historyDepth,
  })

  // Rediriger vers l'accueil si le setup n'est pas requis ou est terminé — sauf
  // pour un utilisateur sans profil à lui, qui n'a rien à voir ailleurs.
  useEffect(() => {
    if (isBootstrapped && shouldLeaveSetup(setupState, setupRequired, needsOwn, personalisationPending)) {
      navigate({ to: '/{-$lang}' })
    }
  }, [isBootstrapped, setupState, setupRequired, needsOwn, personalisationPending, navigate])

  if (!isBootstrapped) {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center gap-6">
        <SetupLanguageSwitch storage="none" disabled />
        <Spinner size="lg" label={t('common.setup.config_loading')} />
      </div>
    )
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-muted">
      <Card className="w-full max-w-lg mx-4">
        <CardHeader>
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              <img src="/logo.png" alt="LevelUp" className="h-8 w-8 rounded-full" />
              <CardTitle>{t('common.setup.config_title')}</CardTitle>
            </div>
            <SetupLanguageSwitch storage={localeStorage(audience)} />
          </div>
        </CardHeader>
        <CardContent>
          {step === 'device_code' && <StepDeviceCode />}
          {step === 'player' && <StepPlayer />}
          {step === 'history_depth' && <StepHistoryDepth />}
          {step === 'initial_sync' && currentPlayer && (
            <StepInitialSync playerSlug={currentPlayer.player_slug} />
          )}
          {step === 'initial_sync' && !currentPlayer && (
            /* Joueur pas encore connu localement mais provisioning en cours */
            <Spinner label={t('common.setup.profile_loading')} />
          )}
          {step === 'personalisation' && <StepPersonalisation />}
          {step === 'done' && (
            <div className="space-y-4">
              <p className="text-success font-semibold">{t('common.setup.config_done')}</p>
              <Button onClick={() => navigate({ to: '/{-$lang}' })}>{t('common.setup.access_app')}</Button>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
