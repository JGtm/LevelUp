/**
 * Ligne discrète des coéquipiers sans note ni rang : sans profil (l'administrateur lance leur
 * synchronisation, les autres lisent qu'il est seul à pouvoir le faire) ou en première synchronisation.
 */
import { beforeEach, describe, expect, it } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { server } from '@/test/setup'
import type { TeammateRow } from '@/lib/api/types'
import { todayUtc } from '@/features/_shared/historyLimit/historyLimit.logic'
import { useAppShellStore } from '@/stores/appShellStore'
import { SquadUntrackedNotice } from './SquadUntrackedNotice'

const row = (gamertag: string, xuid?: string) => ({ gamertag, xuid, encounter_count: 1 }) as TeammateRow
const TEAMMATES = [row('Alpha', '111'), row('Bravo', '222')]

function renderNotice(untracked: string[], syncing: string[] = [], teammates = TEAMMATES) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <SquadUntrackedNotice untracked={untracked} syncing={syncing} teammates={teammates} />
    </QueryClientProvider>,
  )
}

describe('SquadUntrackedNotice', () => {
  beforeEach(() => {
    useAppShellStore.setState({ locale: 'fr', isAdmin: true, currentTitleSlug: 'halo_infinite' })
  })

  it('rien : aucune ligne', () => {
    renderNotice([], [])
    expect(screen.queryByTestId('squad-untracked')).toBeNull()
  })

  it('administrateur, un joueur : phrase et bouton au singulier', () => {
    renderNotice(['Alpha'])
    expect(screen.getByText('Note et rang de Alpha : pas encore disponibles.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Synchroniser tous ses matchs' })).toBeInTheDocument()
  })

  it('administrateur, plusieurs joueurs : phrase et bouton au pluriel', () => {
    renderNotice(['Alpha', 'Bravo'])
    expect(screen.getByText('Note et rang de Alpha et Bravo : pas encore disponibles.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Synchroniser tous leurs matchs' })).toBeInTheDocument()
  })

  it('autre utilisateur : la phrase seule, sans bouton, avec la mention de l\'administrateur', () => {
    useAppShellStore.setState({ isAdmin: false })
    renderNotice(['Alpha'])
    expect(
      screen.getByText(
        "Note et rang de Alpha : pas encore disponibles. Seul l'administrateur peut synchroniser ses matchs.",
      ),
    ).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('première synchronisation en cours : phrase sans bouton', () => {
    renderNotice([], ['Alpha'])
    expect(screen.getByText('Synchronisation des matchs de Alpha en cours.')).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('anglais : textes américains, sans « track »', () => {
    useAppShellStore.setState({ locale: 'en' })
    renderNotice(['Alpha'], ['Bravo'])
    expect(screen.getByText('Rating and rank for Alpha: not available yet.')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Sync all their matches' })).toBeInTheDocument()
    expect(screen.getByText("Syncing Bravo's matches.")).toBeInTheDocument()
  })

  it('xuid inconnu : aucun bouton qui échouerait', () => {
    renderNotice(['Alpha'], [], [row('Alpha')])
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.getByText('Note et rang de Alpha : pas encore disponibles.')).toBeInTheDocument()
  })

  it('le dialogue garde son titre et son texte, au pluriel pour plusieurs joueurs', async () => {
    renderNotice(['Alpha', 'Bravo'])
    await userEvent.click(screen.getByRole('button', { name: 'Synchroniser tous leurs matchs' }))
    expect(screen.getByText('Synchroniser tous les matchs de Alpha et Bravo ?')).toBeInTheDocument()
    expect(
      screen.getByText(
        "Leurs anciens matchs sont récupérés jusqu'à la profondeur choisie, puis chaque nouveau match automatiquement.",
      ),
    ).toBeInTheDocument()
  })

  it('confirmer crée les deux profils, limités à aujourd\'hui, sans changer le joueur courant', async () => {
    const bodies: unknown[] = []
    server.use(
      http.post('*/setup/players', async ({ request }) => {
        bodies.push(await request.json())
        return HttpResponse.json({ player: {}, db_created: false, warnings: [] }, { status: 201 })
      }),
    )
    renderNotice(['Alpha', 'Bravo'])
    await userEvent.click(screen.getByRole('button', { name: 'Synchroniser tous leurs matchs' }))
    await userEvent.click(screen.getByRole('button', { name: 'Synchroniser' }))
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
    const common = {
      profile_mode: 'azure_manual',
      title_slug: 'halo_infinite',
      history_limit: { kind: 'since', since: todayUtc() },
      keep_current_player: true,
    }
    expect(bodies).toEqual([
      { gamertag: 'Alpha', xuid: '111', ...common },
      { gamertag: 'Bravo', xuid: '222', ...common },
    ])
  })

  it('un refus n\'empêche pas de synchroniser le joueur suivant', async () => {
    const asked: string[] = []
    server.use(
      http.post('*/setup/players', async ({ request }) => {
        const { gamertag } = (await request.json()) as { gamertag: string }
        asked.push(gamertag)
        return gamertag === 'Alpha'
          ? HttpResponse.json({ code: 'provisioning_disabled', message: '', retryable: false }, { status: 403 })
          : HttpResponse.json({ player: {}, db_created: false, warnings: [] }, { status: 201 })
      }),
    )
    renderNotice(['Alpha', 'Bravo'])
    await userEvent.click(screen.getByRole('button', { name: 'Synchroniser tous leurs matchs' }))
    await userEvent.click(screen.getByRole('button', { name: 'Synchroniser' }))
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
    expect(asked).toEqual(['Alpha', 'Bravo'])
  })
})
