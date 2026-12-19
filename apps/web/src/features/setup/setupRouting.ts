/**
 * setupRouting — décide si l'utilisateur CONNECTÉ doit passer par le wizard de
 * mise en place, et quelle étape lui montrer (ADR 0035 D3, item 2.8).
 *
 * POURQUOI. `setup_required` et `setup_state` décrivent l'INSTANCE (« existe-t-il
 * au moins un profil ? »), pas l'utilisateur. Sur une instance déjà peuplée, un
 * compte qui vient de se connecter par SSO sans profil recevait donc
 * `setup_state: 'ready'` : il atterrissait sur la page « on synchronise tes
 * derniers matchs » — alors que depuis l'ADR 0035 plus rien ne tourne pour lui
 * (ni poller, ni sync) tant qu'un profil n'existe pas. Il faut le conduire là où
 * il peut en déclarer un.
 *
 * `available_players` est, lui, filtré par propriété côté serveur (ADR 0029) :
 * une liste vide pour un utilisateur connecté et non administrateur signifie
 * exactement « ce compte n'a aucun profil accessible ».
 *
 * Fonctions PURES : la décision ne vit pas dans les composants.
 */

/** Ce que la décision a besoin de savoir de l'utilisateur courant. */
export interface SetupAudience {
  canUseAccounts: boolean
  /** Capacité `can_edit_settings` : faux quand les réglages sont figés (démo). */
  canEditSettings: boolean
  currentUsername: string | null
  isAdmin: boolean
  availablePlayerCount: number
}

export const SETUP_PATH = '/setup'

/**
 * true si l'utilisateur connecté n'a AUCUN profil accessible et doit en déclarer
 * un avant que l'application ait quoi que ce soit à lui montrer.
 *
 * Faux quand :
 * - l'authentification n'est pas activée (mono-utilisateur, démo) : il n'y a pas
 *   de propriété, la liste n'est pas filtrée ;
 * - personne n'est connecté : la garde de login s'applique d'abord ;
 * - l'utilisateur est administrateur : il voit tous les profils de l'instance, et
 *   le cas « aucun profil du tout » est déjà couvert par `setup_required`.
 */
export function needsOwnProfile(audience: SetupAudience): boolean {
  if (!audience.canUseAccounts) return false
  if (!audience.currentUsername) return false
  if (audience.isAdmin) return false
  return audience.availablePlayerCount === 0
}

/**
 * true si l'utilisateur peut lire et changer les réglages de l'INSTANCE (archive des films, langue de
 * l'instance). Sur une instance à comptes, `GET /settings` n'est servi qu'à l'administrateur : un invité
 * ne doit pas voir ce que le serveur lui refuserait.
 */
export function canSetInstanceSettings(audience: SetupAudience): boolean {
  return audience.canEditSettings && (!audience.canUseAccounts || audience.isAdmin)
}

/** Où se range la langue choisie dans l'assistant. */
export type LocaleStorage = 'instance_setting' | 'account' | 'none'

/**
 * Où ranger la langue choisie dans l'assistant :
 * - réglages figés (démo) : nulle part, la langue ne change qu'à l'écran ;
 * - instance à comptes : sur le compte, jamais sur l'instance (même pour l'administrateur) ;
 * - instance sans comptes (bureau, dev) : le réglage d'instance.
 */
export function localeStorage(audience: SetupAudience): LocaleStorage {
  if (!audience.canEditSettings) return 'none'
  return audience.canUseAccounts ? 'account' : 'instance_setting'
}

/**
 * Chemin vers lequel rediriger l'utilisateur, ou null s'il peut rester où il est.
 * Ne redirige jamais depuis une page consultable sans compte, depuis les pages
 * d'authentification, ni depuis le wizard lui-même (anti-boucle).
 */
export function setupRedirectPath(
  audience: SetupAudience,
  currentPath: string,
  isAnonymousPath: (path: string) => boolean,
): string | null {
  if (!needsOwnProfile(audience)) return null
  if (currentPath === SETUP_PATH) return null
  if (currentPath === '/login' || currentPath === '/register') return null
  if (isAnonymousPath(currentPath)) return null
  return SETUP_PATH
}

/** Étapes du wizard, dans l'ordre du parcours. */
export type SetupStep =
  | 'device_code'
  | 'player'
  | 'history_depth'
  | 'initial_sync'
  | 'personalisation'
  | 'done'

/** Avancement local de l'assistant, que le serveur ne connaît pas (`setupFlowStore`). */
export interface SetupFlowProgress {
  /** Le profil est créé ; l'écran « Personnalisation » n'a pas encore été quitté. */
  personalisationPending: boolean
  /** L'écran de profondeur de l'historique est ouvert (le profil n'est pas encore créé). */
  historyDepth: boolean
}

const NO_FLOW_PROGRESS: SetupFlowProgress = { personalisationPending: false, historyDepth: false }

/**
 * Étape à afficher. `needsOwn` (l'utilisateur n'a pas de profil à lui) prime sur
 * l'état d'instance : sans identité Halo liée il faut d'abord la lier, sinon il
 * faut déclarer le profil — quel que soit le nombre de profils des AUTRES.
 *
 * `flow` prime sur l'état d'instance : une fois le profil créé l'instance est « prête », mais l'écran
 * « Personnalisation » reste affiché jusqu'au clic sur « Ouvrir l'application ».
 */
export function resolveSetupStep(
  setupState: string | null | undefined,
  needsOwn: boolean,
  hasLinkedHaloIdentity: boolean,
  flow: SetupFlowProgress = NO_FLOW_PROGRESS,
): SetupStep {
  if (flow.personalisationPending) return 'personalisation'
  const profileStep: SetupStep = flow.historyDepth ? 'history_depth' : 'player'
  if (needsOwn) {
    return hasLinkedHaloIdentity ? profileStep : 'device_code'
  }
  switch (setupState) {
    case 'no_halo_link':
      return 'device_code'
    case 'halo_linked_no_profile':
      return profileStep
    case 'profile_ready_no_sync':
      return 'initial_sync'
    default:
      return 'done'
  }
}

/**
 * true si le wizard doit rendre la main à l'application. Un utilisateur sans
 * profil à lui n'en sort JAMAIS tout seul : sans cette exception il rebondirait
 * vers l'accueil (l'instance, elle, est « prête »), puis la garde de route le
 * renverrait ici — une boucle. Tant que l'écran « Personnalisation » est affiché
 * (`personalisationPending`), aucune relecture du bootstrap ne fait quitter l'assistant :
 * la sortie se fait au clic sur « Ouvrir l'application ».
 */
export function shouldLeaveSetup(
  setupState: string | null | undefined,
  setupRequired: boolean,
  needsOwn: boolean,
  personalisationPending = false,
): boolean {
  if (needsOwn || personalisationPending) return false
  return setupState === 'ready' || !setupRequired
}
