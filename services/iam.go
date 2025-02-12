package services

import (
	"reflect"

	"pegasus-cloud.com/aes/pegasusiamclient/iam"
	iamUtil "pegasus-cloud.com/aes/pegasusiamclient/utility"
)

type IAMInput struct {
	Name                    string
	Hosts, TLS, ConnPerHost interface{}
}

func InitIAM(input *IAMInput) (err error) {
	const _defaultConn int = 3
	_connection, err := iam.New(iam.PoolProvider{
		Mode: iam.TCPMode,
		TCPProvider: iam.TCPProvider{
			Hosts: func(input interface{}) (output []string) {
				if input != nil {
					for _, host := range input.([]interface{}) {
						if reflect.TypeOf(host).Kind() == reflect.String {
							output = append(output, host.(string))
						}
					}
					return output
				}
				return []string{}
			}(input.Hosts),
			TLS: iam.TLSConfig{
				Enable: func(input map[string]interface{}) (output bool) {
					if input != nil &&
						input["enable"] != nil &&
						reflect.TypeOf(input["enable"]).Kind() != reflect.Bool {
						return input["enable"].(bool)
					}
					return false
				}(interface2map(input.TLS)),
				CertPath: func(input map[string]interface{}) (output string) {
					if input != nil &&
						input["cert_path"] != nil {
						return input["cert_path"].(string)
					}
					return ""
				}(interface2map(input.TLS)),
			},
			ConnPerHost: func(input interface{}) (output int) {
				if input != nil &&
					reflect.TypeOf(input).Kind() != reflect.Int {
					return input.(int)
				}
				return _defaultConn
			}(input.ConnPerHost),
		},
		RouteResponseType: iamUtil.JSON,
	})
	if err != nil {
		return err
	}
	ServiceMap[input.Name] = &Service{
		Kind: _iamKind,
		Conn: _connection,
	}
	return nil
}
