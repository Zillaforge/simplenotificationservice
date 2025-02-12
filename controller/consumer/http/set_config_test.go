package http

func (m *mockHTTP) TestSetConfigSuccess() {
	http := &HTTP{}
	http.SetConfig([]byte{})
}
