/**
 * MapNameCell — contenu de la cellule « Carte » d'un tableau de matchs : le nom de la carte, avec
 * sa vignette quand le serveur en sert une (`map_thumb_url`).
 *
 * Deux traitements, un par famille de tableau :
 *  - `full`  : l'image occupe la partie droite de la cellule et se fond dans le fond du tableau
 *              (masque `map-cell-fade`) ; le nom garde la couleur du thème. Tableau de l'historique
 *              des synergies de l'Escouade.
 *  - `dense` : l'image est le FOND de la cellule, sous un voile sombre (`scrim`), le nom passe en
 *              `on-scrim` avec une ombre légère : un petit bandeau sombre dans les deux thèmes.
 *              Tableau de l'Explorateur et tous ses usages. Largeur et troncature de la colonne
 *              inchangées (le nom est tronqué par l'appelant). `selected` allège le voile et pose
 *              un liseré intérieur de la couleur de sélection du thème, pour que la sélection reste
 *              visible sur ce fond.
 *
 * Contrat de placement : l'image et le voile sont positionnés par rapport à la CELLULE, qui doit
 * donc porter `MAP_CELL_HOST_CLASS` (`relative`). Sans image (URL absente) ou si son chargement
 * échoue, le composant rend le nom seul, comme avant l'image : jamais de cellule vide ni d'icône
 * d'image cassée. L'image est décorative (`alt=""`) et ne change pas le nom accessible de la cellule.
 */
import { useState } from 'react'

/** Classe à poser sur la cellule `<td>` qui héberge le composant. */
export const MAP_CELL_HOST_CLASS = 'relative'

export type MapNameCellDensity = 'full' | 'dense'

interface MapNameCellProps {
  /** Libellé affiché (déjà tronqué par l'appelant si la colonne l'exige). */
  name: string
  /** Libellé complet, en infobulle. */
  title?: string
  /** Vignette servie (`map_thumb_url`) ; absente = cellule sans image. */
  thumbUrl?: string | null
  density?: MapNameCellDensity
  /** Ligne sélectionnée (traitement `dense` seulement). */
  selected?: boolean
}

const IMAGE_COMMON = 'pointer-events-none absolute object-cover object-[center_45%]'
const IMAGE_FULL = `${IMAGE_COMMON} map-cell-fade inset-y-0 right-0 h-full w-[62%] opacity-90`
const IMAGE_DENSE = `${IMAGE_COMMON} inset-0 h-full w-full`
const VEIL_BASE = 'pointer-events-none absolute inset-0'
const VEIL_DENSE = `${VEIL_BASE} bg-scrim/55`
const VEIL_DENSE_SELECTED = `${VEIL_BASE} bg-scrim/40 ring-2 ring-inset ring-primary`

export function MapNameCell({ name, title, thumbUrl, density = 'full', selected = false }: MapNameCellProps) {
  // Dernière URL dont le chargement a échoué : une nouvelle URL redonne sa chance à l'image.
  const [failedUrl, setFailedUrl] = useState<string | null>(null)
  if (!thumbUrl || failedUrl === thumbUrl) return <span title={title}>{name}</span>

  const dense = density === 'dense'
  return (
    <>
      <img
        src={thumbUrl}
        alt=""
        aria-hidden="true"
        loading="lazy"
        decoding="async"
        onError={() => setFailedUrl(thumbUrl)}
        className={dense ? IMAGE_DENSE : IMAGE_FULL}
      />
      {dense && <span aria-hidden="true" className={selected ? VEIL_DENSE_SELECTED : VEIL_DENSE} />}
      <span title={title} className={dense ? 'map-cell-name relative text-on-scrim' : 'relative'}>
        {name}
      </span>
    </>
  )
}
