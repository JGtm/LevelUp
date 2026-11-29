/**
 * AscensionTipsBanner — le bandeau d'astuces de jeu de la section Ascension, posé par
 * `SectionHeader` au-dessus de la barre d'onglets (et plus par le layout, sous elle).
 */
import { useMemo } from 'react'

import { TipsTicker } from '@/components/ui/tips-ticker'
import { useAppShellStore } from '@/stores/appShellStore'

import { getAscensionText } from './i18n'
import { buildAscensionTips } from './tips'

function LightbulbIcon() {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="12"
      height="12"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M9 18h6" />
      <path d="M10 22h4" />
      <path d="M12 2a7 7 0 0 0-4 12.7c.7.6 1 1.5 1 2.3h6c0-.8.3-1.7 1-2.3A7 7 0 0 0 12 2z" />
    </svg>
  )
}

export function AscensionTipsBanner() {
  const locale = useAppShellStore((s) => s.locale)
  const t = getAscensionText(locale)
  const tips = useMemo(() => buildAscensionTips(locale), [locale])
  return <TipsTicker tips={tips} ariaLabel={t.tipsTickerAriaLabel} leadingIcon={<LightbulbIcon />} />
}
