/**
 * Libellé d'un palier de défi (Normal, Héroïque, Légendaire, Mythique).
 *
 * Source : les libellés du titre (`challenge_tier`, servis par l'API). Tant qu'ils ne sont pas chargés, le repli est
 * le dictionnaire ci-dessous, dans la langue de l'interface. Les dictionnaires ne se lisent qu'ici : un composant passe
 * par `useTierLabel` (garde-rail `prestigeTierLabel.guard.test.ts`).
 */
import { useAssetLabel } from '@/lib/i18n/fieldMappings'
import type { Locale } from '@/lib/i18n/locale'
import type { Tier } from '@/lib/prestige'
import { useAppShellStore } from '@/stores/appShellStore'

const TIER_LABELS_FR: Record<Tier, string> = {
  normal: 'Normal',
  heroic: 'Héroïque',
  legendary: 'Légendaire',
  mythic: 'Mythique',
}

const TIER_LABELS_EN: Record<Tier, string> = {
  normal: 'Normal',
  heroic: 'Heroic',
  legendary: 'Legendary',
  mythic: 'Mythic',
}

const TIER_LABELS: Record<Locale, Record<Tier, string>> = { fr: TIER_LABELS_FR, en: TIER_LABELS_EN }

/** Libellé du palier `tier` ; chaîne vide quand il n'y a pas de palier ; le palier lui-même s'il est inconnu du repli. */
export function useTierLabel(tier: string | null | undefined): string {
  const locale = useAppShellStore((s) => s.locale)
  const fromTitle = useAssetLabel('challenge_tier', tier ?? '')
  if (!tier) return ''
  if (fromTitle !== tier) return fromTitle
  return (TIER_LABELS[locale] as Record<string, string>)[tier] ?? tier
}
