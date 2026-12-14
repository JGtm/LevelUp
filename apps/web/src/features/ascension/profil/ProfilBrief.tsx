/**
 * ProfilBrief — « Profil en bref » : sélecteurs de périmètre et de période, profil type et deux colonnes de faits
 * chiffrés (points forts, à travailler), une ligne par fait. Pied : matchs retenus, matchs dont le film
 * est lu, mention d'élargissement de la période. Les sélecteurs de périmètre et de période sont posés dans
 * l'en-tête.
 */
import type { ReactNode } from 'react'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { Segmented, type SegmentedOption } from '@/components/ui/segmented'
import { tokenCssVar, type SemanticToken } from '@/lib/accessibility'
import { formatDateRange, formatNumber } from '@/lib/formatters'
import type { AscensionProfile, AscensionScopeCounts } from '../types'
import { ChartCard } from '@/components/ui/chart-card'
import { ProfilScopePicker } from './ProfilScopePicker'
import type { ScopeKey } from './scope_logic'
import {
  buildBriefFacts,
  buildLeverModel,
  withoutLeverSubs,
  type LeverModel,
  dimensionsOf,
  WINDOW_KEYS,
  type HighlightFact,
  type ProfilePhase,
  type WindowKey,
} from './profil_logic'
import { useProfilI18n, type ProfilT } from './useProfilI18n'

const WINDOW_LABEL_KEY = {
  '30d': 'ascension_profil.window.d30',
  '90d': 'ascension_profil.window.d90',
  season: 'ascension_profil.window.season',
  '12m': 'ascension_profil.window.m12',
} as const

interface FactListProps {
  title: string
  facts: HighlightFact[]
  emptyText: string
  token: SemanticToken
  t: ProfilT
  testId: string
  /** Bloc posé avant les faits (les leviers de la note) ; l état vide ne s affiche que sans lui. */
  lead?: ReactNode
}

