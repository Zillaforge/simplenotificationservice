package iam

import (
	"SimpleNotificationService/authentication/common"

	"go.uber.org/zap"
	protos "pegasus-cloud.com/aes/pegasusiamclient/pb"
)

func (h *Handler) GetMembershipByUser(input *common.GetMembershipByUserInput) (output *common.GetMembershipByUserOutput, err error) {
	pInfo, err := h.poolHandler.GetProject(&protos.ProjectID{
		ID: input.ProjectID,
	})
	if err != nil {
		zap.L().With(zap.String("GetProject", "h.poolHandler.GetProject"),
			zap.String("projectId", input.ProjectID),
		).Error(err.Error())
		return nil, err
	}

	mInfo, err := h.poolHandler.GetMembershipByUser(&protos.MemUserProjectInput{
		ProjectID: input.ProjectID,
		UserID:    input.UserID,
	})
	if err != nil {
		zap.L().With(zap.String("GetMembershipByProject", "h.poolHandler.GetMembershipByUser"),
			zap.String("projectId", input.ProjectID),
		).Error(err.Error())
		return nil, err
	}

	output = &common.GetMembershipByUserOutput{
		Member: common.UserInfo{
			UserID:      mInfo.UserID,
			UserName:    mInfo.DisplayName,
			ProjectID:   mInfo.ProjectID,
			ProjectName: pInfo.DisplayName,
			Email:       mInfo.Email,
		},
	}

	return output, nil
}
