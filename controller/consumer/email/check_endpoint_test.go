package email

func (m *mockEmail) TestCheckEndpointSuccess() {
	email := &Email{}

	b, err := email.CheckEndpoint("test@asus.com")
	m.Nil(err)
	m.Equal(true, b)
}

func (m *mockEmail) TestCheckEndpointWithInvalidEndpoint() {
	email := &Email{}

	b, err := email.CheckEndpoint("http://asus.com")
	m.Equal("invalid parameter: Endpoint must match the specified protocol", err.Error())
	m.Equal(false, b)
}
