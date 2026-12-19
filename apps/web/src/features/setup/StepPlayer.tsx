/**
 * StepPlayer — étape 2 du wizard SetupPage : déclaration du profil joueur.
 *
 * Multi-titre (Pass C lot 3) : l'utilisateur choisit les jeux à suivre + le
 * nombre de matchs à synchroniser par jeu (au moins un). Le sélecteur de
 * jeu n'apparaît que s'il y a plus d'un titre actif (single-titre = juste le
 * volume de matchs). L'écran ne crée rien : « Continuer » range les saisies dans
 * `setupFlowStore` (elles survivent à un « Retour ») et ouvre l'écran de profondeur
 * de l'historique (StepHistoryDepth), qui crée les profils.
 */
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { FilmArchivePanel } from '@/features/settings/FilmArchivePanel'
import { GameInstallWizardStep } from '@/features/settings/GameInstallWizardStep'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSetupFlowStore } from '@/stores/setupFlowStore'
import { canSetInstanceSettings } from './setupRouting'
import { useSetupAudience } from './useSetupAudience'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'

const DEFAULT_MAX_MATCHES = 200

function clampMatches(n: number): number {
  if (!Number.isFinite(n) || n < 1) return DEFAULT_MAX_MATCHES
  return Math.min(2000, Math.max(1, Math.trunc(n)))
}

export function StepPlayer() {
  const linkedHaloIdentity = useAppShellStore((s) => s.linkedHaloIdentity)
  const availableTitles = useAppShellStore((s) => s.availableTitles)
  const draft = useSetupFlowStore((s) => s.profileDraft)
  const setProfileDraft = useSetupFlowStore((s) => s.setProfileDraft)
  const setSelectedTitles = useSetupFlowStore((s) => s.setSelectedTitles)
  const setHistoryDepthOpen = useSetupFlowStore((s) => s.setHistoryDepthOpen)
  const gamertag = linkedHaloIdentity?.gamertag ?? draft.gamertag
  const locale = useAppShellStore((s) => s.locale)
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)
  const showFilmArchive = canSetInstanceSettings(useSetupAudience())

  // Titres sélectionnables = actifs uniquement. Overrides locaux (robustes au
  // chargement async du store : on lit l'override sinon le défaut du titre).
  const activeTitles = availableTitles.filter((x) => x.status === 'active')
  const isChecked = (slug: string, isDefault: boolean) => draft.checked[slug] ?? isDefault
  const getMax = (slug: string) => draft.maxMatches[slug] ?? DEFAULT_MAX_MATCHES
  const selected = activeTitles.filter((x) => isChecked(x.slug, x.is_default))
  const showCheckboxes = activeTitles.length > 1

  const canContinue = gamertag.trim() !== '' && selected.length > 0

  function handleContinue() {
    if (!canContinue) return
    const maxByTitle: Record<string, number> = {}
    for (const x of selected) maxByTitle[x.slug] = getMax(x.slug)
    setSelectedTitles(selected.map((x) => x.slug), maxByTitle)
    setHistoryDepthOpen(true)
  }

  return (
    <div className="space-y-4">
      <h2 className="text-lg font-semibold">{t('common.setup.create_player_profile')}</h2>

      {linkedHaloIdentity ? (
        <div className="rounded-lg border border-primary/30 bg-primary/10 p-4">
          <p className="text-xs text-muted-foreground">{t('common.setup.halo_identity_linked')}</p>
          <p className="mt-1 text-2xl font-bold text-primary">{linkedHaloIdentity.gamertag}</p>
          <p className="text-xs text-muted-foreground mt-0.5 font-mono">XUID {linkedHaloIdentity.xuid}</p>
          <p className="mt-2 text-xs text-muted-foreground">{t('common.setup.local_profile_will_be_created')}</p>
        </div>
      ) : (
        <>
          <p className="text-sm text-muted-foreground">{t('common.setup.enter_gamertag')}</p>
          <Input
            value={draft.gamertag}
            onChange={(e) => setProfileDraft({ gamertag: e.target.value })}
            placeholder={t('common.setup.gamertag_placeholder')}
            onKeyDown={(e) => { if (e.key === 'Enter') handleContinue() }}
          />
        </>
      )}

      {/* Sélection des jeux + volume de matchs */}
      {activeTitles.length > 0 && (
        <div className="rounded-lg border border-border p-3">
          <p className="text-sm font-medium">{t('common.setup.select_titles_title')}</p>
          <p className="mt-0.5 text-xs text-muted-foreground">{t('common.setup.select_titles_desc')}</p>
          <div className="mt-2 space-y-1">
            {activeTitles.map((tt) => {
              const checked = isChecked(tt.slug, tt.is_default)
              return (
                <div key={tt.slug} className="flex items-center justify-between gap-3 py-1">
                  <label className="flex items-center gap-2 text-sm">
                    {showCheckboxes && (
                      <input
                        type="checkbox"
                        checked={checked}
                        onChange={(e) => setProfileDraft({ checked: { ...draft.checked, [tt.slug]: e.target.checked } })}
                      />
                    )}
                    <span>{tt.name}</span>
                  </label>
                  <div className="flex items-center gap-2">
                    <span className="text-xs text-muted-foreground">{t('common.setup.matches_to_sync')}</span>
                    <Input
                      type="number"
                      min={1}
                      max={2000}
                      value={getMax(tt.slug)}
                      disabled={!checked}
                      onChange={(e) =>
                        setProfileDraft({
                          maxMatches: { ...draft.maxMatches, [tt.slug]: clampMatches(parseInt(e.target.value, 10)) },
                        })
                      }
                      className="w-20"
                    />
                  </div>
                </div>
              )
            })}
          </div>
        </div>
      )}

      {/* Le choix de l'archive des films se fait avant le premier film téléchargé (ADR 0045 D-12),
          jamais dans l'installeur ; il n'est proposé qu'à qui peut lire les réglages de l'instance. */}
      {showFilmArchive && <FilmArchivePanel variant="wizard" />}
      {/* La question de l'installation du jeu (rejeu 3D) suit le choix de l'archive : même public, et l'étape
          n'existe que dans l'application de bureau (capacité vérifiée par le composant). */}
      {showFilmArchive && <GameInstallWizardStep />}

      <Button onClick={handleContinue} disabled={!canContinue}>
        {t('common.setup.continue')}
      </Button>
    </div>
  )
}
