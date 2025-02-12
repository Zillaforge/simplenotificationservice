package cipher

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
)

type RSABITSIZE int

const (
	RAS_BIT_SIZE_2048 RSABITSIZE = 2048
	RAS_BIT_SIZE_4096 RSABITSIZE = 4096
)

func GenerateRsaKeyPair(bits RSABITSIZE) (*rsa.PrivateKey, *rsa.PublicKey) {
	privkey, _ := rsa.GenerateKey(rand.Reader, int(bits))
	return privkey, &privkey.PublicKey
}

func ExportRsaPrivateKeyAsPemStr(privkey *rsa.PrivateKey) string {
	privkey_bytes := x509.MarshalPKCS1PrivateKey(privkey)
	privkey_pem := pem.EncodeToMemory(
		&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: privkey_bytes,
		},
	)
	return string(privkey_pem)
}

func ParseRsaPrivateKeyFromPemStr(privPEM string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(privPEM))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	return priv, nil
}

func ExportRsaPublicKeyAsPemStr(pubkey *rsa.PublicKey) (string, error) {
	pubkey_bytes, err := x509.MarshalPKIXPublicKey(pubkey)
	if err != nil {
		return "", err
	}
	pubkey_pem := pem.EncodeToMemory(
		&pem.Block{
			Type:  "RSA PUBLIC KEY",
			Bytes: pubkey_bytes,
		},
	)

	return string(pubkey_pem), nil
}

func ParseRsaPublicKeyFromPemStr(pubPEM string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pubPEM))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	switch pub := pub.(type) {
	case *rsa.PublicKey:
		return pub, nil
	default:
		break // fall through
	}
	return nil, errors.New("key type is not RSA")
}

func ExportCertificateAsPemStr(privkey *rsa.PrivateKey, pubkey *rsa.PublicKey, template x509.Certificate) (string, error) {
	cert, err := x509.CreateCertificate(rand.Reader, &template, &template, pubkey, privkey)
	if err != nil {
		return "", err
	}

	cert_pem := pem.EncodeToMemory(
		&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: cert,
		},
	)

	return string(cert_pem), nil
}

func ParserCertFromPemStr(certPEM string) (*x509.Certificate, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}

	return cert, nil
}

func SignByPrivateKey(data []byte, shatype crypto.Hash, privkey *rsa.PrivateKey) (signed []byte, err error) {

	signed, err = rsa.SignPKCS1v15(rand.Reader, privkey, shatype, HSA(shatype, data))
	if err != nil {
		return
	}
	return
}

func SignByPrivatePEM(data []byte, shaType crypto.Hash, privPEM string) (signed []byte, err error) {
	var privKey *rsa.PrivateKey
	privKey, err = ParseRsaPrivateKeyFromPemStr(privPEM)
	if err != nil {
		return
	}
	return SignByPrivateKey(data, shaType, privKey)
}

func VerifyFromPublicKey(playload []byte, sig []byte, shaType crypto.Hash, pubKey *rsa.PublicKey) error {
	return rsa.VerifyPKCS1v15(pubKey, shaType, HSA(shaType, playload), sig)
}

func VerifyFromPublicPEM(playload []byte, sig []byte, shaType crypto.Hash, pubPEM string) (err error) {
	var pubKey *rsa.PublicKey
	pubKey, err = ParseRsaPublicKeyFromPemStr(pubPEM)
	if err != nil {
		return
	}
	return VerifyFromPublicKey(playload, sig, shaType, pubKey)
}

func VerifyFromCert(playload []byte, sig []byte, algo x509.SignatureAlgorithm, cer string) (err error) {
	var c *x509.Certificate
	c, err = ParserCertFromPemStr(cer)
	if err != nil {
		return
	}
	if c.SignatureAlgorithm != algo {
		return errors.New("sha algorithm of cert is not equal algo of input")
	}
	return c.CheckSignature(algo, playload, sig)
}
