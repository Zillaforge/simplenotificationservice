package filterpolicy

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
)

type mockEvalTestSuite struct {
	suite.Suite
}

func TestEvalSuite(t *testing.T) {
	suite.Run(t, new(mockEvalTestSuite))
}

func (suite *mockEvalTestSuite) SetupTest() {

}

func (suite *mockEvalTestSuite) TestSuccessEvalSuite() {
	testcases := []struct {
		Name   string
		Input  map[string]interface{}
		Policy string
		Pass   bool
	}{
		{
			Name:  "case 1",
			Input: nil,
			Policy: `{
		 		"app": [{"prefix": ["bas",true]}]
			}`,
			Pass: false,
		},
		{
			Name: "case 2",
			Input: map[string]interface{}{
				"event": "order_check",
			},
			Policy: `{
				"event":[{"anything-but":"order_checks"}]
			}`,
			Pass: true,
		},
		{
			Name: "case 3",
			Input: map[string]interface{}{
				"store": "55688",
			},
			Policy: `{
				"store":["test2","test","55688"]
			}`,
			Pass: true,
		},
		{
			Name: "case 4",
			Input: map[string]interface{}{
				"price": "50",
			},
			Policy: `{
				"price":[{"numeric":[">=",50,"<",100]}]
			}`,
			Pass: false,
		},
		{
			Name: "case 5",
			Input: map[string]interface{}{
				"customer_interest": "123456",
			},
			Policy: `{
				"customer_interest": [{"prefix": "1234"}]
			}`,
			Pass: true,
		},
		{
			Name: "case 5",
			Input: map[string]interface{}{
				"123": "asd",
			},
			Policy: `{
				"123": [{"exists": false}]
			}`,
			Pass: false,
		},
		{
			Name:  "case 6",
			Input: nil,
			Policy: `{
				"123": [{"exists": false}]
			}`,
			Pass: true,
		},
		{
			Name: "case 7",
			Input: map[string]interface{}{
				"os":                "centos",
				"event":             "order_cancell",
				"price_usd":         50,
				"customer_interest": "cell",
			},
			Policy: `{
		 		"os": ["centos","ubuntu","redhat"],
		 		"event": [{"anything-but": ["order_check"]}],
		 		"price_usd": [{"numeric": ["<=", 90]}],
		 		"customer_interest": [{"prefix": "ce"}]
			}`,
			Pass: true,
		},
		{
			Name: "case 8",
			Input: map[string]interface{}{
				"os":                "centos",
				"event":             "order_cancell",
				"price":             50,
				"customer_interest": "cell",
			},
			Policy: `{
		 		"os": ["centos","ubuntu","redhat"],
		 		"event": [{"anything-but": ["order_check"]}],
		 		"price_usd": [{"numeric": ["<=", 90]}],
				"customer_interest": [{"prefix": "ce"}]
			}`,
			Pass: false,
		},
		{
			Name: "case 9",
			Input: map[string]interface{}{
				"os":                "centos",
				"event":             []string{"soccer", "rugby", "order_check"},
				"price_usd":         50,
				"customer_interest": "cell",
			},
			Policy: `{
				"os": ["centos","ubuntu","redhat"],
				"event": [{"anything-but": ["order_check"]}],
				"price_usd": [{"numeric": ["<=", 90]}],
				"customer_interest": [{"prefix": "ce"}]
			}`,
			Pass: false,
		},
		{
			Name: "case 10",
			Input: map[string]interface{}{
				"os":                "centos",
				"event":             []string{"soccer", "rugby", "order_check"},
				"price_usd":         50,
				"customer_interest": "cell",
			},
			Policy: `{}`,
			Pass:   true,
		},
		{
			Name: "case 11",
			Input: map[string]interface{}{
				"os":                "centos",
				"event":             []string{"soccer", "rugby", "order_check"},
				"price_usd":         50,
				"customer_interest": "cell",
			},
			Policy: "",
			Pass:   true,
		},
	}
	for _, test := range testcases {
		suite.Run(test.Name, func() {
			boo, err := Eval(test.Policy, test.Input)
			if err != nil {
				fmt.Println(err)
			}
			suite.Equal(test.Pass, boo)
		})
	}
}
