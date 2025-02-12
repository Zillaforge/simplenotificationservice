package httpdynamic

func (m *mockHTTPDynamic) TestGetName() {
	httpDynamic := &HTTPDynamic{}
	m.Equal("http-dynamic", httpDynamic.GetName())
}
