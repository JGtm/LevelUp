/** Textes de l'aide en français (contrat : `contract.ts`). */
import type { HelpText } from './contract'

export const FR_TEXT = {
  tabs: {
    glossary: 'Glossaire & Concepts',
    releaseNotes: 'Notes de version',
  },
  page: {
    title: 'Aide',
    subtitle: 'Documentation et concepts de LevelUp',
  },
  releaseNotes: {
    loading: 'Chargement des notes de version…',
    error: 'Impossible de charger les notes de version.',
    title: 'Notes de version',
  },
  glossary: {
    title: 'Glossaire & Concepts',
    search: {
      placeholder: 'Rechercher un terme ou une définition…',
      sectionsLabel: 'Sections du glossaire',
      emptyTitle: 'Aucun résultat',
      emptyDescription:
        'Aucun terme ne correspond à ta recherche. Essaie une autre formulation.',
    },
    sections: [
      {
        title: 'Métriques de performance',
        entries: [
          {
            term: 'LUSR',
            definition:
              "Indice de compétence fondé sur TrueSkill 2 (Microsoft Research), adapté à Halo Infinite. C'est l'équivalent du CSR (rang classé officiel) pour les modes non classés : là où le CSR est attribué par Halo pour les listes de jeu compétitives, le LUSR est calculé localement par LevelUp sur tous les autres modes (arène, grande équipe, Firefight, parties personnalisées…), en appliquant la même logique TrueSkill.\n\nChaque joueur est représenté par deux nombres : sa moyenne estimée μ (talent supposé) et son incertitude σ (à quel point on est sûr de cette estimation). L'affichage public est μ − 3σ : on retire volontairement l'incertitude pour éviter de gonfler le rang d'un joueur dont on connaît mal le niveau.\n\nLe calcul est séparé par famille de listes de jeu (compétitif, arène, grande équipe, Firefight, parties personnalisées). Une famille = un état μ/σ indépendant, pour qu'une mauvaise série en social ne pollue pas le niveau classé.\n\nÀ chaque match, LevelUp calcule un score composite [0 ; 1] qui mesure la performance « objective » du joueur sur ce match, puis l'injecte dans la formule TrueSkill pour mettre à jour μ et σ. Le score composite agrège 8 mesures (voir le tableau dans la formule) avec deux particularités importantes :\n\n• Cinq de ces mesures (précision, efficacité de dégâts, exploit médailles, conversion offensive, résistance défensive) sont comparées à la moyenne glissante du joueur sur ses 50 derniers matchs — et non à une référence absolue. Le score s'ajuste donc au niveau actuel du joueur : progresser devient plus difficile à mesure que le niveau progresse.\n\n• Le niveau adverse est estimé via le ratio des « kills attendus » (mesure de niveau retournée par l'API Halo) entre les deux équipes, plafonné dans [0,5 × ; 2,0 ×] le μ du joueur. Battre une équipe plus forte fait davantage progresser qu'écraser une équipe faible.\n\nRésultats pris en compte : Victoire (poids 1,0), Égalité (0,5), Défaite (0,0). Les abandons comptent faiblement (0,15) pour ne pas pénaliser une déconnexion subie sans pour autant les ignorer totalement.\n\nDérive d'inactivité : au-delà d'une journée sans jouer dans la famille concernée, σ remonte d'1 point par jour (plafonné à 14 jours). Conséquence : le match suivant a plus d'impact sur μ (positif comme négatif), pour rattraper l'éventuelle évolution du niveau réel du joueur pendant la pause.",
            formula:
              'LUSR affiché = μ − 3σ\n\nConstantes du moteur TrueSkill :\n• μ initial : 1 500 · σ initial : 350\n• σ minimum : 60 · σ maximum : 350\n• β (variabilité par match) : 200 · τ (dynamique du talent) : 25\n• K (Elo) : 32 · probabilité d\'égalité : 0,06\n• Dérive d\'inactivité : 1 point/jour au-delà d\'1 jour, plafonné à 14 jours\n• Force adverse : μ adversaire = μ × clamp(KE_adverse / KE_équipe, 0,5 ; 2,0)\n  (KE = kills attendus, mesure de niveau renvoyée par l\'API Halo)\n• σ adversaire : 150 (constant)\n\nScore composite = Σ (composante × poids) / Σ (poids actifs), borné [0 ; 1]\nSi une composante est absente sur le match, son poids est exclu du dénominateur.\n\nTableau des 8 composantes (somme = 1,02, renormalisée automatiquement) :\n\nPoids  Composante                Calcul                              Référence\n─────  ────────────────────────  ──────────────────────────────────  ─────────────────────\n0,27   Frags vs attendus         frags / kills_expected (API)        sigmoïde autour de 1\n0,24   Morts vs attendues        deaths_expected (API) / morts       sigmoïde autour de 1\n0,16   Conversion offensive      {{HP}} × (frags + ass/3) / dégâts      moyenne 50 matchs (P80=0,83)\n0,10   Efficacité de dégâts      dégâts infligés / total dégâts      moyenne 50 matchs\n0,10   Écart de précision        précision − moyenne 50 matchs      0,5 + delta × 2, borné [0;1]\n0,06   Résistance défensive      dégâts reçus / ({{HP}} × morts)        moyenne 50 matchs (P80=1,59)\n0,05   Facteur de victoire       Victoire 1,0 · Égalité 0,5 ·        — (valeur fixe)\n                                 Défaite 0,0 · Abandon 0,15\n0,04   Exploit médailles         score d\'exploit pondéré            moyenne 50 matchs (défaut 5,0)\n\nMise à jour TrueSkill (post-calcul du composite) :\nΔμ = K × (composite − 0,5)\nΔσ ajustée selon la formule TrueSkill (atténuation v(t), w(t) avec marge d\'égalité)\npuis σ recombinée avec τ pour réinjecter une part de dynamique.\n\nFamilles de listes de jeu (états μ/σ séparés) :\nranked · ranked challenge · big_team_battle · firefight · custom · arena (défaut)',
            example:
              "Un joueur avec μ = 1 700 et σ = 80 affiche un LUSR de 1 460 (= 1 700 − 3 × 80).\n\nAprès deux semaines sans jouer, σ remonte d'environ 13 points (1 point par jour, plafonné à 14 jours) pour atteindre 93. Le LUSR affiché tombe alors à 1 421 (= 1 700 − 3 × 93) sans qu'aucun match n'ait été joué — l'incertitude grimpe parce que LevelUp ne sait plus aussi bien où se situe le joueur.\n\nLe match de retour aura plus d'impact qu'un match habituel (positif comme négatif), pour recaler μ vers son nouveau niveau réel.",
          },
          {
            term: 'Score de performance',
            definition:
              "Score relatif de 0 à 100 qui mesure la contribution du joueur sur un match par rapport à son propre historique. Calculé à partir de 13 mesures pondérées — chacune est convertie en rang percentile sur les matchs passés du joueur (sa place dans sa propre distribution).\n\nLe principe : pour chaque mesure, on regarde quelle proportion des matchs précédents affichaient une valeur inférieure ou égale à celle du match évalué. Un match où le joueur obtient son meilleur score depuis 100 parties donne un percentile proche de 100 ; un match médian donne un percentile autour de 50. Le score final est la moyenne pondérée de ces 13 percentiles, normalisée entre 0 et 100.\n\nÉvolution dans le temps — le score n'est pas figé. Pour chaque match, l'historique de référence est constitué de tous les matchs précédents du joueur (jusqu'à la veille de celui qu'on évalue). Plus le joueur joue, plus l'échantillon de comparaison s'agrandit et se précise.\n\nÉvolution avec le niveau — comme la référence est le propre historique du joueur, le score s'auto-recalibre à mesure qu'il progresse. Un match « excellent » d'il y a un an peut devenir simplement « correcte » comparée au niveau actuel : si les performances montent, le seuil pour décrocher un percentile élevé monte avec elles. Conséquence directe : un débutant en progression rapide voit ses scores stagner ou baisser même quand il joue mieux en valeur absolue, parce que sa propre distribution se déplace plus vite que ses gains. À l'inverse, un joueur expérimenté dont le niveau plafonne aura des scores plus stables.\n\nRecalcul rétroactif — chaque score affiché correspond à l'historique tel qu'il était au moment où le match a été joué. Cependant, lors d'une synchronisation avec recalcul activé (option « rafraîchir les scores de performance »), toute la série est recalculée depuis le début avec l'historique à jour. Un match passé peut donc voir son score bouger légèrement après un tel recalcul, surtout s'il se trouvait près du seuil des 10 matchs d'activation.\n\nLes mesures « inversées » (morts par minute) sont traitées dans le sens contraire : moins il y a de morts, plus le percentile est élevé. Les mesures optionnelles (précision, dégâts, médailles, etc.) ne sont prises en compte que si la donnée est disponible — leur poids est exclu du dénominateur sinon, ce qui évite de pénaliser un mode sans précision tracée.\n\nIl faut au moins 10 matchs dans l'historique pour activer le score. En dessous de ce seuil, un repli simple sur le rang percentile du seul ratio FDA est utilisé.\n\nRésistance aux robots : si des robots étaient présents dans l'équipe du joueur, un bonus correctif est appliqué après le calcul. Il dépend de l'écart de niveau estimé entre les deux équipes (delta des MMR rapporté à 30 %, plafonné à ±1). Sur une victoire le bonus vaut au minimum 0,5 point et au maximum 5 ; sur une défaite il monte jusqu'à 7. Cette correction reflète le fait qu'un robot coéquipier alourdit l'équipe — il serait injuste de pénaliser le percentile pour cela.\n\nModes à objectif (Drapeau, Bases, Colline, Oddball, VIP) : les 13 mesures donnent la note de combat, et deux mesures s'y ajoutent. L'objectif : la part de l'objectif de l'équipe prise dans le match, et l'indice d'objectif du match. Le soutien : retours, sécurisations, porteurs et retourneurs abattus, par minute et en part du soutien de l'équipe. Chacune est classée contre l'historique du joueur dans le même mode, et pèse d'autant plus que la part de l'objectif ou du soutien de l'équipe est grande, jusqu'à la moitié de la note ; la note de combat garde au moins la moitié. Celui qui porte l'objectif avec peu de frags n'est plus pénalisé pour cela, et celui qui ne fait que se battre, sans rien pour l'objectif, peut perdre quelques points. Sans données d'objectif (Halo 5, match sans statistiques d'objectif), la note est la note de combat seule.",
            formula:
              'Étape 1 — normalisation par minute pour les mesures de volume.\nÉtape 2 — calcul du rang percentile pour chaque mesure sur l\'historique du joueur.\nÉtape 3 — moyenne pondérée des percentiles :\nScore brut = Σ(percentile × poids) / Σ(poids actifs)\nÉtape 4 — bornage [0 ; 100] et arrondi à 0,1.\n\nSi une mesure optionnelle est absente, son poids n\'entre pas dans le dénominateur.\n\nTableau des 13 mesures (somme = 1,01, renormalisée automatiquement) :\n\nPoids  Mesure                          Sens       Type\n─────  ──────────────────────────────  ─────────  ──────────\n0,14   Frags par minute                normal     requise\n0,11   Efficacité de combat            normal     requise\n0,10   Morts par minute                inversé    requise\n0,10   Score personnel par minute      normal     optionnelle\n0,09   Frags / frags attendus          normal     optionnelle\n0,09   Rendement offensif              normal     optionnelle\n0,07   Morts attendues / morts         normal     optionnelle\n0,06   Dégâts par minute               normal     optionnelle\n0,06   Score d\'exploit médailles       normal     optionnelle\n0,06   Assistances par minute          normal     requise\n0,05   Résistance défensive            normal     optionnelle\n0,04   Précision                       normal     optionnelle\n0,04   Rang final vs rang attendu      normal     optionnelle\n\nSens « inversé » = moins c\'est élevé, mieux c\'est (rang percentile inversé).\n\nBonus robot coéquipier (appliqué après le calcul) :\nfacteur = ((MMR_adverse − MMR_équipe) / MMR_équipe) / 0,30, borné [−1 ; 1]\nVictoire : bonus = max(0,5 ; 3,0 + facteur × 2,0)\nDéfaite : bonus = 5,0 + facteur × 2,0\nBonus ajouté avant le bornage final.\n\nModes à objectif :\nNote = (1 − a_obj − a_sout) × combat + a_obj × objectif + a_sout × soutien\na_obj = 0,12 + 0,38 × part de l\'objectif de l\'équipe\na_sout = 0,38 × part du soutien de l\'équipe\na_obj + a_sout plafonné à 0,50 (la note de combat garde au moins la moitié)',
            example:
              "Avec 200 matchs dans l'historique, sur le match courant :\n• Frags par minute : meilleur que 78 % des matchs → percentile 78 (poids 0,14)\n• Efficacité de combat : meilleur que 65 % → percentile 65 (poids 0,11)\n• Morts par minute (inversé) : moins de morts que dans 82 % des matchs → percentile 82 (poids 0,10)\n• Précision absente sur ce mode → mesure ignorée, son poids 0,04 est retiré du dénominateur\n• … (les 9 autres mesures suivent le même calcul)\n\nMoyenne pondérée des percentiles ≈ 72 → score affiché 72/100.\nLecture : sur ces 12 mesures, la performance se situait en moyenne dans les 28 % les plus performants du propre historique du joueur.",
          },
          {
            term: 'Rendement offensif',
            definition:
              "Efficacité offensive : mesure la quantité de dégâts nécessaire pour convertir une élimination. Le coefficient {{HP}} correspond aux points de vie totaux d'un Spartan dans le titre courant et s'ajuste automatiquement selon le jeu sélectionné (sur Halo Infinite : 229 points, la vie relevée sur le compteur de dégâts du jeu).\n\nAu-dessus de 1,0 : les éliminations coûtent moins de dégâts qu'attendu (précision, tirs à la tête qui ignorent le bouclier).\nEn dessous de 1,0 : des dégâts sont gaspillés (assistances non converties, suivi insuffisant).",
            formula:
              'Rendement offensif = {{HP}} × (éliminations + assistances/3) / dégâts infligés\n\nRepère élite mondiale (jauge) : 0,90',
            example:
              "Avec le barème {{HP}} PV : beaucoup d'éliminations pour peu de dégâts donne un rendement élevé (> 1,0) ; beaucoup de dégâts pour peu d'éliminations, un rendement faible (< 1,0).\n\nExemple chiffré (Halo Infinite, 229 PV) : 10 éliminations, 6 assistances, 2 800 dégâts → 229 × (10 + 2) / 2 800 ≈ 0,98, au-dessus du repère élite (0,90).",
          },
          {
            term: 'Résistance défensive',
            definition:
              "Mesure la quantité de dégâts absorbés par mort. Repose sur le même barème : {{HP}} points de vie pour abattre un Spartan dans le titre courant (sur Halo Infinite : 229 points, la vie relevée sur le compteur de dégâts du jeu).\n\nAu-dessus de 1,0 : la mort survient après avoir encaissé plus qu'une vie de Spartan (bonne résistance, l'adversaire est obligé de vider son chargeur).\nEn dessous de 1,0 : la mort survient rapidement, souvent par surprise ou mauvais positionnement.",
            formula:
              'Résistance défensive = dégâts reçus / ({{HP}} × morts)\n\nRepère élite mondiale (jauge) : 1,65',
            example:
              "Avec le barème {{HP}} PV : encaisser plus d'une vie de Spartan avant de mourir donne une résistance > 1,0 ; mourir tôt dans les échanges, une résistance < 1,0.\n\nExemple chiffré (Halo Infinite, 229 PV) : 5 morts, 1 400 dégâts reçus → 1 400 / (229 × 5) ≈ 1,22, soit 1,22 fois la vie d'un Spartan absorbée par mort.",
          },
          {
            term: 'Profil de combat',
            definition:
              "Trois descripteurs indépendants résumant le style de jeu, calibrés sur la distribution des meilleurs joueurs mondiaux.\n\n• Offensif (conversion dégâts→élimination) : Dispersé · Irrégulier · Équilibré · Précis · Chirurgical.\n• Défensif (dégâts encaissés par mort) : Fragile · Exposé · Solide · Résistant · Inébranlable.\n• Activité (engagement absolu) : Passif · Discret · Mesuré · Actif · Agressif.\n\nL'Activité compare le rythme d'événements du joueur à celui du joueur moyen de son lobby — c'est un engagement ABSOLU, à ne pas confondre avec le Score d'engagement qui compare le joueur à sa propre norme. Les bandes Résistant/Inébranlable et Chirurgical correspondent au niveau des meilleurs mondiaux : il est normal de ne pas les atteindre. Affiché à partir de 15 matchs avec données.",
            formula:
              "Offensif (avg_oc) — bornes 0,78 / 0,81 / 0,85 / 0,90.\nDéfensif (avg_dr) — bornes 1,20 / 1,35 / 1,50 / 1,65.\nActivité — moyenne(pace_joueur / pace_lobby), bornes 0,80 / 0,92 / 1,08 / 1,25 (1,0 = au rythme du lobby).",
            example:
              "OC 0,87 → Précis · DR 1,29 → Exposé · ratio 0,99 → Mesuré : un finisseur précis qui meurt un peu vite et s'engage dans la moyenne du lobby.",
          },
          {
            term: 'FDA',
            definition:
              "Bilan net d'un match : les frags, plus un tiers des assistances, moins les morts. C'est la valeur que l'API Halo renvoie directement pour chaque match. Elle peut être négative : un joueur qui meurt plus qu'il ne produit de frags effectifs passe sous zéro. Le poids d'un tiers reflète le fait qu'aider à abattre un adversaire vaut moins que le faire soi-même : trois assistances valent un frag.\n\nSur plusieurs matchs, le FDA est la moyenne des FDA de chaque match : le net cumulé (frags + assistances / 3 − morts) divisé par le nombre de matchs. Ce n'est jamais un quotient par les morts, et il ne faut pas le confondre avec le K/D (frags / morts), qui est une autre mesure.\n\nLa lettre D vient de « Décès », mais Halo affiche le mot « Morts » dans son interface : les deux désignent la même chose. Lecture : négatif = déficitaire, de 0 à 1 = à l'équilibre, au-delà de 1 = bénéficiaire. Mesure de référence mais sensible au volume : un joueur très actif peut afficher le même FDA qu'un joueur passif. Le score de performance complète cette lecture en intégrant 12 autres mesures.",
            formula:
              "FDA d'un match = frags + assistances / 3 − morts\nFDA sur plusieurs matchs = (frags + assistances / 3 − morts) / nombre de matchs",
            example:
              '15 frags, 4 assistances, 6 morts → FDA = 15 + 4/3 − 6 ≈ 10,33\n4 frags, 3 assistances, 9 morts → FDA = 4 + 3/3 − 9 = −4,00 (sous zéro : plus de morts que de frags effectifs)\n0 frag, 0 assistance, 0 mort → FDA = 0,00\nSur les deux premiers matchs : FDA = (10,33 − 4,00) / 2 ≈ 3,17',
          },
          {
            term: "Score d'engagement",
            definition:
              "Mesure le dynamisme dans un match : écart entre l'engagement observé et l'engagement attendu, normalisé en percentile vs le propre historique du joueur. 50 = comme d'habitude. >50 = plus engagé. <50 = moins engagé.\n\nL'attendu est ancré sur le lobby : c'est la réponse HABITUELLE du joueur à un match d'intensité similaire (calme / standard / chaotique), pas sa part relative à sa seule équipe. Un joueur qui réagit mal aux matchs intenses aura donc un attendu bas dans un match intense — le trait structurel se lit sur la courbe « Joueur attendu » (basse vs l'équipe réelle), la forme du jour se lit sur l'écart réel − attendu.\n\nDistinct du Score de performance : le PerfScore mesure la qualité des actions, l'Engagement mesure leur quantité, leur régularité et l'état d'esprit. Les deux axes sont indépendants.\n\nCalcul intra-match : pour chaque instant t (échantillonné toutes les 10s, fenêtre glissante 90s), on compare le pace d'événements pondérés du joueur (objectif ×1.5, assistance ×0.5, mort ×0 — chaque affrontement compte une fois, côté acteur) au pace du lobby par joueur multiplié par le coefficient de réponse du joueur pour le bin d'intensité du match. La moyenne des écarts donne le résidu brut, normalisé en percentile vs les 200 derniers matchs du joueur dans le même mode.\n\nNiveaux de confiance (qualité de l'HISTORIQUE du percentile) : insufficient_history (<10 matchs, score nil), partial (10-29 matchs), full (≥30 matchs). Base de l'attendu (signal distinct) : bin (coef du bin, ≥10 matchs dans le bin), global (coef lobby global), cold_start (aucun historique → attendu masqué). PvE non couvert v1.",
            formula:
              "Pour chaque instant t :\n  I = mean_t pace_lobby(t)          (intensité du match)\n  b = bin(I) ∈ {calme, standard, chaotique}   (terciles de VOS intensités, par mode)\n  pace_attendu(t) = coef[bin] × pace_lobby(t)\n  écart(t) = pace_joueur(t) − pace_attendu(t)\n\nRésidu brut du match = mean_t écart(t)\nScore final = percentile(résidu brut, distribution historique 200 matchs)\n\nFenêtre glissante : 90s, échantillonnage : 10s. Ancre lobby PARTOUT (équipe/FFA unifiés).\nMin match duration : 3 minutes (sinon score = null).",
            example:
              "Sur ce match, le lobby produit en moyenne 2.9 events/min/joueur (I = 2.9) → bin chaotique. Le coefficient de réponse du joueur dans les matchs chaotiques est 0.93 (une réponse un peu moins forte quand le rythme s'emballe). Pace attendu = 0.93 × 2.9 = 2.70 events/min. Avec 2.43 events/min réalisés, l'écart sous l'attendu est de 0.27 → écart moyen négatif → vs l'historique du joueur, cela le place par exemple au P42 (sous son habitude). Note : l'attendu (2.70) n'est plus collé à l'équipe réelle (2.60) — les deux courbes ont des définitions indépendantes.",
          },
          {
            term: "Coefficient de réponse (bins d'intensité + coef lobby)",
            definition:
              "Caractérise la réponse habituelle du joueur sur la durée, ancrée sur le lobby. Médianes glissantes sur les 200 derniers matchs du joueur par catégorie de mode (PvP_ranked, PvP_unranked).\n\nBins d'intensité : les matchs du joueur sont classés en 3 terciles d'intensité (calme / standard / chaotique) selon le pace du lobby ; pour chacun, on garde la médiane de (pace du joueur / pace lobby par joueur). Un coef décroissant avec l'intensité indique une réponse moins forte aux matchs qui s'emballent ; croissant indique une montée en puissance dans le chaos.\n\nCoef lobby global : part historique du joueur dans l'action totale du lobby, toutes intensités confondues. Sert de repli quand un bin n'a pas assez d'échantillons (<10). Comparable inter-joueurs.\n\nRemplace l'ancien coef_team_share (part intra-équipe), abandonné : l'attendu n'est plus une part relative à l'équipe mais la réponse habituelle du joueur au contexte total du match.",
            formula:
              "Pour chaque bin b (tercile d'intensité) :\n  coef[b] = mediane(pace_joueur / pace_lobby_per_player) des matchs du bin\ncoef lobby global = mediane(pace_joueur / pace_lobby_per_player) sur 200 matchs\n\nBornage [0.1, 5.0]. Filtres : activité ≥ 3 (anti-AFK), pace_lobby ≥ 0.75.\nRecalculés au sync. Un bin à moins de 10 matchs retombe sur le coef lobby global.",
            example:
              "Sur les 200 derniers matchs PvP non classés d'un joueur, ses 3 bins donnent coef 0.94 (calme) / 0.96 (standard) / 0.81 (chaotique) : le rythme se maintient dans les matchs calmes/standards mais décroche un peu dans les matchs chaotiques. Chaque bin porte ~66 matchs (terciles de 198 matchs valides). Dans un match chaotique, l'attendu utilisera 0.81 × pace_lobby ; dans un match calme, 0.94 × pace_lobby.",
          },
          {
            term: 'Intensité du match',
            definition:
              "Caractéristique objective d'un match, indépendante du joueur : events/min/joueur du lobby sur la durée totale. Permet de classer les matchs entre eux (calme / standard / chaotique) et d'interpréter le score d'engagement dans son contexte.\n\nMatchs typiques :\n• Slayer 12 min équilibré : ~10-13 events/min/joueur\n• Slayer 4 min steamroll : ~8-12 (compressé)\n• Strongholds tactique : ~6-9 (longues phases calmes)\n• BTB chaotique : ~12-16",
            formula:
              'match_intensity = total_events_lobby / N_humains_lobby / durée_minutes\n\nStockée au niveau du match (1 valeur par match, ne change jamais après ingestion).',
            example:
              "Match Slayer 11:30, 8 humains au lobby, 95 events highlight (kills + deaths + assists + medals). Intensité = 95 / 8 / 11.5 = 1.03 events/min/joueur côté lobby per_player.\n\nUn match avec 14 events/min/joueur correspond à un cas chaotique (P88 vs l'historique du joueur). Un match à 6 events/min/joueur est à l'inverse calme/tactique.",
          },
          {
            term: 'Mainmise',
            definition:
              "Part de la durée du match passée EN TÊTE du score par l'équipe du joueur, avec le nombre de retournements. Un camp est en tête quand il est seul devant : à égalité, personne ne l'est, et le premier passage en tête n'est pas un retournement.\n\nLe chiffre se lit sur le score du rejeu, sur la partie réellement jouée (du coup d'envoi à la fin du match). Un mode où le score avance trop peu souvent (drapeau, colline, bombe) n'a pas de Mainmise : un tiret remplace le pourcentage, jamais zéro. Il en va de même d'un match dont le film n'a pas été lu.\n\nSur plusieurs matchs, la moyenne ne compte que les matchs qui ont un chiffre.",
            formula:
              'Mainmise = temps seul en tête / durée du match jouée\n\nRetournement = changement de meneur (une égalité suspend le meneur, elle ne le ferme pas)',
            example:
              "Sur un match de 10 minutes où l'équipe du joueur est seule en tête pendant 6 minutes et à égalité pendant 1 minute, la Mainmise vaut 60 %.",
          },
          {
            term: 'Précision par arme',
            definition:
              "Le bloc « Précision » donne, pour chaque arme, ses touches sur ses tirs. La ligne « Toutes armes » vient du compteur du jeu ; chaque arme vient du film du match. Une précision précédée de « ≈ » est estimée : le film ne permet pas de compter exactement les tirs ou les touches de cette arme.\n\nLa barre se lit de gauche à droite : un segment par zone du corps touchée (tête, torse, bassin, bras, jambes, puis « Sans zone »), dont la longueur est sa part des tirs ; la partie grise de droite correspond aux tirs manqués. Quand le film ne donne pas les zones, la barre est d'une seule couleur et « têtes — » remplace la part des têtes.\n\nSous la barre, « têtes » est la part des touches reçue par la tête. Elle compte toutes les touches à la tête, quelle que soit l'arme, qu'elles fassent plus de dégâts ou non. Ce n'est pas la même mesure que les frags à la tête comptés par Halo, qui ne retiennent que le tir qui achève.",
            formula:
              'Précision = touches / tirs\nPart des têtes = touches à la tête / touches\nSegment d’une zone = précision × part de la zone dans les touches',
            example:
              '40 tirs, 18 touches dont 6 à la tête : précision 45 %, têtes 33 % des touches, segment de la tête 15 % des tirs.',
          },
          {
            term: 'Zones touchées',
            definition:
              "La silhouette montre où vont les touches : chaque zone du corps de la cible prend une couleur selon sa part des touches, en cinq paliers (moins de 10 %, 10 à 20 %, 20 à 30 %, 30 à 40 %, 40 % et plus). La vue est de face : la droite de la cible est à gauche de l'écran. Choisir une arme dans le bloc « Précision » affiche ses zones.\n\nLes touches dont le film ne donne pas la zone, souvent celles des explosions, sont comptées à part sous « Sans zone ». Les zones viennent du film : un match dont le rejeu est plus ancien que leur lecture a des zones inconnues. Sur une période qui mêle les deux, les parts se calculent sur les seuls matchs aux zones connues.\n\nDans Tendances, la grille « Zones touchées » suit ces parts mois par mois, puis par horizon, pour l'arme choisie.",
          },
        ],
      },
      {
        title: 'Profil de participation',
        entries: [
          {
            term: 'Impact',
            definition:
              'Rendement offensif normalisé sur les matchs partagés avec l\'escouade. Mesure l\'efficacité offensive : combien de dégâts sont nécessaires pour convertir une élimination. Le coefficient {{HP}} correspond aux points de vie totaux d\'un Spartan dans le titre courant (sur Halo Infinite : 229 points, la vie relevée sur le compteur de dégâts du jeu). Au-dessus de 0,90 (repère élite) : conversion efficace. En dessous : dégâts gaspillés ou assistances non conclues.',
            formula: 'Impact = {{HP}} × (frags + assists/3) / dégâts infligés\nRepère élite mondiale : 0,90',
            example: 'Exemple chiffré (Halo Infinite, 229 PV) : 10 frags, 6 assists, 2 800 dégâts → 229 × 12 / 2 800 ≈ 0,98, au-dessus du repère.',
          },
          {
            term: 'Combat',
            definition:
              'Efficacité de combat sur les matchs partagés : récompense les frags de qualité (tirs à la tête, frags parfaits) et la précision du joueur. Les tirs à la tête et frags parfaits valent chacun la moitié d\'un frag normal, puis l\'ensemble est multiplié par un facteur de précision.',
            formula: 'Combat = (frags + ½ tirs à la tête + ½ frags parfaits) × (1 + précision × 0,4)',
            example: '8 frags, 4 HS, 1 FK, précision 0,45 → (8 + 2 + 0,5) × 1,18 ≈ 12,4.',
          },
          {
            term: 'Survie',
            definition:
              'Résistance défensive normalisée sur les matchs partagés. Mesure la capacité à encaisser des dégâts avant de mourir. Repose sur le même barème que l\'Impact : {{HP}} points de vie pour abattre un Spartan dans le titre courant (229 sur Halo Infinite). Au-dessus de 1,65 (repère élite) : plus d\'une vie complète est encaissée. En dessous de 1,0 : la mort survient tôt dans les engagements.',
            formula: 'Survie = dégâts reçus / ({{HP}} × morts)\nRepère élite mondiale : 1,65',
            example: '5 morts, 1 800 dégâts reçus → 1 800 / 1 125 ≈ 1,60 : proche du repère élite (1,65).',
          },
          {
            term: 'Support',
            definition:
              'Contribution aux assistances sur les matchs partagés. Chaque assistance est pondérée par 50 — même poids que Halo attribue aux assists dans le score personnel — ce qui permet de comparer la contribution Support à la contribution en frags sur une échelle commune.',
            formula: 'Support = assists × 50',
            example: '12 assists → Support = 600.',
          },
          {
            term: 'Score',
            definition:
              'Score personnel résiduel après déduction de la contribution directe en frags et assists. Capture la valeur ajoutée via les médailles, les séries et les actions de mode de jeu (défenses de point, captures bonus, etc.) qui ne sont pas comptabilisées dans les autres axes.',
            formula: 'Score = score personnel − (frags × 100) − (assists × 50) − score objectif, ≥ 0',
            example: 'Score personnel 2 400, 8 frags, 4 assists, 200 pts objectif → 2 400 − 800 − 200 − 200 = 1 200.',
          },
          {
            term: 'Objectif',
            definition:
              'Participation à l\'objectif DE CHAQUE MATCH : la part que le joueur prend de l\'objectif de son équipe, prise et soutien compris (captures, prises, retours, sécurisations, passes de capture, frags de porteurs comptés pour moitié…). Seuls les matchs à objectif comptent (Drapeau, Zones, Roi de la colline, Oddball, Stockage, Extraction, VIP) : les matchs Assassin ne diluent pas la valeur, et l\'axe disparaît si aucun match à objectif n\'est dans le champ. La note ne compare à aucun historique et ne dépend pas du temps de port : un joueur qui escorte, retourne ou abat les porteurs est mesuré sur son soutien. Sur plusieurs matchs, c\'est la moyenne des notes des matchs. Un match que le joueur n\'a pas terminé n\'entre pas dans la moyenne. Sur le radar de l\'Escouade, l\'axe n\'apparaît que si chaque joueur sélectionné a une note mesurée ; sinon il est masqué pour tous, jamais affiché à 0.',
            formula:
              'Note du match = 100 × min(1 ; part × N / 2), part = la plus haute de sa part de l\'objectif et de sa part du soutien dans son équipe, N = joueurs de l\'équipe\nValeur de l\'axe = moyenne des notes des matchs à objectif',
            example:
              'Équipe de 4 : une part équitable (25 %) vaut 50/100, le double (50 %) ou plus vaut 100/100. Sans aucune action d\'objectif dans l\'équipe, la note est de 0.',
          },
        ],
      },
      {
        title: 'Badges narratifs de match',
        entries: [
          {
            term: 'Comment les badges sont calculés',
            definition:
              "Les badges sont déterminés à partir de la courbe de score reconstruite match par match, en analysant l'évolution du score élimination après élimination. Seules les Victoires et Défaites reçoivent un badge (Égalités et abandons sont exclus).\n\nLes matchs avec des robots coéquipiers peuvent être exclus selon les préférences définies. La sensibilité par défaut est « standard » : seuil d'avance fixé à 40 % et seuil de retournement à 35 %.",
            formula:
              "Seuils (sensibilité standard) :\n• Seuil d'avance = score_final_max × 0,40\n• Seuil de retournement = score_final_max × 0,35\n\nPriorité de détection :\n1. Contre-Remontada (priorité maximale)\n2. Remontada\n3. Débandade\n4. Domination\n5. Humiliation",
            example:
              "Partie finale 50–32 (score_final_max = 50) :\nSeuil d'avance = 50 × 0,40 = 20 éliminations d'écart\nSeuil de retournement = 50 × 0,35 = 17,5 éliminations d'écart avant qu'un retournement soit reconnu",
          },
          {
            term: 'Domination',
            definition:
              "Victoire dans laquelle l'équipe a maintenu une avance importante et constante tout au long du match, sans jamais être réellement menacée. Badge de maîtrise totale.",
            formula:
              "Conditions : Victoire + avance maximale du joueur ≥ seuil d'avance\n(et aucun retournement ≥ seuil de retournement)",
            example:
              "Score final 50–28. L'équipe a toujours mené d'au moins 20 éliminations → Domination. Si à un moment l'adversaire avait remonté à 5 éliminations d'écart, c'est trop peu pour déclencher un autre badge.",
          },
          {
            term: 'Humiliation',
            definition:
              "Défaite dans laquelle l'adversaire a maintenu une avance écrasante du début à la fin. L'équipe n'a jamais vraiment été en position de renverser la tendance.",
            formula:
              "Conditions : Défaite + avance maximale adverse ≥ seuil d'avance\n(et aucun retournement ≥ seuil de retournement)",
            example:
              "Score final 32–50. L'adversaire a toujours mené de 20 éliminations ou plus → Humiliation.",
          },
          {
            term: 'Remontada',
            definition:
              "Victoire arrachée après avoir été nettement menée. L'équipe était en position défavorable (retard ≥ seuil) à un moment du match avant de renverser la situation et de l'emporter.",
            formula:
              "Conditions : Victoire + l'adversaire avait une avance ≥ seuil de retournement avant la fin du match",
            example:
              "Score final 50–45. À mi-match l'équipe était en retard de 18 éliminations. Elle a renversé la tendance → Remontada.",
          },
          {
            term: 'Débandade',
            definition:
              "Défaite après avoir été en position de force. L'équipe menait nettement à un moment du match avant de s'effondrer et de perdre.",
            formula:
              'Conditions : Défaite + l\'équipe avait une avance ≥ seuil de retournement avant la fin du match',
            example:
              "Score final 45–50. À mi-match l'équipe menait de 18 éliminations. L'adversaire a rattrapé → Débandade.",
          },
          {
            term: 'Contre-Remontada',
            definition:
              "Le badge le plus rare : victoire après un double retournement. L'équipe a d'abord mené, puis a été rattrapée et dépassée, avant de reprendre l'avantage et de gagner.\n\nLes deux équipes ont eu une avance significative à un moment du match.",
            formula:
              "Conditions : Victoire + l'équipe avait une avance ≥ seuil de retournement à un moment\n+ l'adversaire avait aussi une avance ≥ seuil de retournement à un autre moment\n(priorité maximale — détectée avant Remontada)",
            example:
              "L'équipe menait de 20 éliminations en première moitié. L'adversaire est remonté et l'a dépassée de 18. Elle est repartie et a gagné 50–47 → Contre-Remontada.",
          },
        ],
      },
      {
        title: 'Données et synchronisation',
        entries: [
          {
            term: 'Synchronisation',
            definition:
              "Processus de récupération des matchs depuis l'interface Halo Waypoint et d'écriture dans la base DuckDB locale. Quand l'historique d'un joueur est complet, seuls les nouveaux matchs sont récupérés. Tant qu'il ne l'est pas, chaque synchronisation automatique rattrape jusqu'à 200 matchs plus anciens, une passe toutes les 10 minutes, jusqu'à ce que tout l'historique soit enregistré. Les parties personnalisées ne sont pas synchronisées.\n\nTrois déclencheurs coexistent :\n\n• Synchronisation manuelle — déclenchée par le bouton « Synchroniser maintenant » dans Paramètres › Données & Médias. Elle lance tout de suite la même synchronisation que l'automatique, rattrapage de l'historique compris.\n\n• Synchronisation planifiée — un ordonnanceur interne déclenche une synchronisation incrémentale à intervalle fixe, toutes les 6 heures par défaut. Tant que l'historique d'un joueur n'est pas complet, une passe a lieu toutes les 10 minutes. Activée par défaut sur l'application Windows ; son réglage n'est pas proposé aux joueurs et relève de l'administrateur du site hébergé (Admin · Sync & Jobs). Utile pour garder la base à jour en arrière-plan tant que l'application tourne, indépendamment de l'activité de jeu en cours.\n\n• Détection de présence — un veilleur écoute les notifications Xbox en temps réel via un canal RTA (authentifié par jeton XSTS) et déclenche automatiquement une synchronisation dès qu'il détecte la fin d'un match. Réaction quasi immédiate, sans attendre le prochain tour de l'ordonnanceur.\n\nPrérequis côté Xbox : pour que les notifications RTA soient effectivement reçues, le profil Xbox doit autoriser la lecture publique du statut de connexion et de l'activité de jeu en cours (paramètres « Vous voir en ligne » et « Vous voir jouer à un jeu » réglés sur « Tout le monde »). Si ces paramètres sont restreints (Amis uniquement, Bloqué), le canal RTA refuse l'abonnement et la détection de présence reste silencieuse — la synchronisation planifiée et la synchronisation manuelle continuent en revanche de fonctionner normalement.",
            example:
              "Halo est lancé, 5 parties sont jouées, puis le jeu est fermé :\n• Détection de présence active → chaque fin de match déclenche une synchronisation, les 5 matchs sont remontés au fil de l'eau.\n• Synchronisation planifiée seule (toutes les 6 h) → les 5 matchs sont remontés en une ou deux passes, avec un délai maximum d'environ 6 heures ; le bouton « Synchroniser maintenant » évite d'attendre.\n• Aucune des deux activée → LevelUp est ouvert plus tard et le bouton « Synchroniser maintenant » (Paramètres › Données & Médias) est actionné : les 5 matchs sont récupérés d'un coup, sans retoucher aux 500 déjà stockés.",
          },
          {
            term: 'Recalcul rétroactif',
            definition:
              "Recalcul ou remplissage rétroactif de données manquantes sur l'historique déjà synchronisé. Utile après une mise à jour qui introduit un nouveau champ (par exemple : tirs effectués, rang de compétence, médailles) : le recalcul rétroactif applique ce champ à tous les matchs existants.",
            example:
              "Après l'ajout du calcul de badges en version 6.2, un recalcul rétroactif a été lancé pour produire les badges Remontada, Débandade et Contre-Remontada sur tout l'historique déjà synchronisé.",
          },
          {
            term: 'Normalisation des modes',
            definition:
              "Résolution d'un nom d'affichage unique et lisible en français à partir des variantes brutes renvoyées par l'interface Halo Waypoint. Une même playlist peut remonter sous plusieurs intitulés selon la version du jeu, la saison ou le canal d'où elle est lue.\n\nLevelUp consolide ces variantes en un seul nom français via une table de correspondance et applique le même traitement aux noms de cartes lorsque c'est nécessaire. Cela garantit qu'un match « Capture du drapeau » sur « Aquarius » apparaît toujours sous le même libellé dans les statistiques, l'Explorer et le Palmarès, peu importe sous quel intitulé brut Halo l'a renvoyée.",
            example:
              "L'interface Halo peut renvoyer « Massacre Grande équipe », « Grande équipe Massacre » ou « Massacre — Grande équipe » pour la même playlist : les trois sont unifiées en « Grande équipe — Massacre ».\n« Capture du drapeau », « CDD » et « Drapeau » → unifiés en « Capture du drapeau ».\nLa table de correspondance (mode_pair_overrides) contient une trentaine d'entrées en français et en anglais pour couvrir les cas ambigus.",
          },
          {
            term: 'Fréquences de rafraîchissement',
            definition:
              "Toutes les données affichées par LevelUp ne sont pas rafraîchies au même rythme. Le choix dépend de trois critères : le coût de l'appel à l'interface Halo (certaines requêtes sont lentes ou limitées en débit), la fraîcheur réellement attendue par l'utilisateur, et la possibilité ou non de calculer la donnée à partir de la base locale.\n\nQuatre canaux coexistent :\n\n• Lecture directe Halo à chaque ouverture de page — pour les données « live » qui changent à chaque partie et que l'utilisateur s'attend à voir à jour immédiatement.\n\n• Lecture directe Halo avec cache disque 24 h — pour les données qui changent peu (seuils de rangs, libellés de cartes, descriptions de défis), mais qui sont lourdes à récupérer.\n\n• Cache mémoire court de 5 à 10 minutes sur la base DuckDB locale — pour les agrégats et listes consultés en boucle pendant une session de navigation.\n\n• Mise à jour à la synchronisation uniquement — pour le détail des matchs et les calculs dérivés (LUSR, score de performance, citations, agrégats coéquipiers). La synchronisation elle-même a ses propres déclencheurs : voir l'entrée « Synchronisation » pour les trois modes (manuelle, planifiée, détection de présence) et l'entrée « Recalcul rétroactif » pour les opérations de reprise sur l'historique.",
            example:
              "Lecture directe Halo à chaque ouverture (page Accueil) :\n• Passe de combat saisonnier — niveau et points actuels, repris à chaque rafraîchissement de page.\n• Défis en cours (quotidiens, hebdomadaires, événements) — état d'avancement et récompenses.\n• Succès Xbox Halo Infinite — liste des succès débloqués et progression.\n• Données de carrière — rang Spartan courant, progression vers le palier suivant.\n\nLecture directe Halo avec cache disque 24 h :\n• Référentiel des paliers de carrière (noms, seuils de points)\n• Référentiel des cartes et modes (libellés français, images)\n• Métadonnées du passe de combat saisonnier (récompenses par palier)\nLe cache disque évite de retaper l'interface Halo à chaque ouverture pour des données quasi statiques.\n\nCache mémoire court (5 à 10 minutes) sur DuckDB local :\n• Pages Statistiques et Palmarès (agrégats sur tout l'historique)\n• Page Escouade (synergies, contributions par coéquipier)\n• Listes de matchs paginés dans l'Explorer\n\nMise à jour à la synchronisation uniquement :\n• Détail des parties (frags, dégâts, médailles, événements filmés)\n• Rang LUSR par match (calculé localement) et CSR officiel par match\n• Score de performance par match\n• Citations et badges narratifs\n• Statistiques de coéquipiers sur les parties communes\n→ Voir « Synchronisation » pour les trois modes de déclenchement (manuelle, planifiée, détection de présence).\n\nMise à jour au recalcul rétroactif :\n• Champs ajoutés par une nouvelle version sur des parties anciennes (ex. badges Remontada après v6.2)\n→ Voir « Recalcul rétroactif » pour le déclenchement et la portée.\n\nIndexation automatique en arrière-plan :\n• Les fichiers médias locaux (captures, clips) sont ré-indexés après chaque synchronisation.",
          },
        ],
      },
      {
        title: 'Ascension : profil par dimensions',
        entries: [
          {
            term: 'Ascension',
            definition:
              "Section de LevelUp qui répond à trois questions, une par onglet :\n• Profil : comment le joueur joue, mesuré sur six dimensions et comparé aux autres joueurs des mêmes matchs.\n• Progresser : sur quoi le joueur travaille (cap du moment, objectifs en cours, suggestions du coach, arc en cours).\n• Parcours : ce qui a été accompli (note sur 12 mois, prestige, défis du jeu, journal, records, séries, prochains jalons).\n\nLes anciens onglets Objectifs, Entraînement et Réalisations n'existent plus : leur contenu est réparti entre ces trois onglets.",
          },
          {
            term: 'Dimension',
            definition:
              "Regroupement de mesures du jeu. Six dimensions :\n• Tir : précision, précision de l'arme principale, dégâts par frag, frags parfaits.\n• Survie : durée de vie moyenne, dégâts encaissés par mort, recharges de bouclier, morts à l'écart des coéquipiers.\n• Duels : bilan des ouvertures, frags sans bouclier, vengeances (la distance des frags et des morts : voir Position).\n• Jeu d'équipe : assistances, frags préparés par un coéquipier, temps près d'un coéquipier, distance aux coéquipiers, temps de meilleur joueur.\n• Objectif : parts des prises, des défenses et de la tenue d'objectif, frags d'objectif, prises de drapeau.\n• Ressources : armes de puissance prises, frags par arme de puissance prise, bonus activés, frags sous bonus, utilisations par équipement pris.\n\nLe tableau « Détail d'une dimension » liste les mesures d'une dimension à la fois. Une mesure ne s'affiche que si le titre la fournit ; une dimension sans rien à afficher est retirée.\n\nÀ ne pas confondre avec les axes de la section « Profil de participation » (page Escouade), qui sont une autre lecture.",
          },
          {
            term: 'Position',
            definition:
              "Place d'une mesure parmi les joueurs humains des mêmes matchs, de 0 à 100. Pour chaque match, le joueur est classé en pourcentage parmi les joueurs du match qui ont la mesure ; la position est la moyenne de ces rangs sur les matchs de la période. 50 = la médiane ; 80 = meilleur que 8 joueurs sur 10.\n\n• Une mesure où moins est mieux (dégâts par frag, morts à l'écart des coéquipiers, distance aux coéquipiers) est inversée.\n• Les ex aequo prennent le rang moyen.\n• Un match où le joueur est seul à avoir la mesure ne compte pas.\n• Une mesure n'a de position qu'à partir de 20 matchs retenus.\n• La position d'une dimension est la moyenne des positions de ses mesures.\n• La distance des frags et la distance des morts décrivent une manière de jouer : elles ont une position, mais n'entrent ni dans la position de leur dimension ni dans les points forts et à travailler.",
          },
          {
            term: 'Mesure tirée du film',
            definition:
              "Mesure calculée à partir du film du match. Elle ne compte que les matchs dont le film a été lu, et ne remonte pas au-delà de 12 mois. Les autres mesures viennent de la feuille de match et couvrent tous les matchs de la période. Le tableau de détail indique, pour chaque mesure, le nombre de matchs retenus ; l'en-tête du profil indique sur combien de matchs le film a été lu.",
          },
          {
            term: "Période d'analyse",
            definition:
              "Fenêtre de matchs du profil : 30 jours, 90 jours (par défaut), saison ou 12 mois. Sous 30 matchs dans la période, elle est élargie aux 50 derniers matchs, sans dépasser 12 mois ; l'en-tête le signale. Sous 30 matchs au total, l'onglet affiche « Profil en construction » au lieu des dimensions. Chaque position est aussi calculée sur la période précédente de même durée, pour repérer une évolution.",
          },
          {
            term: 'Périmètre des matchs',
            definition:
              "Choix des matchs du profil : Tout, Classé ou Hors classé, à côté de la période d'analyse. Les positions, les points forts et à travailler, et les cartes et modes sont recalculés sur les seuls matchs du périmètre ; le palier suivant ne change pas. Chaque choix affiche son nombre de matchs. Un périmètre sous 30 matchs reste sélectionnable et affiche « Profil en construction » ; un périmètre sans match est grisé. Le choix est porté par l'adresse de la page.",
          },
          {
            term: 'Évolution des dimensions',
            definition:
              "Une petite courbe par dimension : la position (0 à 100, échelle commune, médiane à 50) sur chaque tranche de durée égale de la période, de 2 à 12 tranches selon le nombre de matchs. Le survol donne les dates de la tranche, la position et le nombre de matchs. Une tranche de moins de 20 matchs n'a pas de point ; sous 40 matchs sur la période, aucune courbe n'est tracée.",
          },
          {
            term: 'Distance des frags par arme',
            definition:
              "Dans le détail de la dimension Tir : pour les armes avec lesquelles le joueur a le plus de frags (8 au plus), la distance des frags lue dans le film, en mètres. La barre va du premier au troisième quartile, le repère marque la médiane, l'échelle est commune à toutes les armes. Une arme a besoin d'assez de frags dont la distance est lue pour apparaître ; le bloc n'existe que si le titre fournit des mesures tirées du film.",
          },
          {
            term: 'Profil type',
            definition:
              "Libellé de la dimension où la position est la plus haute : Tireur (Tir), Survivant (Survie), Duelliste (Duels), Joueur d'équipe (Jeu d'équipe), Joueur d'objectif (Objectif) ou Gestionnaire de ressources (Ressources). À position égale, l'ordre des dimensions ci-dessus départage.",
          },
          {
            term: 'Points forts et points à travailler',
            definition:
              "Mesures où le joueur se distingue des autres joueurs des mêmes matchs, listées dans « Profil en bref » et détaillées chacune par une carte (valeur du joueur contre valeur des autres joueurs).\n\n• Point fort : position de 65 ou plus.\n• À travailler : position de 35 ou moins.\n• En progression ou en baisse : une mesure entre les deux, dont la position a bougé de 10 points ou plus par rapport à la période précédente de même durée.\n• Levier vers le palier suivant : avec une note fiable, « À travailler » commence par les deux composantes de la note qui rapporteraient le plus de points par match si le joueur égalait le haut de ses propres résultats, avec le nombre de matchs que l'écart au palier représente à ce rythme. Un joueur a donc toujours un axe à travailler pour monter d'un palier. Sous chaque levier, ses sous-leviers : les mesures du profil qui le servent (trois au plus, la position la plus basse d'abord), avec la valeur du joueur et celle des autres joueurs.\n\nMinimum de 20 matchs retenus par mesure. Trois entrées au plus de chaque côté, les plus éloignées de 50. Zéro point fort est un résultat valide : « Aucun point fort marqué sur la période ».",
          },
          {
            term: 'Palier suivant',
            definition:
              "Écart entre la note actuelle et le palier suivant. Sur les parties classées, l'écart se lit en points de CSR. Sur les autres modes, il se lit en points de LUSR, avec le gain de note attendu pour chacune des huit composantes de la note (frags et morts par rapport à l'attendu, facteur de victoire, efficacité des dégâts, écart de précision, médailles, conversion offensive, résistance défensive) si elle rejoignait le haut des propres résultats du joueur. Voir LUSR.",
          },
          {
            term: 'Cartes et modes',
            definition:
              "Écart, en points, entre le taux de victoire sur une carte ou un mode et le taux de victoire global du joueur. Seuls les cartes et les modes avec assez de matchs sont montrés ; « Aucune carte ni aucun mode marqué » signifie qu'aucun ne s'écarte assez.",
          },
          {
            term: "Niveau au fil d'une session",
            definition:
              "FDA moyenne du match selon son rang dans la session de jeu (premier match, deuxième match, etc.). Montre si la performance monte ou baisse au fil de la soirée. Voir Sessions.",
          },
        ],
      },
      {
        title: 'Ascension : objectifs et coach',
        entries: [
          {
            term: 'Cap du moment',
            definition:
              "Axe travaillé en priorité, un seul à la fois. Le bloc montre le niveau au départ, le niveau actuel et la cible, avec la série lissée en courbe. Le joueur le choisit parmi les points à travailler du profil. « Changer de cap » choisit un autre axe (axe du radar ou composante de la note) et la sélection de listes de jeu visée ; « Mettre en pause » suspend le cap (le bloc affiche « En pause ») et « Reprendre » le remet en route ; « Clore » met fin au cap, qui apparaît dans le journal du Parcours avec son résultat. Techniquement, le cap est la campagne d'amélioration.",
          },
          {
            term: 'Objectif LevelUp',
            definition:
              "Mesure chiffrée avec une cible et une échéance, propre à LevelUp. Source : le coach, un arc, le mode pilote ou une création libre (« Nouvel objectif »).\n\nChaque ligne du bloc « Objectifs en cours » indique la source, le palier, les points de prestige à la réussite (quand l'objectif en rapporte), la valeur sur la cible, le rythme (cible atteinte, pas encore commencé, dans les temps ou en retard sur l'échéance, sans échéance) et l'échéance. « Abandonner » retire un objectif qui ne vient pas d'un arc, sans crédit de points.\n\nUn objectif réussi, expiré ou abandonné figure dans le journal du parcours ; une notification d'objectif réussi ouvre sa ligne. À ne pas confondre avec les défis du jeu.",
          },
          {
            term: "Palier d'un objectif",
            definition:
              "Niveau de difficulté d'un objectif : Normal, Héroïque, Légendaire ou Mythique. Il est fixé à la création d'après l'écart entre la cible et le niveau habituel du joueur ; quand assez de joueurs ont la mesure, la position de la cible parmi eux le plafonne. Plus le palier est haut, plus l'objectif rapporte de points de prestige. Ne pas confondre avec le palier de note.",
          },
          {
            term: 'Défis du jeu',
            definition:
              "Défis officiels de Halo, proposés par le jeu. Ils sont distincts des objectifs LevelUp : le journal les range sous « Défis du jeu » (une ligne par défi terminé, avec la date et l'XP), et le bloc « Défis du jeu » du Parcours montre les défis terminés par semaine sur 12 semaines, avec l'XP gagnée en courbe sur l'axe de droite. Les notifications « défi terminé » et « défi ajouté » ouvrent le journal sur ce type d'événement.",
          },
          {
            term: 'Suggestions du coach',
            definition:
              "Objectifs proposés par le coach, à accepter ou à ignorer. Rien n'est créé sans acceptation, hors mode pilote. Chaque suggestion indique :\n• pourquoi : la mesure du profil qui la motive ;\n• la mesure et la portée : « atteinte k fois sur n » ;\n• le palier et les points de prestige.\n\nUne suggestion est mesurable (le serveur sait compter sa mesure) et atteignable : la cible a été atteinte de 3 à 12 fois sur les 20 dernières unités du joueur (match, session ou tranche selon le modèle d'objectif). En dessous de 3, la cible est trop dure ; au-dessus de 12, trop facile : dans les deux cas rien n'est proposé. « Accepter » crée l'objectif ; « Ignorer » retire la suggestion. Sans écart net sur le profil, le bloc affiche « Aucune suggestion ».",
          },
          {
            term: 'Coach proactif',
            definition:
              "Réglage (Paramètres, Analyse) qui active les suggestions du coach : objectifs et arcs calibrés sur les résultats récents. Une suggestion n'apparaît que si la cible a déjà été atteinte quelques fois récemment, et arrive avec les boutons Accepter et Ignorer. Activé par défaut.",
          },
          {
            term: 'Mode pilote',
            definition:
              "Interrupteur du bloc « Objectifs en cours ». Activé, le coach attribue les objectifs sans validation, dans la limite de plafonds quotidiens, hebdomadaires et mensuels. Les objectifs ainsi attribués portent la source « Pilote ».",
          },
          {
            term: 'Suivi du coach (administration)',
            definition:
              "Onglet Coach de l'administration : devenir de toutes les propositions du coach sur 30 jours, 90 jours ou 12 mois, tous joueurs confondus (proposées, acceptées, réussies, ignorées, expirées sans réponse, remplacées, obsolètes), part des candidates écartées par la règle d'atteignabilité (trop faciles ou trop dures), et découpage par mesure du profil avec le taux de réussite des propositions acceptées.",
          },
          {
            term: 'Arc',
            definition:
              "Enchaînement d'objectifs dans l'ordre. Seule l'étape en cours progresse ; une étape manquée reste visible. Statuts d'une étape : terminée, en cours, à venir, manquée. Un arc se choisit parmi les arcs prédéfinis du titre (« Adopter ») ou se crée (« Créer un arc »). Un arc créé librement n'a aucune étape et s'affiche comme « Arc sans étape ». « Abandonner l'arc » (avec confirmation) supprime l'arc ; quand il a un objectif en cours, on choisit d'abandonner ces objectifs (sans points) ou de les garder (ils redeviennent libres, et reviennent dans les objectifs en cours) ; le bloc revient alors au choix ou à la création d'un arc, et le coach peut reproposer l'arc. Terminer un arc rapporte un bonus de points de prestige, égal à une fraction des points des objectifs de l'arc. Chaque étape réussie et chaque arc terminé figurent au journal.",
          },
          {
            term: "Objectif d'escouade",
            definition:
              "Objectif partagé par une escouade enregistrée, affiché dans le bloc « Objectifs d'escouade » sous le bandeau de chiffres de la page Escouade, quel que soit l'onglet. Chaque membre a sa barre de progression vers la cible, comptée sur les matchs joués ensemble depuis le lancement ; la barre passe au vert quand la cible est atteinte. Un match compte si tout l'effectif de l'escouade y joue et qu'aucun coéquipier d'une autre escouade enregistrée n'y est ; les joueurs inconnus sont ignorés.\n\nL'objectif est réussi quand tous les membres inscrits ont atteint la cible. Chaque membre reçoit alors des points de prestige, une seule fois par objectif, selon le palier choisi en rejoignant l'objectif (Héroïque par défaut). Un membre non inscrit ne bloque pas la réussite et n'est pas crédité ; il apparaît atténué, « Non inscrit », hors du compte « N sur M ». La progression affichée est recalculée au chargement ; la réussite et les points sont enregistrés après chaque synchronisation d'un membre.\n\nSans objectif en cours, le bloc propose des suggestions avec leur motif et leur portée (« atteinte dans k sessions sur n » pour un objectif cumulatif) et un bouton « Lancer ». « Rejoindre » inscrit un membre à un objectif lancé ; « Abandonner » demande une confirmation. Si la composition choisie n'est pas une escouade enregistrée, le bloc propose de l'enregistrer.",
          },
          {
            term: "Orientation de l'escouade",
            definition:
              "Bloc du même nom dans « Objectifs d'escouade » : la position de l'escouade sur les six dimensions du Profil (Tir, Survie, Duels, Jeu d'équipe, Objectif, Ressources), de 0 à 100, 50 étant la médiane des autres joueurs des mêmes matchs. Le point plein est l'escouade, chaque petit point un membre mesuré ; le survol donne le joueur et sa valeur. La dimension à 35 ou moins est marquée « À travailler », celle à 65 ou plus « Point fort ». Un membre sans assez de matchs est listé sans point, « profil en construction ». Quand aucune dimension n'a de valeur, le bloc le dit en pointillé.",
          },
        ],
      },
      {
        title: 'Ascension : parcours et prestige',
        entries: [
          {
            term: 'Journal du parcours',
            definition:
              "Tous les événements du parcours au même endroit, du plus récent au plus ancien, filtrables par genre : Objectifs (réussis, expirés ou abandonnés, et réussites d'objectifs d'escouade), Arcs, Records, Jalons, Séries, Paliers, Défis du jeu, Niveaux de prestige. Une notification d'objectif réussi, d'arc terminé, de niveau de prestige gagné ou de défi du jeu ouvre directement sa ligne. Le journal ne crée aucune donnée : il lit les objectifs, arcs, records, jalons, séries, paliers et défis déjà enregistrés.",
          },
          {
            term: 'Note et événements sur 12 mois',
            definition:
              "Courbe de la note LUSR sur 12 mois, avec un point marqué pour chaque événement du parcours ; le survol donne le détail.",
          },
          {
            term: 'Prestige',
            definition:
              "Progression propre à LevelUp, indépendante du rang Halo officiel. Les points de prestige viennent des objectifs réussis (selon leur palier), des arcs terminés (bonus) et des objectifs d'escouade réussis. Plus un objectif est dur, plus il rapporte.\n\nLe bloc Prestige du Parcours montre :\n• le niveau, les points et le seuil du prochain niveau (« Niveau maximal » au sommet) ; les niveaux sont des seuils de points nommés ;\n• le bonus de série en cours (voir Bonus de série) ;\n• les points gagnés par semaine sur 12 semaines, par source : objectifs, arcs, bonus de série, autres sources ;\n• le prestige des amis : total des points de chaque ami suivi, comparé à celui du joueur, avec les seuils de niveaux.\n\nChaque niveau gagné ajoute une ligne « Niveaux de prestige » au journal. Un titre sans points de prestige affiche « Prestige désactivé ».",
          },
          {
            term: 'Série',
            definition:
              "Suite de jours ou de semaines consécutifs satisfaisant une condition. Quatre types : un match par jour, une performance par jour (stat principale au-dessus du seuil personnel), cinq matchs par semaine, FDA hebdomadaire au-dessus du seuil personnel. Un bouclier par mois protège une période manquée : la série passe alors « en pause » au lieu de s'interrompre. Sans bouclier, elle est interrompue ; l'interruption garde sa date, et le bonus repart de zéro.\n\nLe bloc « Activité et séries » montre une case par jour sur 13 semaines et la liste des séries : en cours, en pause ou interrompues.",
          },
          {
            term: 'Bonus de série',
            definition:
              "Multiplicateur affiché dans le bloc Prestige, fixé par la longueur de la série en cours la plus longue (en jours ou en semaines selon le type) : ×1,10 dès 4, ×1,25 dès 8, ×1,50 dès 15, ×1,75 dès 30 ; ×1 en dessous de 4. À la réussite d'un objectif, d'un arc ou d'un objectif d'escouade, le joueur reçoit en plus les points du bonus (points × (multiplicateur − 1), arrondis), dans une ligne « Bonus de série » séparée ; chaque joueur d'une escouade compte avec sa propre série. Le journal range sous « Séries » une ligne par série interrompue et une ligne par série en cours qui a un multiplicateur.",
          },
          {
            term: 'Record',
            definition:
              "Meilleure valeur atteinte sur une mesure. Le bloc « Records » compare, pour chaque mesure, le meilleur match des 90 derniers jours au record de carrière. Un record battu ajoute une ligne « Records » au journal, avec la période du record (30 jours, 90 jours ou carrière).",
          },
          {
            term: 'Jalon',
            definition:
              "Seuil de volume franchi automatiquement, sans rien à activer : matchs joués, victoires, frags, tirs à la tête, assistances. Le catalogue dépend du titre. Exemple (Halo Infinite) : 100 matchs joués donnent le jalon « Centurion ». Le bloc « Prochains jalons » montre les plus proches ; les jalons obtenus figurent au journal.",
          },
          {
            term: 'Palier de note',
            definition:
              "Montée de palier de la note, tracée par la notification de montée et rangée sous « Paliers » dans le journal. Ne pas confondre avec le palier d'un objectif.",
          },
        ],
      },
      {
        title: 'Navigation et organisation',
        entries: [
          {
            term: 'Sessions',
            definition:
              "Regroupement automatique de matchs consécutifs séparés par moins de 2 heures d'inactivité. Une session représente une « soirée de jeu » continue.\n\nL'analyse des sessions permet d'étudier comment la performance évolue au fil d'une même session (fatigue, échauffement, etc.).",
            example:
              '5 matchs joués entre 20 h 00 et 22 h 30 → 1 session.\nUn 6ᵉ match joué à 1 h 00 → nouvelle session distincte.',
          },
          {
            term: 'Escouade',
            definition:
              "Composition de coéquipiers analysés ensemble : les pages Escouade calculent des statistiques agrégées sur les matchs joués en commun (synergies, contributions, carte de chaleur d'intensité). Plusieurs escouades peuvent être sauvegardées, nommées et rechargées.\n\nÀ ne pas confondre avec les Groupes : une escouade est une composition d'analyse, elle ne donne aucun accès aux données.",
            example:
              "Si trois coéquipiers réguliers utilisent LevelUp, la page Escouade affichera les matchs joués avec eux et leurs statistiques sur cet échantillon commun.",
          },
          {
            term: 'Groupes',
            definition:
              "Cercles familles/amis qui définissent à quelles bases de données l'accès est ouvert pour explorer les stats. Inviter un membre (via sa connexion Xbox) ouvre l'accès mutuel aux données de chacun.\n\nÀ ne pas confondre avec l'Escouade : un groupe gère l'ACCÈS aux données ; l'escouade est une composition d'analyse de coéquipiers.",
            example:
              "Un groupe « Famille » créé et un proche invité : chacun peut alors explorer les stats de l'autre. Pour analyser les parties jouées ensemble, le proche est ensuite sélectionné comme coéquipier sur la page Escouade.",
          },
          {
            term: 'Explorer',
            definition:
              "Vue d'exploration détaillée de tous les matchs avec filtres en cascade : carte, mode, liste de jeu, résultat, date, session. Permet une analyse fine et la navigation vers la vue détaillée de chaque match.",
            example:
              "Filtrer par carte « Streets », mode « Capture du drapeau », résultat « Victoire » sur les 30 derniers jours pour isoler les matchs gagnés récemment dans cette configuration.",
          },
          {
            term: 'Accessibilité couleurs',
            definition:
              "Paramètre de l'onglet Accessibilité (Paramètres) permettant de basculer toute l'interface sur la palette Okabe-Ito (2008). Cette palette utilise 8 couleurs distinguables par les trois principaux types de daltonisme (protanopie, deutéranopie, tritanopie). Le choix est persisté localement et n'affecte pas les autres joueurs.",
            example:
              "Si les barres de performance rouge/vert se ressemblent, la palette Okabe-Ito permet de les distinguer : les mêmes niveaux de performance sont alors encodés en bleu ciel, bleu-vert, jaune, orange et vermillon — distincts pour tous les types de vision.",
          },
          {
            term: 'Palmarès',
            definition:
              "Section regroupant les classements (tableau local par liste de jeu et par saison), les relations (alliés fréquents, ennemis récurrents, victimes habituelles), la comparaison face-à-face avec un autre joueur, et le passe saisonnier Halo.",
            example:
              "Le sous-onglet Relations met en évidence les cinq alliés les plus fréquents et leur taux de victoire commun, ainsi que les cinq ennemis récurrents et le solde des affrontements.",
          },
        ],
      },
    ],
  },
} satisfies HelpText
