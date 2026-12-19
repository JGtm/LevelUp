package replayartifact

// transport.go — LA FORME D'UN ARTEFACT SUR LE RÉSEAU : le JSON compressé en gzip, celle du disque ([Write]).
// L'ouvrier compresse ([Pack]), le serveur décompresse sous une borne ([Unpack]).

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
)

// ErrTooLarge : le contenu décompressé dépasse la borne donnée à [Unpack].
var ErrTooLarge = errors.New("artefact décompressé au-delà de la borne")

// Pack compresse le JSON d'un artefact pour son envoi.
func Pack(doc []byte) ([]byte, error) { return encode(doc) }

// Unpack décompresse un artefact reçu du réseau et refuse ([ErrTooLarge]) un contenu de plus de maxBytes octets.
//
// DEUX PASSES : la première compte les octets sans les garder, la seconde les écrit dans un tampon à la taille
// exacte. Un contenu hors borne est donc refusé sans occuper de mémoire, et un contenu accepté n'en occupe que sa
// taille (un tampon qui grandit en tiendrait jusqu'au triple pendant sa dernière copie).
func Unpack(packed []byte, maxBytes int64) ([]byte, error) {
	size, err := unpackedSize(packed, maxBytes)
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, err
	}
	defer func() { _ = zr.Close() }()
	doc := make([]byte, size)
	if _, err := io.ReadFull(zr, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// unpackedSize compte les octets décompressés, sans en lire plus de maxBytes + 1. La lecture jusqu'à la fin du flux
// vérifie aussi la somme de contrôle gzip.
func unpackedSize(packed []byte, maxBytes int64) (int64, error) {
	zr, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return 0, err
	}
	defer func() { _ = zr.Close() }()
	size, err := io.Copy(io.Discard, io.LimitReader(zr, maxBytes+1))
	if err != nil {
		return 0, err
	}
	if size > maxBytes {
		return 0, fmt.Errorf("%w (%d octets)", ErrTooLarge, maxBytes)
	}
	return size, nil
}
