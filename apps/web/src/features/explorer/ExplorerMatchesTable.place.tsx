/**
 * Cellule de la colonne « Placement » : la place du joueur au tableau des scores (« 3/8 ») et, quand il y en a un,
 * son titre de fin de match (MVP ou LVP).
 *
 * Largeur FIXE : deux cases, la place (chiffres à chasse fixe, alignés à droite) puis une case réservée au badge,
 * vide sans titre. Les places restent ainsi alignées d'une ligne à l'autre, avec ou sans badge. Le badge prend les
 * jetons du badge du tableau des scores (victoire pour MVP, défaite pour LVP).
 *
 * Ne pas confondre avec « En placement » (`ExplorerMatchesTable.placement.tsx`) : ce mot-là désigne la phase de
 * classement du joueur, pas sa place dans le match.
 */
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import { ROLE_TOKENS } from '@/lib/charts/roles/model'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'

import { PLACE_CELL_COLUMNS } from './ExplorerMatchesTable.logic'

interface PlaceCellProps {
  rank: number | null | undefined
  size: number | null | undefined
  role: 'mvp' | 'lvp' | null | undefined
}

export function PlaceCell({ rank, size, role }: PlaceCellProps) {
  const locale = useAppShellStore((s) => s.locale)
  const rankText = rank == null ? '-' : size != null && size > 0 ? `${rank}/${size}` : String(rank)
  return (
    <span className="inline-grid items-center gap-1" style={{ gridTemplateColumns: PLACE_CELL_COLUMNS }}>
      <span className="text-right font-mono tabular-nums" data-testid="place-cell-rank">
        {rankText}
      </span>
      <span className="flex items-center" data-testid="place-cell-badge-slot">
        {role && (
          <span
            className="rounded px-1 py-0 text-2xs font-bold uppercase tracking-wide"
            style={{
              backgroundColor: `color-mix(in oklab, ${tokenCssVar(ROLE_TOKENS[role])} 80%, transparent)`,
              color: 'var(--foreground)',
            }}
            data-testid="place-cell-badge"
          >
            {formatMessage(commonManifest, `common.roles.${role}`, locale)}
          </span>
        )}
      </span>
    </span>
  )
}
