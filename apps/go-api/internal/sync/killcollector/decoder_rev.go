package killcollector

import "github.com/JGtm/halo-infinite-film-decoder/decfilm"

// DecoderRevSeparateur separe, dans [KillSourceDecoderRev], la revision du journal des morts de
// celles de la grammaire et du profil.
const DecoderRevSeparateur = "+"

// KillSourceDecoderRev : la revision stockee dans `decoder_rev` (journal des morts) et dans
// `killsource_sans_killfeed_rev`. Elle porte les trois revisions de la facade du decodeur :
// un changement de grammaire ou de profil peut alterer les faits sans que `decfilm.Rev` bouge.
//
// Deux lecteurs, deux exigences. La commande `backfill-killsource` compare la valeur ENTIERE : une
// revision de plus relance la passe. Le backlog automatique du post-sync ne compare que la tete
// (`decfilm.Rev`, `split_part(..., DecoderRevSeparateur, 1)`) : un changement de grammaire ou de
// profil ne relance aucun redecodage de lui-meme.
const KillSourceDecoderRev = decfilm.Rev + DecoderRevSeparateur +
	decfilm.GrammarRev + DecoderRevSeparateur + decfilm.ProfileRev
