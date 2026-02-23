package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"

	"SimpleNotificationService/utility/request/binding"

	tests "github.com/Zillaforge/toolkits/testing"

	"github.com/stretchr/testify/assert"
)

type snsHandlerSuite struct {
	tests.BaseSuite
	w   *httptest.ResponseRecorder
	c   *gin.Context
	err error
}

func TestSNSHandler(t *testing.T) {
	s := &snsHandlerSuite{}
	s.Origin = s
	suite.Run(t, s)
}
func (s *snsHandlerSuite) SetupTest() {
	gin.SetMode(gin.TestMode)
	s.w = httptest.NewRecorder()
	s.c, _ = gin.CreateTestContext(s.w)
	s.NewRequest(s.c)
	s.err = nil
}

type attributeEntity struct {
	Key   string `sns:"key"`
	Value string `sns:"value"`
}
type tagEntity struct {
	Key   string `sns:"Key"`
	Value string `sns:"Value"`
}

type tagKeysEntity struct {
	Key string
}
type msgAttributeEntry struct {
	Name        string `sns:"Name"`
	DataType    string `sns:"Value.DataType"`
	StringValue string `sns:"Value.StringValue"`
}

type inputWithSNS struct {
	Attrs    []attributeEntity   `sns:"Attributes.entry" json:",omitempty"`
	Tags     []tagEntity         `sns:"Tags.member,Tags.Tag" json:",omitempty"`
	MsgAttrs []msgAttributeEntry `sns:"MessageAttributes.entry" json:",omitempty"`
	TagKeys  []tagKeysEntity     `sns:"TagKeys.TagKey,TagKeys.member" json:",omitempty"`
}

func (i *inputWithSNS) AttrsHandler(input []string) {
	i.Attrs = append(i.Attrs, attributeEntity{
		Key:   input[0],
		Value: input[1],
	})
}

func (i *inputWithSNS) TagsHandler(input []string) {
	i.Tags = append(i.Tags, tagEntity{
		Key:   input[0],
		Value: input[1],
	})
}

func (i *inputWithSNS) TagKeysHandler(input []string) {
	i.TagKeys = append(i.TagKeys, tagKeysEntity{
		Key: input[0],
	})
}

func (i *inputWithSNS) MsgAttrsHandler(input []string) {
	i.MsgAttrs = append(i.MsgAttrs, msgAttributeEntry{
		Name:        input[0],
		DataType:    input[1],
		StringValue: input[2],
	})
}

func (s *snsHandlerSuite) TestQueryBindingHandler() {
	h := QueryBindingHandler{}
	cases := []struct {
		keyValues map[string]string
		result    string
	}{
		{
			keyValues: map[string]string{
				"Attributes.entry.1.key":   "key1",
				"Attributes.entry.1.value": "value1",
			},
			result: `{"Attrs":[{"Key":"key1","Value":"value1"}]}`,
		},
		{
			keyValues: map[string]string{
				"Tags.member.1.Key":   "key1",
				"Tags.member.1.Value": "value1",
				"Tags.Tag.2.Key":      "key2",
				"Tags.Tag.2.Value":    "value2",
			},
			result: `{"Tags":[{"Key":"key1","Value":"value1"},{"Key":"key2","Value":"value2"}]}`,
		},
		{
			keyValues: map[string]string{
				"TagKeys.member.1": "key1",
				"TagKeys.TagKey.2": "key2",
			},
			result: `{"TagKeys":[{"Key":"key1"},{"Key":"key2"}]}`,
		},
		{
			keyValues: map[string]string{
				"Attributes.entry.1.key":   "key1",
				"Attributes.entry.1.value": "value1",
				"Tags.member.1.Key":        "key1",
				"Tags.member.1.Value":      "value1",
			},
			result: `{"Attrs":[{"Key":"key1","Value":"value1"}],"Tags":[{"Key":"key1","Value":"value1"}]}`,
		},
		{
			keyValues: map[string]string{
				"MessageAttributes.entry.1.Name":              "key1",
				"MessageAttributes.entry.1.Value.DataType":    "String",
				"MessageAttributes.entry.1.Value.StringValue": "value1",
			},
			result: `{"MsgAttrs":[{"Name":"key1","DataType":"String","StringValue":"value1"}]}`,
		},
		{
			keyValues: map[string]string{
				"Attributes.entry.1.key":                      "key1",
				"Attributes.entry.1.value":                    "value1",
				"Tags.member.1.Key":                           "key1",
				"Tags.member.1.Value":                         "value1",
				"MessageAttributes.entry.1.Name":              "key1",
				"MessageAttributes.entry.1.Value.DataType":    "String",
				"MessageAttributes.entry.1.Value.StringValue": "value1",
			},
			result: `{"Attrs":[{"Key":"key1","Value":"value1"}],"Tags":[{"Key":"key1","Value":"value1"}],"MsgAttrs":[{"Name":"key1","DataType":"String","StringValue":"value1"}]}`,
		},
	}
	for _, c := range cases {
		input := &inputWithSNS{}
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		query := req.URL.Query()
		for key, value := range c.keyValues {
			query.Add(key, value)
		}
		req.URL.RawQuery = query.Encode()
		binding := binding.New()
		binding.AddHandler(h.SNSQueryArray)
		binding.Bind(req, input)
		b, _ := json.Marshal(input)
		assert.Equal(s.T(), c.result, string(b))
	}
}
