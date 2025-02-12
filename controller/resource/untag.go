package resource

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"encoding/xml"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// UntagResourceInput ...
type UntagResourceInput struct {
	ResourceArn string             `form:"ResourceArn" binding:"required"`
	TagKeys     []ctl.TagKeyEntity `sns:"TagKeys.TagKey" binding:"required"`
}

func (u *UntagResourceInput) TagKeysHandler(input []string) {
	u.TagKeys = append(u.TagKeys, ctl.TagKeyEntity{
		Key: input[0],
	})
}

// UntagResourceOutput ...
type UntagResourceOutput struct {
	XMLName             xml.Name `xml:"UntagResourceOutput"`
	Xmlns               string   `xml:"xmlns,attr"`
	UntagResourceResult struct {
	} `xml:"UntagResourceResult"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// UntagResource ...
func UntagResource(c *gin.Context) {
	input := &UntagResourceInput{}
	requestID := c.GetString(cnt.RequestID)
	zap.L().With(
		zap.String(cnt.Controller, "UntagResource"),
		zap.String(cnt.RequestID, requestID),
	).Debug(cnt.ControllerWork)

	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	arnResult, err := arn.ParseResourceArn(input.ResourceArn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ParseResourceArn(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("ResourceArn", input.ResourceArn),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Bad Request",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if arnResult.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, requestID), zap.String("arnInfo.ProjectID", arnResult.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidClientTokenId",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	untagResourceInput := &sns.UntagResourceInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: arnResult.ProjectID,
				RequestID: requestID,
			},
		},
		TopicName: arnResult.TopicName,
		TagKeys:   input.TagKeys,
	}

	if err := sns.UntagResource(untagResourceInput); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.UntagResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("UntagResourceInput", untagResourceInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	render.XML(c, http.StatusOK, &UntagResourceOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
