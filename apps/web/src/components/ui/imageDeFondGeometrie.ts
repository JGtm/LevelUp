/**
 * Géométrie d'une image de fond cadrée : à quelle taille l'image nette s'affiche dans son cadre, et où
 * commence la copie floutée.
 *
 * Règle commune : l'image garde sa taille d'origine et n'est jamais agrandie au-delà de 100 %, sauf quand
 * le cadre est plus haut qu'elle : elle grandit alors juste assez pour remplir la hauteur, sans dépasser
 * `ECHELLE_MAX_HAUTEUR`. Une image plus large que le cadre est rognée sur les côtés ; une image plus étroite
 * laisse de la place de chaque côté, que la copie floutée remplit.
 */

export interface Taille {
  largeur: number
  hauteur: number
}

/** Taille d'origine des bandeaux de pass de saison (986 × 248) : elle fixe les proportions du cadre et sa hauteur dès le premier rendu. */
export const TAILLE_BANDEAU_DE_PASS: Taille = { largeur: 986, hauteur: 248 }

/** Agrandissement maximal d'une image dans un cadre plus haut qu'elle (la bannière de joueur de Halo est agrandie de 112 %). */
export const ECHELLE_MAX_HAUTEUR = 1.15

/** Largeur maximale, en pixels, de la zone où l'image nette se fond dans la copie floutée. */
const FONDU_MAX_LARGEUR_PX = 96
/** Hauteur maximale, en pixels, de cette zone en haut et en bas de l'image. */
const FONDU_MAX_HAUTEUR_PX = 48
/** Part de la dimension de l'image que la zone de fondu occupe au plus. */
const FONDU_PART = 0.12
/** Écart sous lequel un bord de l'image est confondu avec celui du cadre (arrondis de mise en page). */
const TOLERANCE_PX = 0.5

export interface Fondu {
  /** Largeur de la zone de fondu de chaque côté de l'image nette, 0 quand l'image touche les bords du cadre. */
  lateral: number
  /** Hauteur de la zone de fondu en haut et en bas, 0 quand l'image touche les bords du cadre. */
  vertical: number
}

export type DispositionFond =
  /** Taille du cadre ou de l'image inconnue : l'image remplit le cadre, sans copie floutée. */
  | { genre: 'repli' }
  /** Source plus étroite que la moitié du cadre : la copie floutée seule, sans centre net. */
  | { genre: 'flou-seul' }
  | { genre: 'net'; taille: Taille; fondu: Fondu }

function tailleValide(t: Taille | null | undefined): t is Taille {
  return t != null && t.largeur > 0 && t.hauteur > 0 && Number.isFinite(t.largeur) && Number.isFinite(t.hauteur)
}

function zoneDeFondu(imagePx: number, cadrePx: number, plafondPx: number): number {
  return imagePx < cadrePx - TOLERANCE_PX ? Math.min(plafondPx, imagePx * FONDU_PART) : 0
}

/**
 * Échelle de l'image nette. Cadre libre : 100 %, ou davantage pour remplir la hauteur (au plus 115 %).
 * Cadre à proportions fixes : l'image suit le cadre à la baisse tant qu'il est plus étroit qu'elle (elle le
 * couvre sans rognage), et s'arrête à 100 % au-delà.
 */
function echelle(cadre: Taille, origine: Taille, proportionsFixes: boolean): number {
  if (proportionsFixes) {
    return Math.min(1, Math.max(cadre.largeur / origine.largeur, cadre.hauteur / origine.hauteur))
  }
  return Math.min(ECHELLE_MAX_HAUTEUR, Math.max(1, cadre.hauteur / origine.hauteur))
}

/**
 * @param cadre taille mesurée du cadre, `null` tant qu'elle est inconnue
 * @param origine taille d'origine de l'image, `null` tant qu'elle est inconnue (image non chargée)
 * @param proportionsFixes vrai quand le cadre garde ses proportions jusqu'à la largeur d'origine de l'image
 */
export function disposerFond(cadre: Taille | null, origine: Taille | null, proportionsFixes = false): DispositionFond {
  if (!tailleValide(cadre) || !tailleValide(origine)) return { genre: 'repli' }
  if (origine.largeur < cadre.largeur / 2) return { genre: 'flou-seul' }
  const e = echelle(cadre, origine, proportionsFixes)
  const taille = { largeur: origine.largeur * e, hauteur: origine.hauteur * e }
  return {
    genre: 'net',
    taille,
    fondu: {
      lateral: zoneDeFondu(taille.largeur, cadre.largeur, FONDU_MAX_LARGEUR_PX),
      vertical: zoneDeFondu(taille.hauteur, cadre.hauteur, FONDU_MAX_HAUTEUR_PX),
    },
  }
}

/** Vrai quand l'image nette ne couvre pas tout le cadre : la copie floutée a de la place à remplir. */
export function copieFloutee(disposition: DispositionFond): boolean {
  if (disposition.genre === 'repli') return false
  if (disposition.genre === 'flou-seul') return true
  return disposition.fondu.lateral > 0 || disposition.fondu.vertical > 0
}

/**
 * Masque en dégradé de l'image nette : opaque au centre, transparent sur ses bords qui laissent voir la
 * copie floutée. Les deux dégradés (côtés, haut et bas) se combinent par intersection. `currentcolor` ne
 * sert que d'opacité pleine : un masque lit l'alpha, jamais la teinte.
 */
export function masqueDeFondu(fondu: Fondu): { image: string; composite: string } | null {
  const couches: string[] = []
  if (fondu.lateral > 0) {
    couches.push(
      `linear-gradient(to right, transparent, currentcolor ${fondu.lateral}px, currentcolor calc(100% - ${fondu.lateral}px), transparent)`,
    )
  }
  if (fondu.vertical > 0) {
    couches.push(
      `linear-gradient(to bottom, transparent, currentcolor ${fondu.vertical}px, currentcolor calc(100% - ${fondu.vertical}px), transparent)`,
    )
  }
  return couches.length === 0 ? null : { image: couches.join(', '), composite: 'intersect' }
}
