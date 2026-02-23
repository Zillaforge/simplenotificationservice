package middlewares

import (
	"SimpleNotificationService/authentication"
	"SimpleNotificationService/authentication/common"
	cnt "SimpleNotificationService/constants"
	util "SimpleNotificationService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/awsv4"
	"github.com/Zillaforge/toolkits/mviper"
)

// RequestVerification ...
func RequestVerification(c *gin.Context) {
	if c.MustGet(cnt.AuthorizationSkip).(bool) {
		return
	}
	certificate, err := awsv4.Verification(c.Request,
		func(accessKey string) (credential *awsv4.GetCredentialOutput, err error) {
			resp, err := authentication.Use().GetCredential(&common.GetCredentialInput{
				AccessKey: accessKey,
			})
			if err != nil {
				return nil, err
			}
			if mviper.GetBool("simple_notification_service.transparent.enable") && c.GetHeader(cnt.TransparentProject) != "" &&
				resp.ProjectID == mviper.GetString("simple_notification_service.transparent.project") {
				zap.L().With(zap.String("middlewares", "RequestVerification"), zap.Any("transparent_project", c.GetHeader(cnt.TransparentProject))).Debug("doing transparent mode")
				if err := authentication.Use().CheckProjectExist(&common.CheckProjectExistInput{ID: c.GetHeader(cnt.TransparentProject)}); err != nil {
					return nil, err
				}
				c.Set(cnt.CtxProjectID, c.GetHeader(cnt.TransparentProject))
				resp.ProjectID = c.GetHeader(cnt.TransparentProject)
			} else {
				c.Set(cnt.CtxProjectID, resp.ProjectID)
			}
			c.Set(cnt.CtxUserID, resp.UserID)
			return resp, err
		})
	if err != nil {
		zap.L().With(zap.String("middlewares", "RequestVerification")).Error(err.Error())
		util.ErrorWithType(c, http.StatusForbidden, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "SignatureDoesNotMatch",
			Message: err.Error(),
		})
		return
	}
	// log certificate
	zap.L().With(zap.String("middlewares", "RequestVerification"), zap.Any("Certificate", certificate)).Debug("Verify Success")
}
