package utility

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

func GetCertFilename(topicID string) (fn string, err error) {
	fn = strings.ReplaceAll(topicID, "-", "")
	return fn, nil
}

func GetCertTopicID(fn string) (topicID string, err error) {
	u, err := uuid.Parse(fn)
	if err != nil {
		return "", fmt.Errorf("invalid input: %v", err)
	}
	return u.String(), nil
}
