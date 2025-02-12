package https

func (m *mockHTTPs) TestGetKey() {
	https := &HTTPS{}
	m.Equal(4, https.GetKey())
}
