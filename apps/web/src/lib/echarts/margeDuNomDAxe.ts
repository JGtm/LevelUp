type AxeY = { name?: string; nameLocation?: string; nameGap?: number; inverse?: boolean }

/** Écart par défaut d'ECharts entre le bout de l'axe et son nom. */
const NAME_GAP_PAR_DEFAUT = 15
/** Hauteur d'une ligne de nom d'axe (10 px de texte, jambages compris). */
const HAUTEUR_DU_NOM = 13

/**
 * ECharts écrit le nom d'un axe vertical au-dessus de lui, hors de la grille, sans lui faire de place : une marge
 * haute trop petite le coupe. La marge est relevée au minimum lisible ; une marge plus grande reste telle quelle.
 */
export function margeDuNomDAxe<T extends object | undefined>(option: T): T {
  if (!option) return option
  const { grid, yAxis } = option as { grid?: { top?: unknown }; yAxis?: AxeY | AxeY[] }
  if (!grid || Array.isArray(grid) || typeof grid.top !== 'number' || !yAxis) return option
  const requis = (Array.isArray(yAxis) ? yAxis : [yAxis])
    .filter((a) => a?.name && (a.nameLocation ?? 'end') === 'end' && !a.inverse)
    .map((a) => (a.nameGap ?? NAME_GAP_PAR_DEFAUT) + HAUTEUR_DU_NOM)
  const top = Math.max(grid.top, ...requis)
  return top === grid.top ? option : ({ ...option, grid: { ...grid, top } } as T)
}
