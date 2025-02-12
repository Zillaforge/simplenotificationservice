package httpdynamic

func (m *mockHTTPDynamic) TestInitPluginSuccess() {
	httpDynamic := &HTTPDynamic{}
	res := httpDynamic.InitPlugin()

	m.Equal(true, res)
}
