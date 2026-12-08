/**
 * DataUpdating — message « données en cours de mise à jour » d'une page dont la lecture a échoué
 * sur une base occupée : ton info, texte résolu dans CHAQUE langue de `config/locales.toml`.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'

import { commonManifest } from '@/lib/i18n/generated/common'
import { KNOWN_LOCALES } from '@/lib/i18n/generated/locales'
import { useAppShellStore } from '@/stores/appShellStore'

import { DataUpdating } from './data-updating'

afterEach(() => {
  useAppShellStore.setState({ locale: 'fr' })
})

describe('DataUpdating', () => {
  it('en français : titre « Données en cours de mise à jour » et mention « Nouvel essai automatique »', () => {
    useAppShellStore.setState({ locale: 'fr' })
    render(<DataUpdating />)
    const notice = screen.getByTestId('data-updating')
    expect(notice).toHaveAttribute('data-tone', 'info')
    expect(notice).toHaveAttribute('role', 'status')
    expect(notice).toHaveTextContent('Données en cours de mise à jour')
    expect(notice).toHaveTextContent('Nouvel essai automatique')
  })

  it.each(KNOWN_LOCALES)('langue %s : texte du manifeste, non vide', (locale) => {
    useAppShellStore.setState({ locale })
    render(<DataUpdating testId="n" />)
    const notice = screen.getByTestId('n')
    const titre = commonManifest['common.data_updating.title'][locale]
    const essai = commonManifest['common.data_updating.retry'][locale]
    expect(titre.length).toBeGreaterThan(0)
    expect(essai.length).toBeGreaterThan(0)
    expect(notice).toHaveTextContent(titre)
    expect(notice).toHaveTextContent(essai)
  })

  it.each([502, 504])('erreur de passerelle %i : aucune mention de nouvel essai', (status) => {
    useAppShellStore.setState({ locale: 'fr' })
    render(<DataUpdating error={{ status, code: 'x', message: 'm' }} />)
    const notice = screen.getByTestId('data-updating')
    expect(notice).toHaveTextContent('Données en cours de mise à jour')
    expect(notice).not.toHaveTextContent('Nouvel essai automatique')
  })

  it('erreur 500 ou base occupée : le nouvel essai reste annoncé', () => {
    useAppShellStore.setState({ locale: 'fr' })
    render(<DataUpdating error={{ status: 500, code: 'x', message: 'm' }} />)
    expect(screen.getByTestId('data-updating')).toHaveTextContent('Nouvel essai automatique')
  })

  it('en anglais : texte distinct du français', () => {
    useAppShellStore.setState({ locale: 'en' })
    render(<DataUpdating />)
    expect(screen.getByTestId('data-updating')).toHaveTextContent('Data update in progress')
    expect(screen.queryByText('Données en cours de mise à jour')).toBeNull()
  })
})
