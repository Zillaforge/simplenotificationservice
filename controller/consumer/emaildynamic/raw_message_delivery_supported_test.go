package emaildynamic

func (m *mockEmailDynamic) TestRawMessageDeliverySupported() {
	emailDynamic := &EmailDynamic{}

	m.Equal(false, emailDynamic.RawMessageDeliverySupported())
}
