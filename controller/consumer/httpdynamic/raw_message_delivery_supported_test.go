package httpdynamic

func (m *mockHTTPDynamic) TestRawMessageDeliverySupported() {
	httpDynamic := &HTTPDynamic{}

	m.Equal(true, httpDynamic.RawMessageDeliverySupported())
}
