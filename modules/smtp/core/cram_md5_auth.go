package core

import (
	"crypto/hmac"
	"crypto/md5"
	"fmt"
)

type cramMD5Auth struct {
	username, secret   string
	insecureSkipVerify bool
}

// CRAMMD5Auth returns an Auth that implements the CRAM-MD5 authentication
// mechanism as defined in RFC 2195.
// The returned Auth uses the given username and secret to authenticate
// to the server using the challenge-response mechanism.
func CRAMMD5Auth(username, secret string, insecureSkipVerify bool) Auth {
	return &cramMD5Auth{username, secret, insecureSkipVerify}
}

func (a *cramMD5Auth) Start(server *ServerInfo) (string, []byte, error) {
	return "CRAM-MD5", nil, nil
}

func (a *cramMD5Auth) Next(fromServer []byte, more bool) ([]byte, error) {
	if more {
		d := hmac.New(md5.New, []byte(a.secret))
		d.Write(fromServer)
		s := make([]byte, 0, d.Size())
		return []byte(fmt.Sprintf("%s %x", a.username, d.Sum(s))), nil
	}
	return nil, nil
}

func (a *cramMD5Auth) InsecureSkipVerify() bool {
	return a.insecureSkipVerify
}

func (a *cramMD5Auth) HasAuth() bool {
	return true
}
