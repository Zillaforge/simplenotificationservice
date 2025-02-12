package subscription

import "encoding/xml"

type Member struct {
	XMLName         xml.Name `xml:"member"`
	Endpoint        string   `xml:"Endpoint,omitempty"`
	Owner           string   `xml:"Owner,omitempty"`
	Protocol        string   `xml:"Protocol,omitempty"`
	SubscriptionArn string   `xml:"SubscriptionArn,omitempty"`
	TopicArn        string   `xml:"TopicArn,omitempty"`
}
