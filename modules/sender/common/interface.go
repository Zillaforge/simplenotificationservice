package common

import (
	"context"
)

type GetMetricsInput struct {
	Data *SenderData
	Path string
}

type GetMetaDataInput struct {
	Data *SenderData
}

type SenderIntf interface {
	GetName() string
	Prepare(ctx context.Context) error
	GetMetrics(ctx context.Context, input *GetMetricsInput) error
	GetTemplate(ctx context.Context) (string, error)
	GetMetaData(ctx context.Context, input *GetMetaDataInput) error
}
