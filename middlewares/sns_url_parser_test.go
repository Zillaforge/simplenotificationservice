package middlewares

import (
	cnt "SimpleNotificationService/constants"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockSNSUrlParser struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestSNSUrlParser(t *testing.T) {
	s := &mockSNSUrlParser{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockSNSUrlParser) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
}

func (m *mockSNSUrlParser) TestNormalSNSAction() {
	m.WithQuery(m.c, cnt.QueryAction, "CreateTopic")
	SNSUrlParser(m.c)
	action, exist := m.c.Get(cnt.SNSOperationKey)
	m.Equal(true, exist)
	m.Equal(false, m.c.MustGet(cnt.AuthorizationSkip))
	m.Equal(cnt.OpCreateTopic, action)
}

func (m *mockSNSUrlParser) TestRetryConfirm() {
	m.WithQuery(m.c, cnt.QueryAction, "Subscribe")
	m.WithQuery(m.c, cnt.QueryReturnSubscriptionArn, "true")
	SNSUrlParser(m.c)
	action, exist := m.c.Get(cnt.SNSOperationKey)
	m.Equal(true, exist)
	m.Equal(false, m.c.MustGet(cnt.AuthorizationSkip))
	m.Equal(cnt.OpRetryConfirm, action)
}

func (m *mockSNSUrlParser) TestSubscribe() {
	m.WithQuery(m.c, cnt.QueryAction, "Subscribe")
	SNSUrlParser(m.c)
	action, exist := m.c.Get(cnt.SNSOperationKey)
	m.Equal(true, exist)
	m.Equal(false, m.c.MustGet(cnt.AuthorizationSkip))
	m.Equal(cnt.OpSubscribe, action)
}

func (m *mockSNSUrlParser) TestConfirmWithoutAuthOnUnsubscribe() {
	m.WithQuery(m.c, cnt.QueryAction, "ConfirmSubscription")
	SNSUrlParser(m.c)
	action, exist := m.c.Get(cnt.SNSOperationKey)
	m.Equal(true, exist)
	m.Equal(true, m.c.MustGet(cnt.AuthorizationSkip))
	m.Equal(cnt.OpConfirmSubscription, action)
	m.Equal("anonymous", m.c.GetString(cnt.CtxUserID))
	m.Equal("anonymous", m.c.GetString(cnt.CtxProjectID))
}

func (m *mockSNSUrlParser) TestNormalAPIWithSNSAction() {
	m.NewRequestWithMethod(m.c, "GET", fmt.Sprintf("%s%s", cnt.APIPrefix, cnt.APIVersion), "")
	m.WithQuery(m.c, cnt.SNSOperationKey, cnt.OpCreateTopic)
	SNSUrlParser(m.c)
	action, exist := m.c.Get(cnt.SNSOperationKey)
	m.Equal(false, exist, "find action key")
	m.Nil(action)
	m.Equal(true, m.c.MustGet(cnt.AuthorizationSkip))
}

func (m *mockSNSUrlParser) BeforeTestNormalAPIWithSNSAction() {
	m.NewRequest(m.c)
}

func (m *mockSNSUrlParser) TestDownloadCertification() {
	m.NewRequestWithMethod(m.c, "GET", "/SimpleNotificationService-00000000000000000000000000000000.pem", "")
	SNSUrlParser(m.c)
	action, exist := m.c.Get(cnt.SNSOperationKey)
	m.Equal(true, exist, "find action key")
	m.Equal(true, m.c.MustGet(cnt.AuthorizationSkip))
	m.Equal(cnt.OpDownloadCertification, action)
}

func (m *mockSNSUrlParser) BeforeTestDownloadCertification() {
	m.NewRequest(m.c)
}

func (m *mockSNSUrlParser) TestNonSNSOperation() {
	m.NewRequestWithMethod(m.c, "GET", fmt.Sprintf("%s%s", cnt.APIPrefix, cnt.APIVersion), "")
	SNSUrlParser(m.c)
	action, exist := m.c.Get(cnt.SNSOperationKey)
	m.Equal(false, exist, "find action key")
	m.Equal(true, m.c.MustGet(cnt.AuthorizationSkip))
	m.Equal(nil, action)
}
func (m *mockSNSUrlParser) BeforeTestNonSNSOperation() {
	m.NewRequest(m.c)
}
