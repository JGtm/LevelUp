/**
 * Bandeau des coéquipiers non suivis : il nomme les joueurs et ce qui manque ; l'administrateur les suit
 * d'ici sans quitter son profil, les autres lisent à qui le demander.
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
import { getSquadText } from './i18n'
import { SquadUntrackedNotice } from './SquadUntrackedNotice'

const t = getSquadText('fr').untracked
const row = (gamertag: string, xuid?: string) => ({ gamertag, xuid, encounter_count: 1 }) as TeammateRow
const TEAMMATES = [row('Alpha', '111'), row('Bravo', '222')]

function renderNotice(gamertags: string[], teammates = TEAMMATES) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <SquadUntrackedNotice gamertags={gamertags} teammates={teammates} />
    </QueryClientProvider>,
  )
}

describe('SquadUntrackedNotice', () => {
  beforeEach(() => {
    useAppShellStore.setState({ locale: 'fr', isAdmin: true, currentTitleSlug: 'halo_infinite' })
  })

  it('tous suivis : aucun bandeau', () => {
    renderNotice([])
    expect(screen.queryByTestId('squad-untracked')).toBeNull()
  })

  it('sans droit d\'administration : la marche à suivre, aucun bouton', () => {
    useAppShellStore.setState({ isAdmin: false })
    renderNotice(['Alpha'])
    expect(screen.getByText(t.title('Alpha', 1))).toBeInTheDocument()
    expect(screen.getByText(t.askAdmin)).toBeInTheDocument()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('xuid inconnu : aucun bouton qui échouerait', () => {
    renderNotice(['Alpha'], [row('Alpha')])
    expect(screen.queryByRole('button')).toBeNull()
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
    expect(screen.getByText(t.title('Alpha et Bravo', 2))).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: t.follow('', 2) }))
    await userEvent.click(screen.getByRole('button', { name: t.confirm }))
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

  it('un refus n\'empêche pas de suivre le joueur suivant', async () => {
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
    await userEvent.click(screen.getByRole('button', { name: t.follow('', 2) }))
    await userEvent.click(screen.getByRole('button', { name: t.confirm }))
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull())
    expect(asked).toEqual(['Alpha', 'Bravo'])
  })
})
