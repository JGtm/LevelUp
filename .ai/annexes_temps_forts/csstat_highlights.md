# Temps forts de csstat : ce que LevelUp peut en reprendre

Rédigé le 2026-11-30, en lecture seule. Aucun code écrit, aucun commit.
« vérifié » = lu dans le fichier cité (chemins relatifs au dépôt csstat, sauf mention « LevelUp »).
« déduit » = raisonné sans preuve ; la vérification possible est dite.

## 1. Ce qui est supposé, et les limites

- Le dépôt csstat lu est la copie locale, dans son état du jour. (vérifié)
- **Le système éprouvé de csstat est plus simple que sa spécification.** `docs/highlights-pipeline.md`
  décrit des phases de manche, une note par élimination, une intensité continue et des bornes dynamiques,
  mais les marque « à implémenter » (`docs/highlights-pipeline.md:32-35`, vérifié). Le parseur Go ne
  contient aucun paquet de temps forts (recherche de « highlight » dans `services/parser` : aucun
  résultat, vérifié). Ce qui tourne est dans `apps/api/src/services/stats.match.service.ts:446-948`.
- Le programme Windows qui rend les clips n'est pas dans le dépôt : seules ses routes le sont. Son
  comportement interne est donc déduit des routes et des commentaires.
- **Licence.** csstat n'a aucun fichier de licence et son `package.json` porte `"private": true`
  (`package.json:4`, vérifié), sans champ `license`. Par défaut, tous les droits sont réservés. Aucun
  extrait ne se copie dans LevelUp (public, AGPL) sans accord écrit du titulaire des droits, même avec
  crédit. Les idées et les schémas ne sont pas protégés : tout ce qui suit se reprend librement, réécrit
  en Go et en React. Le crédit du principe, déjà présent dans LevelUp
  (`analysis/highlights/params.go`, commentaire de `ActValues`, vérifié), suffit.

## 2. Détection

### Ce que csstat fait réellement (vérifié, `stats.match.service.ts`)

| Sujet | csstat | Ligne |
|---|---|---|
| Unité | un temps fort par manche et par joueur, calculé à la lecture, jamais rangé | 659-893 |
| Natures | trois : multi-élimination (2 et plus), clutch, élimination seule « exotique » | 515-518 |
| Clutch | seulement si toutes les éliminations viennent après la mort du dernier coéquipier, joueur vivant, manche gagnée | 818-828 |
| Élimination seule | retenue si : à travers un mur, sans viser, à travers la fumée, aveuglé, couteau, Zeus, ou tir lointain avec une arme qui n'est pas un sniper | 565-575 |
| Note | 1 à 5 étoiles, tirées de la nature et du libellé seuls | 903-926 |
| Moment du match | un seul par match : étoiles les plus hautes, puis manche la plus tardive | 935-948 |
| Bornes | 3 s avant la première élimination, 3 s après la dernière ; fixes | 448-449 |
| Sous-segments | éliminations à plus de 8 s d'écart : le clip est coupé en sous-segments, puis recollé | 450, 542-563 |
| Plafond par joueur | aucun ; le tri se fait par filtre de libellé à l'écran | - |
| Révision | aucune | - |

Les marges ont été raccourcies d'une seconde de chaque côté après usage
(`packages/db/migrations/postgres/023_clip_ticks_shrink.sql`, vérifié).

### Ce que csstat a et que le détecteur de LevelUp n'a pas

LevelUp (lu dans `LevelUp-wt-tf-a/apps/go-api/internal/analysis/highlights/`) a déjà : l'écart rallongé
par la valeur de l'acte (`acts.go:214-231`), la coupure à la mort et au changement de manche
(`acts.go:214-217`), la fusion des moments voisins (`detect.go:75-87`), le plafond de 5 par joueur et
la révision (`params.go:10`, `Revision` ; `DefaultParams`, champ `MaxMoments`). (vérifié)

