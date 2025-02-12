package httpdynamic

func (m *mockHTTPDynamic) TestSetConfigSuccess() {
	httpDynamic := &HTTPDynamic{}
	httpDynamic.SetConfig([]byte{})
}
