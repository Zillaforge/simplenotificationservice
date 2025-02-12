package filterpolicy

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type mockCheckFormatTestSuite struct {
	suite.Suite
}

func TestCheckFormatSuite(t *testing.T) {
	suite.Run(t, new(mockCheckFormatTestSuite))
}

func (suite *mockCheckFormatTestSuite) SetupTest() {

}

func (suite *mockCheckFormatTestSuite) TestSuccessCheckFormatSuite() {
	testcases := []struct {
		Name     string
		Policy   string
		ErrorMsg string
	}{
		{
			Name: "case 1",
			Policy: `{
				"event":[{"anything-but":"order_checks"}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 2",
			Policy: `{
				"event":[{"anything-but": ["order_checks", "menu"]}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 3",
			Policy: `{
				"event":[{"anything-but": ["order_checks", true]}]
			}`,
			ErrorMsg: "convert error: the anything-but value must be string array with key:event",
		},
		{
			Name: "case 4",
			Policy: `{
				"event":[{"anything-but": 1234}]
			}`,
			ErrorMsg: "convert error: the anything-but value must be string with key:event",
		},
		{
			Name: "case 5",
			Policy: `{
		 		"app": [{"prefix": "bas"}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 6",
			Policy: `{
				"app": [{"prefix": true}]
			}`,
			ErrorMsg: "convert error: the prefix value must be string with key:app",
		},
		{
			Name: "case 7",
			Policy: `{
				"price":[{"numeric":[">=",50,"<",100]}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 8",
			Policy: `{
				"price":[{"numeric":["<",100]}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 9",
			Policy: `{
				"price":[{"numeric":[>=,50,<,100]}]
			}`,
			ErrorMsg: "json unmarshal failed: invalid character '>' looking for beginning of value",
		},
		{
			Name: "case 10",
			Policy: `{
				"price":[{"numeric":[">=",50,20,100]}]
			}`,
			ErrorMsg: "convert error: the numeric value \"20\" must be \"= , < , > , <= , >=\" with key:price",
		},
		{
			Name: "case 11",
			Policy: `{
				"price":[{"numeric":[">=",100,"<",50]}]
			}`,
			ErrorMsg: "convert error: the range of numeric value is invalid with key:price",
		},
		{
			Name: "case 12",
			Policy: `{
				"price":[{"numeric":["%",100,">",50]}]
			}`,
			ErrorMsg: "convert error: the numeric value \"%\" must be \"= , < , > , <= , >=\" with key:price",
		},
		{
			Name: "case 13",
			Policy: `{
				"store":["test2","test","55688"]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 14",
			Policy: `{
				"store":["test2","test",55688]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 15",
			Policy: `{
				"123": [{"exists": true}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 16",
			Policy: `{
				"123": [{"exists": "test"}]
			}`,
			ErrorMsg: "convert error: the exists value must be boolean with key:123",
		},

		{
			Name: "case 17",
			Policy: `{
				"123": [{"exists": false}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 18",
			Policy: `{
		 		"os": ["centos","ubuntu","redhat"],
		 		"event": [{"anything-but": ["order_check"]}],
		 		"price_usd": [{"numeric": ["<=", 90]}],
				"customer_interest": [{"prefix": "ce"}]
			}`,
			ErrorMsg: "",
		},
		{
			Name: "case 19",
			Policy: `{
		 		"os": ["centos","ubuntu","redhat"],
		 		"event": [{"anything-but": ["order_check"]}],
		 		"price_usd": [{"numeric": ["<=", 90]}],
		 		"customer_interest": [{"prefix": "ce"}],
				"store":["test2","test","55688"],
				"123": [{"exists": false}]
			}`,
			ErrorMsg: "convert error: can not have more than 5 key-value pairs",
		},
		{
			Name: "case 20",
			Policy: `{
				"os": ["centos","ubuntu","redhat"],
				"event": [{"anything-but": ["order_check"]}],
				"price_usd": [{"numeric": ["<=", "90"]}],
				"customer_interest": [{"prefix": "ce"}]
			}`,
			ErrorMsg: "convert error: the numeric value 90 must be a number with key:price_usd",
		},
		{
			Name:     "case 21",
			Policy:   `{}`,
			ErrorMsg: "",
		},
		{
			Name:     "case 22",
			Policy:   "",
			ErrorMsg: "json unmarshal failed: unexpected end of JSON input",
		},
	}
	for _, test := range testcases {
		suite.Run(test.Name, func() {
			var errMsg string
			err := CheckFormat(test.Policy)
			if err != nil {
				errMsg = err.Error()
			}
			suite.Equal(test.ErrorMsg, errMsg)
		})
	}
}
