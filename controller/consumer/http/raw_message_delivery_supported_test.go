package http

func (m *mockHTTP) TestRawMessageDeliverySupported() {
	http := &HTTP{}

	m.Equal(true, http.RawMessageDeliverySupported())
}
