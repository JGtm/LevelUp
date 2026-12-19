import { KNOWN_LOCALES, type Locale } from '@/lib/i18n/locale'
import { playerRelativePath } from '@/lib/title-routing'

/** Titre localisé — une langue manquante ne compile pas (`Record<Locale, …>`, CLAUDE.md règle 1). */
type LocalizedTitle = Record<Locale, string>

interface RouteTitleRule {
  pattern: string
  title: LocalizedTitle
}

// Overrides de titre par SUFFIXE relatif au joueur : le pathname title-scoped a la
// forme `/{-lang}/t/{slug}/players/{playerSlug}{suffix}` et seul le suffixe identifie
// la page (cf. playerRelativePath). Patterns ancrés (^…$) → l'ordre n'est indicatif
// que de l'intention (le plus spécifique déclaré avant le plus générique). Aucun
// littéral `/players/` (garde-rail D-10).
//
// Table EXHAUSTIVE (I18, 2026-07-24) : couvre CHAQUE route réelle sous le scope joueur
// (garde-rail `pageTitle.test.ts` — un nouveau fichier de route sans entrée ici fait
// échouer le test). Remplace l'ancienne dérivation depuis
// `shellNavigation.{PLAYER_PRIMARY,PLAYER_SECONDARY}_NAV_ITEMS` : ces deux exports
// n'avaient plus AUCUN autre consommateur (la nav réelle vit dans `navL1Sections.tsx` /
// `SectionHeader.tsx`, locale-aware via `commonManifest`), portaient des libellés FR figés sans
// variante EN, et sont supprimés du même coup avec `shellNavigation.ts` (règle CLAUDE.md
// n°7, 0 code mort). Les libellés EN ci-dessous reprennent VERBATIM les traductions
// canoniques déjà établies ailleurs (`lib/i18n/generated/common.ts` `common.nav.*`,
// `features/citations/i18n` via `citationsManifest`, `features/compare/i18n.ts`,
// `features/squad/i18n`) pour rester cohérentes avec la barre d'onglets réellement
// affichée. Cette copie est VERROUILLÉE (CLAUDE.md règle n°6 : une copie sans
// garde-rail re-diverge) par `pageTitle.labels.guard.test.ts` pour les 4 sous-routes
// Escouade : la table SUIT `features/squad/i18n`, jamais l'inverse. `lib/` ne peut
// pas importer `features/` (frontière), d'où le verrou par test plutôt que par import.
const PLAYER_SUFFIX_OVERRIDES: RouteTitleRule[] = [
  // Accueil
  { pattern: '', title: { fr: 'Accueil', en: 'Home' } }, // racine joueur nue
  { pattern: '/home', title: { fr: 'Accueil', en: 'Home' } },
  // Solo
  { pattern: '/stats/timeseries', title: { fr: 'Séries temporelles', en: 'Time series' } },
  { pattern: '/stats/sessions', title: { fr: 'Sessions', en: 'Sessions' } },
  { pattern: '/stats/synthesis', title: { fr: 'Synthèse', en: 'Summary' } },
  // EN aligné sur `common.nav.tab_tendances` (garde-rail `pageTitle.labels.guard.test.ts`).
  { pattern: '/stats/tendances', title: { fr: 'Tendances', en: 'Trends' } },
  { pattern: '/stats', title: { fr: 'Solo', en: 'Solo' } },
  // Escouade
  { pattern: '/squad/synergies', title: { fr: 'Synergies', en: 'Synergies' } },
  { pattern: '/squad/contributions', title: { fr: 'Contributions', en: 'Contributions' } },
  { pattern: '/squad/dynamique', title: { fr: 'Dynamique', en: 'Dynamics' } },
  { pattern: '/squad/emprise', title: { fr: 'Emprise', en: 'Map control' } },
  { pattern: '/squad', title: { fr: 'Escouade', en: 'Squad' } },
  // Carrière — les deux routes de citations (/career/citations = moteur dérivé Infinite,
  // /career/commendations = totaux natifs H5) portent le libellé de l'onglet affiché,
  // `common.nav.tab_citations` : « Citations » en FR, « Commendations » en EN (terme
  // officiel Halo des deux titres). Garde-rail `pageTitle.labels.guard.test.ts`.
  { pattern: '/career/citations', title: { fr: 'Citations', en: 'Commendations' } },
  { pattern: '/career/commendations', title: { fr: 'Citations', en: 'Commendations' } },
  { pattern: '/career/medals', title: { fr: 'Médailles', en: 'Medals' } },
  { pattern: '/career/season-pass', title: { fr: 'Pass saisonnier', en: 'Season pass' } },
  { pattern: '/career', title: { fr: 'Carrière', en: 'Career' } },
  // Ascension : Profil, Progresser, Parcours, Tactique. EN aligné sur `common.nav.tab_*`
  // (garde-rail `pageTitle.labels.guard.test.ts`).
  {
    pattern: '/ascension/progresser',
    title: { fr: 'Ascension — Progresser', en: 'Ascension — Progress' },
  },
  {
    pattern: '/ascension/parcours',
    title: { fr: 'Ascension — Parcours', en: 'Ascension — Journey' },
  },
  // Onglet « Tactique » : le titre est le libellé de l'onglet SANS le préfixe de rubrique.
  // Masqué pour un titre sans rejeu mais la route reste réelle : titre non-fallback exigé.
  // EN aligné sur `common.nav.tab_tactique` (garde-rail `pageTitle.labels.guard.test.ts`).
  { pattern: '/ascension/tactique', title: { fr: 'Tactique', en: 'Tactical' } },
  { pattern: '/ascension', title: { fr: 'Ascension', en: 'Ascension' } },
  // Route historique /objectifs redirect → /ascension/progresser (préservée pour bookmarks).
  { pattern: '/objectifs', title: { fr: 'Ascension', en: 'Ascension' } },
  // Communauté / Palmarès
  { pattern: '/community/compare', title: { fr: 'Face-à-face', en: 'Head-to-head' } },
  { pattern: '/community/relations', title: { fr: 'Relations', en: 'Relations' } },
  { pattern: '/community/prestige', title: { fr: 'Leaderboard PP', en: 'Leaderboard PP' } },
  { pattern: '/community', title: { fr: 'Communauté', en: 'Community' } },
  // Médias / Explorer
  { pattern: '/media', title: { fr: 'Médias', en: 'Media' } },
  { pattern: '/explorer', title: { fr: 'Explorer', en: 'Explorer' } },
  // Divers
  { pattern: '/matches/$matchId/replay', title: { fr: 'Replay', en: 'Replay' } },
  { pattern: '/matches/$matchId', title: { fr: 'Match', en: 'Match' } },
  { pattern: '/notifications', title: { fr: 'Notifications', en: 'Notifications' } },
]

