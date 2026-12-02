/**
 * MatchHeaderBackdrop — le fond du bandeau d'en-tête du match : l'image de la carte, à sa taille d'origine et
 * centrée, côtés floutés quand le bandeau est plus large, sous un voile sombre. Il sert la carte d'en-tête ET la barre repliée.
 *
 * Cascade de l'image (D-6) : la grande image de présentation (`heroUrl`), à défaut ou en cas d'échec de chargement
 * la miniature (`thumbUrl`), puis plus d'image : le bandeau reste un fond uni sombre. Le bandeau est sombre dans
 * les deux thèmes (`scrim` / `on-scrim`, identiques en thème clair et sombre) : le texte posé dessus est toujours
 * clair, voir `MatchHeader.onImage.ts`.
 */
import { useState, type CSSProperties, type ReactNode, type Ref } from 'react'
import { ImageDeFondCadree } from '@/components/ui/ImageDeFondCadree'

interface MatchHeaderBackdropProps {
  /** `header.map_hero_url` : la grande image de la carte, absente si le titre n'en publie pas. */
  heroUrl?: string | null
  /** `header.map_image_url` : la miniature, qui sert de repli. */
  thumbUrl?: string | null
  className?: string
  style?: CSSProperties
  /** Élément observé pour savoir si le bandeau est encore à l'écran (`useHeaderFolded`). */
  containerRef?: Ref<HTMLDivElement>
  children: ReactNode
}

export function MatchHeaderBackdrop({ heroUrl, thumbUrl, className = '', style, containerRef, children }: MatchHeaderBackdropProps) {
  // Les adresses dont le chargement a échoué : une adresse nouvelle (autre match) repart d'un état propre.
  const [failed, setFailed] = useState<readonly string[]>([])
  const src = [heroUrl, thumbUrl].find((url): url is string => Boolean(url) && !failed.includes(url as string))

  return (
    <div ref={containerRef} className={`relative overflow-hidden bg-scrim text-on-scrim ${className}`} style={style}>
      {src && (
        <>
          <ImageDeFondCadree
            src={src}
            positionVerticale={45}
            testId="match-header-backdrop-image"
            onError={() => setFailed((previous) => [...previous, src])}
          />
          <div aria-hidden="true" className="absolute inset-0 bg-scrim/60" />
        </>
      )}
      <div className="relative h-full">{children}</div>
    </div>
  )
}
