package email

import (
	"errors"
	"regexp"
)

func (m *Email) CheckEndpoint(val string) (bool, error) {
	re := regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+\\/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
	if !re.MatchString(val) {
		errMessage := "invalid parameter: Endpoint must match the specified protocol"
		return false, errors.New(errMessage)
	}
	return true, nil
}
