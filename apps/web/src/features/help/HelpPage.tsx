import { useNavigate, useRouterState } from '@tanstack/react-router'
import { StickyTabBar } from '@/components/foundations/StickyTabBar'
import { useAppShellStore } from '@/stores/appShellStore'
import { useEffectiveHpToKill } from '@/lib/damage/effectiveHp'
import { getHelpText, type HelpTab } from './i18n'
import { GlossaryTab } from './GlossaryTab'
import { ReleaseNotesTab } from './ReleaseNotesTab'

const TABS: HelpTab[] = ['glossary', 'release-notes']

export function HelpPage() {
  const navigate = useNavigate()
  const routerState = useRouterState()
  const locale = useAppShellStore((s) => s.locale)
  // Barème PV-pour-tuer du titre courant (bootstrap) : rend le copy combat (rendement /
  // résistance) title-aware ; absent tant que le bootstrap n'est pas chargé.
  const effectiveHpToKill = useEffectiveHpToKill()
  const text = getHelpText(locale, effectiveHpToKill)

  const rawTab = new URLSearchParams(routerState.location.search).get('tab')
  const activeTab: HelpTab =
    TABS.includes(rawTab as HelpTab) ? (rawTab as HelpTab) : 'glossary'

  function setActiveTab(tab: HelpTab) {
    navigate({ to: '/help', search: { tab }, replace: true }).catch(() => {})
  }

  const tabLabels: Record<HelpTab, string> = {
    glossary: text.tabs.glossary,
    'release-notes': text.tabs.releaseNotes,
  }

  return (
    <div className="p-6 space-y-6">
      {/* Onglets : collés en haut au défilement (la page a un remplissage, la ligne déborde dessus). */}
      <StickyTabBar
        tabs={TABS.map((tab) => ({ id: tab, label: tabLabels[tab] }))}
        active={activeTab}
        onChange={setActiveTab}
        ariaLabel={text.page.title}
        bleed
      />

      {/* Contenu */}
      {activeTab === 'glossary' && <GlossaryTab text={text} />}
      {activeTab === 'release-notes' && (
        <ReleaseNotesTab
          locale={locale}
          loadingMessage={text.releaseNotes.loading}
          errorMessage={text.releaseNotes.error}
        />
      )}
    </div>
  )
}
