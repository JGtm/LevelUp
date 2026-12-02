/**
 * viewOverlays — QUELS CADRES LA CARTE POSE PAR-DESSUS ELLE, SELON LA VUE : une seule décision, lue par la toile.
 *
 * La commande de zoom (bas droit) et la légende de la probabilité de réapparition (bas gauche de la toile) sont des
 * cadres de la carte 2D. Quand la scène 3D est à l'écran, la toile n'est plus que sa mini-carte : ces cadres
 * recouvriraient le bas de la scène, au-dessus du compteur de munitions, et le zoom de la carte n'a plus de prise
 * (les gestes de cadrage sont éteints, cf. `useReplayView`). Les préférences de l'utilisateur ne changent pas : elles
 * reprennent leur effet au retour en 2D.
 */

/** Les cadres de la carte, affichés ou non dans la vue courante. */
export interface ViewOverlays {
  /** La commande de cadrage (− +, croix) du Standard. */
  zoomControl: boolean
  /** Le calque de la probabilité de réapparition (teinte, repères et sa légende). */
  respawnForecast: boolean
}

/** overlaysOfView : `sceneOnScreen` = la scène 3D est à l'écran (la toile est sa mini-carte). */
export function overlaysOfView(sceneOnScreen: boolean): ViewOverlays {
  return { zoomControl: !sceneOnScreen, respawnForecast: !sceneOnScreen }
}
