package https

func (m *mockHTTPs) TestInitPluginSuccess() {
	https := &HTTPS{}
	res := https.InitPlugin()

	m.Equal(true, res)
}
