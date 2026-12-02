/**
 * viewOverlays — CE QUE LA CARTE POSE PAR-DESSUS ELLE, SELON LA VUE : une seule décision, lue par la toile.
 *
 * La commande de zoom (bas droit) et la légende de la probabilité de réapparition (bas gauche de la toile) sont des
 * cadres de la carte 2D. Quand la scène 3D est à l'écran, la toile n'est plus que sa mini-carte : ces cadres
 * recouvriraient le bas de la scène, au-dessus du compteur de munitions, et le zoom de la carte n'a plus de prise
 * (les gestes de cadrage sont éteints, cf. `useReplayView`). Les préférences de l'utilisateur ne changent pas : elles
 * reprennent leur effet au retour en 2D.
 *
 * La même décision dit la mini-carte (son côté) et ce qu'elle impose au fil des éliminations (son décalage) : la
 * règle de place est dans `stageOverlayLayout`.
 */
import { minimapSidePx, planFeedOffsetPx } from './stageOverlayLayout'

/** Les cadres de la carte, affichés ou non dans la vue courante, et leur place. */
export interface ViewOverlays {
  /** La commande de cadrage (− +, croix) du Standard. */
  zoomControl: boolean
  /** Le calque de la probabilité de réapparition (teinte, repères et sa légende). */
  respawnForecast: boolean
  /** Le côté carré de la mini-carte en px CSS ; `null` en 2D (la toile est la carte). */
  minimapSidePx: number | null
  /** Le décalage vertical du centre du fil des éliminations (négatif = vers le haut) : 0 en 2D. */
  planFeedOffsetPx: number
}

/**
 * overlaysOfView : `sceneOnScreen` = la scène 3D est à l'écran (la toile est sa mini-carte) ; `stageHeight` = la
 * hauteur de la boîte du plan, que la mini-carte et le fil se partagent.
 */
export function overlaysOfView(sceneOnScreen: boolean, stageHeight: number): ViewOverlays {
  const side = sceneOnScreen ? minimapSidePx(stageHeight) : null
  return {
    zoomControl: !sceneOnScreen,
    respawnForecast: !sceneOnScreen,
    minimapSidePx: side,
    planFeedOffsetPx: planFeedOffsetPx(stageHeight, side),
  }
}
