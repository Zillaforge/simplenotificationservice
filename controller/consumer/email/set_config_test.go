package email

func (m *mockEmail) TestSetConfigSuccess() {
	email := &Email{}

	email.SetConfig([]byte("{\"host\": \"0.0.0.0\"}"))
	m.Equal("0.0.0.0", email.Host)
}
