package emailjson

import (
	"fmt"
	"regexp"
)

func (m *EmailJSON) CheckEndpoint(val string) (bool, error) {
	re := regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
	if !re.MatchString(val) {
		return false, fmt.Errorf("invalid parameter: Endpoint must match the specified protocol")
	}
	return true, nil
}
