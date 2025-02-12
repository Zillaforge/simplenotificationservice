package emaildynamic

func (m *mockEmailDynamic) TestGetKey() {
	emailDynamic := &EmailDynamic{}

	m.Equal(2, emailDynamic.GetKey())
}
