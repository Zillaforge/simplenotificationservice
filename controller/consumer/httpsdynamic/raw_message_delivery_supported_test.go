package httpsdynamic

func (m *mockHTTPsDynamic) TestRawMessageDeliverySupported() {
	httpsDynamic := &HTTPSDynamic{}

	m.Equal(true, httpsDynamic.RawMessageDeliverySupported())
}
