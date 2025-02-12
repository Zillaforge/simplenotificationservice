package cipher

import "crypto"

func HSA(t crypto.Hash, payload []byte) []byte {
	h := crypto.Hash.New(t)
	h.Write(payload)
	return h.Sum(nil)
}
