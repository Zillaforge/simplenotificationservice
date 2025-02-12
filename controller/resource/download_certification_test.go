package resource

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockDownloadCertification struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestConfirmSubscriptionSuite(t *testing.T) {
	s := &mockDownloadCertification{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockDownloadCertification) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
}

func (m *mockDownloadCertification) TestSuccess() {
	mockOp := mockModules{}
	mockOp.On("DownloadCertification", mock.Anything).Return(&sns.DownloadCertificationOutput{
		Certification: "MOCK_CERTIFICATION",
	}, nil)
	sns.ReplaceGlobal(mockOp)
	MOCK_FILENAME := "SimpleNotificationService-6381d5f1cd638b858e89f376a89aaed1.pem"
	m.c.Set(cnt.CtxSimpleNotificationServiceString, "/"+MOCK_FILENAME)
	m.c.Set(cnt.CtxCertFilename, "6381d5f1cd638b858e89f376a89aaed1")

	DownloadCertification(m.c)

	m.Equal(http.StatusOK, m.w.Result().StatusCode)
	m.Equal(fmt.Sprintf("attachment; filename=%s", MOCK_FILENAME), m.w.Header().Get("Content-Disposition"))
	m.Equal("application/text/plain", m.w.Header().Get("Content-Type"))
	m.Equal("MOCK_CERTIFICATION", m.w.Body.String())
	m.Equal("18", m.w.Header().Get("Accept-Length"))
}

func (m *mockDownloadCertification) TestTopicIDFormatError() {
	m.c.Set(cnt.RequestID, "MOCK_REQUEST_ID")
	m.c.Set(cnt.CtxCertFilename, "11111111111111111111111111111111")

	DownloadCertification(m.c)

	m.Equal(http.StatusBadRequest, m.w.Result().StatusCode)
	m.XMLAssertf(`
	<ErrorResponse xmlns="http://sns.amazonaws.com/doc/2010-03-31/">
	<Error>
		<Type>Sender</Type>
		<Code>MalformedInput</Code>
		<Message>cannot find break character</Message>
	</Error>
	<RequestId>MOCK_REQUEST_ID</RequestId>
	</ErrorResponse>
	`, m.w.Body.String())
}
