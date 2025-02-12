package httpsdynamic

func (m *mockHTTPsDynamic) TestGetKey() {
	httpsDynamic := &HTTPSDynamic{}
	m.Equal(6, httpsDynamic.GetKey())
}
