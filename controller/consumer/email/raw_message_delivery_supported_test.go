package email

func (m *mockEmail) TestRawMessageDeliverySupported() {
	email := &Email{}

	m.Equal(false, email.RawMessageDeliverySupported())
}
