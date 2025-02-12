package http

func (m *mockHTTP) TestInitPluginSuccess() {
	http := &HTTP{}
	res := http.InitPlugin()

	m.Equal(true, res)
}
