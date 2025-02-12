package core

type nonAuth struct {
	Auth
	insecureSkipVerify bool
}

func NonAuth(insecureSkipVerify bool) Auth {
	return &nonAuth{insecureSkipVerify: insecureSkipVerify}
}

func (a *nonAuth) Start(server *ServerInfo) (string, []byte, error) {
	return "LOGIN", []byte{}, nil
}

func (a *nonAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	return nil, nil
}

func (a *nonAuth) InsecureSkipVerify() bool {
	return a.insecureSkipVerify
}

func (a *nonAuth) HasAuth() bool {
	return false
}
