package https

func (m *mockHTTPs) TestCheckEndpointSuccess() {
	https := &HTTPS{}

	b, err := https.CheckEndpoint("https://asus.com")
	m.Nil(err)
	m.Equal(true, b)
}

func (m *mockHTTPs) TestCheckEndpointWithInvalidInput() {
	https := &HTTPS{}

	b, err := https.CheckEndpoint("http://asus.com")
	m.Equal("invalid parameter: Endpoint must match the specified protocol", err.Error())
	m.Equal(false, b)
}
