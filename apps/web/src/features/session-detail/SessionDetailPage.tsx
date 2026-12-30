/**
 * SessionDetailPage — page détail d'une session avec colonne compare inline.
 *
 * Quand le compare est ouvert, la page passe en deux colonnes côte-à-côte (boîte de contenu ≥ seuil xl)
 * dans le même conteneur de scroll (`main`), donnant un scroll synchronisé naturel.
 * La colonne compare commence sous le bandeau des filtres car elle est dans le flux DOM de l'Outlet,
 * pas en position fixed.
 *
 * Animation : le conteneur est une grille dont la 2e piste passe de 0fr à 1fr via
 * une transition `grid-template-columns` — le panneau glisse et pousse la colonne
 * principale vers la gauche. La query utilise `keepPreviousData` pour ne pas
 * démonter le layout pendant le fetch compare (sinon la transition ne joue pas).
 *
 * Comparaison "côte à côte" : la session active (gauche) et la session comparée
 * (drawer, droite) affichent les MEMES sections (`SessionColumnBody`), et depuis le
 * 2026-09-21 (D16) dans des RANGEES PARTAGEES : les deux colonnes sont des subgrids de
 * rangees de la grille racine, une rangee par cle de section (union des deux colonnes).
 * Un cote sans la section rend un placeholder « Sans equivalent dans cette session ».
 * Le profil de participation reste en miroir (axe a droite a gauche / a gauche a droite).
 */
import { useEffect, useMemo, useRef, useState } from 'react'
import { useStickyTopBelowFilters } from '@/components/shell/useStickyTopBelowFilters'
import { useNavigate, useParams, useSearch, useRouter } from '@tanstack/react-router'
import { useTitleSlug } from '@/lib/title-routing'

import { Button } from '@/components/ui/button'
import { Tooltip } from '@/components/ui/tooltip'
import { Card, CardContent } from '@/components/ui/card'
import { EmptyStateCard, EmptyStateNotice } from '@/components/ui/empty-state'
import { PageUnavailable } from '@/components/ui/page-unavailable'
import { Spinner } from '@/components/ui/spinner'
import { apiErrorCode } from '@/lib/api/client'
import { useSoloFilterStore } from '@/stores/soloFilterStore'
import { useSessionContextStore, type SessionMatchContext } from '@/stores/sessionContextStore'
import type { SessionManifestKey } from '@/lib/i18n/generated/session'
import { useAppShellStore } from '@/stores/appShellStore'

import { useEffectiveHpToKill, useProvidesDamageTaken } from '@/lib/damage/effectiveHp'

import { useSessionDetailPage } from './queries'
import { useSessionT } from './_shared'
import { SessionParamPills } from './SessionParamPills'
import { SessionColumnBody } from './SessionColumnBody'
import { useSessionPrecisionBindings } from './useSessionPrecisionBindings'
import { useCapability } from '@/lib/capabilities/capabilities'
import { sessionLabelText } from '@/lib/sessions/sessionLabels'
import { sessionRowKeys } from './_sections'
import { sessionColumnBlocks } from './sessionEmprise.logic'
import { computeCompareScale, rangeDeltaDomain, type CompareScale } from './_compareScale'
import { perMinuteDomains } from './sessionPerMinute.logic'

/**
 * Message de la page sans session, selon le contexte Solo / Escouade / Mixte : en Solo ou en
 * Escouade, il dit que le contexte écarte des matchs et où les retrouver (une session choisie
 * peut n'avoir été jouée que dans l'autre contexte).
 */
const NO_SESSION_IN_SCOPE_KEYS: Record<
  SessionMatchContext,
  { title: SessionManifestKey; description: SessionManifestKey }
> = {
  solo: {
    title: 'session.detail.no_session_in_scope_solo_title',
    description: 'session.detail.no_session_in_scope_solo_description',
  },
  squad: {
    title: 'session.detail.no_session_in_scope_squad_title',
    description: 'session.detail.no_session_in_scope_squad_description',
  },
  all: {
    title: 'session.detail.no_session_in_scope_title',
    description: 'session.detail.no_session_in_scope_description',
  },
}

