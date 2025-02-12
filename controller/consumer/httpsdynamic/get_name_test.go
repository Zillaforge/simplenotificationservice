package httpsdynamic

func (m *mockHTTPsDynamic) TestGetName() {
	httpsDynamic := &HTTPSDynamic{}
	m.Equal("https-dynamic", httpsDynamic.GetName())
}
