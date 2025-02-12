package iam

import (
	"SimpleNotificationService/authentication/common"

	"go.uber.org/zap"
)

func (h *Handler) GetAdminProject(input *common.GetAdminProjectInput) (output *common.GetAdminProjectOutput, err error) {
	projectID, err := h.poolHandler.GetAdminProject()
	if err != nil {
		zap.L().With(
			zap.String("GetAdminProject", "h.poolHandler.GetAdminProject"),
		).Error(err.Error())
		return nil, err
	}
	output = &common.GetAdminProjectOutput{
		ID: projectID.ID,
	}

	return output, nil
}
