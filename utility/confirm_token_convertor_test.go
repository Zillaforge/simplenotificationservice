package utility

import (
	"testing"

	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockConfirmTokenConvertor struct {
	tests.BaseSuite
}

func TestConfirmTokenConvertorSuite(t *testing.T) {
	s := &mockConfirmTokenConvertor{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockConfirmTokenConvertor) TestGetConfirmToken() {
	fn, err := GetConfirmToken(&ConfirmTokenInfo{TopicID: "ac94ca3c-2376-43df-a5e2-2e2c39595630", ProjectID: "ac94ca3c-2376-43df-a5e2-2e2c39595630", SubscribeID: "11111111-1111-1111-1111-111111111111"})
	m.Equal("53b379aacc52f530f02ee65857c2714181aa782f5f6e9860cf44d5c570b1587940f8fea93cdc3e924290a05b5e3882ddf9456ee4dec0891b52ea354ed144bac2e83ae6675bb694b4ddfcb8bc183080b236f02ea57b54f12c32b38cbfae0ecf84d901622cc6de2201a8975eaf8c2c7f869cd4cffb74baa520c66efefb5bba159c", fn)
	m.Equal(nil, err)
}

func (m *mockConfirmTokenConvertor) TestGetSubscriptionID() {
	info, err := GetSubscriptionID("53b379aacc52f530f02ee65857c2714181aa782f5f6e9860cf44d5c570b1587940f8fea93cdc3e924290a05b5e3882ddf9456ee4dec0891b52ea354ed144bac2e83ae6675bb694b4ddfcb8bc183080b236f02ea57b54f12c32b38cbfae0ecf84d901622cc6de2201a8975eaf8c2c7f869cd4cffb74baa520c66efefb5bba159c")
	m.Nil(err)
	m.Equal(1, info.TopicID)
	m.Equal("ac94ca3c-2376-43df-a5e2-2e2c39595630", info.ProjectID)
	m.Equal("11111111-1111-1111-1111-111111111111", info.SubscribeID)

}
