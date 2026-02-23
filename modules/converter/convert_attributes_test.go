package converter

import (
	"testing"

	"github.com/stretchr/testify/suite"
	tests "github.com/Zillaforge/toolkits/testing"
)

type mockAttributeEntity struct {
	Key   string
	Value string
}

type mockAttrs []mockAttributeEntity

type mockAttributesInput struct {
	Attributes struct {
		DeliveryPolicy string
		DisplayName    string
		Policy         string
		KmsMasterKeyId string
	}
	_ struct{}
}

// for testing unexpected kind of attribute
type mockAttr mockAttributeEntity

var (
	mockDP   string = "MOCK_DP_VALUE"
	mockDN   string = "MOCK_DN_VALUE"
	mockP    string = "MOCK_P_VALUE"
	mockKMKI string = "MOCK_KMKI_VALUE"
	mockT    string = "MOCK_T_VALUE"
)

type mockConvertAttributes struct {
	tests.BaseSuite
}

func TestConvertAttributesSuite(t *testing.T) {
	s := &mockConvertAttributes{}
	s.Origin = s
	suite.Run(t, s)
}

func (t *mockConvertAttributes) TestExactlyConvertAttributes() {
	attrs := mockAttrs{
		mockAttributeEntity{
			Key: "DeliveryPolicy", Value: mockDP,
		},
		mockAttributeEntity{
			Key: "DisplayName", Value: mockDN,
		},
		mockAttributeEntity{
			Key: "Policy", Value: mockP,
		},
		mockAttributeEntity{
			Key: "KmsMasterKeyId", Value: mockKMKI,
		},
	}
	input := &mockAttributesInput{}
	err := ConvertAttributes(attrs, &input.Attributes)

	expected := &mockAttributesInput{}
	expected.Attributes.DeliveryPolicy = mockDP
	expected.Attributes.DisplayName = mockDN
	expected.Attributes.Policy = mockP
	expected.Attributes.KmsMasterKeyId = mockKMKI

	t.Nil(err)
	t.Equal(expected, input)
}

func (t *mockConvertAttributes) TestLooselyConvertAttributes() {
	attrs := mockAttrs{
		// mockAttributeEntity{
		// 	Key: "DeliveryPolicy", Value: mockDP,
		// },
		mockAttributeEntity{
			Key: "DisplayName", Value: mockDN,
		},
		mockAttributeEntity{
			Key: "Policy", Value: mockP,
		},
		mockAttributeEntity{
			Key: "KmsMasterKeyId", Value: mockKMKI,
		},
		mockAttributeEntity{
			Key: "Test", Value: mockT,
		},
	}
	input := &mockAttributesInput{}
	err := ConvertAttributes(attrs, &input.Attributes)

	expected := &mockAttributesInput{}
	expected.Attributes.DisplayName = mockDN
	expected.Attributes.Policy = mockP
	expected.Attributes.KmsMasterKeyId = mockKMKI

	t.Nil(err)
	t.Equal(expected, input)
}

func (t *mockConvertAttributes) TestMockAttr() {
	attrs := mockAttr{
		Key: "DeliveryPolicy", Value: mockDP,
	}
	input := &mockAttributesInput{}
	err := ConvertAttributes(attrs, &input.Attributes)

	t.EqualError(err, "a is invalid")
}

func (t *mockConvertAttributes) TestConvertAttributesWithPointer() {
	attrs := mockAttrs{}
	for key, value := range map[string]string{
		"DeliveryPolicy": mockDP,
		"DisplayName":    mockDN,
		"Policy":         mockP,
		"KmsMasterKeyId": mockKMKI,
	} {
		attrs = append(attrs, mockAttributeEntity{
			Key: key, Value: value,
		})
	}
	type mockAttributesInput struct {
		Attributes struct {
			DeliveryPolicy *string
			DisplayName    *string
			Policy         *string
			KmsMasterKeyId *string
		}
	}
	input := &mockAttributesInput{}
	err := ConvertAttributes(attrs, &input.Attributes)
	t.NotNil(input.Attributes)
	t.Equal(mockDP, *input.Attributes.DeliveryPolicy)
	t.Equal(mockDN, *input.Attributes.DisplayName)
	t.Equal(mockP, *input.Attributes.Policy)
	t.Equal(mockKMKI, *input.Attributes.KmsMasterKeyId)
	t.Nil(err)
}