export function SessionDetailPage() {
  const { playerSlug } = useParams({ strict: false }) as { playerSlug: string }
  const { session: initialSession } = useSearch({ strict: false }) as { session?: string }
  const t = useSessionT()

  const [sessionLabel, setSessionLabel] = useState(initialSession ?? '')
  const [compareSessionLabel, setCompareSessionLabel] = useState('')
  const [enableCompare, setEnableCompare] = useState(false)

  const filterContext = useSoloFilterStore((s) => s.filterContext)
  const filterContextHash = useSoloFilterStore((s) => s.filterContextHash)
  // Contexte Solo/Escouade/Mixte (sélecteur de la barre de filtres, page Sessions).
  // Store DÉDIÉ (≠ filterContext partagé) → n'affecte que cette page.
  const sessionMatchContext = useSessionContextStore((s) => s.matchContext)
  // Locale envoyée au backend pour la résolution FR/EN des cartes/modes/playlists
  // (aligné Home/Explorer) ; incluse dans la queryKey → refetch au changement de locale.
  const locale = useAppShellStore((s) => s.locale)
  // La Mainmise (carte « match par match ») n'existe que sur un titre qui decode le film.
  const hasFilmDecoder = useCapability('replay')

  // Le contexte filtre le périmètre (solo/escouade/mixte). On l'injecte dans les
  // filtres envoyés au backend (sessions listées, session par défaut, prev/next,
  // vivier de comparaison). Mémorisé pour stabiliser la requête.
  const scopedFilters = useMemo(
    () => ({ ...filterContext, match_context: sessionMatchContext }),
    [filterContext, sessionMatchContext],
  )

  // Changement de contexte → la session courante (et la session comparée) peut ne
  // plus exister dans le nouveau périmètre. On retombe sur la dernière session du
  // nouveau contexte (sessionLabel vide → backend choisit la plus récente) et on
  // ferme le compare. Ref-gardé pour ne PAS écraser un deep-link au montage.
  const prevContextRef = useRef(sessionMatchContext)
  useEffect(() => {
    if (prevContextRef.current === sessionMatchContext) return
    prevContextRef.current = sessionMatchContext
    setSessionLabel('')
    setCompareSessionLabel('')
    setEnableCompare(false)
  }, [sessionMatchContext])

  const navigate = useNavigate()

  const titleSlug = useTitleSlug()
  const router = useRouter()
  const { data, isLoading, isError, error, isFetching, refetch } = useSessionDetailPage(
    playerSlug,
    {
      filters: scopedFilters,
      session_label: sessionLabel || undefined,
      compare_session_label: compareSessionLabel || undefined,
      enable_compare: enableCompare,
      locale,
    },
    `${filterContextHash}:${sessionMatchContext}`,
    sessionLabel,
    compareSessionLabel,
    enableCompare,
    locale,
  )

  // En-tête L3 sticky : il se colle SOUS la ligne d'onglets de l'en-tête de page puis sous le bandeau
  // des filtres (mesuré par le hook, partagé avec les autres pages à collant sous les filtres).
  const rootRef = useRef<HTMLDivElement>(null)
  const stickyTop = useStickyTopBelowFilters(rootRef)

  // Échelle PARTAGÉE A/B (mode comparaison) : bornes communes calculées une fois depuis les
  // deux sessions, passées aux DEUX colonnes → graphes directement comparables. Drawer fermé
  // (ou compare pas encore chargé) → undefined = auto-scale comme avant.
  // Barème PV-pour-tuer du titre courant (bootstrap) → conversion des
  // dégâts en vies pour le domaine partagé de la balance des dégâts cumulée.
  const hp = useEffectiveHpToKill()
  const withDamageTaken = useProvidesDamageTaken()
  const compareScale = useMemo<CompareScale | undefined>(() => {
    if (!enableCompare || !data?.compare_session || hp === undefined) return undefined
    return {
      ...computeCompareScale(
        data.matches ?? [],
        data.current_session,
        data.compare_matches ?? [],
        data.compare_session ?? null,
        hp,
      ),
      // L'axe Y de la portée se calcule sur les BLOCS, pas sur les matchs : composé ici
      // plutôt que passé à `computeCompareScale` (cf. son en-tête, seuil de paramètres).
      rangeDelta: rangeDeltaDomain(data.range_profiles, data.compare_range_profiles),
      // Même raison pour les cadences par minute : le choix « dégâts subis fournis ou non » est un
      // paramètre de plus. Les deux axes (comptes à gauche, dégâts à droite) se bornent ensemble.
      ...perMinuteDomains([data.matches ?? [], data.compare_matches ?? []], withDamageTaken),
    }
  }, [enableCompare, data, hp, withDamageTaken])
  // Les blocs de chaque colonne, stables tant que la réponse ne change pas (modèles mémoïsés des cartes).
  const currentBlocks = useMemo(() => (data ? sessionColumnBlocks(data, 'current') : null), [data])
  const compareBlocks = useMemo(() => (data ? sessionColumnBlocks(data, 'compare') : null), [data])
  // Tri du bloc « Précision » : un état pour les deux colonnes (la commande est dans la principale).
  const precision = useSessionPrecisionBindings(currentBlocks, compareBlocks, enableCompare && compareBlocks?.entry != null)

  // Bouton « Voir les synergies » (V72-09) — deep-link vers /squad scopé sur la
  // session, MÊME pattern que la card session escouade de l'accueil
  // (HomePage.goToSquadSession) : `session` + `teammates` (composition à
  // pré-sélectionner). SessionCompareEntry ne porte pas de liste de coéquipiers
  // (contrairement à SessionSummaryItem côté Home) : `teammates` par défaut vide,
  // SquadLayout ouvre alors la session épinglée SANS composition pré-sélectionnée
  // — chemin déjà supporté (cf. sessionCoreTeammates côté Home, même dégradation
  // quand aucun ami n'est commun à tous les matchs).
  function goToSquadSynergies(sessionLabel: string, teammates: string[] = []) {
    void navigate({
      to: '/{-$lang}/t/$titleSlug/players/$playerSlug/squad',
      params: { titleSlug, playerSlug },
      search: {
        session: sessionLabel,
        teammates: teammates.length > 0 ? teammates.join(',') : undefined,
      },
    })
  }

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center p-6">
        <Spinner size="lg" label={t('session.detail.loading')} />
      </div>
    )
  }

  if (isError) {
    // ADR 0029 Couche B : session demandée inexistante (404 session_not_found) ou
    // accès refusé (403 player_forbidden) → page "Indisponible" claire avec
    // navigation, au lieu du message d'erreur générique / d'une page vide.
    const code = apiErrorCode(error)
    if (code === 'session_not_found' || code === 'player_forbidden') {
      return (
        <PageUnavailable
          title={t('session.detail.unavailable_title')}
          description={t('session.detail.unavailable_not_found')}
          actions={[
            {
              label: t('session.detail.action_home'),
              variant: 'default',
              onClick: () => {
                navigate({ to: '/{-$lang}/t/$titleSlug/players/$playerSlug/home', params: { titleSlug, playerSlug } }).catch(() => {})
              },
            },
            {
              label: t('session.detail.action_back'),
              onClick: () => {
                if (router.history.length > 1) router.history.back()
                else
                  navigate({ to: '/{-$lang}/t/$titleSlug/players/$playerSlug/explorer', params: { titleSlug, playerSlug } }).catch(
                    () => {},
                  )
              },
            },
            {
              label: t('session.detail.action_matches'),
              onClick: () => {
                navigate({ to: '/{-$lang}/t/$titleSlug/players/$playerSlug/explorer', params: { titleSlug, playerSlug } }).catch(
                  () => {},
                )
              },
            },
          ]}
        />
      )
    }
    return (
      <div className="p-6">
        <Card>
          <CardContent className="py-8 text-center">
            <p className="font-medium text-destructive">{t('session.detail.load_error')}</p>
            <button onClick={() => refetch()} className="mt-2 text-sm text-primary underline">
              {t('session.errors.retry')}
            </button>
          </CardContent>
        </Card>
      </div>
    )
  }

  if (!data) {
    return (
      <div className="p-6">
        <EmptyStateCard
          title={t('session.detail.empty_title')}
          description={t('session.detail.empty_description')}
          actionLabel={t('session.errors.retry')}
          onAction={() => refetch()}
        />
      </div>
    )
  }

  // Le contrat OpenAPI déclare ces collections nullable (le Go peut renvoyer null) ;
  // on les normalise en tableaux pour les itérations et les passages aux sous-composants.
  const availableSessions = data.available_sessions ?? []
  const selectedSessionLabel = sessionLabel || data.current_session?.session_label || ''
  const selectedCompareSessionLabel =
    compareSessionLabel || data.compare_session?.session_label || data.suggested_compare?.session_label || ''
  const hasSessions = availableSessions.length > 0
  const drawerOpen = enableCompare && hasSessions
  // Compare demande mais donnees pas encore arrivees (placeholder de la requete
  // precedente) : on affiche un spinner dans le panneau pendant qu'il glisse.
  const isCompareLoading = drawerOpen && !data.compare_session && isFetching

  // D16 — RANGEES PARTAGEES. En comparaison, les deux colonnes ne sont plus deux piles
  // independantes : on calcule l'union ordonnee de leurs sections et chaque colonne rend
  // cette meme liste (sa section, ou le placeholder « Sans equivalent dans cette
  // session »). Les colonnes sont alors des `grid-rows: subgrid` de la grille racine :
  // la i-eme section de gauche et celle de droite partagent LA MEME rangee, donc la
  // meme hauteur et la meme ligne de titre. Aucune mesure JS — la grille suffit.
  const rowKeys = drawerOpen ? sessionRowKeys(data, hasFilmDecoder) : null
  // 1 rangee d'en-tete L3 + 1 rangee par section : les deux colonnes s'y accrochent.
  const gridRowsStyle = rowKeys ? { gridTemplateRows: `repeat(${rowKeys.length + 1}, auto)` } : undefined

  return (
    // Layout en grille a deux colonnes anime via `grid-template-columns` : la
    // 2e colonne passe de 0fr a 1fr, ce qui fait glisser le panneau compare ET
    // pousse la colonne principale vers la gauche (un seul flux de scroll). Le
    // conteneur reste monte en permanence pour que la transition CSS se declenche.
    <div
      ref={rootRef}
      style={gridRowsStyle}
      className={`@grille-xl/page:grid @grille-xl/page:transition-[grid-template-columns] @grille-xl/page:duration-300 @grille-xl/page:ease-out ${
        drawerOpen
          ? '@grille-xl/page:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]'
          : '@grille-xl/page:grid-cols-[minmax(0,1fr)_minmax(0,0fr)]'
      }`}
    >
      {/* Colonne principale.
          `[&>*]:min-w-0` + `overflow-x-clip` QUAND LE DRAWER EST OUVERT, et pas avant : la
          colonne cesse alors d'être un bloc pour devenir une grille (`@grille-xl/page:grid` +
          `grid-rows-subgrid`, lot D16). Un enfant de bloc a `min-width: 0` et rétrécit avec
          son parent ; un ÉLÉMENT DE GRILLE a `min-width: auto` et refuse de descendre sous
          la largeur intrinsèque de son contenu — un canevas ECharts, qui porte une largeur
          en pixels. Sans cette remise à zéro, l'ouverture du drawer rétrécissait la piste
          sans rétrécir les blocs : les graphes restaient à leur largeur et débordaient sous
          le drawer, et ECharts, ne voyant jamais son conteneur bouger, ne redessinait
          jamais. `overflow-x: clip` (et NON `hidden`, qui casserait le `position: sticky` du
          header L3 en créant un conteneur de scroll) est le même filet que la piste du
          drawer porte déjà : rien ne peut plus s'échapper vers la colonne voisine. */}
      <div
        className={`min-w-0 space-y-6 p-6 ${
          drawerOpen
            ? 'overflow-x-clip [&>*]:min-w-0 @grille-xl/page:row-span-full @grille-xl/page:grid @grille-xl/page:grid-rows-subgrid @grille-xl/page:gap-6 @grille-xl/page:space-y-0 @grille-xl/page:border-r'
            : ''
        }`}
      >
        {hasSessions ? (
          <>
            {/* En-tete session "L3" : sticky sous le bandeau des filtres (top = sa hauteur mesurée),
                bleed horizontal via -mx-6 pour s'aligner sur les bords de la colonne.
                @grille-xl/page:h-14 → hauteur fixe en vue côte-à-côte, identique au L3 drawer, pour
                que les deux headers (et le contenu sous eux) s'alignent pile. */}
            <div
              className="sticky z-20 -mx-6 -mt-6 flex flex-col gap-3 border-b border-border bg-background px-6 py-3 sm:flex-row sm:items-center sm:justify-between @grille-xl/page:h-14 @grille-xl/page:overflow-x-clip"
              style={{ top: stickyTop }}
            >
              <div className="flex items-center gap-3">
                <button
                  type="button"
                  disabled={!data.previous_session_label}
                  onClick={() => data.previous_session_label && setSessionLabel(data.previous_session_label)}
                  aria-label={t('session.detail.drawer_prev_session')}
                  className="rounded-md border border-border p-1.5 text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground disabled:cursor-not-allowed disabled:opacity-40"
                >
                  <ChevronIcon direction="left" />
                </button>
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2 @grille-xl/page:flex-nowrap">
                    <h2 className="min-w-0 truncate text-lg font-semibold text-foreground">{sessionLabelText(selectedSessionLabel, locale)}</h2>
                    <SessionParamPills entry={data.current_session} />
                  </div>
                </div>
                <button
                  type="button"
                  disabled={!data.next_session_label}
                  onClick={() => data.next_session_label && setSessionLabel(data.next_session_label)}
                  aria-label={t('session.detail.drawer_next_session')}
                  className="rounded-md border border-border p-1.5 text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground disabled:cursor-not-allowed disabled:opacity-40"
                >
                  <ChevronIcon direction="right" />
                </button>
              </div>

              {!drawerOpen && (data.current_session?.with_friends || availableSessions.length >= 2) && (
                <div className="flex items-center gap-2">
                  {data.current_session?.with_friends && (
                    <Button
                      variant="outline"
                      onClick={() => goToSquadSynergies(selectedSessionLabel)}
                      aria-label={t('session.detail.header_synergies_aria')}
                    >
                      {t('session.detail.header_synergies')}
                    </Button>
                  )}

                  {availableSessions.length >= 2 && (
                    <Tooltip
                      content={
                        <div className="space-y-2">
                          <p className="font-semibold">{t('session.detail.compare_tooltip_title')}</p>
                          <p className="text-muted-foreground">{t('session.detail.compare_tooltip_desc')}</p>
                          {data.suggested_compare && (
                            <div className="border-t border-border pt-2">
                              <p>
                                <span className="text-muted-foreground">{t('session.detail.compare_tooltip_suggested')} : </span>
                                <span className="font-medium">{sessionLabelText(data.suggested_compare.session_label ?? '', locale)}</span>
                              </p>
                            </div>
                          )}
                        </div>
                      }
                      className="max-w-xs"
                    >
                      <Button
                        onClick={() => {
                          setCompareSessionLabel(data.suggested_compare?.session_label ?? '')
                          setEnableCompare(true)
                        }}
                        aria-label={t('session.detail.header_compare_aria')}
                      >
                        {t('session.detail.header_compare')}
                      </Button>
                    </Tooltip>
                  )}
                </div>
              )}
            </div>

            {/* Corps de colonne (tout ce qui est sous le L3). Le DRAWER monte le MÊME
                composant en `compact` → "ce qui est sous le L3" est strictement identique
                des deux côtés (seules les données diffèrent). */}
            <SessionColumnBody
              blocks={currentBlocks ?? sessionColumnBlocks(data, 'current')}
              playerSlug={playerSlug}
              compact={drawerOpen}
              rowKeys={rowKeys ?? undefined}
              precision={precision.main}
              scale={compareScale}
              intensityRows={data.intensity_rows ?? []}
              firstBlood={data.first_blood ?? []}
            />
          </>
        ) : (
          <EmptyStateCard
            title={t(NO_SESSION_IN_SCOPE_KEYS[sessionMatchContext].title)}
            description={t(NO_SESSION_IN_SCOPE_KEYS[sessionMatchContext].description)}
          />
        )}
      </div>

      {/* Colonne compare — 2e piste de la grille. Le contenu est masque tant que la piste
          est a 0fr puis se revele a mesure qu'elle grandit (effet glisse + pousse). On clippe
          le debordement HORIZONTAL via `overflow-x: clip` et NON `overflow-hidden` : `hidden`
          etablirait un conteneur de scroll qui CASSERAIT le `position: sticky` du header L3
          drawer (il se collerait a cette piste au lieu du `<main>`). `clip` clippe le meme
          debordement (pas de scrollbar horizontale pendant l'animation) SANS creer de conteneur
          de scroll, et laisse overflow-y visible pour que le sticky resolve bien sur `<main>`.
          `[&>*]:min-w-0` sur les deux niveaux de grille, comme la colonne principale : sinon la colonne
          garde la largeur de son contenu et son bord droit sort de l'ecran.
          Sous le seuil xl de la boîte de contenu, la colonne se place sous la colonne principale. */}
      <div
        className={`overflow-x-clip ${
          drawerOpen ? '[&>*]:min-w-0 @grille-xl/page:row-span-full @grille-xl/page:grid @grille-xl/page:grid-rows-subgrid' : 'hidden @grille-xl/page:block'
        }`}
        aria-hidden={!drawerOpen}
      >
        <div
          className={`flex flex-col space-y-6 border-t p-6 transition-opacity duration-300 @grille-xl/page:border-l @grille-xl/page:border-t-0 ${
            drawerOpen
              ? 'opacity-100 [&>*]:min-w-0 @grille-xl/page:row-span-full @grille-xl/page:grid @grille-xl/page:grid-rows-subgrid @grille-xl/page:gap-6 @grille-xl/page:space-y-0'
              : 'opacity-0'
          }`}
        >
          {(drawerOpen || data.compare_session) && (
            <>
              {/* En-tête L3 du drawer — équivalent du L3 page : une seule ligne
                  "Comparaison · [sélecteur de session] [pills]" + fermeture. STICKY au
                  même `top` (`stickyTop`) que le L3 principal (→ alignés côte-à-côte, figés
                  au scroll) et de hauteur fixe h-14 identique. bleed -mx-6 -mt-6 vers les
                  bords de la colonne (p-6 aligné sur la colonne principale). Le sticky ne
                  tient QUE parce que la piste parente clippe via `overflow-x: clip`. */}
              <div
                className="sticky z-20 -mx-6 -mt-6 flex h-14 items-center gap-1 border-b border-border bg-background px-6"
                style={{ top: stickyTop }}
              >
                <h2 className="whitespace-nowrap text-sm font-semibold text-foreground">
                  {t('session.detail.compare_label')}
                </h2>
                <span aria-hidden="true" className="text-muted-foreground">
                  ·
                </span>
                <select
                  value={selectedCompareSessionLabel}
                  onChange={(event) => setCompareSessionLabel(event.target.value)}
                  aria-label={t('session.detail.session_compared')}
                  className="min-w-0 max-w-[14rem] shrink rounded-md border border-border bg-background px-1 py-1 text-sm text-foreground"
                >
                  <option value="">{t('session.detail.smart_selection')}</option>
                  {availableSessions
                    .filter((session) => session !== selectedSessionLabel)
                    .map((session) => (
                      <option key={session} value={session}>
                        {sessionLabelText(session, locale)}
                      </option>
                    ))}
                </select>
                {/* Pills de la session comparée — clippées si la place manque (la ligne
                    reste à hauteur fixe, pas de wrap). */}
                <div className="min-w-0 overflow-hidden">
                  <SessionParamPills entry={data.compare_session ?? null} />
                </div>
                <button
                  type="button"
                  onClick={() => setEnableCompare(false)}
                  aria-label={t('session.detail.drawer_close_aria')}
                  className="ml-auto shrink-0 rounded p-1 text-muted-foreground hover:bg-accent hover:text-accent-foreground"
                >
                  <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                    <line x1="18" y1="6" x2="6" y2="18" />
                    <line x1="6" y1="6" x2="18" y2="18" />
                  </svg>
                </button>
              </div>

              {/* Corps de la session comparée = clone EXACT du corps de la colonne
                  principale en mode compact (même composant SessionColumnBody) — rien de
                  spécifique au drawer (ni métriques A/B, ni dense, ni miroir). */}
              {data.compare_session ? (
                <SessionColumnBody
                  blocks={compareBlocks ?? sessionColumnBlocks(data, 'compare')}
                  playerSlug={playerSlug}
                  compact
                  rowKeys={rowKeys ?? undefined}
                  precision={precision.compare}
                  participationSide="left"
                  scale={compareScale}
                  intensityRows={data.compare_intensity_rows ?? []}
                  firstBlood={data.compare_first_blood ?? []}
                />
              ) : isCompareLoading ? (
                <div className="flex items-center justify-center py-12">
                  <Spinner size="md" label={t('session.detail.loading')} />
                </div>
              ) : (
                <Card data-testid="session-no-compare">
                  <CardContent className="pt-4">
                    <EmptyStateNotice
                      title={t('session.detail.no_compare_title')}
                      description={t('session.detail.drawer_no_compare')}
                    />
                  </CardContent>
                </Card>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  )
}

function ChevronIcon({ direction }: { direction: 'left' | 'right' }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {direction === 'left' ? (
        <polyline points="15 18 9 12 15 6" />
      ) : (
        <polyline points="9 18 15 12 9 6" />
      )}
    </svg>
  )
}
