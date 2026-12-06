/**
 * RoleTimelineGrid — la grille des rôles : une ligne par joueur, une case par tranche de match, colorée au
 * jeton du rôle tenu (MVP, aucun des deux, LVP), et à droite le temps passé dans chaque rôle.
 *
 * Rendu DOM/CSS, pas ECharts (même choix que `StackedTrack`) : une colonne de totaux alignée sur chaque ligne,
 * des repères Début / Milieu / Fin au-dessus des cases, un nom accessible par case et un ordre de lignes
 * vérifiable en test. `Heatmap2DChart` ne porte ni totaux par ligne ni séparateurs de phase.
 *
 * Le composant ne connaît ni match ni joueur : il reçoit des lignes déjà calculées et des textes déjà écrits.
 * Couleur binaire, sans dégradé. Une case d'avant l'arrivée d'un joueur (`role: null`) reste vide, au fond de la
 * carte, sans nom accessible : elle ne dit rien.
 */
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'
import { ROLE_TOKENS, type RoleKey } from '@/lib/charts/roles/model'

/** Hauteur d'une ligne de joueur, en pixels. */
const ROW_HEIGHT_PX = 26

/** Colonnes : nom du joueur, cases, totaux. */
const ROW_COLUMNS = 'minmax(5rem, 7.5rem) minmax(0, 1fr) minmax(7rem, 9.5rem)'

export interface RoleTimelineGridCell {
  key: string
  /** Rôle tenu à la fin de la tranche ; `null` = le joueur n'est pas encore au classement. */
  role: RoleKey | null
  /** Repère de phase de la tranche (0 début, 1 milieu, 2 fin) : une case qui ouvre une phase porte un filet. */
  phase: number
  /** Nom accessible et infobulle de la case ; absent sur une case vide. */
  ariaLabel?: string
}

export interface RoleTimelineGridRow {
  key: string
  name: string
  isMe?: boolean
  isBot?: boolean
  cells: RoleTimelineGridCell[]
  /** Temps par rôle, déjà formatés. */
  totals: Record<RoleKey, string>
  /** Nom accessible de la colonne de totaux de la ligne. */
  totalsAriaLabel: string
}

export interface RoleTimelineGridPhase {
  key: string
  label: string
  /** Nombre de tranches de la phase ; zéro = repère non affiché. */
  count: number
}

export interface RoleTimelineGridProps {
  rows: RoleTimelineGridRow[]
  phases: RoleTimelineGridPhase[]
  /** Titre de la colonne des totaux (« MVP · LVP · aucun »). */
  totalsHeader: string
  /** Nom accessible de la grille. */
  ariaLabel: string
  /** Hauteur plancher du corps, pour que la grille et son état vide aient la même taille. */
  minHeightPx?: number
  testId?: string
}

export function RoleTimelineGrid({
  rows,
  phases,
  totalsHeader,
  ariaLabel,
  minHeightPx,
  testId = 'role-timeline-grid',
}: RoleTimelineGridProps) {
  const cellCount = rows[0]?.cells.length ?? 0
  const shownPhases = phases.filter((p) => p.count > 0)
  return (
    <div role="group" aria-label={ariaLabel} data-testid={testId} style={{ minHeight: minHeightPx }}>
      <div
        className="mb-1 grid items-end gap-x-2.5 text-xs text-muted-foreground"
        style={{ gridTemplateColumns: ROW_COLUMNS }}
        data-testid="role-grid-phases-row"
      >
        <div />
        <div
          className="grid"
          style={{ gridTemplateColumns: `repeat(${cellCount}, minmax(0, 1fr))` }}
          data-testid="role-grid-phases"
        >
          {shownPhases.map((p) => (
            <span
              key={p.key}
              className="truncate border-b border-border pb-0.5 text-center"
              style={{ gridColumn: `span ${p.count}` }}
              data-testid="role-grid-phase"
            >
              {p.label}
            </span>
          ))}
        </div>
        <div className="truncate text-right" data-testid="role-grid-totals-header">
          {totalsHeader}
        </div>
      </div>
      {rows.map((r) => (
        <div
          key={r.key}
          className="grid items-center gap-x-2.5"
          style={{ gridTemplateColumns: ROW_COLUMNS, height: ROW_HEIGHT_PX }}
          data-testid="role-grid-row"
          data-me={r.isMe ? 'true' : undefined}
          data-bot={r.isBot ? 'true' : undefined}
        >
          <div
            className={`truncate text-xs ${r.isMe ? 'font-bold' : 'font-semibold'} text-foreground`}
            title={r.name}
            data-testid="role-grid-name"
          >
            {r.name}
          </div>
          <div className="grid gap-px" style={{ gridTemplateColumns: `repeat(${r.cells.length}, minmax(0, 1fr))` }}>
            {r.cells.map((c, i) => (
              <RoleCell key={c.key} cell={c} opensPhase={i > 0 && c.phase !== r.cells[i - 1]!.phase} />
            ))}
          </div>
          <RoleTotals row={r} />
        </div>
      ))}
    </div>
  )
}

function RoleCell({ cell, opensPhase }: { cell: RoleTimelineGridCell; opensPhase: boolean }) {
  const measured = cell.role !== null
  return (
    <span
      className={`block h-5 rounded-sm ${opensPhase ? 'ml-1' : ''}`}
      style={measured ? { backgroundColor: tokenCssVar(ROLE_TOKENS[cell.role!]) } : undefined}
      role={measured ? 'img' : undefined}
      aria-label={measured ? cell.ariaLabel : undefined}
      title={measured ? cell.ariaLabel : undefined}
      data-testid="role-grid-cell"
      data-phase-start={opensPhase ? '' : undefined}
    />
  )
}

/** « 1:00 · 0:30 · 1:30 » : MVP et LVP aux jetons de leur rôle, aucun des deux en texte courant. */
function RoleTotals({ row }: { row: RoleTimelineGridRow }) {
  return (
    <div
      className="truncate text-right text-xs tabular-nums text-muted-foreground"
      aria-label={row.totalsAriaLabel}
      data-testid="role-grid-totals"
    >
      <span data-role="mvp" style={{ color: tokenCssVar(ROLE_TOKENS.mvp) }}>
        {row.totals.mvp}
      </span>
      {' · '}
      <span data-role="lvp" style={{ color: tokenCssVar(ROLE_TOKENS.lvp) }}>
        {row.totals.lvp}
      </span>
      {' · '}
      {row.totals.none}
    </div>
  )
}
