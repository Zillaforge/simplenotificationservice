package httpsdynamic

func (m *mockHTTPsDynamic) TestSetConfigSuccess() {
	httpsDynamic := &HTTPSDynamic{}
	httpsDynamic.SetConfig([]byte{})
}
