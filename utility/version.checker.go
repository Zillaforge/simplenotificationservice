package utility

import (
	"strings"
)

// IsCVMatchWithSV is used to verify whether configuration is the same version as system or not.
func IsCVMatchWithSV(configVersion string, systemVersion string) bool {
	apiVersionStruct := strings.Split(configVersion, ".")
	versionStruct := strings.Split(systemVersion, ".")
	if len(apiVersionStruct) != len(versionStruct) {
		return false
	}
	if apiVersionStruct[0] == versionStruct[0] && apiVersionStruct[1] == versionStruct[1] {
		return true
	}
	return false
}
