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

// ListTagsForResourceInput ...
type ListTagsForResourceInput struct {
	ResourceArn string `form:"ResourceArn" binding:"required"`
}

// ListTagsForResourceOutput ...
type ListTagsForResourceOutput struct {
	XMLName                   xml.Name `xml:"ListTagsForResourceResponse"`
	Xmlns                     string   `xml:"xmlns,attr"`
	ListTagsForResourceResult struct {
		XMLName xml.Name `xml:"ListTagsForResourceResult"`
		Tags    struct {
			XMLName xml.Name        `xml:"Tags"`
			Member  []ctl.TagEntity `xml:"member"`
		}
	}
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// ListTagsForResource ...
func ListTagsForResource(c *gin.Context) {
	zap.L().With(zap.String(cnt.Controller, "ListTagsForResource"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID))).Debug(cnt.ControllerWork)
	input := &ListTagsForResourceInput{}
	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// parse ResourceArn
	// ResourceArn example: arn:aws:sns:<Region>:<ProjectID>:<TopicName>
	arnResult, err := arn.ParseResourceArn(input.ResourceArn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ParseResourceArn(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("resourceArn", input.ResourceArn),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if arnResult.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.String("arnInfo.ProjectID", arnResult.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	// call module ListTagsForResources
	listTagsForResourcesInput := &sns.ListTagsForResourcesInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: arnResult.ProjectID,
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		TopicName: arnResult.TopicName,
	}
	listTagsForResourcesOutput, err := sns.ListTagsForResources(listTagsForResourcesInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ListTagsForResources"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("listTagsForResourcesInput", listTagsForResourcesInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	// generate xml output
	output := &ListTagsForResourceOutput{
		Xmlns: cnt.AWSSNSDocsRef,
	}
	output.ResponseMetadata.RequestID = c.GetString(cnt.RequestID)
	output.ListTagsForResourceResult.Tags.Member = listTagsForResourcesOutput.Tags
	render.XML(c, http.StatusOK, &output)
}
