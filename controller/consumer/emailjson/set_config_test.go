package emailjson

func (m *mockEmailJSON) TestSetConfigSuccess() {
	emailJSON := &EmailJSON{}

	emailJSON.SetConfig([]byte("{\"host\": \"0.0.0.0\"}"))
	m.Equal("0.0.0.0", emailJSON.Host)
}
