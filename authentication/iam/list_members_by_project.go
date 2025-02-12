package iam

import (
	"SimpleNotificationService/authentication/common"

	"go.uber.org/zap"
	protos "pegasus-cloud.com/aes/pegasusiamclient/pb"
)

func (h *Handler) ListMembershipsByProject(input *common.ListMembershipsByProjectInput) (output *common.ListMembershipsByProjectOutput, err error) {
	pInfo, err := h.poolHandler.GetProject(&protos.ProjectID{
		ID: input.ProjectID,
	})
	if err != nil {
		zap.L().With(zap.String("GetProject", "h.poolHandler.GetProject"),
			zap.String("projectId", input.ProjectID),
		).Error(err.Error())
		return nil, err
	}

	mInfo, err := h.poolHandler.ListMembershipsByProject(&protos.ListMembershipByProjectInput{
		ProjectID: input.ProjectID,
		Data: &protos.LimitOffset{
			Limit:  -1,
			Offset: 0,
		},
	})
	if err != nil {
		zap.L().With(zap.String("ListMembershipsByProject", "h.poolHandler.ListMembershipsByProject"),
			zap.String("projectId", input.ProjectID),
		).Error(err.Error())
		return nil, err
	}

	output = &common.ListMembershipsByProjectOutput{}
	for _, member := range mInfo.Data {
		if input.TargetRoleMap[member.TenantRole] {
			output.Members = append(output.Members, common.UserInfo{
				UserID:      member.UserID,
				UserName:    member.DisplayName,
				ProjectID:   member.ProjectID,
				ProjectName: pInfo.DisplayName,
				Email:       member.Email,
			})
		}
	}

	return output, nil
}
