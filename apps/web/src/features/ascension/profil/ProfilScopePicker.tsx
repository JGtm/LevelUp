/**
 * ProfilScopePicker — le sélecteur Tout / Classé / Hors classé. Chaque choix affiche son nombre de
 * matchs ; un périmètre sans match est grisé, un périmètre sous le seuil reste sélectionnable et le dit
 * au survol (profil en construction).
 */
import { Segmented, type SegmentedOption } from '@/components/ui/segmented'
import type { AscensionScopeCounts } from '../types'
import { buildScopeOptions, type ScopeKey } from './scope_logic'
import { useProfilI18n } from './useProfilI18n'

const SCOPE_LABEL_KEY = {
  all: 'ascension_profil.scope.all',
  ranked: 'ascension_profil.scope.ranked',
  social: 'ascension_profil.scope.social',
} as const

interface ProfilScopePickerProps {
  value: ScopeKey
  onChange: (next: ScopeKey) => void
  /** Comptes servis ; absents tant que la réponse n'est pas là. */
  counts?: AscensionScopeCounts
}

export function ProfilScopePicker({ value, onChange, counts }: ProfilScopePickerProps) {
  const { t } = useProfilI18n()
  const options: SegmentedOption<ScopeKey>[] = buildScopeOptions(counts).map((o) => {
    const label = t(SCOPE_LABEL_KEY[o.key])
    return {
      value: o.key,
      label: o.matches == null ? label : t('ascension_profil.scope.option', { label, n: o.matches }),
      disabled: o.disabled,
      title: o.disabled
        ? t('ascension_profil.scope.none')
        : o.building && o.matches != null
          ? t('ascension_profil.scope.building', { n: o.matches })
          : undefined,
    }
  })
  return <Segmented options={options} value={value} onChange={onChange} ariaLabel={t('ascension_profil.scope.label')} />
}
