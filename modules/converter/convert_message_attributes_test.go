package converter

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockMessageAttributeEntity struct {
	Name        string
	DataType    string
	StringValue string
	_           struct{}
}

type mockMsgAttrs []mockMessageAttributeEntity

type mockConvertMessageAttributes struct {
	tests.BaseSuite
}

func TestConvertMessageAttributes(t *testing.T) {
	s := &mockConvertMessageAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (t *mockConvertMessageAttributes) TestSuccess() {
	attrs := mockMsgAttrs{
		{
			Name: "Name1", DataType: "String", StringValue: "String1",
		},
		{
			Name: "Name2", DataType: "Number", StringValue: "1",
		},
		{
			Name: "Name3", DataType: "String.Array", StringValue: "[\"String1\", \"String2\"]",
		},
	}
	input, err := ConvertMessageAttributes(attrs)

	expected := map[string]interface{}{
		"Name1": "String1",
		"Name2": 1,
		"Name3": []interface{}{"String1", "String2"},
	}

	t.Nil(err)
	t.Equal(expected, input)
}

func (t *mockConvertMessageAttributes) TestPointerInputSuccess() {
	attrs := &mockMsgAttrs{
		{
			Name: "Name1", DataType: "String", StringValue: "String1",
		},
		{
			Name: "Name2", DataType: "Number", StringValue: "1",
		},
		{
			Name: "Name3", DataType: "String.Array", StringValue: "[\"String1\", \"String2\"]",
		},
	}
	input, err := ConvertMessageAttributes(attrs)

	expected := map[string]interface{}{
		"Name1": "String1",
		"Name2": 1,
		"Name3": []interface{}{"String1", "String2"},
	}

	t.Nil(err)
	t.Equal(expected, input)
}

func (t *mockConvertMessageAttributes) TestInvalidDataType() {
	attrs := &mockMsgAttrs{
		{
			Name: "Name1", DataType: "String", StringValue: "String1",
		},
		{
			Name: "Name2", DataType: "Number", StringValue: "1",
		},
		{
			Name: "Name3", DataType: "Map", StringValue: "[\"String1\", \"String2\"]",
		},
	}
	_, err := ConvertMessageAttributes(attrs)

	t.NotNil(err)
	t.Equal(err, fmt.Errorf("invalid input: invalid data type"))
}

func (t *mockConvertMessageAttributes) TestInvalidNumberValue() {
	attrs := &mockMsgAttrs{
		{
			Name: "Name1", DataType: "String", StringValue: "String1",
		},
		{
			Name: "Name2", DataType: "Number", StringValue: "1o",
		},
		{
			Name: "Name3", DataType: "String.Array", StringValue: "[\"String1\", \"String2\"]",
		},
	}
	_, err := ConvertMessageAttributes(attrs)

	t.NotNil(err)
	t.Equal(err, fmt.Errorf("invalid input: strconv.Atoi: parsing \"1o\": invalid syntax"))
}

func (t *mockConvertMessageAttributes) TestInvalidArrayValue() {
	attrs := &mockMsgAttrs{
		{
			Name: "Name1", DataType: "String", StringValue: "String1",
		},
		{
			Name: "Name2", DataType: "Number", StringValue: "1",
		},
		{
			Name: "Name3", DataType: "String.Array", StringValue: "[String1, \"String2\"]",
		},
	}
	_, err := ConvertMessageAttributes(attrs)

	t.NotNil(err)
	t.Equal(err, fmt.Errorf("invalid input: invalid character 'S' looking for beginning of value"))
}
