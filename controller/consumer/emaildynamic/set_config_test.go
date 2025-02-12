package emaildynamic

func (m *mockEmailDynamic) TestSetConfigSuccess() {
	emailDynamic := &EmailDynamic{}

	emailDynamic.SetConfig([]byte("{\"host\": \"0.0.0.0\"}"))
	m.Equal("0.0.0.0", emailDynamic.Host)
}
