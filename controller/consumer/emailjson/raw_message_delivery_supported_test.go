package emailjson

func (m *mockEmailJSON) TestRawMessageDeliverySupported() {
	emailJSON := &EmailJSON{}

	m.Equal(false, emailJSON.RawMessageDeliverySupported())
}
