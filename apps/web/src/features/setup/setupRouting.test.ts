/**
 * Tests — setupRouting : un compte connecté sans profil à lui va au wizard, et
 * n'en sort pas tant qu'il n'a pas déclaré de profil (ADR 0035 D3).
 */
import { describe, expect, it } from 'vitest'

import {
  canSetInstanceSettings,
  localeStorage,
  needsOwnProfile,
  resolveSetupStep,
  SETUP_PATH,
  setupRedirectPath,
  shouldLeaveSetup,
  type SetupAudience,
} from './setupRouting'

/** Compte SSO connecté, non administrateur, sans aucun profil accessible. */
const compteSansProfil: SetupAudience = {
  canUseAccounts: true,
  canEditSettings: true,
  currentUsername: 'inconnuaubataillon',
  isAdmin: false,
  availablePlayerCount: 0,
}

const neJamaisRediriger = () => false

describe('needsOwnProfile', () => {
  it('vrai pour un compte connecté, non admin, sans profil accessible', () => {
    expect(needsOwnProfile(compteSansProfil)).toBe(true)
  })

  it('faux dès que le compte a un profil', () => {
    expect(needsOwnProfile({ ...compteSansProfil, availablePlayerCount: 1 })).toBe(false)
  })

  it("faux pour un administrateur (il voit tous les profils ; l'instance vide est couverte par setup_required)", () => {
    expect(needsOwnProfile({ ...compteSansProfil, isAdmin: true })).toBe(false)
  })

  it("faux quand l'authentification n'est pas activée (mono-utilisateur, démo)", () => {
    expect(needsOwnProfile({ ...compteSansProfil, canUseAccounts: false })).toBe(false)
  })

  it('faux quand personne n’est connecté (la garde de login passe avant)', () => {
    expect(needsOwnProfile({ ...compteSansProfil, currentUsername: null })).toBe(false)
  })

  it('vrai aussi en mode mot de passe', () => {
    expect(needsOwnProfile({ ...compteSansProfil, canUseAccounts: true })).toBe(true)
  })
})

describe('setupRedirectPath', () => {
  it('conduit au wizard depuis une page applicative', () => {
    expect(setupRedirectPath(compteSansProfil, '/', neJamaisRediriger)).toBe(SETUP_PATH)
  })

  it('ne rebondit pas sur le wizard lui-même (anti-boucle)', () => {
    expect(setupRedirectPath(compteSansProfil, SETUP_PATH, neJamaisRediriger)).toBeNull()
  })

  it('laisse les pages d’authentification tranquilles', () => {
    expect(setupRedirectPath(compteSansProfil, '/login', neJamaisRediriger)).toBeNull()
    expect(setupRedirectPath(compteSansProfil, '/register', neJamaisRediriger)).toBeNull()
  })

  it('laisse les pages consultables sans compte', () => {
    const anonyme = (p: string) => p === '/privacy'
    expect(setupRedirectPath(compteSansProfil, '/privacy', anonyme)).toBeNull()
  })

  it('ne redirige pas un compte qui a déjà un profil', () => {
    const etabli = { ...compteSansProfil, availablePlayerCount: 2 }
    expect(setupRedirectPath(etabli, '/', neJamaisRediriger)).toBeNull()
  })
})

describe('resolveSetupStep', () => {
  it("montre l'étape profil à un compte sans profil MAIS déjà lié à Xbox, même si l'instance est « prête »", () => {
    expect(resolveSetupStep('ready', true, true)).toBe('player')
  })

  it('demande d’abord la liaison Xbox si elle manque', () => {
    expect(resolveSetupStep('ready', true, false)).toBe('device_code')
  })

  it('suit l’état d’instance quand le compte a déjà un profil', () => {
    expect(resolveSetupStep('no_halo_link', false, false)).toBe('device_code')
    expect(resolveSetupStep('halo_linked_no_profile', false, true)).toBe('player')
    expect(resolveSetupStep('profile_ready_no_sync', false, true)).toBe('initial_sync')
    expect(resolveSetupStep('ready', false, true)).toBe('done')
    expect(resolveSetupStep(null, false, true)).toBe('done')
  })
})

