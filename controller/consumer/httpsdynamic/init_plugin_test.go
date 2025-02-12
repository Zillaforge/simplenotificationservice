package httpsdynamic

func (m *mockHTTPsDynamic) TestInitPluginSuccess() {
	httpsDynamic := &HTTPSDynamic{}
	res := httpsDynamic.InitPlugin()

	m.Equal(true, res)
}