| Écart | Dans csstat | Intérêt pour Halo |
|---|---|---|
| **Sous-segments** d'un moment long | codé | Moyen. LevelUp coupe aujourd'hui un moment de plus de 20 s à sa meilleure fenêtre (`clips_instruction.md`, point 1, règle 2). Les sous-segments gardent tous les actes et retirent le temps mort. |
| **Détail des actes** dans le temps fort (arme, victime, instant) | codé (`kills_detail`, 502-508) | Fort pour l'écran. Le `Moment` de LevelUp ne porte que le nombre d'éliminations (`types.go`, champ `Kills`, vérifié) : la fiche du lot B n'a rien à montrer. |
| **Moment du match** unique | codé | Fort, coût nul : c'est le mieux noté des joueurs sélectionnés. |
| **Paliers lisibles** au lieu d'une note brute | codé (étoiles) | Moyen. LevelUp a déjà quatre paliers de signaux (`params.go:14-16`, vérifié) : les afficher, pas la note. |
| **Tir lointain écarté pour un sniper** | codé | Faible, et contredit par les votes : sniper 11 sur 12, 50 m et plus 8 sur 8 (`propositions.md`, P3 et P4, vérifié). Ne pas reprendre. |
| **Rupture sur grand déplacement** | spécification seule (§2.2 B) | Faible. Sprint, grappin et véhicules rendent le seuil instable. (déduit) |
| **Phases de manche, silence de rechargement, économie** | spécification seule | Nul. Propres à CS2. Les signaux de rythme n'ont pas séparé les votes (`propositions.md`, §4, vérifié). |
| **Marge d'avant selon la nature** (clutch plus long) | spécification seule (§4.1) | À voir à l'écran. Un acte d'objectif gagne peut-être à montrer l'approche. (déduit) |

### Comment mesurer sur la vérité terrain

- Chaque variante est une table `Params` de plus, passée au test de vérité terrain (item A.2 du plan),
  qui affiche les deux taux de D-2 : part de « bon » dans les 3 premiers, part des « bon » retrouvés.
  Une variante se garde si un taux monte sans que l'autre baisse, puis `Revision` monte. (déduit du plan,
  ligne 340 ; le test lui-même n'a pas été relu)
- Limite : les votes jugent le moment, pas ses bornes. Sous-segments et marges ne se mesurent donc pas
  sur les votes. Ils se jugent sur trois clips rendus, à l'écran. (vérifié : `propositions.md` ne vote
  aucune borne)
- Premier chiffre à sortir avant de coder les sous-segments : la part des moments du parc qui dépassent
  20 s. Sous 5 %, l'idée ne vaut pas son coût. (déduit)

## 3. Rangement et cycle de vie

| Sujet | csstat | Référence |
|---|---|---|
| Temps forts | recalculés à chaque lecture pour (match, joueur) ; rien n'est rangé | `stats.match.service.ts:659` |
| Clips | une ligne par demande : propriétaire (le joueur vu), match, manche, libellé, bornes, sous-segments, état, erreur, taille, durée | migrations `012`, `019`, `028` |
| Demandeur | colonne à part quand un coéquipier demande le clip d'un autre | `024_clip_requested_by.sql` |
| Lien clip et temps fort | par (propriétaire, manche, libellé) ; la borne de début a été retirée de la clé, car un nouveau calcul la décalait et le bouton « lire » disparaissait | `apps/web/src/components/groups/GroupHighlights.tsx:51-61` |
| Suppression | supprimer un clip = rejeter le temps fort : toutes ses versions partent, les trois fichiers sont effacés, la ligne reste comme trace, un badge « clip rejeté » s'affiche | `apps/api/src/services/clips.delete.service.ts:8-14` |
| Fichiers orphelins | balayage qui compare les noms de fichiers aux lignes, sans toucher un fichier au nom inattendu | `apps/api/src/services/clips.orphans.service.ts:10-16` |
| Purge | aucune purge automatique, aucun plafond de place | `032_clip_progress_events.sql:10-11` |

(tout vérifié)

À reprendre :

1. **Le clip garde ses propres bornes.** Une montée de révision du détecteur ne doit ni décaler ni
   invalider un clip déjà rendu. LevelUp a la révision ; il lui manque une identité de moment qui survit
   à un recalcul.
2. **Le rapprochement clip et moment tolère un décalage** : même match, même joueur, fenêtres qui se
   chevauchent. Jamais une égalité d'image. C'est la leçon directe de csstat.
3. **La trace du rejet.** Un moment écarté par le user ne revient pas comme une proposition neuve.

À ne pas reprendre : le calcul à la lecture sans révision, et l'absence de plafond de place. LevelUp
fait déjà mieux (fichier par match avec révision, D-7 ; avertissement de place, D-10 point 3).

## 4. Génération des clips et file

csstat n'utilise pas sa file de travaux pour les clips : la table des clips sert de file, et un poste
Windows la vide par des routes protégées par une clé. (vérifié, `apps/api/src/routes/clips.ts:25-37`)

