# N4 : mesure de validité des mesures nouvelles (D-14)

Date : 2026-12-13. Données : copie de la base partagée du titre `halo_infinite` (1,3 Go), période de 12 mois,
1135 matchs et 9564 participants humains. Règle appliquée sans assouplissement : corrélation pairs/impairs >= 0,4
ET écart victoires moins défaites de même signe pour tous les joueurs comptés, avec au moins 3 joueurs par épreuve.
Un joueur compte dans l'épreuve pairs/impairs avec au moins `MinMatchesPerMeasure` valeurs, et dans l'épreuve du
résultat avec au moins 5 victoires et 5 défaites.

Commandes (sur la copie seulement, artefacts de rejeu lus en lecture seule) :

    levelup backfill-usage-summary --base <copie> --artifacts-dir <dossier des artefacts> --months 12
    levelup ascension-validity --base <copie>

## outnumbered_death_share (N1) : ÉCARTÉE

- Couverture : 566 matchs sur 1135, 2805 joueurs, 4538 observations.
- Pairs/impairs : 3 joueurs comptés, corrélation -0,934 (seuil 0,4) : échec.
- Victoires moins défaites : 4 joueurs, écarts négatifs 3, positifs 0, un écart nul ; écart global -0,0044.

| joueur | victoires | défaites | écart |
|---|---|---|---|
| joueur A | 238 | 284 | -0,0082 |
| joueur B | 109 | 133 | -0,0078 |
| joueur C | 7 | 8 | +0,0000 |
| joueur D | 124 | 140 | -0,0099 |

Lecture : l'écart va dans le bon sens (moins de morts en infériorité dans les matchs gagnés) mais il est minuscule,
et la mesure ne se retrouve pas d'un joueur à l'autre d'une moitié de ses matchs à l'autre. Seuls 3 joueurs ont
assez de matchs pour l'épreuve : la population de la copie est étroite. Verdict consigné : défavorable.

## lost_duel_shield (N2) et isolated_kill_share (N3) : NON MESURABLES

Aucune valeur. Le rattrapage du résumé d'usage sur la copie a lu 1136 artefacts de la fenêtre : 1130 portent le schéma 128
(schéma courant 156), le résumé refuse un artefact de schéma périmé (aucun champ de bouclier ni de position fiable à lire) et
6 matchs n'ont pas d'artefact. Résultat : 0 résumé écrit, colonnes vides. Régénérer les rejeux était hors périmètre. Aucun
verdict consigné : les deux mesures restent écartées (non servies).

À refaire après la régénération du parc des rejeux : `backfill-usage-summary --base <copie> --artifacts-dir <dossier> --months 12`
puis `ascension-validity --base <copie>`.
