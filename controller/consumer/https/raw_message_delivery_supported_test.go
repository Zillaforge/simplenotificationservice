package https

func (m *mockHTTPs) TestRawMessageDeliverySupported() {
	https := &HTTPS{}

	m.Equal(true, https.RawMessageDeliverySupported())
}
