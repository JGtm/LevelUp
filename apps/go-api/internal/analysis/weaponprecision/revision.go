// Package weaponprecision porte les règles pures de la précision par arme et de la part des têtes.
package weaponprecision

// ProjectionRev est la révision de la projection du bilan de tirs d'un document de rejeu vers les lignes de
// `match_weapon_accuracy` : ce que la projection lit (bilan par arme, touches à la tête) et la règle qui compte
// les têtes (catégorie `Headshot` seule, bornée par les touches du bilan, têtes inconnues sans touche
// catégorisée).
//
// Elle est rangée sur chaque ligne écrite (`projection_rev`) et, une fois toute la passe de rattrapage finie,
// dans le `sync_meta` partagé (`weapon_accuracy_revision`). Elle change à la main avec la règle : une valeur
// datée, jamais dérivée du code.
const ProjectionRev = "2026-12-12.1"

// SyncMetaKey est la clé du `sync_meta` partagé qui range la révision du dernier rattrapage complet.
const SyncMetaKey = "weapon_accuracy_revision"
