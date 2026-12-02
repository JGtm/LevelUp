/**
 * useMatchNavigation — la navigation entre matchs de la fiche : voisins, pas en attente, raccourcis clavier
 * (flèches gauche et droite), compteur et sortie du contexte.
 *
 * Monté UNE fois par page : le résultat est passé à la ligne du fil d'Ariane et à la barre repliée, qui ne
 * posent chacune que des boutons. Un seul écouteur de clavier, jamais un par endroit d'affichage.
 */
import { useCallback, useEffect, useRef } from 'react'
import type { MatchNeighbors } from '@/lib/api/types'
import { useMatchNeighborsResolved, type ResolvedNeighbors } from '@/lib/match-nav/useMatchNeighborsResolved'
import { useNavigateToMatch } from '@/lib/match-nav/useNavigateToMatch'
import { clearNavContext } from '@/lib/match-nav/navContext'
import { MATCH_VIEW_TEXT, buildContextLabel, buildDescriptorLabel, type MatchViewLocale } from './i18n'

export interface MatchNavigation {
  /** « Match 12/48 » ou, avec un contexte typé, « Matchs récents 12/47 » ; « … » tant que les voisins sont ceux du match précédent. */
  counter: string
  /** « 12/48 », sans le contexte ; « … » en attente. */
  shortCounter: string
  /** Le libellé du contexte, quand il n'est pas déjà intégré au compteur. */
  contextLabel: string | null
  showExit: boolean
  canPrevious: boolean
  canNext: boolean
  step: (direction: 'previous' | 'next') => void
  exitContext: () => void
}

/** Les paramètres d'URL qui portent un contexte de navigation. */
const CONTEXT_PARAMS = ['playlist', 'mode', 'from', 'to', 'session', 'outcome', 'with_player']

/** Purge le contexte de navigation de ce match : sessionStorage, state et paramètres d'URL. */
function exitMatchContext(matchId: string) {
  // Phase 2b : si l'URL contenait playlist/mode/from/..., on les retire
  // pour que le hook cascade retombe sur l'API globale propre.
  clearNavContext(matchId)
  const url = new URL(window.location.href)
  for (const k of CONTEXT_PARAMS) url.searchParams.delete(k)
  window.history.replaceState({}, '', url.toString())
  window.dispatchEvent(new PopStateEvent('popstate'))
}

/** Un seul écouteur de clavier : flèche gauche = match précédent, flèche droite = match suivant. */
function useArrowKeyStep(step: (direction: 'previous' | 'next') => void) {
  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return
      if (e.key === 'ArrowLeft') step('previous')
      if (e.key === 'ArrowRight') step('next')
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [step])
}

/** Ce que la navigation affiche : compteurs, libellé de contexte, sortie, état des boutons. */
function describeNavigation(
  neighbors: MatchNeighbors,
  resolved: ResolvedNeighbors,
  locale: MatchViewLocale,
): Omit<MatchNavigation, 'step' | 'exitContext'> {
  const t = MATCH_VIEW_TEXT[locale]
  const { source, contextLabel, contextDescriptor, navContext, isPlaceholder } = resolved
  // Cascade des labels (Phase 2c) :
  //   1. ContextDescriptor typé (préféré, depuis state/sessionStorage)
  //   2. filtersLabel pré-localisé legacy (Phase 2a)
  //   3. buildContextLabel(filterSpec) côté API (Phase 2b, URL params)
  // Si descriptor → format intégré "Matchs <ctx> X/Y" (matchCounterCtxFmt).
  // Sinon → "Match X/Y" classique + chip contexte à droite.
  const descriptorFragment = buildDescriptorLabel(contextDescriptor, locale)
  const apiContextLabel =
    source === 'api' && navContext?.filterSpec ? buildContextLabel(navContext.filterSpec, locale) : null
  const fallbackLabel = contextLabel ?? apiContextLabel ?? null
  const position = neighbors.current_index + 1
  const counter = isPlaceholder
    ? '…' // le compteur du match précédent serait faux : aucun nombre tant que ceux-ci n'arrivent pas
    : descriptorFragment
      ? t.matchCounterCtxFmt(descriptorFragment, position, neighbors.total_matches)
      : t.matchCounter(position, neighbors.total_matches)

  return {
    counter,
    shortCounter: isPlaceholder ? '…' : `${position}/${neighbors.total_matches}`,
    contextLabel: descriptorFragment ? null : fallbackLabel,
    showExit: !!descriptorFragment || !!fallbackLabel,
    canPrevious: isPlaceholder || !!neighbors.previous_match_id,
    canNext: isPlaceholder || !!neighbors.next_match_id,
  }
}

/** Null tant que les voisins du match ne sont pas connus : rien à afficher. */
export function useMatchNavigation(
  playerSlug: string,
  matchId: string,
  locale: MatchViewLocale,
): MatchNavigation | null {
  const navigateToMatch = useNavigateToMatch(playerSlug)
  const resolved = useMatchNeighborsResolved(playerSlug, matchId)
  const { data: neighbors, navContext, isPlaceholder } = resolved
  // Pas demandé pendant que les voisins du match PRÉCÉDENT sont encore affichés (placeholder) : ils
  // ne désignent pas les cibles de CE match. Le pas est retenu et joué dès que les bons voisins arrivent.
  const pendingStep = useRef<'previous' | 'next' | null>(null)

  const goTo = useCallback(
    (targetMatchId: string | null | undefined) => {
      if (!targetMatchId) return
      // Propage le contexte courant lors d'un prev/next : la liste matchIds
      // reste valable, on continue dans le même périmètre filtré.
      navigateToMatch(targetMatchId, navContext)
    },
    [navigateToMatch, navContext],
  )

  const exitContext = useCallback(() => exitMatchContext(matchId), [matchId])

  const step = useCallback(
    (dir: 'previous' | 'next') => {
      if (isPlaceholder) {
        pendingStep.current = dir
        return
      }
      goTo(dir === 'previous' ? neighbors?.previous_match_id : neighbors?.next_match_id)
    },
    [isPlaceholder, goTo, neighbors],
  )

  useEffect(() => {
    if (isPlaceholder || !pendingStep.current) return
    const dir = pendingStep.current
    pendingStep.current = null
    goTo(dir === 'previous' ? neighbors?.previous_match_id : neighbors?.next_match_id)
  }, [isPlaceholder, goTo, neighbors])

  useArrowKeyStep(step)

  if (!neighbors) return null

  return { ...describeNavigation(neighbors, resolved, locale), step, exitContext }
}
