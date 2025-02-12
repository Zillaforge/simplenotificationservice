package emailjson

func (m *mockEmailJSON) TestCheckEndpointSuccess() {
	emailJSON := &EmailJSON{}

	b, err := emailJSON.CheckEndpoint("test@asus.com")
	m.Nil(err)
	m.Equal(true, b)
}

func (m *mockEmailJSON) TestCheckEndpointWithInvalidEndpoint() {
	emailJSON := &EmailJSON{}

	b, err := emailJSON.CheckEndpoint("http://asus.com")
	m.Equal("invalid parameter: Endpoint must match the specified protocol", err.Error())
	m.Equal(false, b)
}