// Titres des pages agnostiques (hors scope joueur). Table EXHAUSTIVE (I18) — couvre
// chaque route STATIQUE réelle, dont les 6 sous-onglets Administration (DC-8) qui
// n'avaient PAS de titre propre : le pattern `/admin` est ANCRÉ (`^\/admin\/?$`) et ne
// matchait jamais `/admin/xxx`, donc `/admin/management`, `/admin/data`,
// `/admin/detections`, `/admin/sync` et `/admin/system` retombaient tous sur le
// fallback 'LevelUp'. Remplace aussi la dérivation depuis
// `shellNavigation.GLOBAL_SHELL_LINKS` (même sort que PLAYER_*_NAV_ITEMS ci-dessus —
// supprimé, 0 autre consommateur).
const STATIC_ROUTE_TITLES: RouteTitleRule[] = [
  { pattern: '/', title: { fr: 'Accueil', en: 'Home' } },
  {
    pattern: '/admin/detections',
    title: { fr: 'Administration — Détections', en: 'Administration — Detections' },
  },
  {
    pattern: '/admin/data',
    title: { fr: 'Administration — Données', en: 'Administration — Data' },
  },
  {
    pattern: '/admin/sync',
    title: { fr: 'Administration — Sync', en: 'Administration — Sync' },
  },
  {
    pattern: '/admin/tasks',
    title: { fr: 'Administration — Tâches', en: 'Administration — Tasks' },
  },
  {
    pattern: '/admin/coach',
    title: { fr: 'Administration — Coach', en: 'Administration — Coach' },
  },
  {
    pattern: '/admin/system',
    title: { fr: 'Administration — Système', en: 'Administration — System' },
  },
  {
    pattern: '/admin/management',
    title: { fr: 'Administration — Gestion', en: 'Administration — Management' },
  },
  { pattern: '/admin', title: { fr: 'Administration', en: 'Administration' } },
  { pattern: '/changelog', title: { fr: 'Changelog', en: 'Changelog' } },
  { pattern: '/groups', title: { fr: 'Amis et groupes', en: 'Friends and groups' } },
  { pattern: '/help', title: { fr: 'Aide', en: 'Help' } },
  { pattern: '/join', title: { fr: 'Rejoindre LevelUp', en: 'Join LevelUp' } },
  // Sandbox dev interne, jamais lié depuis la nav prod (cf. ChartsShowcasePage) —
  // conservé pour que l'onglet ne reste pas nu si on y accède en direct.
  { pattern: '/lab/charts', title: { fr: 'Aperçu graphiques', en: 'Charts gallery' } },
  { pattern: '/login', title: { fr: 'Connexion', en: 'Sign in' } },
  { pattern: '/onboarding/openspartan', title: { fr: 'Bienvenue', en: 'Welcome' } },
  { pattern: '/privacy', title: { fr: 'Confidentialité', en: 'Privacy' } },
  { pattern: '/terms', title: { fr: "Conditions d'utilisation", en: 'Terms of use' } },
  { pattern: '/telecharger', title: { fr: 'Télécharger pour Windows', en: 'Download for Windows' } },
  { pattern: '/register', title: { fr: 'Inscription', en: 'Register' } },
  { pattern: '/settings', title: { fr: 'Paramètres', en: 'Settings' } },
  { pattern: '/setup', title: { fr: 'Configuration', en: 'Setup' } },
]

