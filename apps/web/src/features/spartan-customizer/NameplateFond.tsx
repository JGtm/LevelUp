import { ImageDeFondCadree, type Taille } from '@/components/ui/ImageDeFondCadree'
import { RecoloredMask } from './RecoloredMask'
import type { RecolorColors } from './recolor'

/** Taille d'origine des plaques Halo 5 (les 308 fichiers de `public/titles/halo_5/spartan/nameplates/` la partagent). */
const NAMEPLATE_TAILLE_ORIGINE: Taille = { largeur: 1296, hauteur: 272 }

interface NameplateFondProps {
  titleSlug: string
  nameplateId: string
  colors: RecolorColors
}

/**
 * Plaque Spartan recolorisée en fond d'un bandeau d'identité : couche `absolute inset-0` du parent, à la
 * taille d'origine de la plaque, côtés flous quand le bandeau est plus large.
 */
export function NameplateFond({ titleSlug, nameplateId, colors }: NameplateFondProps) {
  return (
    <ImageDeFondCadree tailleOrigine={NAMEPLATE_TAILLE_ORIGINE}>
      <RecoloredMask
        src={`/titles/${titleSlug}/spartan/nameplates/${nameplateId}.webp`}
        colors={colors}
        alt=""
        className="h-full w-full object-cover"
      />
    </ImageDeFondCadree>
  )
}
