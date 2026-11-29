/**
 * MapNameCell — nom de carte + vignette décorative : sans URL ou en erreur de chargement, le nom
 * seul (cellule d'avant l'image) ; avec URL, `full` fond l'image à droite et `dense` en fait le
 * fond de la cellule sous un voile.
 */
import { describe, expect, it } from 'vitest'
import { fireEvent, render } from '@testing-library/react'

import { MAP_CELL_HOST_CLASS, MapNameCell } from './MapNameCell'

const URL_A = '/api/v1/assets/maps/halo_infinite/map-a/thumb'
const TITRE = 'Streets (complet)'

type Props = React.ComponentProps<typeof MapNameCell>

function Cellule(props: Partial<Props>) {
  return (
    <table>
      <tbody>
        <tr>
          <td className={MAP_CELL_HOST_CLASS}>
            <MapNameCell name="Streets" title={TITRE} {...props} />
          </td>
        </tr>
      </tbody>
    </table>
  )
}

function renderCell(props: Partial<Props> = {}) {
  return render(<Cellule {...props} />)
}

function voiles(container: HTMLElement) {
  return container.querySelectorAll('span[aria-hidden]')
}

function nom(container: HTMLElement) {
  return container.querySelector(`[title="${TITRE}"]`) as HTMLElement
}

describe('MapNameCell', () => {
  it('sans URL : le nom seul, avec son infobulle, sans image ni voile', () => {
    const { container } = renderCell()
    const td = container.querySelector('td') as HTMLElement
    expect(td).toHaveTextContent('Streets')
    expect(nom(container)).not.toBeNull()
    expect(td.querySelector('img')).toBeNull()
    expect(voiles(container)).toHaveLength(0)
  })

  it('URL nulle ou vide : même rendu que sans URL', () => {
    for (const thumbUrl of [null, '']) {
      const { container, unmount } = renderCell({ thumbUrl, density: 'dense' })
      expect(container.querySelector('img')).toBeNull()
      expect(voiles(container)).toHaveLength(0)
      unmount()
    }
  })

  it.each(['full', 'dense'] as const)('%s : image décorative, nom accessible inchangé', (density) => {
    const { container } = renderCell({ thumbUrl: URL_A, density })
    const img = container.querySelector('img') as HTMLImageElement
    expect(img).toHaveAttribute('src', URL_A)
    expect(img).toHaveAttribute('alt', '')
    expect(img).toHaveAttribute('aria-hidden', 'true')
    expect(img).toHaveAttribute('loading', 'lazy')
    expect(img.className).toContain('object-[center_45%]')
    expect(img.className).toContain('pointer-events-none')
    // Le texte de la cellule reste le nom : ni voile ni image n'en ajoutent.
    expect(container.querySelector('td')?.textContent).toBe('Streets')
  })

  it('full : image fondue sur la droite, nom à la couleur du thème, pas de voile', () => {
    const { container } = renderCell({ thumbUrl: URL_A, density: 'full' })
    const img = container.querySelector('img') as HTMLImageElement
    expect(img.className).toContain('map-cell-fade')
    expect(img.className).toContain('right-0')
    expect(img.className).toContain('w-[62%]')
    expect(voiles(container)).toHaveLength(0)
    expect(nom(container).className).not.toContain('text-on-scrim')
    expect(nom(container).className).toContain('relative')
  })

  it('dense : image en fond de cellule, voile 55 %, nom en texte sur voile avec ombre', () => {
    const { container } = renderCell({ thumbUrl: URL_A, density: 'dense' })
    const img = container.querySelector('img') as HTMLImageElement
    expect(img.className).toContain('inset-0')
    expect(img.className).not.toContain('map-cell-fade')
    const voile = voiles(container)[0] as HTMLElement
    expect(voile.className).toContain('bg-scrim/55')
    expect(voile.className).not.toContain('ring-')
    expect(nom(container).className).toContain('text-on-scrim')
    expect(nom(container).className).toContain('map-cell-name')
  })

  it('dense et sélectionnée : voile allégé à 40 % et liseré intérieur de la couleur de sélection', () => {
    const { container } = renderCell({ thumbUrl: URL_A, density: 'dense', selected: true })
    const voile = voiles(container)[0] as HTMLElement
    expect(voile.className).toContain('bg-scrim/40')
    expect(voile.className).toContain('ring-2')
    expect(voile.className).toContain('ring-inset')
    expect(voile.className).toContain('ring-primary')
    expect(voile.className).not.toContain('bg-scrim/55')
  })

  it("erreur de chargement : l'image et le voile disparaissent, le nom revient à sa couleur", () => {
    const { container } = renderCell({ thumbUrl: URL_A, density: 'dense' })
    fireEvent.error(container.querySelector('img') as HTMLImageElement)
    const td = container.querySelector('td') as HTMLElement
    expect(td.querySelector('img')).toBeNull()
    expect(voiles(container)).toHaveLength(0)
    expect(td).toHaveTextContent('Streets')
    expect(nom(container).className).not.toContain('text-on-scrim')
  })

  it("une nouvelle URL redonne sa chance à l'image après une erreur", () => {
    const { container, rerender } = renderCell({ thumbUrl: URL_A })
    fireEvent.error(container.querySelector('img') as HTMLImageElement)
    expect(container.querySelector('img')).toBeNull()
    rerender(<Cellule thumbUrl="/autre/thumb" />)
    expect(container.querySelector('img')).toHaveAttribute('src', '/autre/thumb')
  })

  it('densité par défaut : full', () => {
    const { container } = renderCell({ thumbUrl: URL_A })
    expect(container.querySelector('img')?.className).toContain('map-cell-fade')
  })
})
