package resource

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// DownloadCertificationInput ...
type DownloadCertificationInput struct {
	Filename string
	TopicID  string
}

// DownloadCertification ...
func DownloadCertification(c *gin.Context) {
	topicID, err := util.GetCertTopicID(c.GetString(cnt.CtxCertFilename))
	if err != nil {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	modInput := &sns.DownloadCertificationInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: c.GetString(cnt.CtxProjectID),
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		TopicID: topicID,
	}
	modOutput, err := sns.DownloadCertification(modInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.DownloadCertification(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", modInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}
	c.Header("Content-Disposition",
		fmt.Sprintf("attachment; filename=%s",
			strings.ReplaceAll(c.GetString(cnt.CtxSimpleNotificationServiceString), "/", "")))
	c.Header("Content-Type", "application/text/plain")
	c.Header("Accept-Length", fmt.Sprintf("%d", len(modOutput.Certification)))

	c.Data(http.StatusOK, "application/text/plain", []byte(modOutput.Certification))

}
