/**
 * Tests composant — Replay3DSection (onglet Jeux) : absente hors du bureau ; activer ouvre la question ;
 * « Pas maintenant » laisse l'interrupteur éteint ; désactiver enregistre l'état refusé ; dossier des fichiers
 * 3D et plafond enregistrés ; bloc pointillé à la place de la place occupée.
 */
import { describe, it, expect, afterEach, beforeEach, vi } from 'vitest'
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { renderWithProviders } from '@/test/render-utils'
import { serveReplay3D } from '@/test/replay3d'
import { desktopCapabilities, testCapabilities } from '@/test/capabilities'
import { useAppShellStore } from '@/stores/appShellStore'
import { Replay3DSection } from './Replay3DSection'
import { useSaveFeedbackStore } from './saveFeedbackStore'

vi.mock('@tanstack/react-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@tanstack/react-router')>()),
  Link: ({ children, to, className }: { children?: React.ReactNode; to: string; className?: string }) => (
    <a href={to} className={className}>
      {children}
    </a>
  ),
}))

const JEU = 'C:/Jeux/Halo Infinite/deploy'

/** L'interrupteur du rejeu 3D : le premier bouton de la section sans nom accessible. */
function toggleButton() {
  return screen.getAllByRole('button', { name: '' })[0]!
}

