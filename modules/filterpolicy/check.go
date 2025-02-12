package filterpolicy

import "SimpleNotificationService/utility"

func CheckFormat(policyStr string) error {
	_, err := convertPolicy2OpaFormat("", utility.StrToBytes(policyStr))
	if err != nil {
		return err
	}

	return nil
}
