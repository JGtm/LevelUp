/**
 * MatchHeader — composants de la ligne du haut de la page match.
 *
 * Refonte 2026-11-29 (carte d'en-tête sur image, barre repliée) :
 *   - MatchBreadcrumb : fil d'Ariane (retour, joueur, match), avec un emplacement `action` à droite
 *   - MatchNavInline : navigation précédent / suivant, compteur, contexte et sortie du contexte, posée dans
 *     l'emplacement `action` du fil ; l'état est dans `useMatchNavigation`, monté une fois par la page
 *   - MatchNavigationBar : MatchNavInline avec son propre état, pour la page d'erreur
 *   - MatchHeaderCard (MatchHeader.card.tsx) : la carte d'en-tête ; MatchFoldedBar
 *     (MatchHeader.foldedBar.tsx) : la barre d'une ligne qui la remplace au défilement
 *
 * Découpage 2026-05 (audit #6 god-file split) :
 *   - MatchHeader.utils.ts : formatDuration() + nextTierLabel()
 *   - MatchHeader.card.tsx : MatchHeaderCard ; .stats, .actions, .backdrop, .perfRank, .badges : ses parties
 */
import { type ReactNode } from 'react'
import { Link, useRouter } from '@tanstack/react-router'
import { useTitleSlug } from '@/lib/title-routing'
import { MATCH_VIEW_TEXT, type MatchViewLocale } from './i18n'
import { useMatchNavigation, type MatchNavigation } from './useMatchNavigation'

// Re-export pour préserver l'API publique (tests + MatchViewPage)
export { MatchHeaderCard } from './MatchHeader.card'
export { MatchFoldedBar } from './MatchHeader.foldedBar'
export { DominanceBadgeInline } from './MatchHeader.badges'

// ────────────────────────────────────────────────────────────────────────────
// Breadcrumb
//
// OUVERT AUX PAGES FILLES LE 2026-09-02 (compaction de la tête du rejeu). Le rejeu avait
// SA propre tête sous ce fil : un titre, un rappel du match et un bouton, soit ~84 px qui
// répétaient ce que le fil disait déjà — `buildMatchHeadingStr` y était appelé DEUX fois
// sur les mêmes arguments, et « Slayer sur Streets » s'imprimait deux fois à 50 px d'écart.
// Les trois emplacements ci-dessous accueillent cette tête SUR la ligne du fil. Ils sont
// tous optionnels : sans eux, le rendu est celui d'avant, au pixel près.
// ────────────────────────────────────────────────────────────────────────────

interface MatchBreadcrumbProps {
  playerSlug: string
  matchLabel: string
  locale: MatchViewLocale
  /**
   * LE SEGMENT FEUILLE — la page courante quand ce n'est PAS la fiche du match. Sa présence
   * rétrograde `matchLabel` au rang de parent : c'est la feuille qui prend l'encre vive, le
   * match repasse en gris. C'est aussi là que vit le `h1` de la page fille.
   */
  leaf?: ReactNode
  /** Complément de la feuille (date, playlist). Il porte sa propre ponctuation. */
  detail?: ReactNode
  /** Action poussée à droite de la MÊME ligne (cf. rejeu : « Fiche du match »). */
  action?: ReactNode
}

