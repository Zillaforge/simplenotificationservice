package http

func (m *mockHTTP) TestGetKey() {
	http := &HTTP{}
	m.Equal(3, http.GetKey())
}
