package cipher

import (
	"bytes"
	"encoding/base64"
	"encoding/gob"
)

// EncodeGOBwithB64 ...
func EncodeGOBwithB64(e interface{}) (encodedData string, err error) {
	var b []byte
	if b, err = EncodeGOB(e); err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(b), nil
}

// EncodeGOB ...
func EncodeGOB(e interface{}) (encodeData []byte, err error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err = enc.Encode(e); err != nil {
		return []byte{}, err
	}
	return buf.Bytes(), nil
}

// DecodeGOBfromB64 ...
func DecodeGOBfromB64(b64 string, d interface{}) (err error) {
	var b []byte

	if b, err = base64.StdEncoding.DecodeString(b64); err != nil {
		return err
	}
	if err = DecodeGOB(b, d); err != nil {
		return err
	}
	return nil
}

// DecodeGOB ...
func DecodeGOB(b []byte, d interface{}) (err error) {
	var buf bytes.Buffer
	buf.Write(b)
	dec := gob.NewDecoder(&buf)
	return dec.Decode(d)
}
