package emaildynamic

func (m *mockEmailDynamic) TestCheckEndpointSuccess() {
	emailDynamic := &EmailDynamic{}

	b, err := emailDynamic.CheckEndpoint(_dynamicEndpoint)
	m.Nil(err)
	m.Equal(true, b)
}

func (m *mockEmailDynamic) TestCheckEndpointWithInvalidEndpoint() {
	emailDynamic := &EmailDynamic{}

	b, err := emailDynamic.CheckEndpoint("test@asus.com")
	m.Equal("invalid endpoint", err.Error())
	m.Equal(false, b)
}
