package emailjson

func (m *mockEmailJSON) TestGetKeySuccess() {
	emailJSON := &EmailJSON{}

	m.Equal(1, emailJSON.GetKey())
}
