package httpdynamic

func (m *mockHTTPDynamic) TestGetKey() {
	httpDynamic := &HTTPDynamic{}
	m.Equal(5, httpDynamic.GetKey())
}
