/**
 * heatmapRowLabels : le style des étiquettes de l'axe Y de la grille canonique : lignes en gras
 * (la ligne de total d'un tableau d'armes) et ligne choisie (fond teinté, gras).
 *
 * Le fond teinté est celui du thème (`splitAreaB`, translucide) : aucune couleur nouvelle.
 */

interface LabelBase {
  color: string
  fontSize: number
}

export interface RowLabelStyle {
  /** Catégories écrites en gras. */
  bold?: readonly string[]
  /** Catégorie choisie : fond teinté et gras. */
  selected?: string
  /** Fond de la catégorie choisie (couleur déjà résolue). */
  selectedBackground: string
}

/** `rich` reprend couleur et taille de l'axe ; seuls la graisse et le fond changent. */
export function styledRowLabels(base: LabelBase, style: RowLabelStyle) {
  const gras = new Set(style.bold ?? [])
  const { color, fontSize } = base
  return {
    ...base,
    formatter: (categorie: string) => {
      if (categorie === style.selected) return `{choisie|${categorie}}`
      return gras.has(categorie) ? `{gras|${categorie}}` : categorie
    },
    rich: {
      gras: { color, fontSize, fontWeight: 'bold' },
      ...(style.selected == null
        ? {}
        : {
            choisie: {
              color,
              fontSize,
              fontWeight: 'bold',
              backgroundColor: style.selectedBackground,
              padding: [3, 6],
              borderRadius: 3,
            },
          }),
    },
  }
}
