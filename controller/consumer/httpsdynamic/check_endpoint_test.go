package httpsdynamic

func (m *mockHTTPsDynamic) TestCheckEndpointSuccess() {
	httpsDynamic := &HTTPSDynamic{}

	b, err := httpsDynamic.CheckEndpoint(_dynamicEndpoint)
	m.Nil(err)
	m.Equal(true, b)
}

func (m *mockHTTPsDynamic) TestCheckEndpointWithInvalidInput() {
	httpsDynamic := &HTTPSDynamic{}

	b, err := httpsDynamic.CheckEndpoint("http://asus.com")
	m.Equal("invalid endpoint", err.Error())
	m.Equal(false, b)
}
