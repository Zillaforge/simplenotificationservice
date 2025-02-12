package emaildynamic

func (m *mockEmailDynamic) TestGetName() {
	emailDynamic := &EmailDynamic{}

	m.Equal("email-dynamic", emailDynamic.GetName())
}
