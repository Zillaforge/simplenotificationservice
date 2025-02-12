package http

func (m *mockHTTP) TestGetName() {
	http := &HTTP{}
	m.Equal("http", http.GetName())
}
