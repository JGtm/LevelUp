/**
 * Auteurs de la page Médias : résolution du choix retenu (store `mediaPrefsStore`)
 * en filtre effectif.
 */

/** Valeur du filtre d'auteurs quand « aucun » est coché (le serveur ne renvoie rien). */
export const NO_AUTHORS_SENTINEL = '__no_authors_selected__'

/**
 * authorsPending — vrai tant qu'un choix retenu d'auteurs précis attend la liste des auteurs du profil :
 * la page n'interroge pas le serveur avant de pouvoir restreindre ce choix. `available === null` = liste pas
 * encore chargée ; une liste en échec arrive ici comme `[]` (le choix retombe alors sur « mes médias »).
 */
export function authorsPending(stored: string[] | null, available: string[] | null): boolean {
  if (stored === null || stored.length === 0) return false
  if (stored.length === 1 && stored[0] === NO_AUTHORS_SENTINEL) return false
  return available === null
}

/**
 * resolveAuthorSlugs — filtre d'auteurs effectif d'une visite.
 *
 *  - `stored === null` (jamais choisi) : « mes médias », donc le joueur de la page ;
 *  - `[]` : tous les auteurs ;
 *  - une liste : le choix retenu, restreint aux auteurs disponibles quand la
 *    liste est connue (`available !== null`), pour qu'un auteur choisi dans un
 *    autre profil ne s'impose pas à celui-ci. Si plus aucun auteur retenu n'est
 *    disponible, retour au défaut « mes médias » plutôt qu'à « tous ».
 *
 * « Aucun auteur » (sentinelle) est un choix explicite et passe tel quel.
 */
export function resolveAuthorSlugs(
  stored: string[] | null,
  playerSlug: string,
  available: string[] | null,
): string[] {
  if (stored === null) return [playerSlug]
  if (stored.length === 0) return []
  if (stored.length === 1 && stored[0] === NO_AUTHORS_SENTINEL) return stored
  if (available === null) return stored
  const kept = stored.filter((slug) => available.includes(slug))
  return kept.length > 0 ? kept : [playerSlug]
}