describe('shouldLeaveSetup', () => {
  it('retient un compte sans profil dans le wizard (sinon : boucle de redirection)', () => {
    expect(shouldLeaveSetup('ready', false, true)).toBe(false)
    expect(shouldLeaveSetup('profile_ready_no_sync', true, true)).toBe(false)
  })

  it('rend la main dès que le compte a un profil et que l’instance est prête', () => {
    expect(shouldLeaveSetup('ready', true, false)).toBe(true)
    expect(shouldLeaveSetup('halo_linked_no_profile', false, false)).toBe(true)
  })

  it('garde dans le wizard une instance encore à configurer', () => {
    expect(shouldLeaveSetup('halo_linked_no_profile', true, false)).toBe(false)
  })
})

const installateur: SetupAudience = {
  canUseAccounts: false,
  canEditSettings: true,
  currentUsername: null,
  isAdmin: false,
  availablePlayerCount: 0,
}
const demo: SetupAudience = { ...installateur, canEditSettings: false }

describe('canSetInstanceSettings', () => {
  it('vrai pour l’installateur d’une instance sans comptes', () => {
    expect(canSetInstanceSettings(installateur)).toBe(true)
  })

  it('vrai pour l’administrateur d’une instance à comptes', () => {
    expect(canSetInstanceSettings({ ...compteSansProfil, isAdmin: true })).toBe(true)
  })

  it('faux pour un invité d’une instance à comptes (GET /settings lui est refusé)', () => {
    expect(canSetInstanceSettings(compteSansProfil)).toBe(false)
  })

  it('faux quand les réglages sont figés (démo), même sans comptes', () => {
    expect(canSetInstanceSettings(demo)).toBe(false)
    expect(canSetInstanceSettings({ ...demo, canUseAccounts: true, isAdmin: true })).toBe(false)
  })
})

describe('localeStorage', () => {
  it('range la langue dans le réglage d’instance quand il n’y a pas de comptes', () => {
    expect(localeStorage(installateur)).toBe('instance_setting')
  })

  it('range la langue sur le compte quand les comptes sont actifs, administrateur compris', () => {
    expect(localeStorage(compteSansProfil)).toBe('account')
    expect(localeStorage({ ...compteSansProfil, isAdmin: true })).toBe('account')
  })

  it('ne range rien en démo, avec ou sans comptes', () => {
    expect(localeStorage(demo)).toBe('none')
    expect(localeStorage({ ...demo, canUseAccounts: true })).toBe('none')
  })
})

describe('étape « personalisation » (profil créé, choix d’affichage en cours)', () => {
  const enCours = { personalisationPending: true, historyDepth: false }

  it('prime sur l’état d’instance, qui dit déjà « prêt »', () => {
    expect(resolveSetupStep('ready', false, true, enCours)).toBe('personalisation')
  })

  it('prime aussi pour un compte qui vient de créer son premier profil', () => {
    expect(resolveSetupStep('ready', true, true, enCours)).toBe('personalisation')
  })

  it('ne retient pas le wizard hors de ce cas', () => {
    expect(resolveSetupStep('ready', false, true)).toBe('done')
  })

  it('retient le wizard tant que le drapeau est levé, instance prête ou non', () => {
    expect(shouldLeaveSetup('ready', false, false, true)).toBe(false)
    expect(shouldLeaveSetup('profile_ready_no_sync', false, false, true)).toBe(false)
  })

  it('rend la main dès que le drapeau tombe', () => {
    expect(shouldLeaveSetup('ready', false, false, false)).toBe(true)
  })
})

describe('étape « history_depth » (profondeur de l’historique, avant toute création)', () => {
  it('suit l’étape profil quand l’écran de profondeur est ouvert', () => {
    const flow = { personalisationPending: false, historyDepth: true }
    expect(resolveSetupStep('halo_linked_no_profile', false, true, flow)).toBe('history_depth')
    expect(resolveSetupStep('ready', true, true, flow)).toBe('history_depth')
  })

  it('ne s’ouvre pas avant la liaison du compte Xbox', () => {
    const flow = { personalisationPending: false, historyDepth: true }
    expect(resolveSetupStep('no_halo_link', false, false, flow)).toBe('device_code')
  })
})
