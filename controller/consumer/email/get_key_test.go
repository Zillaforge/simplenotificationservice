package email

func (m *mockEmail) TestGetKeySuccess() {
	email := &Email{}

	m.Equal(0, email.GetKey())
}