describe('Replay3DSection', () => {
  beforeEach(() => {
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: testCapabilities(desktopCapabilities()) })
    })
  })
  afterEach(() => {
    useSaveFeedbackStore.getState().clear()
    act(() => {
      useAppShellStore.setState({ locale: 'fr', capabilities: null, isAdmin: false })
    })
  })

  it('n’existe pas hors de l’application de bureau', () => {
    act(() => useAppShellStore.setState({ capabilities: testCapabilities() }))
    serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    expect(screen.queryByText('Désactivé')).not.toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })

  it('montre l’interrupteur éteint et le bloc pointillé des fichiers 3D, sans bouton inactif', async () => {
    serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByText('Désactivé')).toBeInTheDocument()
    expect(screen.getByText('Aucun fichier 3D construit pour le moment.')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Libérer/ })).not.toBeInTheDocument()
  })

  it('activer sans jeu enregistré ouvre la question, sans rien écrire', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    expect(await screen.findByText('Où est installé Halo Infinite ?')).toBeInTheDocument()
    expect(fake.patches).toEqual([])
  })

  it('« Pas maintenant » ferme la question et laisse l’interrupteur éteint', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    fireEvent.click(await screen.findByRole('button', { name: 'Pas maintenant' }))
    await waitFor(() => expect(screen.queryByText('Où est installé Halo Infinite ?')).not.toBeInTheDocument())
    expect(fake.patches).toEqual([{ etat: 'refuse' }])
    expect(screen.getByText('Désactivé')).toBeInTheDocument()
  })

  it('choisir un jeu depuis la question active le rejeu 3D', async () => {
    const fake = serveReplay3D({ candidates: { steam: [JEU] } })
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    fireEvent.click(await screen.findByRole('button', { name: 'Steam' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Utiliser ce dossier' }))
    expect(await screen.findByText('Activé')).toBeInTheDocument()
    expect(fake.patches).toEqual([{ etat: 'actif', deploy: JEU }])
    expect(await screen.findByText('Jeu trouvé')).toBeInTheDocument()
  })

  it('désactiver enregistre l’état refusé et garde le dossier du jeu', async () => {
    const fake = serveReplay3D({ state: { etat: 'actif', deploy: JEU, jeu_trouve: true } })
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Activé')
    fireEvent.click(toggleButton())
    expect(await screen.findByText('Désactivé')).toBeInTheDocument()
    expect(fake.patches).toEqual([{ etat: 'refuse' }])
    expect(screen.getByText(JEU)).toBeInTheDocument()
  })

  it('propose la préparation des autres matchs d’une carte prête quand le rejeu 3D est actif, et l’enregistre', async () => {
    const fake = serveReplay3D({ state: { etat: 'actif', deploy: JEU, jeu_trouve: true } })
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByText("Préparer les autres matchs d'une carte prête")).toBeInTheDocument()
    expect(screen.getByText(/matchs des 30 derniers jours joués sur la même carte/)).toBeInTheDocument()
    fireEvent.click(screen.getAllByRole('button', { name: '' })[1]!)
    await waitFor(() => expect(fake.patches).toEqual([{ meme_carte_auto: false }]))
  })

  it('ne propose pas la préparation des autres matchs tant que le rejeu 3D est désactivé', async () => {
    serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    expect(screen.queryByText("Préparer les autres matchs d'une carte prête")).not.toBeInTheDocument()
  })

  it('réactiver avec un jeu encore trouvé n’ouvre pas la question', async () => {
    const fake = serveReplay3D({ state: { etat: 'refuse', deploy: JEU, jeu_trouve: true } })
    renderWithProviders(<Replay3DSection />)
    await screen.findByText('Désactivé')
    fireEvent.click(toggleButton())
    expect(await screen.findByText('Activé')).toBeInTheDocument()
    expect(fake.patches).toEqual([{ etat: 'actif' }])
    expect(screen.queryByText('Où est installé Halo Infinite ?')).not.toBeInTheDocument()
  })

  it('signale un jeu enregistré qui a disparu', async () => {
    serveReplay3D({ state: { etat: 'actif', deploy: JEU, jeu_trouve: false } })
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByText(/Dossier introuvable/)).toBeInTheDocument()
  })

  it('enregistre le dossier des fichiers 3D', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    const champ = await screen.findByLabelText('Dossier des fichiers 3D')
    fireEvent.change(champ, { target: { value: 'D:/fichiers3d' } })
    fireEvent.click(screen.getAllByRole('button', { name: 'Enregistrer' })[0]!)
    await waitFor(() => expect(fake.patches).toEqual([{ dossier: 'D:/fichiers3d' }]))
  })

  it('dit que changer de dossier ne déplace pas les fichiers déjà construits, et par quelle commande les déplacer', async () => {
    serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    const champ = await screen.findByLabelText('Dossier des fichiers 3D')
    const aide = champ.closest('div')?.parentElement?.textContent ?? ''
    expect(aide).toContain('ne déplace pas les fichiers déjà construits')
    expect(aide).toContain('ancien dossier')
    expect(aide).toContain('levelup replay3d move')
  })

  it('dit la même chose en anglais', async () => {
    act(() => useAppShellStore.setState({ locale: 'en' }))
    serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    const champ = await screen.findByLabelText('3D files folder')
    const aide = champ.closest('div')?.parentElement?.textContent ?? ''
    expect(aide).toContain('does not move the files already built')
    expect(aide).toContain('old folder')
    expect(aide).toContain('levelup replay3d move')
  })

  it('enregistre le plafond en octets, et refuse une saisie sous 1 Go', async () => {
    const fake = serveReplay3D()
    renderWithProviders(<Replay3DSection />)
    const champ = await screen.findByLabelText('Place maximale pour les fichiers 3D')
    expect(champ).toHaveValue('20')
    const enregistrer = screen.getAllByRole('button', { name: 'Enregistrer' })[1]!
    fireEvent.change(champ, { target: { value: '0,5' } })
    expect(enregistrer).toBeDisabled()
    fireEvent.change(champ, { target: { value: '12' } })
    fireEvent.click(enregistrer)
    await waitFor(() => expect(fake.patches).toEqual([{ plafond_cache: 12 * 2 ** 30 }]))
  })

  it('renvoie vers l’onglet Tâches, pour un administrateur et quand le rejeu 3D est actif', async () => {
    act(() => useAppShellStore.setState({ isAdmin: true }))
    serveReplay3D({ state: { etat: 'actif', deploy: JEU, jeu_trouve: true } })
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByRole('link', { name: /onglet Tâches/ })).toHaveAttribute('href', '/admin/tasks')
    act(() => useAppShellStore.setState({ isAdmin: false }))
    expect(screen.queryByRole('link')).not.toBeInTheDocument()
  })

  it('signale un serveur sans lecteur 3D compilé', async () => {
    serveReplay3D({ state: { scene_compilee: false } })
    renderWithProviders(<Replay3DSection />)
    expect(await screen.findByText(/lecteur 3D n'est pas inclus/)).toBeInTheDocument()
  })

  describe('fichiers 3D construits', () => {
    const GO = 2 ** 30
    const DESKTOP = {
      maps: [
        { map_key: 'carte-a' },
        { map_key: 'carte-b' },
      ],
      maps_bytes: 5 * GO,
      libraries_bytes: 2.5 * GO,
      free_bytes: 80 * GO,
    }
    const ACTIF = { etat: 'actif', deploy: JEU, jeu_trouve: true }

    it('montre la place des éléments communs, des cartes sur le plafond et l’espace libre, avec « Libérer l’espace »', async () => {
      serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      const bloc = await screen.findByTestId('replay3d-usage')
      expect(bloc).toHaveTextContent('Éléments communs (jamais supprimés)')
      expect(bloc).toHaveTextContent('2.5 Go')
      expect(bloc).toHaveTextContent('5 Go / 20 Go')
      expect(bloc).toHaveTextContent('80 Go')
      expect(screen.getByRole('button', { name: "Libérer l'espace" })).toBeInTheDocument()
      expect(screen.queryByText('Aucun fichier 3D construit pour le moment.')).not.toBeInTheDocument()
    })

    it('compte le dépôt de textures partagées dans la place sous le plafond et le montre à part', async () => {
      serveReplay3D({ state: ACTIF, desktop: { ...DESKTOP, textures_bytes: 2 * GO } })
      renderWithProviders(<Replay3DSection />)
      const bloc = await screen.findByTestId('replay3d-usage')
      expect(bloc).toHaveTextContent('Textures partagées des calques')
      expect(bloc).toHaveTextContent('2 Go')
      expect(bloc).toHaveTextContent('Place comptée pour le plafond')
      expect(bloc).toHaveTextContent('7 Go / 20 Go')
    })

    it('dit que les éléments communs attendent de la place sur le disque', async () => {
      const message = 'Place insuffisante pour préparer les éléments communs de la 3D : il manque 1,0 Go sur le disque.'
      serveReplay3D({ state: ACTIF, desktop: { libraries: { state: 'no_space', message } } })
      renderWithProviders(<Replay3DSection />)
      expect(await screen.findByTestId('replay3d-libraries-no-space')).toHaveTextContent(message)
    })

    it('dit que le serveur travaille sur son dossier par défaut quand le dossier choisi est d’une version plus récente', async () => {
      const message =
        "Le dossier des fichiers 3D choisi (D:/3d) contient des fichiers d'une version plus récente de LevelUp. Cette version travaille dans son dossier par défaut (C:/donnees/cache/replay3d) pour ne pas les reconstruire."
      serveReplay3D({ state: ACTIF, desktop: { format_notice: message } })
      renderWithProviders(<Replay3DSection />)
      const notice = await screen.findByTestId('replay3d-format-notice')
      expect(notice).toHaveTextContent(message)
      expect(notice).toHaveAttribute('role', 'status')
    })

    it('ne dit rien du format quand le dossier choisi est celui qui sert', async () => {
      serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      await screen.findByTestId('replay3d-usage')
      expect(screen.queryByTestId('replay3d-format-notice')).not.toBeInTheDocument()
    })

    it('dit le dépassement du plafond', async () => {
      serveReplay3D({ state: ACTIF, desktop: { ...DESKTOP, over_cap_bytes: 4 * GO } })
      renderWithProviders(<Replay3DSection />)
      expect(await screen.findByText(/Au-dessus du plafond : 4 Go/)).toBeInTheDocument()
    })

    it('« Libérer l’espace » appelle la purge et affiche son message', async () => {
      const fake = serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      fireEvent.click(await screen.findByRole('button', { name: "Libérer l'espace" }))
      // La question d'abord : rien n'est retiré avant la réponse.
      expect(fake.purges).toEqual([])
      fireEvent.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: "Libérer l'espace" }))
      expect(await screen.findByText('Place libérée.')).toBeInTheDocument()
      expect(fake.purges).toEqual([{}])
    })

    it('« Libérer l’espace » : annuler la question ne retire rien', async () => {
      const fake = serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      fireEvent.click(await screen.findByRole('button', { name: "Libérer l'espace" }))
      fireEvent.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: 'Annuler' }))
      expect(fake.purges).toEqual([])
      expect(screen.queryByRole('alertdialog')).not.toBeInTheDocument()
    })

    it('éléments communs seuls : la place se lit, mais aucun bouton « Libérer l’espace » (rien à retirer)', async () => {
      serveReplay3D({ state: ACTIF, desktop: { libraries_bytes: GO } })
      renderWithProviders(<Replay3DSection />)
      await screen.findByTestId('replay3d-usage')
      expect(screen.queryByRole('button', { name: "Libérer l'espace" })).not.toBeInTheDocument()
    })

    it('désactiver avec des cartes construites demande s’il faut supprimer les fichiers, sans rien écrire avant la réponse', async () => {
      const fake = serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      await screen.findByTestId('replay3d-usage')
      fireEvent.click(toggleButton())
      expect(await screen.findByText('Supprimer aussi les fichiers 3D ?')).toBeInTheDocument()
      expect(fake.patches).toEqual([])
      expect(fake.purges).toEqual([])
    })

    it('« Supprimer les fichiers » retire chaque carte puis désactive', async () => {
      const fake = serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      await screen.findByTestId('replay3d-usage')
      fireEvent.click(toggleButton())
      fireEvent.click(await screen.findByRole('button', { name: 'Supprimer les fichiers' }))
      await waitFor(() => expect(fake.patches).toEqual([{ etat: 'refuse' }]))
      expect(fake.purges).toEqual([{ map_key: 'carte-a' }, { map_key: 'carte-b' }])
    })

    it('si la suppression est refusée, ne désactive pas, garde la question ouverte et montre le refus du serveur', async () => {
      const message = 'Une préparation 3D est en cours : réessayez quand elle sera terminée.'
      const fake = serveReplay3D({
        state: ACTIF,
        desktop: DESKTOP,
        purgeRefusal: { status: 409, code: 'replay3d_busy', message },
      })
      renderWithProviders(<Replay3DSection />)
      await screen.findByTestId('replay3d-usage')
      fireEvent.click(toggleButton())
      fireEvent.click(await screen.findByRole('button', { name: 'Supprimer les fichiers' }))
      expect(await screen.findByText(message)).toBeInTheDocument()
      expect(fake.patches).toEqual([])
      expect(screen.getByText('Supprimer aussi les fichiers 3D ?')).toBeInTheDocument()
      expect(screen.getByText('Activé')).toBeInTheDocument()
      // L'utilisateur peut réessayer, garder les fichiers ou annuler.
      expect(screen.getByRole('button', { name: 'Supprimer les fichiers' })).toBeEnabled()
      expect(screen.getByRole('button', { name: 'Les garder' })).toBeEnabled()
      expect(screen.getByRole('button', { name: 'Annuler' })).toBeEnabled()
    })

    it('« Les garder » désactive sans rien supprimer', async () => {
      const fake = serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      await screen.findByTestId('replay3d-usage')
      fireEvent.click(toggleButton())
      fireEvent.click(await screen.findByRole('button', { name: 'Les garder' }))
      await waitFor(() => expect(fake.patches).toEqual([{ etat: 'refuse' }]))
      expect(fake.purges).toEqual([])
    })

    it('« Annuler » laisse le rejeu 3D activé', async () => {
      const fake = serveReplay3D({ state: ACTIF, desktop: DESKTOP })
      renderWithProviders(<Replay3DSection />)
      await screen.findByTestId('replay3d-usage')
      fireEvent.click(toggleButton())
      fireEvent.click(await screen.findByRole('button', { name: 'Annuler' }))
      await waitFor(() => expect(screen.queryByText('Supprimer aussi les fichiers 3D ?')).not.toBeInTheDocument())
      expect(fake.patches).toEqual([])
      expect(screen.getByText('Activé')).toBeInTheDocument()
    })
  })
})
