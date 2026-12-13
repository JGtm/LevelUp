// Package weaponprecision porte les règles pures de la précision par arme et de la part des têtes.
package weaponprecision

// ProjectionRev est la révision de la projection du bilan de tirs d'un document de rejeu vers les lignes de
// `match_weapon_accuracy` : ce que la projection lit (le bilan par arme `shotStats[].weapons[]`, ses tirs, ses
// touches et ses zones du corps ; plus `hits[]`) et la règle des zones (connues pour tout le match ou aucune :
// schéma 156 ou plus et au moins une zone nommée ; sinon NULL, sans repli sur l'ancienne colonne des têtes ;
// une ligne dont la somme des zones s'écarte des touches de plus de 0,05 perd ses zones).
//
// Elle est rangée sur chaque ligne écrite (`projection_rev`) et, une fois toute la passe de rattrapage finie,
// dans le `sync_meta` partagé (`weapon_accuracy_revision`). Elle change à la main avec la règle : une valeur
// datée, jamais dérivée du code.
const ProjectionRev = "2026-12-13.1"

// SyncMetaKey est la clé du `sync_meta` partagé qui range la révision du dernier rattrapage complet.
const SyncMetaKey = "weapon_accuracy_revision"
