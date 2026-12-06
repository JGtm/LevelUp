/**
 * LE CONTRAT DE TEXTE DES CALQUES ET DU TIROIR — commandes de lecture, calques de la carte, objets posés, armes au sol et socles.
 * Extrait de `i18nContract.ts` (seuil de taille, CLAUDE.md n°5) ; `ReplayText` les compose par `extends`, la parité FR/EN
 * reste tenue par le typage.
 */
import type { PadEquipmentFamilyKey } from '../model/weaponPadFamilies'

export interface ReplayTextLayers {
  layerAim: string
  layerAimHint: string
  /** Libellé accessible du groupe de commandes de zoom du cadrage de la carte. */
  zoomGroup: string
  zoomIn: string
  zoomOut: string
  zoomReset: string
  /** « Tout » à 1x, sinon le facteur — cf. ReplayZoomControl. */
  zoomLevelFmt: (zoom: number) => string
  panUp: string
  panDown: string
  panLeft: string
  panRight: string
  layerZones: string
  layerZonesHint: string
  /** « Fond : Rendu / Plan » : l'image posée sous la carte (le plan n'existe que pour les fonds qui en ont un). */
  layerBackground: string
  layerBackgroundRender: string
  layerBackgroundRenderHint: string
  layerBackgroundPlan: string
  layerBackgroundPlanHint: string
  /** « Orientation » : la commande à quatre positions (0°, 90°, 180°, 270°) qui tourne la carte. */
  orientationTitle: string
  orientationHint: string
  /** Noms des joueurs sous leur marqueur (calque éteignable — un BTB à 24 joueurs). */
  /**
   * TRAÎNÉE derrière chaque marqueur (V1, retour utilisateur du 2026-08-18 : « avoir la
   * traînée en option »). ALLUMÉE par défaut : c'est elle qui dit le SENS d'un déplacement,
   * et le verdict du 16/08 sur le marqueur la comptait dans le « Parfait ».
   */
  layerTrail: string
  layerTrailHint: string
  layerShotFx: string
  layerShotFxHint: string
  layerKillFx: string
  layerKillFxHint: string
  /**
   * POSES D'ÉQUIPEMENT (schéma 10) : le calque et les
   * NOMS des familles que le calque sait dessiner. Les clés de `placementFamily` sont les
   * RÈGLES DE RENDU (`PlacementKind`), pas les familles du document : deux familles qui
   * partageraient un tracé partageraient son libellé, et une famille que le calque ne dessine
   * pas n'a besoin d'aucun nom — elle n'a pas d'infobulle.
   *
   * Les noms français des trois familles ajoutées le 2026-08-18 viennent du manifeste du titre
   * (`replay_labels.toml`, `[ability_palettes.ranks]`), la même source que le fil et les
   * fiches : « traqueur de menaces » (rang 12), « champ de réparation » (rang 23),
   * « translocateur quantique » (rang 11) dont la BALISE est l'objet posé.
   *
   * LA FAMILLE `other` N'Y FIGURE PAS : c'est le défaut du serveur, jamais dessiné. Le garde-rail
   * `placementFamily.guard.test.ts` tient cette liste alignée sur `PLACEMENT_RENDER` (calque) et sur
   * `equipmentFamilies` (Go).
   */
  layerPlacements: string
  layerPlacementsHint: string
  /**
   * OBJETS DE PUISSANCE LÂCHÉS (décision produit du 2026-08-18). La commande apparaît dès que
   * le film en porte, dans TOUS les modes — la restriction « hors Fiesta » a été levée le
   * 2026-08-20. Son libellé n'a donc toujours pas à parler de Fiesta, et pour une raison
   * désormais plus simple : le mode n'entre plus dans la règle.
   */
  layerPlacementsDropped: string
  layerPlacementsDroppedHint: string
  placementFamily: Record<'wall' | 'sensor' | 'rift' | 'shroud' | 'seeker' | 'field', string>
  /** Le nom d'un objet d'équipement dont la nature n'est pas établie (la section d'usage de l'équipement le nomme ; la carte ne le dessine pas). */
  placementUnnamedLabel: string
  /** Ligne « posé par <joueur> » de l'infobulle ; le poseur est une MESURE (proximité). */
  placementOwnerFmt: (name: string) => string
  /**
   * L'INFOBULLE D'UN OBJET LÂCHÉ : ce qu'il est, qui l'a lâché, et à quel instant du rejeu.
   *
   * `placementDroppedOwnerFmt` remplace « posé par » : le geste n'est pas le même, et écrire
   * « posé » sur un objet tombé d'un cadavre serait faux. `placementDroppedAtFmt` reçoit un
   * chronomètre déjà formaté (`m:ss`) — un INSTANT et jamais une durée écoulée.
   */
  placementDroppedLabel: string
  placementDroppedOwnerFmt: (name: string) => string
  placementDroppedAtFmt: (clock: string) => string
  /**
   * SOCLES D'ARME (schéma 11) : le calque, ses trois états, son compte à rebours et son cycle.
   *
   * LES TROIS ÉTATS NE SE VALENT PAS, et les libellés doivent le dire : « Disponible » est une
   * présence PROUVÉE, « Pris » une absence PROUVÉE, « Incertain » l'intervalle de ~20 s entre
   * les deux, que le film ne date pas. Aucun de ces libellés ne nomme un joueur : le ramasseur
   * n'est pas AFFICHÉ (`padPickups[].xuid` est publié depuis le schéma 30 ; cet écran ne
   * l'exploite pas), et aucune ligne d'écran ne doit
   * laisser croire qu'on le connaît.
   *
   * NI MÉDIANE NI ÉCARTS À L'ÉCRAN (verdict du 2026-08-18) : le cycle mesuré ne sert plus qu'à
   * DATER le compte à rebours, il ne s'affiche plus. `padCycleFmt` a donc été retiré avec sa
   * ligne d'infobulle — du texte qu'aucun écran ne rend est du code mort (CLAUDE.md n°7).
   */
  layerWeaponPads: string
  layerWeaponPadsHint: string
  /**
   * LES DRAPEAUX DE CTF (schéma 15) : le calque et son infobulle. Titre au PLURIEL — une partie
   * de capture en porte deux, et c'est leur opposition qui se lit.
   *
   * LE CAMP SE DIT « allié » / « adverse », jamais par une couleur ni un nom d'équipe : la page
   * ne connaît que le point de vue du joueur (accessibilité du rejeu), et un film dont la ligne
   * « moi » manque n'a AUCUN camp allié — d'où la troisième clé, qui ne nomme que l'objet.
   *
   * L'ÉTAT « porté, fin non datée » PORTE SA RÉSERVE DANS SON LIBELLÉ, et `flagOpenNote` la
   * développe : l'intervalle court jusqu'à la fin du film, c'est une BORNE HAUTE. Une icône
   * atténuée seule se lirait comme un effet de style.
   */
  /**
   * LES OBJECTIFS DU MODE (2026-09-18) : le calque statique du terrain de l'enjeu — collines,
   * bases, zones de capture, socles et points de livraison — et son aide, qui explique les
   * ANNEAUX et les CONTOURS d'étage (le même langage que les pions). Premier du groupe.
   */
  layerModeObjectives: string
  layerModeObjectivesHint: string
  layerFlagCarries: string
  layerFlagCarriesHint: string
  flagSide: Record<'ally' | 'enemy' | 'unknown', string>
  flagState: Record<'carried' | 'carried_open' | 'dropped' | 'home', string>
  /** Le porteur que le tableau de bord ne nomme pas — jamais un identifiant brut à l'écran. */
  flagCarrierUnknown: string
  /** Depuis combien de temps l'état courant dure (infobulle). */
  flagSinceFmt: (seconds: number) => string
  /** La réserve de `carried_open`, en toutes lettres. */
  flagOpenNote: string
  /**
   * LA JAUGE DE RETOUR d'un drapeau au sol (schéma 63), en fraction [0, 1] — c'est un
   * REMPLISSAGE, jamais un compte à rebours : le taux suit une série harmonique et la jauge se
   * vide quand plus personne n'est dans la zone.
   */
  flagReturnFmt: (progress: number) => string
  /** LA COURONNE VIP (schéma 22) : le nom du calque et sa réserve, identiques FR/EN (« VIP »). */
  layerVipCrown: string
  layerVipCrownHint: string
  /** LE PORTEUR DU CRÂNE d'Oddball (schéma 23) : le nom du calque et sa réserve. */
  layerSkullCarrier: string
  layerSkullCarrierHint: string
  /**
   * LA BOMBE d'Assaut (schéma 30) : le nom du calque et sa réserve — portée elle suit son
   * porteur, lâchée elle reste au dernier point du lâcheur jusqu'à la reprise ou l'explosion.
   */
  layerBombCarrier: string
  layerBombCarrierHint: string
  /**
   * LES ARMES AU SOL (schéma 27) : le nom du calque et sa réserve.
   *
   * LA RÉSERVE EST LE SUJET, pas un ornement : ce calque affiche des objets dont la
   * disparition n'est PAS toujours datée. La réserve doit dire, en toutes lettres, ce que
   * l'estompage veut dire — sans quoi il se lit comme un effet de style, exactement le défaut
   * que `flagOpenNote` corrige sur les portages ouverts.
   */
  layerGroundWeapons: string
  layerGroundWeaponsHint: string
  /**
   * LE FILTRE « ARMES SPÉCIALES SEULEMENT » du calque des armes au sol. Sniper, power,
   * special : ce qu'un socle distribue et qu'un adversaire a intérêt à ramasser — 17,4 % des
   * objets au sol, mais 65,3 % des reprises OBSERVÉES. Une bascule fille du calque, comme les
   * objets non identifiés des poses d'équipement : elle ne s'affiche qu'avec son calque.
   */
  layerGroundWeaponsSpecialOnly: string
  layerGroundWeaponsSpecialOnlyHint: string
  layerGroundWeaponsStarting: string
  layerGroundWeaponsStartingHint: string
  /**
   * L'INFOBULLE D'UNE ARME AU SOL (lot 6.5, 2026-09-10) : UNE LIGNE, jamais deux — même
   * mécanique que les trois calques survolables voisins (poses, socles, drapeaux). Le geste se
   * lit « <arme> · lâchée par X », puis « · reprise par Y » si un ramasseur est mesuré.
   *
   * UNE ARME `spawned` (arme de départ abandonnée, arme éjectée d'un râtelier) N'A PAS de
   * lâcheur mesuré : le canal ne le nomme JAMAIS pour cette origine (mesuré sur le parc,
   * rapport §2.2 : `dropper` connu équivaut EXACTEMENT à `origin == "dropped"`, 9 794 = 9 794
   * sur 61 films d'arène) — elle est dite « apparue », sans lâcheur inventé.
   *
   * « JOUEUR NON NOMMÉ » PLUTÔT QUE LE SILENCE : 20,9 % des lâcheurs `dropped` ne se résolvent
   * pas en joueur via `identity.bipedSlots` (mesuré, rapport §2.5) — la ligne le DIT plutôt que
   * de disparaître, ce qui laisserait croire qu'aucune arme n'est jamais lâchée par personne.
   * Même réserve, séparée, côté ramasseur (0,3 % non résolus).
   */
  groundWeaponSpawned: string
  groundWeaponDroppedByFmt: (name: string) => string
  groundWeaponDropperUnknown: string
  groundWeaponPickedByFmt: (name: string) => string
  groundWeaponPickerUnknown: string
  /**
   * LES MUNITIONS DE L'ARME LÂCHÉE (lot 6.6, 2026-09-10) — ET POURQUOI ELLES SONT DATÉES.
   *
   * Le chiffre n'est PAS celui du lâcher : les munitions ne sont pas sur l'objet (mesure du
   * lot : 0 égalité sur 1 524 comparaisons
   * pour la liste de chargeurs du record de création, 10 sur 6 477 pour le R(7) voisin). Ce
   * qui s'affiche est la dernière lecture d'inventaire du LÂCHEUR avant le lâcher, prise aux
   * images-clés, en retard de 9,0 s en médiane et de 18,0 s au neuvième décile.
   *
   * LES DEUX STRINGS PORTENT DONC LE « ≈ » ET L'ÂGE, ET C'EST NON NÉGOCIABLE : sans eux, le
   * lecteur croirait lire l'état de l'arme au moment où elle tombe — c'est-à-dire exactement
   * la fenêtre pendant laquelle le porteur a tiré. La seconde forme s'emploie quand le film
   * écrit AUSSI la réserve ; l'absence de réserve n'est pas un zéro (cf. `AmmoSlot`).
   */
  groundWeaponAmmoFmt: (mag: number, age: string) => string
  groundWeaponAmmoResFmt: (mag: number, res: number, age: string) => string
  /**
   * LA FORME EXACTE (lot 6.10, 2026-09-11) : le chargeur et la réserve LUS SUR L'OBJET, dans son
   * record de création — c'est-à-dire à l'instant même du lâcher.
   *
   * ELLE NE PORTE NI « ≈ » NI ÂGE, ET C'EST LA SEULE DIFFÉRENCE QUI COMPTE avec les deux formes
   * ci-dessus. Les leur ajouter ferait passer une mesure pour une estimation ; les leur retirer
   * à elles ferait passer une estimation pour une mesure. Les trois strings vivent donc
   * ensemble, et `groundWeaponAmmoLine` choisit sur la nature de la lecture, jamais sur le goût
   * de l'appelant.
   */
  groundWeaponAmmoExactFmt: (mag: number, res: number) => string
  /**
   * LES VÉHICULES (schéma 29) : le nom du calque et sa réserve.
   *
   * LA RÉSERVE DIT LA FIN DE VIE, et c'est le point qui trompe le plus facilement : la
   * disparition du sprite n'est PAS une destruction — le film ne date aucune destruction
   * (mesuré et réfuté, `V3_DESTRUCTION_DATEE_2026-09-02.md`). Le calque cesse de dessiner un
   * véhicule à la dernière preuve de sa présence, jamais au moment où il explose.
   */
  layerVehicles: string
  layerVehiclesHint: string
  /**
   * LE NOM D'UN SOCLE QUI NE PORTE PAS UNE ARME (schéma 17). Les clés sont les familles
   * d'équipement publiées par le document (`weaponPads[].weapon`), énumérées une par une dans
   * `weaponPadFamilies.ts` — d'où le typage : une famille ajoutée là-bas sans libellé ici ne
   * compile pas, dans AUCUNE des deux langues.
   *
   * POURQUOI CES LIBELLÉS SONT LOCAUX ET NON SERVIS PAR LE DOCUMENT : le manifeste du titre
   * (`replay_labels.toml`) ne porte, sur ses `[[equipment_objects]]`, que l'identité (famille,
   * provenance, nature) — aucun libellé bilingue, aucune icône — et aucun canal du document ne
   * transporte de libellé d'équipement au client (il n'existe pas de `equipmentLabels`). Les
   * noms des familles DESSINÉES vivent déjà ici, dans `placementFamily` : ceux-ci les
   * rejoignent, avec les mêmes mots que le jeu.
   */
  padEquipmentFamily: Record<PadEquipmentFamilyKey, string>
  /** Compte à rebours COMPACT, celui de la carte (« 12 s ») — il ne dit pas sa source. */
  padCountdownFmt: (seconds: number) => string
  /**
   * LES DEUX COMPTES À REBOURS DE L'INFOBULLE, et leur différence est la seule chose qui compte
   * (D3, 2026-08-27) : `Measured` vise la prochaine apparition VUE dans le film — le rejeu
   * connaît la suite, le chiffre est EXACT et n'a pas à porter de « ≈ » ; `Expected` vise ce que
   * le CYCLE prédit, pour le dernier trou qu'aucune apparition ne ferme, et garde sa réserve.
   *
   * DEUX CLÉS ET NON UN DRAPEAU dans une seule phrase : les deux langues n'insèrent pas la
   * réserve au même endroit, et une phrase à trous se serait figée sur l'ordre du français.
   *
   * SANS PARENTHÈSE D'EXPLICATION depuis le 2026-08-28 (« je ne veux pas de blabla dedans ») :
   * la source du chiffre tient dans le « ≈ », et l'infobulle ne porte plus que deux lignes.
   */
  padRespawnMeasuredFmt: (seconds: number) => string
  padRespawnExpectedFmt: (seconds: number) => string
  /**
   * L'INFOBULLE D'UN EMPLACEMENT DE NAISSANCE DE VEHICULE (schema 63, lot 5.8).
   *
   * QUATRE CLES POUR TROIS LIGNES, et le compte a rebours n'en fait pas partie : il est celui
   * des socles (`padRespawnMeasuredFmt` / `padRespawnExpectedFmt`), parce que c'est la MEME
   * question et la meme reserve. Un cinquieme libelle aurait fait dire deux fois la meme phrase
   * a deux endroits, avec deux traductions a tenir en phase.
   *
   * `vehicleCycleTitle` est le repli de NOM : la famille dominante est publiee en clair quand la
   * table des chassis en nomme une (`vehicleLabels[famille]`), et ce titre generique sert quand
   * l'emplacement n'a que son cycle. Jamais le nom d'une famille voisine.
   *
   * `vehicleCycleFmt` dit la mediane ET les deciles d'un coup : ce sont deux chiffres de la meme
   * mesure, et les separer en deux lignes ferait lire l'intervalle comme une seconde grandeur.
   * `vehicleCycleGapsFmt` dit sur COMBIEN de cycles la mesure repose — c'est la reserve, et elle
   * a sa place ici (une infobulle est le lieu des lectures d'analyse), pas sur la carte.
   *
   * `vehicleCycleOccupied` repond a la seule question que le survol d'un emplacement OCCUPE
   * pose : « pourquoi aucun compte ». Parce qu'un vehicule s'y trouve, et que l'horloge du jeu
   * ne repart qu'a sa destruction.
   */
  vehicleCycleTitle: string
  vehicleCycleFmt: (medianS: number, p10S: number, p90S: number) => string
  vehicleCycleGapsFmt: (gaps: number) => string
  vehicleCycleOccupied: string
  /**
   * Carte de chaleur : le calque, ce qu'il mesure, et sa légende. JAMAIS « heatmap » à
   * l'écran (règle FR sans anglicismes) — « carte de chaleur » partout.
   */
  layerHeatmap: string
  layerHeatmapHint: string
  heatmapReading: string
  heatmapMode: Record<'presence' | 'kills', string>
  heatmapModeHint: Record<'presence' | 'kills', string>
  /**
   * PORTÉE DE TEMPS de la carte de chaleur (V2, 2026-08-18) : toute la partie — la lecture
   * d'analyse d'après-match, et le défaut — ou jusqu'à l'image courante, la carte qui se
   * remplit en même temps que le rejeu.
   */
  heatmapSpanTitle: string
  heatmapSpan: Record<'match' | 'live', string>
  heatmapSpanHint: Record<'match' | 'live', string>
  /**
   * COULEUR DES POINTS des joueurs (option du tiroir, 2026-08-24) : par équipe — le défaut,
   * la couleur dit le camp (D1) — ou distincte par joueur, pour suivre quelqu'un dans la
   * mêlée. Les hints disent ce que chaque lecture garde et ce qu'elle déplace.
   */
  markerColorsTitle: string
  markerColorsMode: Record<'team' | 'player', string>
  markerColorsHint: Record<'team' | 'player', string>
  /** Extrémités de la légende : elles nomment la QUANTITÉ, le titre dit de quoi il s'agit. */
  heatLegendLow: string
  heatLegendHigh: string
  heatLegendHint: string
  /** Fiches joueur : ce qui est lu, et ce qui ne l'est pas. */
  rosterEmpty: string
  /**
   * Les deux tuiles d'une place SANS FICHE (règle des places, lot M2.4, 2026-09-23) :
   * `seatVacant` est ce qu'affiche une place que personne ne tient (Q20 — elle reste visible,
   * vide, jusqu'à l'arrivée du remplaçant ; aucun nom : un parti n'est jamais affiché) ;
   * `seatNotSpawned` ce qu'affiche, sous son nom, un occupant qui tient sa place sans être encore
   * apparu (Q21). Les deux `*Hint` sont leurs descriptions accessibles : ce que la tuile dit, pas
   * ce qu'elle montre.
   */
  seatVacant: string
  seatVacantHint: string
  seatNotSpawned: string
  seatNotSpawnedHint: string
  bridgeDiag: (named: number, total: number, collisions: number) => string
  /**
   * Libellé d'équipe (cascade `lib/halo/teamLabel.ts`, mêmes textes que la Match View). AUCUN
   * « équipe inconnue » ici : sur la page Rejeu, un camp est toujours un désignateur du film, et
   * son plancher est `teamNumberedFmt` (`resolveKnownTeamLabel`, décision du 2026-10-06).
   */
  teamLabelFmt: (name: string) => string
  teamNumberedFmt: (n: number) => string
  /** Frags / morts / assistances : deux grandeurs qui ne se confondent pas. */
  countersLive: string
  countersMatch: string
  /**
   * LE FDA du triplet affiché — le net canonique (frags + assistances/3 − morts, cf.
   * `lib/fda.ts`). Le fond coloré du triplet le dit d'un coup d'oeil ; l'infobulle le dit
   * en toutes lettres, parce qu'une couleur seule n'est pas une mesure.
   */
  fdaTooltipFmt: (counters: string, fda: string) => string
}
