/**
 * SidebarMoreMenu — le menu « Plus » du pied de la barre latérale de bureau, dépliée comme repliée.
 *
 * Chaque barre choisit les entrées qui ne tiennent pas dans son pied (`items`) ; elles s'affichent toujours
 * dans le même ordre, avec la même icône et le même geste que leur bouton du pied. L'entrée
 * « Administration » ne s'affiche que si le bootstrap publie `is_admin`. Le déclencheur est marqué quand
 * une page du menu est ouverte (Aide, Paramètres, Administration).
 */
import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import {
  BookOpenTextIcon,
  BugIcon,
  EllipsisIcon,
  InfoIcon,
  SettingsIcon,
  ShieldCheckIcon,
  SunMoonIcon,
} from '@/components/icons/lucide'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import type { Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'
import { RailMenu } from './RailPopover'
import { isAdminPath, useSidebarFooterActions } from './sidebarFooterActions'

export type SidebarMoreItem = 'help' | 'feedback' | 'settings' | 'admin' | 'theme' | 'about'

/** Ordre d'affichage des entrées, quelle que soit la liste demandée. */
const ITEM_ORDER: readonly SidebarMoreItem[] = ['help', 'feedback', 'settings', 'admin', 'theme', 'about']

const ITEM_CLASS =
  'flex w-full items-center gap-2 px-3 py-1.5 text-left text-sm whitespace-nowrap text-popover-foreground hover:bg-accent hover:text-accent-foreground focus-visible:bg-accent focus-visible:outline-none'
const ITEM_ACTIVE_CLASS = 'bg-accent text-accent-foreground'
const ITEM_ICON_CLASS = 'h-4 w-4 shrink-0'

interface MenuPageProps {
  to: '/help' | '/settings' | '/admin'
  search?: { tab: 'glossary' | 'appearance' }
  label: string
  icon: ReactNode
  active: boolean
  onClose: () => void
}

/** Une entrée qui ouvre une page, marquée quand cette page est la page courante. */
function MenuPage({ to, search, label, icon, active, onClose }: MenuPageProps) {
  return (
    <Link
      to={to}
      search={search}
      role="menuitem"
      onClick={onClose}
      aria-current={active ? 'page' : undefined}
      className={`${ITEM_CLASS} ${active ? ITEM_ACTIVE_CLASS : ''}`}
    >
      {icon}
      {label}
    </Link>
  )
}

interface MenuActionProps {
  label: string
  icon: ReactNode
  /** `menuitemcheckbox` pour une bascule, avec son état. */
  checked?: boolean
  onRun: () => void
  onClose: () => void
}

/** Une entrée qui agit sur place (panneau, thème, fenêtre), puis referme le menu. */
function MenuAction({ label, icon, checked, onRun, onClose }: MenuActionProps) {
  return (
    <button
      type="button"
      role={checked === undefined ? 'menuitem' : 'menuitemcheckbox'}
      aria-checked={checked}
      onClick={() => {
        onRun()
        onClose()
      }}
      className={ITEM_CLASS}
    >
      {icon}
      {label}
    </button>
  )
}

export interface SidebarMoreMenuProps {
  items: readonly SidebarMoreItem[]
  pathname: string
  locale: Locale
  onOpenAbout: () => void
  /** Classes du déclencheur, selon son état actif (le pied de chaque barre a son gabarit). */
  triggerClassName: (active: boolean) => string
  iconClassName: string
  /** `bottom` : le menu monte à droite de l'icône (barre repliée) ; `above` : il s'ouvre au-dessus (barre dépliée). */
  placement: 'bottom' | 'above'
}

export function SidebarMoreMenu({ items, pathname, locale, onOpenAbout, triggerClassName, iconClassName, placement }: SidebarMoreMenuProps) {
  const t = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)
  const isAdmin = useAppShellStore((s) => s.isAdmin)
  const { openFeedback, isDark, toggleTheme } = useSidebarFooterActions()
  const shown = ITEM_ORDER.filter((item) => items.includes(item) && (item !== 'admin' || isAdmin))
  const pageActive: Partial<Record<SidebarMoreItem, boolean>> = {
    help: pathname.startsWith('/help'),
    settings: pathname.startsWith('/settings'),
    admin: isAdminPath(pathname),
  }
  const current = shown.some((item) => pageActive[item])

  const render = (item: SidebarMoreItem, close: () => void): ReactNode => {
    const active = pageActive[item] === true
    switch (item) {
      case 'help':
        return <MenuPage key={item} to="/help" search={{ tab: 'glossary' }} label={t('common.shell.nav_help')} icon={<BookOpenTextIcon className={ITEM_ICON_CLASS} />} active={active} onClose={close} />
      case 'feedback':
        return <MenuAction key={item} label={t('common.shell.nav_feedback')} icon={<BugIcon className={ITEM_ICON_CLASS} />} onRun={openFeedback} onClose={close} />
      case 'settings':
        return <MenuPage key={item} to="/settings" search={{ tab: 'appearance' }} label={t('common.shell.nav_settings')} icon={<SettingsIcon className={ITEM_ICON_CLASS} />} active={active} onClose={close} />
      case 'admin':
        return <MenuPage key={item} to="/admin" label={t('common.admin.page_title')} icon={<ShieldCheckIcon className={ITEM_ICON_CLASS} />} active={active} onClose={close} />
      case 'theme':
        return <MenuAction key={item} label={t('common.shell.nav_theme')} icon={<SunMoonIcon className={ITEM_ICON_CLASS} />} checked={isDark} onRun={toggleTheme} onClose={close} />
      case 'about':
        return <MenuAction key={item} label={t('common.shell.nav_about')} icon={<InfoIcon className={ITEM_ICON_CLASS} />} onRun={onOpenAbout} onClose={close} />
    }
  }

  return (
    <RailMenu
      label={t('common.shell.nav_more')}
      trigger={<EllipsisIcon className={iconClassName} />}
      triggerClassName={triggerClassName(current)}
      current={current}
      placement={placement}
    >
      {(close) => <>{shown.map((item) => render(item, close))}</>}
    </RailMenu>
  )
}