export function MatchBreadcrumb({
  playerSlug,
  matchLabel,
  locale,
  leaf,
  detail,
  action,
}: MatchBreadcrumbProps) {
  const router = useRouter()
  const titleSlug = useTitleSlug()
  const t = MATCH_VIEW_TEXT[locale]

  function handleBack() {
    const canGoBack = router.history.length > 1
    if (canGoBack) {
      router.history.back()
    } else {
      void router.navigate({
        to: '/{-$lang}/t/$titleSlug/players/$playerSlug/explorer',
        params: { titleSlug, playerSlug },
      })
    }
  }

  return (
    // `flex-wrap` : la ligne ne déborde jamais de la page ; en zone étroite, la navigation passe à la ligne.
    <div className="flex flex-wrap items-center gap-x-2 gap-y-1 px-6 pt-4 pb-2 text-sm text-muted-foreground">
      <button
        type="button"
        onClick={handleBack}
        className="flex items-center gap-1 hover:text-foreground transition-colors"
        aria-label={t.back}
      >
        <svg
          xmlns="http://www.w3.org/2000/svg"
          viewBox="0 0 20 20"
          fill="currentColor"
          className="h-4 w-4"
          aria-hidden="true"
        >
          <path
            fillRule="evenodd"
            d="M17 10a.75.75 0 01-.75.75H5.612l4.158 3.96a.75.75 0 11-1.04 1.08l-5.5-5.25a.75.75 0 010-1.08l5.5-5.25a.75.75 0 111.04 1.08L5.612 9.25H16.25A.75.75 0 0117 10z"
            clipRule="evenodd"
          />
        </svg>
        {t.back}
      </button>
      <span aria-hidden="true">·</span>
      <Link
        to="/{-$lang}/t/$titleSlug/players/$playerSlug/home"
        params={{ titleSlug, playerSlug }}
        className="hover:text-foreground transition-colors truncate max-w-[12rem]"
      >
        {playerSlug}
      </Link>
      <span aria-hidden="true">›</span>
      <span className={leaf ? 'truncate' : 'text-foreground truncate'}>{matchLabel}</span>
      {leaf && (
        <>
          <span aria-hidden="true">›</span>
          <span className="flex shrink-0 items-center gap-1.5 text-foreground">{leaf}</span>
        </>
      )}
      {detail}
      {/* `ml-auto` plutôt qu'un `justify-between` sur le conteneur : sans action, la ligne
          doit rester exactement celle d'avant — segments serrés à gauche. `min-w-0 max-w-full` :
          l'action peut rétrécir à la largeur de la ligne, ce qui laisse jouer le `truncate` de son contenu. */}
      {action && <span className="ml-auto min-w-0 max-w-full">{action}</span>}
    </div>
  )
}

// ────────────────────────────────────────────────────────────────────────────
// Navigation entre matchs — ← Match X/Y →
// ────────────────────────────────────────────────────────────────────────────

/** Bouton carré de 32 px de la navigation. */
const NAV_BUTTON_CLASS =
  'inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-border text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50'

const KEY_HINT_CLASS =
  'hidden shrink-0 rounded-md border border-border px-1.5 text-2xs font-medium text-muted-foreground md:inline-block'

interface MatchNavInlineProps {
  nav: MatchNavigation | null
  locale: MatchViewLocale
}

/** Ne rend rien tant que les voisins du match ne sont pas connus. */
export function MatchNavInline({ nav, locale }: MatchNavInlineProps) {
  const t = MATCH_VIEW_TEXT[locale]
  if (!nav) return null
  return (
    <div data-testid="match-nav-inline" className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
      <button
        type="button"
        disabled={!nav.canPrevious}
        onClick={() => nav.step('previous')}
        title={`${t.prevMatch} (←)`}
        aria-label={t.prevMatch}
        className={NAV_BUTTON_CLASS}
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M15 18l-6-6 6-6" />
        </svg>
      </button>
      <span className="shrink-0 whitespace-nowrap font-medium tabular-nums text-foreground">{nav.counter}</span>
      <button
        type="button"
        disabled={!nav.canNext}
        onClick={() => nav.step('next')}
        title={`${t.nextMatch} (→)`}
        aria-label={t.nextMatch}
        className={NAV_BUTTON_CLASS}
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d="M9 18l6-6-6-6" />
        </svg>
      </button>
      <kbd aria-hidden="true" className={KEY_HINT_CLASS}>←</kbd>
      <kbd aria-hidden="true" className={KEY_HINT_CLASS}>→</kbd>
      {nav.contextLabel && (
        <>
          <span aria-hidden="true" className="shrink-0">·</span>
          <span className="min-w-0 truncate" title={nav.contextLabel}>{nav.contextLabel}</span>
        </>
      )}
      {nav.showExit && (
        <>
          <span aria-hidden="true" className="shrink-0">·</span>
          <button
            type="button"
            onClick={nav.exitContext}
            className="shrink-0 whitespace-nowrap underline-offset-2 hover:text-foreground hover:underline"
            title={t.exitContext}
          >
            {t.exitContext} ↩
          </button>
        </>
      )}
    </div>
  )
}

interface MatchNavigationBarProps {
  playerSlug: string
  matchId: string
  locale: MatchViewLocale
}

/** La navigation avec son propre état : la page d'erreur, qui n'a ni carte ni barre repliée à nourrir. */
export function MatchNavigationBar({ playerSlug, matchId, locale }: MatchNavigationBarProps) {
  const nav = useMatchNavigation(playerSlug, matchId, locale)
  return <MatchNavInline nav={nav} locale={locale} />
}
