package https

func (m *mockHTTPs) TestGetName() {
	https := &HTTPS{}
	m.Equal("https", https.GetName())
}
