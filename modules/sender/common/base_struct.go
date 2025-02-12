package common

import (
	"context"

	"pegasus-cloud.com/aes/pegasusiamclient/pb"
)

type SenderInput struct {
	ProjectID string
}

type SenderData struct {
	in      *SenderInput
	Extra   map[string]interface{}
	Project *pb.ProjectInfo
	Users   []*pb.UserInfo
	Owner   *pb.UserInfo
	Metrics []interface{}
}

func New(in *SenderInput) *SenderData {
	data := &SenderData{
		in: in,
	}
	return data
}

func (rd *SenderData) Set(key string, v interface{}) {
	if rd.Extra == nil {
		rd.Extra = make(map[string]interface{})
	}
	rd.Extra[key] = v
}

func (rd *SenderData) PrepareBasicInfo(ctx context.Context) error {
	return nil
}
