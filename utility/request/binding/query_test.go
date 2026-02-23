package binding

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	tests "github.com/Zillaforge/toolkits/testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type mockBindingSuite struct {
	tests.BaseSuite

	w *httptest.ResponseRecorder
	c *gin.Context
}

func TestQueryBinding(t *testing.T) {
	s := &mockBindingSuite{}
	s.Origin = s
	suite.Run(t, s)
}
func (m *mockBindingSuite) SetupTest() {
	m.w = httptest.NewRecorder()
	m.c, _ = gin.CreateTestContext(m.w)
	m.NewRequest(m.c)
}

func (m *mockBindingSuite) TestQueryBindingSuccessful() {
	type stringInput struct {
		MockKey string `form:"mockKey"`
	}
	type intInput struct {
		MockKey int `form:"mockKey"`
	}
	testcases := []struct {
		input    interface{}
		query    map[string]string
		expected string
	}{
		{
			input:    &stringInput{},
			query:    map[string]string{"mockKey": "mockValue"},
			expected: `{"MockKey":"mockValue"}`,
		},
		{
			input:    &stringInput{},
			query:    map[string]string{},
			expected: `{"MockKey":""}`,
		},
		{
			input:    &intInput{},
			query:    map[string]string{"mockKey": "0"},
			expected: `{"MockKey":0}`,
		},
	}
	var custombinding QueryBinding
	for _, testcase := range testcases {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		query := url.Values{}
		for key, value := range testcase.query {
			query.Add(key, value)
		}
		req.URL.RawQuery = query.Encode()
		custombinding = New()
		custombinding.Bind(req, testcase.input)
		b, _ := json.Marshal(testcase.input)
		m.Equal(testcase.expected, string(b))
	}
}

func (m *mockBindingSuite) TestCallNameFunc() {
	var custombinding QueryBinding
	custombinding = New()
	m.Equal("query", custombinding.Name())
}

func (m *mockBindingSuite) TestCallAddHandlerFunc() {
	type intInput struct {
		MockKey int `form:"mockKey"`
	}
	var custombinding QueryBinding
	custombinding = New()
	custombinding.AddHandler(func(req *http.Request, obj interface{}) (err error) { return nil })
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	custombinding.Bind(req, &intInput{})
	m.Len(custombinding.handlers, 1)
}