function FactList({ title, facts, emptyText, token, t, testId, lead }: FactListProps) {
  return (
    <div data-testid={testId}>
      <p className="mb-1 text-xs text-muted-foreground">{title}</p>
      {lead}
      {facts.length === 0 && lead == null ? (
        <p className="text-sm text-muted-foreground">{emptyText}</p>
      ) : facts.length === 0 ? null : (
        <ul className="space-y-1">
          {facts.map((f) => (
            <li key={f.key} className="grid grid-cols-[auto_1fr_auto_auto] items-baseline gap-x-3 text-sm">
              <span
                className="inline-block h-2 w-2 rounded-full"
                style={{ backgroundColor: tokenCssVar(token) }}
                aria-hidden
              />
              <span className="text-foreground">{f.label}</span>
              <span className="font-medium tabular-nums text-foreground">{f.valueText}</span>
              <span className="text-xs text-muted-foreground">
                {f.kind === 'trend'
                  ? t(token === 'outcome-win' ? 'ascension_profil.brief.trend_up' : 'ascension_profil.brief.trend_down')
                  : f.referenceText != null
                    ? t('ascension_profil.brief.reference', { value: f.referenceText })
                    : ''}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

interface LeverListProps {
  model: LeverModel
  t: ProfilT
  intlTag: string
}

/** Les leviers de la note : une ligne par composante (gain par match, nombre de matchs que l écart représente), puis ses sous-leviers. */
function LeverList({ model, t, intlTag }: LeverListProps) {
  return (
    <div data-testid="profil-levers" className="mb-2">
      <p className="mb-1 text-xs text-muted-foreground">
        {t('ascension_profil.brief.lever_title', { tier: model.nextLabel })}
      </p>
      <ul className="space-y-1">
        {model.facts.map((f) => (
          <li key={f.key} className="grid grid-cols-[auto_1fr_auto_auto] items-baseline gap-x-3 text-sm">
            <span
              className="inline-block h-2 w-2 rounded-full"
              style={{ backgroundColor: tokenCssVar('warning') }}
              aria-hidden
            />
            <span className="text-foreground">{f.label}</span>
            <span className="font-medium tabular-nums text-foreground">
              {t('ascension_profil.brief.lever_gain', { n: formatNumber(f.gain, intlTag, f.gain < 10 ? 1 : 0) })}
            </span>
            <span className="text-xs text-muted-foreground">
              {f.matches != null ? t('ascension_profil.brief.lever_matches', { n: f.matches }) : ''}
            </span>
            {f.subs.length > 0 && (
              <ul className="col-span-4 mt-1 space-y-1 pl-5" data-testid={`profil-sub-levers-${f.key}`}>
                {f.subs.map((s) => (
                  <li key={s.key} className="grid grid-cols-[auto_1fr_auto_auto] items-baseline gap-x-3 text-sm">
                    <span
                      className="inline-block h-2 w-2 rounded-full"
                      style={{ backgroundColor: tokenCssVar('warning') }}
                      aria-hidden
                    />
                    <span className="text-foreground">{s.label}</span>
                    <span className="font-medium tabular-nums text-foreground">{s.valueText}</span>
                    <span className="text-xs text-muted-foreground">
                      {s.kind === 'trend'
                        ? t('ascension_profil.brief.trend_down')
                        : s.referenceText != null
                          ? t('ascension_profil.brief.reference', { value: s.referenceText })
                          : ''}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}

interface WindowPickerProps {
  value: WindowKey
  onChange: (next: WindowKey) => void
}

/** Le sélecteur de période, aussi posé sur les états de chargement, d'erreur et de profil en construction. */
export function WindowPicker({ value, onChange }: WindowPickerProps) {
  const { t } = useProfilI18n()
  const options: SegmentedOption<WindowKey>[] = WINDOW_KEYS.map((k) => ({ value: k, label: t(WINDOW_LABEL_KEY[k]) }))
  return <Segmented options={options} value={value} onChange={onChange} ariaLabel={t('ascension_profil.window.label')} />
}

interface ProfilPickersProps {
  window: WindowKey
  onWindowChange: (next: WindowKey) => void
  scope: ScopeKey
  onScopeChange: (next: ScopeKey) => void
  /** Comptes de chaque périmètre ; absents sur les états de chargement et d'erreur. */
  counts?: AscensionScopeCounts
}

/** Les deux sélecteurs de l'onglet, côte à côte : périmètre des matchs puis période. */
export function ProfilPickers({ window, onWindowChange, scope, onScopeChange, counts }: ProfilPickersProps) {
  return (
    <div className="flex flex-wrap items-center justify-end gap-2">
      <ProfilScopePicker value={scope} onChange={onScopeChange} counts={counts} />
      <WindowPicker value={window} onChange={onWindowChange} />
    </div>
  )
}

interface ProfilBriefProps {
  profile: AscensionProfile
  window: WindowKey
  onWindowChange: (next: WindowKey) => void
  scope: ScopeKey
  onScopeChange: (next: ScopeKey) => void
  phase: ProfilePhase
}

export function ProfilBrief({ profile, window, onWindowChange, scope, onScopeChange, phase }: ProfilBriefProps) {
  const { t, intlTag } = useProfilI18n()
  const dims = dimensionsOf(profile)
  const strengths = buildBriefFacts(profile.strengths, dims, intlTag)
  const levers = buildLeverModel(profile, intlTag)
  const toWork = withoutLeverSubs(buildBriefFacts(profile.to_improve, dims, intlTag), levers)
  const w = profile.window
  return (
    <ChartCard
      testId="profil-brief"
      title={t('ascension_profil.brief.title')}
      info={t('ascension_profil.brief.info')}
      trailing={
        <ProfilPickers
          window={window}
          onWindowChange={onWindowChange}
          scope={scope}
          onScopeChange={onScopeChange}
          counts={profile.scope_matches}
        />
      }
    >
      {phase === 'ready' ? (
      <div className="grid gap-x-10 gap-y-4 @grille-md/page:grid-cols-[auto_1fr_1fr]">
        <div data-testid="profil-type">
          <p className="mb-1 text-xs text-muted-foreground">{t('ascension_profil.brief.type')}</p>
          <p className="text-xl font-medium text-foreground">{profile.type?.label ?? '—'}</p>
        </div>
        <FactList
          title={t('ascension_profil.brief.strengths')}
          facts={strengths}
          emptyText={t('ascension_profil.brief.none_strengths')}
          token="outcome-win"
          t={t}
          testId="profil-strengths"
        />
        <FactList
          title={t('ascension_profil.brief.to_work')}
          facts={toWork}
          emptyText={t('ascension_profil.brief.none_to_work')}
          token="warning"
          t={t}
          testId="profil-to-work"
          lead={levers ? <LeverList model={levers} t={t} intlTag={intlTag} /> : undefined}
        />
      </div>
      ) : (
        <EmptyStateNotice
          title={t(phase === 'building' ? 'ascension_profil.state.building_title' : 'ascension_profil.state.no_dimension_title')}
          description={
            phase === 'building'
              ? t('ascension_profil.state.building_description', { n: profile.window.matches })
              : t('ascension_profil.state.no_dimension_description')
          }
        />
      )}
      <div className="mt-4 flex flex-wrap items-center gap-x-4 gap-y-1 border-t border-border pt-2 text-xs text-muted-foreground">
        <span>
          {t('ascension_profil.brief.matches', { n: w.matches, range: formatDateRange(w.from, w.to, intlTag) })}
        </span>
        <span>{t('ascension_profil.brief.film', { n: w.film_matches })}</span>
        <span>{t('ascension_profil.brief.compare')}</span>
        {w.widened && <span data-testid="profil-widened">{t('ascension_profil.brief.widened')}</span>}
      </div>
    </ChartCard>
  )
}
