package email

func (m *mockEmail) TestGetNameSuccess() {
	email := &Email{}

	m.Equal("email", email.GetName())
}
