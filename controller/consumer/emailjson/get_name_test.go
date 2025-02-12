package emailjson

func (m *mockEmailJSON) TestGetNameSuccess() {
	emailJSON := &EmailJSON{}

	m.Equal("email-json", emailJSON.GetName())
}
