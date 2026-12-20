package main

// delivery.go — la livraison de l'artefact construit, et ce que devient le job quand elle échoue.

import (
	"context"
	"errors"
	"fmt"

	"levelup/go-api/internal/domain"
)

// errArtifactNotDelivered : l'artefact a été construit mais n'est pas arrivé chez
// le web. Distinct d'un échec de travail : il ne se rend PAS au serveur (rien à
// annoncer), il laisse le bail expirer et le job repart en file.
var errArtifactNotDelivered = errors.New("artefact non transmis")

// errArtifactTooLarge : le serveur (ou nginx devant lui) refuse l'artefact pour sa taille. Le
// refus est définitif : reconstruire et renvoyer rendrait le même fichier. Le job se rend donc en échec.
var errArtifactTooLarge = errors.New("artefact refusé par le serveur pour sa taille")

// deliverArtifact envoie l'artefact et classe l'échec : refus pour taille (errArtifactTooLarge) ou
// transmission ratée (errArtifactNotDelivered).
//
// Contexte frais : un Ctrl-C pendant le décodage ne doit pas jeter un artefact qui a coûté des
// dizaines de secondes de CPU alors qu'il ne reste qu'à l'envoyer.
func (w *worker) deliverArtifact(ctx context.Context, job *domain.BuildQueueJob, blob []byte) (domain.BuildArtifactReceipt, error) {
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), artifactUploadTimeout)
	defer cancel()
	receipt, err := w.client.sendArtifact(sctx, job.JobID, w.identity.workerID, blob)
	switch {
	case err == nil:
		return receipt, nil
	case errors.Is(err, errArtifactTooLarge):
		return receipt, err
	default:
		return receipt, fmt.Errorf("%w : %v", errArtifactNotDelivered, err)
	}
}

// failureErrorCode rend le code d'échec d'un job que l'ouvrier rend raté.
func failureErrorCode(err error) string {
	if errors.Is(err, errArtifactTooLarge) {
		return domain.BuildJobErrorCodeArtifactTooLarge
	}
	return genericBuildFailedErrorCode
}