| Sujet | csstat | Référence (`routes/clips.ts` sauf mention) |
|---|---|---|
| États | en attente, en cours, fait, en erreur | `012_clips.sql` |
| Prise de travail | tous les clips en attente passent « en cours » d'un coup, **groupés par match** : une ouverture de démo par match | 101-199 |
| Unicité | aucune : chaque demande ou nouvel essai crée une ligne ; l'écran ne garde que la plus récente | `MatchHighlights.tsx:214-215`, `GroupHighlights.tsx:325-327` |
| Nouvel essai | manuel ; remet « en attente » et efface la progression de l'essai d'avant | `services/admin.service.ts:340-360` |
| Rendu bloqué | remise en file à la main ; la reprise automatique sur battement manquant est restée un « à faire » | `admin.service.ts:362-380`, `031_clip_progress.sql:7-8` |
| Progression | 13 étapes nommées, envoyées aux changements d'étape ; étape courante sur la ligne, historique daté à part, diffusé en direct | 356-416, `apps/web/src/lib/clip-stages.ts:9-23` |
| Suppression en cours de rendu | l'envoi du fichier est refusé si le clip a été supprimé entre-temps | 207-212 |
| Fin | notification « clip prêt », envoyée au demandeur ; en erreur : notification et signalement | 247-261, 339-352 |
| Annulation | possible en attente seulement, pas en cours | `MatchHighlights.tsx:189-191` |
| Miniature et aperçu | une image fixe et un aperçu animé, faits par le poste de rendu | 267-322 |
| Partage | page publique sans connexion, avec les balises d'aperçu pour les messageries | 499-534, `apps/web/src/app/[locale]/clips/[id]/page.tsx:25-28` |
| Téléchargement | nom parlant : date, nature, carte, manche | `apps/web/src/lib/clipFilename.ts:4-8` |

(tout vérifié)

Ce que LevelUp doit en tirer pour C.3 :

- **Grouper par match.** La scène 3D se charge une fois, et le passage en haute définition (D-11) se
  paie une fois par match, pas par clip. (déduit ; C.1 chiffre le gain)
- **Une clé d'unicité** (match, joueur, moment) dans la file. Le plan dit déjà « doublon sans effet » ;
  csstat montre ce que coûte son absence : des lignes en double que l'écran doit trier.
- **Des étapes nommées et un battement**, avec remise en file automatique d'un rendu muet. csstat ne
  l'a jamais fini et débloque à la main.
- **Refuser le fichier d'un clip supprimé pendant son rendu**, sinon il reste un fichier orphelin.

## 5. Écran

Ce que csstat montre (vérifié) :

- **Une seule fiche de temps fort**, la même sur la page du match, dans Médias et dans les groupes. La
  fiche est visuelle ; chaque page lui passe son bouton (`components/highlights/HighlightCard.tsx:14-17`).
  Contenu : manche, nombre d'éliminations, libellé coloré par nature, étoiles, bandeau « moment du
  match », badge « clip rejeté », arme principale et « +N » (`HighlightCard.tsx:101-144`).
- **Un bouton à cinq états** : créer ; en attente, avec annulation ; en cours ; lire, avec supprimer ;
  réessayer, avec le message d'erreur en infobulle (`components/highlights/ClipButtons.tsx:56-178`).
- **Groupe** : un bloc par match, un onglet par joueur, moments du joueur choisi chargés à la demande ;
  filtres par joueur et par libellé (`GroupHighlights.tsx:126-150`, `448-449`).
- **Galerie** : aperçu animé au survol (`components/media/ClipGallery.tsx:56-97`) ; regroupement par
  match, par session de 4 h, ou à plat ; tri par date (`components/media/MediaTabs.tsx:18-27`) ; lecteur
  en carrousel qui enchaîne les clips, plein écran tenu (`components/ui/VideoModal.tsx:73-75`, `118-122`).
- **Bandeau « clips en cours »** dans Médias, relu toutes les 15 s (`components/media/InProgressMediaBanner.tsx:24-26`).
- **Page sur plusieurs matchs** : un seul appel paginé rend matchs, temps forts et clips. La version
  d'avant, un appel par match, saturait le serveur (`services/stats.match-history-highlights.service.ts:1-13`).
  Filtre dans un ordre logique, pas alphabétique (`MediaTabs.tsx:334-337`).

Limite : cette page sur plusieurs matchs est réservée aux administrateurs, « le temps de stabiliser le
contenu » (`MediaTabs.tsx:533-536`, vérifié). C'est la partie la moins éprouvée de csstat.

Propositions pour le lot B :

1. Une fiche unique de moment, réutilisée par la page du match, le panneau du lecteur 3D et la page D.
   L'action (« Voir dans le rejeu », plus tard « Créer le clip ») est passée par la page.
2. Sur la fiche : nature, instant du chrono, joueur, signaux en étiquettes, arme et victimes. Un palier
   (fort, moyen, léger) à la place de la note.
