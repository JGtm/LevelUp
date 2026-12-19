/**
 * ImageDeFondCadree — image de fond d'un cadre qui garde toute sa largeur. L'image reste à sa taille
 * d'origine, centrée, sans jamais dépasser 100 % ; de chaque côté, une copie floutée et assombrie de la même
 * image remplit la place et les bords de l'image nette s'y fondent. Détail de la règle :
 * `imageDeFondGeometrie.ts`.
 *
 * Deux sources :
 *  - une adresse d'image (`src`) : la taille d'origine est lue au chargement, sauf si l'appelant la connaît
 *    d'avance et la passe en propriété `tailleOrigine` (elle prime alors) : un cadre à proportions fixes a sa
 *    hauteur juste dès le premier rendu, sans saut quand l'image arrive ;
 *  - un enfant canevas (`children`, par exemple `RecoloredMask`) avec sa taille d'origine en propriété
 *    `tailleOrigine`. L'enfant est rendu deux fois, net puis flou : il porte `h-full w-full object-cover`.
 *
 * Tant que l'image n'est pas chargée, ou que le cadre n'est pas mesuré, l'image remplit le cadre sans copie
 * floutée. Sans `proportions`, le composant est une couche `absolute inset-0` du parent (qui doit être
 * `relative` et `overflow-hidden`) ; avec `proportions`, il est le cadre lui-même, en flux, à ces proportions
 * jusqu'à la largeur d'origine de l'image, puis à sa hauteur d'origine.
 */
import { useLayoutEffect, useRef, useState, type CSSProperties, type ReactNode, type RefObject } from 'react'
import { observeSize } from '@/lib/layout/observeSize'
import { copieFloutee, disposerFond, masqueDeFondu, type DispositionFond, type Taille } from './imageDeFondGeometrie'

export type { Taille } from './imageDeFondGeometrie'

interface PropsCommunes {
  /** Texte alternatif de l'image nette ; vide (défaut) pour un fond décoratif, masqué aux lecteurs d'écran. */
  alt?: string
  /** Ratio largeur / hauteur d'un cadre à proportions fixes ; absent, le composant remplit son parent. */
  proportions?: number
  /** Point de l'image aligné sur le même point du cadre quand elle est rognée en hauteur, de 0 à 100 (défaut : centre). */
  positionVerticale?: number
  /** Classes de la couche ou du cadre (opacité, empilement, transition). */
  className?: string
  style?: CSSProperties
  /** `data-testid` de l'image nette. */
  testId?: string
  /** Échec de chargement de l'image nette. */
  onError?: () => void
}

type PropsImageDeFondCadree = PropsCommunes &
  (
    | { src?: string | null; children?: undefined; tailleOrigine?: Taille }
    | { children: ReactNode; tailleOrigine: Taille; src?: undefined }
  )

/** Taille du cadre, `null` tant qu'elle est inconnue (avant la première mesure, ou cadre sans dimension). */
function useTailleCadre(ref: RefObject<HTMLElement | null>): Taille | null {
  const [taille, setTaille] = useState<Taille | null>(null)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const lire = () => {
      const { clientWidth: largeur, clientHeight: hauteur } = el
      setTaille((prec) => {
        if (largeur <= 0 || hauteur <= 0) return null
        return prec?.largeur === largeur && prec.hauteur === hauteur ? prec : { largeur, hauteur }
      })
    }
    // Première mesure avant la peinture : sans elle, l'image s'afficherait un instant en repli.
    lire()
    return observeSize(el, lire)
  }, [ref])
  return taille
}

function styleImageNette(disposition: DispositionFond, positionVerticale: number): CSSProperties | undefined {
  if (disposition.genre !== 'net') return undefined
  const { taille, fondu } = disposition
  const masque = masqueDeFondu(fondu)
  return {
    width: taille.largeur,
    height: taille.hauteur,
    inset: 'auto',
    left: '50%',
    top: `${positionVerticale}%`,
    transform: `translate(-50%, -${positionVerticale}%)`,
    ...(masque && {
      maskImage: masque.image,
      WebkitMaskImage: masque.image,
      maskComposite: masque.composite,
      WebkitMaskComposite: 'source-in',
    }),
  }
}

export function ImageDeFondCadree({
  src,
  alt = '',
  tailleOrigine,
  children,
  proportions,
  positionVerticale = 50,
  className = '',
  style,
  testId,
  onError,
}: PropsImageDeFondCadree) {
  const racineRef = useRef<HTMLDivElement>(null)
  const cadre = useTailleCadre(racineRef)
  const [lue, setLue] = useState<{ src: string; taille: Taille } | null>(null)

  const origine = tailleOrigine ?? (lue !== null && lue.src === src ? lue.taille : null)
  const disposition = disposerFond(cadre, origine, proportions !== undefined)
  const decoratif = alt === ''

  const racine = proportions === undefined ? 'absolute inset-0' : 'relative w-full'
  const styleRacine: CSSProperties =
    proportions === undefined
      ? { ...style }
      : { aspectRatio: String(proportions), ...(origine && { maxHeight: origine.hauteur }), ...style }

  const imageNette = src ? (
    <img
      src={src}
      alt={alt}
      aria-hidden={decoratif ? true : undefined}
      decoding="async"
      data-testid={testId}
      className="block h-full w-full max-w-none object-cover"
      style={{ objectPosition: `center ${positionVerticale}%` }}
      onLoad={(e) => {
        const { naturalWidth: largeur, naturalHeight: hauteur } = e.currentTarget
        if (largeur > 0 && hauteur > 0) setLue({ src, taille: { largeur, hauteur } })
      }}
      onError={onError}
    />
  ) : (
    children
  )

  const styleNette = styleImageNette(disposition, positionVerticale)

  return (
    <div
      ref={racineRef}
      data-disposition={disposition.genre}
      className={`pointer-events-none ${racine} overflow-hidden ${className}`}
      style={styleRacine}
    >
      {copieFloutee(disposition) && (
        <div aria-hidden="true" data-image-de-fond="flou" className="absolute -inset-8 blur-2xl brightness-50">
          {src ? <img src={src} alt="" className="block h-full w-full max-w-none object-cover" /> : children}
        </div>
      )}
      <div
        hidden={disposition.genre === 'flou-seul'}
        className={styleNette ? 'absolute' : 'absolute inset-0'}
        style={styleNette}
      >
        {imageNette}
      </div>
    </div>
  )
}
