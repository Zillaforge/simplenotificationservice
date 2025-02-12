package http

func (m *mockHTTP) TestCheckEndpointSuccess() {
	http := &HTTP{}

	b, err := http.CheckEndpoint("http://asus.com")
	m.Nil(err)
	m.Equal(true, b)
}

func (m *mockHTTP) TestCheckEndpointWithInvalidInput() {
	http := &HTTP{}

	b, err := http.CheckEndpoint("https://asus.com")
	m.Equal("invalid parameter: Endpoint must match the specified protocol", err.Error())
	m.Equal(false, b)
}