3. Un seul bandeau « moment du match » par match.
4. Repères de la barre de lecture colorés par nature ; un clip déjà rendu y a son repère (lot C).

Propositions pour le lot D :

1. Un seul appel paginé (matchs, moments, clips), défilement continu. Conforme à l'ADR 0036.
2. Un bloc par match ; dans le bloc, un onglet par joueur sélectionné, joueur actif ouvert d'abord.
3. Filtres : nature de moment (ordre des paliers), joueur, carte, mode. Regroupement par match ou par
   session, selon la règle du user sur les indicateurs multi-matchs.
4. Section « Clips » de Médias : aperçu au survol, bandeau de la file, lecteur qui enchaîne.

Écarté : les favoris et la page publique de partage. D-10 point 7 garde le clip sur le poste.

## 6. Recommandations classées

| Rang | Recommandation | Lot | Effort | Décision du user |
|---|---|---|---|---|
| 1 | Identité stable d'un moment ; le clip garde ses bornes ; rapprochement par chevauchement de fenêtres | A, C | M | non |
| 2 | Détail des actes dans le fichier de temps forts : instant, nature, arme, victime, distance | A | M | non |
| 3 | File des clips groupée par match : une scène chargée et un passage en haute définition par match | C | S | non |
| 4 | Clé d'unicité (match, joueur, moment) ; fichier refusé si le clip a été supprimé pendant le rendu | C | S | non |
| 5 | Étapes de rendu nommées, battement, remise en file automatique d'un rendu muet, notification de fin | C | M | non |
| 6 | Fiche unique de moment, bouton à cinq états, bandeau « moment du match », paliers au lieu de la note | B | S | oui, par la maquette B.1 |
| 7 | « Écarter ce moment » : rejet mémorisé et badge ; un clip créé ou écarté compte comme un vote de plus | B, C | M | oui |
| 8 | Miniature et aperçu animé au survol, faits au moment du rendu | C | S à M | oui, par la maquette C.5m |
| 9 | Page D : un appel paginé, bloc par match, onglets par joueur, filtres dans l'ordre des paliers | D | M | oui, par la maquette D.1 |
| 10 | Nom de fichier parlant pour le MP4 : date, nature, carte, instant du chrono | C | S | oui |
| 11 | Sous-segments pour un moment de plus de 20 s, à la place de la meilleure fenêtre | A, C | L | oui |
| 12 | Marge d'avant plus longue pour un acte d'objectif ou un clutch, jugée sur clips rendus | A | S | oui |

Précisions :

- **Rang 1 et 2** changent la forme du fichier : `FileSchemaVersion` et `Revision` montent
  (`service/highlights/service.go`, LevelUp, vérifié). À faire avant le lot B, qui lit ce fichier.
- **Rang 7** répond à la limite notée dans `propositions.md` : aucun vote sur des matchs neufs. Le lieu
  de rangement du rejet reste à choisir, sous les règles d'écriture des bases partagées. (déduit)
- **Rang 8** : la page de rendu tient déjà les images ; elle peut en garder une comme miniature sans
  ffmpeg. (déduit ; à vérifier en C.1)
- **Rang 11** : à ne lancer qu'après le chiffre « part des moments de plus de 20 s ».

## 7. Effet sur les décisions du plan

- **D-10 point 1** (durée) : le rang 11 offre une alternative à « garder la meilleure fenêtre de 20 s ».
  C'est le seul point où csstat propose autre chose que le plan.
- **D-6** (aucune suppression automatique) : inchangé. Le rang 7 ajoute un comportement : supprimer un
  clip rejette aussi le moment. Au user de le vouloir ou non.
- **D-7** (fichier par match) : confirmé ; les rangs 1 et 2 en changent la forme, pas le principe. Rien dans
  csstat ne contredit les autres décisions.

## En bref

- Le système éprouvé de csstat est simple : trois natures de temps fort, calculées à la lecture, bornes
  fixes. Le détecteur de LevelUp est déjà plus riche ; le gain est ailleurs.
- Le gain est dans le cycle de vie du clip et dans l'écran : identité stable du moment, file groupée par
  match, étapes de rendu, fiche unique, rejet mémorisé.
- Aucun extrait de csstat ne se copie : pas de licence, dépôt privé. Les idées se reprennent.

Décisions attendues :

- **Dire si « écarter un moment » entre dans le produit** (rang 7) : il sert aussi de vote.
- **Dire si les sous-segments remplacent la fenêtre de 20 s** (rang 11), après le chiffre du parc.
- **Valider les rangs 6, 8, 9 par les maquettes** déjà prévues (B.1, C.5m, D.1).
