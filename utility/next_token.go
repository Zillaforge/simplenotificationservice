package utility

import (
	"SimpleNotificationService/utility/cipher"
)

type NextToken struct {
	Offset        int
	UnixTimestamp int64
}

func NTUnmarshal(raw string, nt *NextToken) (err error) {
	return cipher.DecodeGOBfromB64(raw, nt)
}

func NTMarshal(nt *NextToken) (b64Str string, err error) {
	return cipher.EncodeGOBwithB64(nt)
}

func NTVerify(raw string) (ok bool, err error) {
	tmpNT := &NextToken{}
	if err := NTUnmarshal(raw, tmpNT); err != nil {
		return false, err
	}
	return true, nil
}
