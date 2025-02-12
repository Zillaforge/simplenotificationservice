package utility

import (
	"SimpleNotificationService/utility/cipher"
	"bytes"
	"crypto"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"math/big"
	"reflect"
	"time"
)

const (
	_shaAlgo     = crypto.SHA256
	_x509SHAAlgo = x509.SHA256WithRSA
)

type SignedFields []string

var (
	_type1 SignedFields = []string{"Message", "MessageId", "SubscribeURL", "Timestamp", "Token", "TopicArn", "Type"}
)

func GenX509(ComName, Orig, Contry string) (privPEM, pubPEM, cert string) {
	tmp := x509.Certificate{
		Version:      3,
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName:   ComName,
			Organization: []string{Orig},
			Country:      []string{Contry},
		},
		NotBefore:          time.Unix(1000, 0),
		NotAfter:           time.Unix(100000, 0),
		SignatureAlgorithm: _x509SHAAlgo,
		KeyUsage:           x509.KeyUsageCertSign,
	}
	priv, pub := cipher.GenerateRsaKeyPair(cipher.RAS_BIT_SIZE_2048)

	privPEM = cipher.ExportRsaPrivateKeyAsPemStr(priv)
	pubPEM, _ = cipher.ExportRsaPublicKeyAsPemStr(pub)
	cert, _ = cipher.ExportCertificateAsPemStr(priv, pub, tmp)

	return
}

func SignMessageB64(v interface{}, privatePEM string) (signedB64 string, err error) {
	var b []byte
	b, err = cipher.SignByPrivatePEM(buildCanonical(v, _type1), _shaAlgo, privatePEM)
	if err != nil {
		return
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

func VerifyMessageB64(v interface{}, signature string, cert string) (verified bool, err error) {
	var sigB []byte
	if sigB, err = base64.StdEncoding.DecodeString(signature); err != nil {
		return
	}

	err = cipher.VerifyFromCert(buildCanonical(v, _type1), sigB, _x509SHAAlgo, cert)
	if err != nil {
		return
	}
	return true, nil
}

// buildCanonical reference https://docs.aws.amazon.com/sns/latest/dg/sns-verify-signature-of-message.html
func buildCanonical(v interface{}, fieldType SignedFields) []byte {
	var (
		builtSignature bytes.Buffer
	)

	for _, key := range fieldType {
		reflectedStruct := reflect.ValueOf(v)
		field := reflect.Indirect(reflectedStruct).FieldByName(key)
		value := field.String()
		if field.IsValid() && value != "" {
			builtSignature.WriteString(key + "\n")
			builtSignature.WriteString(value + "\n")
		}
	}
	return builtSignature.Bytes()
}
