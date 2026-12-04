/**
 * instantLabelsMock — remplace `useInstantLabels` dans les tests qui rendent les tableaux de temps forts : les
 * mappings du titre ne sont pas servis en test, le crochet rendrait les clés brutes. Les libellés suivent la langue
 * du store, comme ceux des mappings (`config/titles/halo_infinite/mappings`).
 *
 * Usage : `vi.mock('@/lib/highlights/useInstantLabels', async () => (await import('@/test/instantLabelsMock')).instantLabelsMock)`
 */
import type { InstantLabels } from '@/lib/highlights/useInstantLabels'
import type { Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'

const LABELS: Record<Locale, InstantLabels> = {
  fr: { fda: 'FDA', tie: 'Égalité' },
  en: { fda: 'KDA', tie: 'Tie' },
}

export const instantLabelsMock = {
  useInstantLabels: (): InstantLabels => LABELS[useAppShellStore((s) => s.locale)],
}
