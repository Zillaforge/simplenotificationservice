package utility

import (
	"SimpleNotificationService/utility/cipher"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockConfirmSubscriptionToken struct {
	tests.BaseSuite
}

func TestConfirmSubscriptionToken(t *testing.T) {
	s := &mockConfirmSubscriptionToken{}
	s.Origin = s
	suite.Run(t, s)
}

func (t *mockConfirmSubscriptionToken) TestSuccessGenX509() {
	privPEM, pubPEM, cert := GenX509("example.ci.asus.com", "pegasus", "TW")

	privPEMArgs := strings.Split(strings.TrimSuffix(privPEM, "\n"), "\n")
	t.Equal("-----BEGIN RSA PRIVATE KEY-----", privPEMArgs[0])
	t.Equal("-----END RSA PRIVATE KEY-----", privPEMArgs[len(privPEMArgs)-1])

	pubPEMArgs := strings.Split(strings.TrimSuffix(pubPEM, "\n"), "\n")
	t.Equal("-----BEGIN RSA PUBLIC KEY-----", pubPEMArgs[0])
	t.Equal("-----END RSA PUBLIC KEY-----", pubPEMArgs[len(pubPEMArgs)-1])

	certArgs := strings.Split(strings.TrimSuffix(cert, "\n"), "\n")
	t.Equal("-----BEGIN CERTIFICATE-----", certArgs[0])
	t.Equal("-----END CERTIFICATE-----", certArgs[len(certArgs)-1])

	x509, err := cipher.ParserCertFromPemStr(cert)
	t.Nil(err)
	t.Equal("example.ci.asus.com", x509.Issuer.CommonName)
	t.Equal([]string{"pegasus"}, x509.Issuer.Organization)
	t.Equal([]string{"TW"}, x509.Issuer.Country)
}

func (t *mockConfirmSubscriptionToken) TestSuccessSignMessageB64() {
	signedStr, err := SignMessageB64(signatureStruct, privPEM)
	t.Nil(err)
	t.Equal(signedB64, signedStr)
}

func (t *mockConfirmSubscriptionToken) TestSuccessVerifyMessageB64() {
	b, err := VerifyMessageB64(signatureStruct, signedB64, cert)
	t.Nil(err)
	t.True(b)
}

var (
	signatureStruct = struct {
		Message      string
		MessageId    string
		SubscribeURL string
		Timestamp    string
		Token        string
		TopicArn     string
		Type         string
	}{
		Message:      "MOCK_MESSAGE",
		MessageId:    "ac94ca3c-2376-43df-a5e2-2e2c39595630",
		SubscribeURL: "MOCK_SUBSCRIBEURL",
		Timestamp:    "0000-00-00T00:00:00.000Z",
		Token:        "MOCK_TOKEN",
		TopicArn:     "arn:aws:sns:MOCK_REGION:MOCK_PROJECT_ID:MOCK_TOPIC_NAME",
		Type:         "SubscriptionConfirmation",
	}
)

const (
	signedB64        = "nfbvyBeeikhSjmNP/9aBM0CU5f17/hW0JRm55gn4tLWlMstUNfqfAj82vbb2xWBi/n6IZxmhjMONS1M0PYKFGMwfMVSdBCN9TE/rACiDhnqlRH0fKl5VmCURmRwp3hd4cNVfgGbPhyMn935zj/HnSZ6atg9M1XttjElR+S82dUco+Hh9XCB5FY7ya0oheCGSKZz+KiyIjHP+ig+hWveH0gR4WyagNA8qBYKo2Kkybv+k/7SMVKWk7yCVRTiDNjxFGsfK1GY9rhRbswG9mRQVBcFdJhrqBLPz0C2LQd5R1sCdkh1C62Nx1VQLvnSYyXyu34/k04N6jAUIuj+1QWyatA=="
	privPEM   string = `
-----BEGIN RSA PRIVATE KEY-----
MIIEogIBAAKCAQEA+JwZnn48E8AHZQrrOTIWod4JZNk6yCAuzPCcnyt6+VKvY2vo
YiF7fbcjkFeYCTutKTx2SwiBX8GVL6jZxem9d8yHPDF3UFQ30Dk/xQ77y0jGqgJL
ivaMrL5eEJ80wibywgyjLAkMvguBzcwnI4OqJYCApYzQWzn7bpyefKDzE1WZP6CZ
5xs6Ah71npua7TQc9JIjUoOZyPlAhN3dNbhyWUDyO6tOnW8qvOlMfHCHDxLmOiia
RKHhh2XhfyXCyXKNGp68uT14l3VOTNipar0G3CFPHU3uqk0jzOYZACNB6gLJuB3y
9pdhnBNfgwS93iu6o46uKExexVSfjtxWfmDu8wIDAQABAoIBAFEBO+/Cnfypcz9f
IWnPgkRXvqPXjCmtItKwC7hpSHZ4lKFGhb+DvWMnCzV69RT9Ftz60Gh+avkycFPJ
Jrwv/wZL5DyeuYu5BT6ZiMfCrBR+sAyxFsA+uXOHy8qKtXwViL/lsj0k7bv2r+LI
hHAz9HqntkM68KDo8Z4G9jURlGJVu2PXw+XtyFn92N4S+3l28gwAXAAcvRXBFss5
/cHunnsIhnOiqv5oZr+fZV2oqU0JddHgIV+c5SHKFz+tdGLvts/8fEai3JWMeuV3
8RueK3YSdoaZAJCMTsW5QjD4zghaBj53jERGrJuxiJETLE7LKgIJrGGMYqm3+N4R
/706sKECgYEA/XnpSuxSeB2esBlv+br/Z3DpjrF8YgvF+4Q1hCwIYjBLihJFdnDP
KyRXfDhs2uYzHSuoSU7ex+hVPE3fjhZ6Sz0MsSwe10/7RY8E/QkjLAfeVVKJgcz4
4c642GgWkI2z+w/7U+FDzXoTFPlHbeCVvrA+0tklXMFp+llfua/wsikCgYEA+xXI
3NRy/Ta9L62lIBmNgDn/O4y2BJ1bZmwi1VWX/EmUNhKCtHXC6zEDHayNgOKc86vc
hBTheD/c0awTKJYNdK0GpBodCGwf2ie/Bb96jVt3sYmOXh/OZ1MHus0AmLLW3kij
ZFF/NK1Hz43LcTLkf53QiPVTgZgua7AqX93f07sCgYAHTF5SQPGy8a9jBKh7uU2n
TdH7wNKDBDHEJy9fSeFH6noSVKpZWbAtXtOCCSHhP6WTHnGvAq1ZdjAWF2vrbGxD
BFP8Off9XRkwDIkpO/0eRG+7Zy/8Y8l6vvgFiyGzMdFP1kr3RFIudWhdPzw2RrQp
FGwKqCPyQsNpaO9fqlg02QKBgDij8WvfgREeCA95XIahPQpwCuOkGmtwE+5G9pSp
el+vOX/5LQMIjbAAnnNTOZiZhk5xto0VKMe3oFisOKYvM1nermDWgzYjLgxIaw8g
4sSAnb+vCC6zfhxQ3q2FEV1g+peqSzGWMNvxOwHXOs2ObX1cXG6I6Q2TBuXEF8sI
gjWBAoGAWiFe7fmF1dfL262NN/c+Pu+gQY+QG0WTakLOLnfypeRkcAJSr/rRtNiz
YXQCi1gaue3KxRE9NC1wFTy92frNh22z+osydYuIM95UYNzZwhxy0i9WRv+7gIdb
KvS8DOh3SryX882y5x2bVHPf8eIaxQuEpO1O2CJavvYh+f/EXxU=
-----END RSA PRIVATE KEY-----
	`
	pubPEM string = `
-----BEGIN RSA PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA+JwZnn48E8AHZQrrOTIW
od4JZNk6yCAuzPCcnyt6+VKvY2voYiF7fbcjkFeYCTutKTx2SwiBX8GVL6jZxem9
d8yHPDF3UFQ30Dk/xQ77y0jGqgJLivaMrL5eEJ80wibywgyjLAkMvguBzcwnI4Oq
JYCApYzQWzn7bpyefKDzE1WZP6CZ5xs6Ah71npua7TQc9JIjUoOZyPlAhN3dNbhy
WUDyO6tOnW8qvOlMfHCHDxLmOiiaRKHhh2XhfyXCyXKNGp68uT14l3VOTNipar0G
3CFPHU3uqk0jzOYZACNB6gLJuB3y9pdhnBNfgwS93iu6o46uKExexVSfjtxWfmDu
8wIDAQAB
-----END RSA PUBLIC KEY-----
	`

	cert string = `
-----BEGIN CERTIFICATE-----
MIIDBzCCAe+gAwIBAgIB/zANBgkqhkiG9w0BAQsFADA9MQswCQYDVQQGEwJUVzEQ
MA4GA1UEChMHcGVnYXN1czEcMBoGA1UEAxMTZXhhbXBsZS5jaS5hc3VzLmNvbTAe
Fw03MDAxMDEwMDE2NDBaFw03MDAxMDIwMzQ2NDBaMD0xCzAJBgNVBAYTAlRXMRAw
DgYDVQQKEwdwZWdhc3VzMRwwGgYDVQQDExNleGFtcGxlLmNpLmFzdXMuY29tMIIB
IjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA+JwZnn48E8AHZQrrOTIWod4J
ZNk6yCAuzPCcnyt6+VKvY2voYiF7fbcjkFeYCTutKTx2SwiBX8GVL6jZxem9d8yH
PDF3UFQ30Dk/xQ77y0jGqgJLivaMrL5eEJ80wibywgyjLAkMvguBzcwnI4OqJYCA
pYzQWzn7bpyefKDzE1WZP6CZ5xs6Ah71npua7TQc9JIjUoOZyPlAhN3dNbhyWUDy
O6tOnW8qvOlMfHCHDxLmOiiaRKHhh2XhfyXCyXKNGp68uT14l3VOTNipar0G3CFP
HU3uqk0jzOYZACNB6gLJuB3y9pdhnBNfgwS93iu6o46uKExexVSfjtxWfmDu8wID
AQABoxIwEDAOBgNVHQ8BAf8EBAMCAgQwDQYJKoZIhvcNAQELBQADggEBAHO+gQ+q
t4rI3temp3uMB4ZSwVlzqY+XQl7s4APZSg1J/9dCjow8cLHquT7W4nLZeCBl65ja
grgfUzWz+OxdVURrUkK6ZtWrDyc6vJzwd3XuknTH2kFgaabnb0S9Wz2u9OZQtBey
55W/F/bg3nnI+ip/QcoGVvCdRzR32/adZi7zBT89BlQK+ZCT8Q5U3LgIYeMBC0OK
NOMUTHL00w92OQ7fzxAf+7KY1G2wGbSfRqAczyn+XE8bXiRC06v3qBCCKX/4/ZZz
RzIrba28DHGXjU9n28UcvMN1BdFcLKbRXyjacfcdxfFD+JU3Pty0f3KLac/rB5/L
9qSoBlafnlfvqvg=
-----END CERTIFICATE-----
`
)
