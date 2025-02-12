package iam

import (
	"SimpleNotificationService/authentication/common"
	"fmt"

	"go.uber.org/zap"
	protos "pegasus-cloud.com/aes/pegasusiamclient/pb"
	"pegasus-cloud.com/aes/toolkits/awsv4"
)

// GetCredential returns a common.Credential structure if user is exist in iam service by access key
// otherwise, returns a error message.
func (h *Handler) GetCredential(input *common.GetCredentialInput) (output *awsv4.GetCredentialOutput, err error) {
	credential, err := h.poolHandler.GetSecret(&protos.Access{Key: input.AccessKey})
	if err != nil {
		zap.L().With(zap.String("GetCredential", "h.poolHandler.GetSecret"), zap.String("accesskey", input.AccessKey)).Error(err.Error())
		return nil, err
	}

	uInfo, err := h.poolHandler.GetUser(&protos.UserID{ID: credential.UserID})
	if err != nil {
		zap.L().With(zap.String("GetCredential", "h.poolHandler.GetUser"),
			zap.String("accesskey", input.AccessKey),
			zap.String("userid", credential.UserID)).Error(err.Error())
		return nil, err
	}
	if uInfo.Frozen {
		zap.L().With(zap.String("GetCredential", "h.poolHandler.GetUser"),
			zap.String("accesskey", input.AccessKey),
			zap.String("userId", credential.UserID),
			zap.Bool("frozen", uInfo.Frozen),
		).Warn(fmt.Sprintf("user (%s) is frozen", uInfo.ID))
		return nil, fmt.Errorf("the user(%s) is frozen", uInfo.ID)
	}

	pInfo, err := h.poolHandler.GetProject(&protos.ProjectID{ID: credential.ProjectID})
	if err != nil {
		zap.L().With(zap.String("GetCredential", "h.poolHandler.GetProject"),
			zap.String("accesskey", input.AccessKey),
			zap.String("projectId", credential.ProjectID)).Error(err.Error())
		return nil, err
	}
	if pInfo.Frozen {
		zap.L().With(zap.String("GetCredential", "h.poolHandler.GetProject"),
			zap.String("accesskey", input.AccessKey),
			zap.String("projectId", credential.ProjectID),
			zap.Bool("frozen", pInfo.Frozen),
		).Warn(fmt.Sprintf("project (%s) is frozen", pInfo.ID))
		return nil, fmt.Errorf("the project(%s) is frozen", pInfo.ID)
	}

	mInfo, err := h.poolHandler.GetMembership(&protos.MemUserProjectInput{
		UserID:    credential.UserID,
		ProjectID: credential.ProjectID,
	})
	if err != nil {
		zap.L().With(zap.String("GetCredential", "h.poolHandler.GetMembership"),
			zap.String("accesskey", input.AccessKey),
			zap.String("projectId", credential.ProjectID),
			zap.String("userId", credential.UserID)).Error(err.Error())
		return nil, err
	}
	if mInfo.Frozen {
		zap.L().With(zap.String("GetCredential", "h.poolHandler.GetMembership"),
			zap.String("accesskey", input.AccessKey),
			zap.String("projectId", credential.ProjectID),
			zap.String("userId", credential.UserID),
			zap.Bool("frozen", mInfo.Frozen),
		).Warn(fmt.Sprintf("member (%s) is frozen at project (%s)", mInfo.UserID, mInfo.ProjectID))
		return nil, fmt.Errorf("the member is frozen")
	}

	return &awsv4.GetCredentialOutput{
		ProjectID: credential.ProjectID,
		UserID:    credential.UserID,
		Secret:    credential.Secret,
	}, nil
}
