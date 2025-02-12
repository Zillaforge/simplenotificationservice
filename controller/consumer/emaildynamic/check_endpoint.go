package emaildynamic

import "fmt"

// CheckEndpoint ...
// email-dynamic should be subscribed with Endpoint = '_endpoint'
func (m *EmailDynamic) CheckEndpoint(val string) (bool, error) {
	// check if val == _endpoint
	if val != _dynamicEndpoint {
		return false, fmt.Errorf("invalid endpoint")
	}
	return true, nil
}
