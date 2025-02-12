package iam

import (
	"SimpleNotificationService/authentication/common"
	"errors"

	"go.uber.org/zap"
	protos "pegasus-cloud.com/aes/pegasusiamclient/pb"
)

// CheckProjectExist returns a error with nil is project exist
func (h *Handler) CheckProjectExist(input *common.CheckProjectExistInput) (err error) {
	project, err := h.poolHandler.GetProject(&protos.ProjectID{ID: input.ID})
	if err != nil {
		zap.L().With(zap.String("CheckProjectExist", "h.poolHandler.GetProject"), zap.String("ProjectID", input.ID)).Error(err.Error())
		return err
	}
	if project.ID == "" {
		errMesage := "can't find project"
		zap.L().With(zap.String("CheckProjectExist", "h.poolHandler.GetProject"), zap.String("ProjectID", input.ID)).Error(errMesage)
		return errors.New(errMesage)
	}
	return nil
}