function escapeRegex(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function compileRoutePattern(pattern: string): RegExp {
  // Index : `/` et `/{lang}/` (segment de langue optionnel, locales connues seulement).
  if (pattern === '/') return new RegExp(`^(?:/(?:${KNOWN_LOCALES.join('|')}))?/?$`)
  if (pattern === '') return /^$/

  const escaped = escapeRegex(pattern)
  const withParams = escaped.replace(/\\\$[A-Za-z][A-Za-z0-9]*/g, '[^/]+')
  return new RegExp(`^${withParams}/?$`)
}

const PLAYER_RULES = PLAYER_SUFFIX_OVERRIDES.map((rule) => ({
  ...rule,
  regex: compileRoutePattern(rule.pattern),
}))

const STATIC_RULES = STATIC_ROUTE_TITLES.map((rule) => ({
  ...rule,
  regex: compileRoutePattern(rule.pattern),
}))

/**
 * Titre d'onglet navigateur pour un pathname donné, dans la locale active.
 *
 * MÉCANISME UNIQUE (I18, 2026-07-24) : consommé exclusivement par l'effet
 * `[pathname, locale]` de `__root.tsx`. Les anciens effets locaux dupliqués
 * (`MedalsPage`, `ComparePage`, `UnifiedCitationsPage`) sont supprimés — ils étaient de
 * toute façon systématiquement écrasés par CE résolveur, rejoué à chaque navigation
 * après le montage des effets enfants (cause du symptôme « onglet figé/nu »).
 */
export function resolvePageTitle(pathname: string, locale: Locale): string {
  // Sous un scope joueur : on matche le SUFFIXE ; sinon (page agnostique) le pathname.
  const suffix = playerRelativePath(pathname)
  const rules = suffix !== null ? PLAYER_RULES : STATIC_RULES
  const target = suffix !== null ? suffix : pathname
  const matchingRule = rules.find((rule) => rule.regex.test(target))
  return matchingRule ? `LevelUp - ${matchingRule.title[locale]}` : 'LevelUp'
}
