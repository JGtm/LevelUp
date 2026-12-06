# 0.9 — Les réglages du Marteau dans les fichiers du jeu (2026-12-06)

Agent Sonnet, lecture seule, sur le jeu installé, avec le lecteur de tags du rejeu 3D. Les extraits du jeu restent dans le
dossier temporaire ; seules les valeurs utiles sont recopiées ici. Question : d'où viennent les 21 tirs que l'API compte par
coup de Marteau (`05b_marteau_jauge.txt`) ?

## Lu (vérifié)

- Marteau (`weap` 841ac5e5) : aucun canon, aucun chargeur ; aucun champ de batterie ni de coût par coup trouvé ; aucun champ
  qui vaille 21, 2,14 par pourcent ou 10 coups par batterie.
- Bloc de mêlée du Marteau : effets de dégât 45975ea4 (175), 3e61899d (1), e5ad817a (115), 67fd23b8 (140), et l'effet de coup
  `effe` eea252a1.
- L'effet eea252a1 contient le dégât de zone ef5d9e6c (rayon 1,75 à 2,5, dégât 480 et 592,5, comme `04_effets_table.tsv`),
  **3 projectiles** (8f27d0e1 une fois, f56eb8d0 deux fois, à ±15°), 2 dégâts secondaires ebcbab64, un son et un décalque.
- Ces projectiles en lancent d'autres (8f27d0e1 -> 3ada37b4 par deux réponses de matériau ; f56eb8d0 -> 7d4f5d49).
- Épée (`weap` 4ff3937e) : même bloc de mêlée, un seul dégât (698aacdb, 460), aucun projectile, aucun effet de coup.

## Conclusion

- Le 21 n'est pas expliqué par un champ du jeu. La règle du Marteau reste marquée approximative (D-9, item 3.5).
- Piste (déduit) : à chaque coup, le Marteau crée des projectiles, eux-mêmes porteurs de projectiles secondaires ; l'Épée n'en
  crée aucun, et l'API ne lui compte presque aucun tir. Le Crémateur de Fiesta montre le même écart (≈ 2,3 tirs API par tir
  écrit, `08_touches_fiesta.md`). Hypothèse commune : l'API compte les projectiles créés par l'arme, secondaires compris.
  Elle se teste dans le film à l'item 2.4.
