package httpdynamic

func (m *mockHTTPDynamic) TestCheckEndpointSuccess() {
	httpDynamic := &HTTPDynamic{}

	b, err := httpDynamic.CheckEndpoint(_dynamicEndpoint)
	m.Nil(err)
	m.Equal(true, b)
}

func (m *mockHTTPDynamic) TestCheckEndpointWithInvalidInput() {
	httpDynamic := &HTTPDynamic{}

	b, err := httpDynamic.CheckEndpoint("https://asus.com")
	m.Equal("invalid endpoint", err.Error())
	m.Equal(false, b)
}
