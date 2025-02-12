package iam

import (
	"SimpleNotificationService/authentication/common"

	"go.uber.org/zap"
	protos "pegasus-cloud.com/aes/pegasusiamclient/pb"
)

func (h *Handler) GetUser(input *common.GetUserInput) (output *common.GetUserOutput, err error) {
	userInfo, err := h.poolHandler.GetUser(&protos.UserID{
		ID: input.ID,
	})
	if err != nil {
		zap.L().With(zap.String("GetUser", "h.poolHandler.GetUser"),
			zap.String("userID", input.ID),
		).Error(err.Error())
		return nil, err
	}
	output = &common.GetUserOutput{
		ID:          userInfo.ID,
		DisplayName: userInfo.DisplayName,
		Email:       userInfo.Email,
	}

	return output, nil
}
