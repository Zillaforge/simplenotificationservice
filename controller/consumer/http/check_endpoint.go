package http

import (
	"errors"
	"regexp"
)

func (m *HTTP) CheckEndpoint(val string) (bool, error) {
	re := regexp.MustCompile(`^http://.*`)
	if !re.MatchString(val) {
		errMessage := "invalid parameter: Endpoint must match the specified protocol"
		return false, errors.New(errMessage)
	}
	return true, nil
}
