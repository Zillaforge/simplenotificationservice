package httpdynamic

import "fmt"

func (m *HTTPDynamic) CheckEndpoint(val string) (bool, error) {
	// check if val == _endpoint
	if val != _dynamicEndpoint {
		return false, fmt.Errorf("invalid endpoint")
	}
	return true, nil
}
