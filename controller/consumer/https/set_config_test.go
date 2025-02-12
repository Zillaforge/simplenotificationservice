package https

func (m *mockHTTPs) TestSetConfigSuccess() {
	https := &HTTPS{}
	https.SetConfig([]byte{})
}
