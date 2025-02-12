package https

import (
	"errors"
	"regexp"
)

func (m *HTTPS) CheckEndpoint(val string) (bool, error) {
	re := regexp.MustCompile(`^https://.*`)
	if !re.MatchString(val) {
		errMessage := "invalid parameter: Endpoint must match the specified protocol"
		return false, errors.New(errMessage)
	}
	return true, nil
}
