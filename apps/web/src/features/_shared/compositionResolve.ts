/**
 * compositionResolve — ce que les pages qui montent `SquadCompositionPicker` hors de l'Escouade font de la
 * composition choisie : la traduire en xuids pour le serveur et en lignes du sélecteur, et proposer les
 * sessions dans son sens. Partagé par l'onglet Tactique et l'onglet Temps forts de Médias. Module pur, sans React.
 */
import type { SessionLabelEntry, SessionOption, TeammateOption } from '@/lib/api/types'

/**
 * sessionsProposees — les sessions offertes au sélecteur, DANS LE SENS DE LA
 * COMPOSITION (même mécanique que la barre de l'Escouade) : dès qu'un coéquipier
 * est choisi, on propose les sessions d'ESCOUADE ; sinon les sessions SOLO.
 *
 * ÉCART ASSUMÉ AVEC LA PAGE ESCOUADE, et il est dans le sens de la prudence : elle
 * propose les sessions de la COMPOSITION EXACTE, que seule sa requête de page sait
 * calculer (`composition_sessions`). Ici la liste vient de `/filters/resolve`, donc
 * des sessions d'escouade du joueur — et c'est le SERVEUR qui resserre ensuite sur
 * la composition (liste blanche × `coequipiers`). Une session proposée peut donc ne
 * porter aucun match de la composition ; l'inverse — masquer une session que la
 * composition a jouée — serait la faute grave, et il ne peut pas se produire.
 *
 * La forme change aussi : `/filters/resolve` rend des `SessionOption`
 * (`started_at_utc`), `SessionMultiSelect` attend des `SessionLabelEntry`
 * (`started_at`). La projection est ici, pas dans le composant partagé.
 */
export function sessionsProposees(
  options: readonly SessionOption[],
  avecComposition: boolean,
): SessionLabelEntry[] {
  return options
    .filter((o) => o.is_squad === avecComposition)
    .map((o) => ({
      label: o.label,
      started_at: o.started_at_utc,
      ended_at: o.ended_at_utc,
      match_count: o.match_count,
    }))
}


/** Résultat de la traduction gamertags → xuids de la composition. */
export interface CompositionResolue {
  /** Les xuids à envoyer, dans l'ordre de la composition. */
  xuids: string[]
  /** Les gamertags qu'on n'a pas su traduire — la requête ne doit PAS partir. */
  inconnus: string[]
}

/**
 * resoudreComposition — traduit les gamertags de la composition en xuids.
 *
 * POURQUOI UN NOM NON RÉSOLU ARRÊTE TOUT plutôt que d'être ignoré : l'ignorer
 * ÉLARGIT le périmètre (le serveur ne resserrerait plus sur ce joueur) et rendrait
 * une grille plus fournie que demandé, sans que rien ne le dise. Un filtre qu'on ne
 * sait pas appliquer se signale, il ne se retire pas tout seul.
 *
 * Le cas normal est transitoire : la liste des coéquipiers arrive de façon
 * asynchrone. Le cas durable est une URL bricolée — la page le dit alors en clair.
 */
export function resoudreComposition(
  gamertags: readonly string[],
  options: readonly TeammateOption[],
): CompositionResolue {
  const parGamertag = new Map<string, string>()
  for (const o of options) {
    if (o.xuid) parGamertag.set(o.gamertag.toLowerCase(), o.xuid)
  }
  const xuids: string[] = []
  const inconnus: string[] = []
  for (const gt of gamertags) {
    const xuid = parGamertag.get(gt.trim().toLowerCase())
    if (xuid) xuids.push(xuid)
    else inconnus.push(gt)
  }
  return { xuids, inconnus }
}

/**
 * lignesDeLaComposition — les coéquipiers choisis que l'annuaire connaît, avec leur xuid, dans
 * l'ordre de la composition : de quoi « Enregistrer la compo » depuis le sélecteur.
 */
export function lignesDeLaComposition(
  gamertags: readonly string[],
  annuaire: readonly TeammateOption[],
): TeammateOption[] {
  const parGamertag = new Map(annuaire.map((o) => [o.gamertag.toLowerCase(), o]))
  return gamertags.flatMap((gt) => parGamertag.get(gt.trim().toLowerCase()) ?? [])
}
