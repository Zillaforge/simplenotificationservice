package authentication

import (
	"SimpleNotificationService/authentication/common"
	"SimpleNotificationService/authentication/iam"
	"SimpleNotificationService/services"
	"fmt"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/awsv4"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

const (
	// IAMType is a authentication type, it must have a IAM server to verify users
	_iamType            = "iam"
	_iamServiceModeType = ""
)

var provider Provider

// Provider define functions which can be implemented for authentication
type Provider interface {
	GetCredential(input *common.GetCredentialInput) (output *awsv4.GetCredentialOutput, err error)
	CheckProjectExist(input *common.CheckProjectExistInput) (err error)
	GetUser(input *common.GetUserInput) (output *common.GetUserOutput, err error)
	ListMembershipsByProject(input *common.ListMembershipsByProjectInput) (output *common.ListMembershipsByProjectOutput, err error)
	GetAdminProject(input *common.GetAdminProjectInput) (output *common.GetAdminProjectOutput, err error)
	GetMembershipByUser(input *common.GetMembershipByUserInput) (output *common.GetMembershipByUserOutput, err error)
}

// New creates a new authentication instance
func New(service string) {
	kind := services.ServiceMap[service].Kind
	switch kind {
	case _iamType:
		zap.L().Info(fmt.Sprintf("Authentication is %s(%s) service mode", kind, service))
		provider = iam.New(iam.WithServiceName(mviper.GetString("authentication.service")))
	default:
		panic(fmt.Errorf("authentication does not support %s mode", kind))
	}
}

// Use returns authentication instance which is created by authentication.New() function
func Use() Provider {
	return provider
}

// Replace replaces global provider by p
func Replace(p Provider) {
	provider = p
}
