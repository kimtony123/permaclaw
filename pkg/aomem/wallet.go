package aomem

import (
	"github.com/kimtony123/goao/signer"
)

// LoadWallet reads an Arweave wallet from a JWK file and returns a signer.Signer.
func LoadWallet(path string) (signer.Signer, error) {
	return signer.NewRSASignerFromPath(path)
}
