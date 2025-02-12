package resource

import (
	"SimpleNotificationService/modules/sns"

	"github.com/stretchr/testify/mock"
)

type mockModules struct {
	mock.Mock
	sns.SNSInterface
}

func (mo mockModules) Publish(input *sns.PublishInput) (res *sns.PublishOutput, err error) {

	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.PublishOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.PublishOutput), args.Get(1).(error)
	}
}

func (m mockModules) TagResource(input *sns.TagResourceInput) (err error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(error)
}

func (m mockModules) UntagResource(input *sns.UntagResourceInput) (err error) {
	args := m.Called(input)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(error)
}

func (mo mockModules) DownloadCertification(input *sns.DownloadCertificationInput) (output *sns.DownloadCertificationOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.DownloadCertificationOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.DownloadCertificationOutput), args.Get(1).(error)
	}
}

func (mo mockModules) ListTagsForResources(input *sns.ListTagsForResourcesInput) (output *sns.ListTagsForResourcesOutput, err error) {
	args := mo.Called(input)
	switch {
	case args.Get(0) == nil && args.Get(1) == nil:
		return nil, nil
	case args.Get(0) != nil && args.Get(1) == nil:
		return args.Get(0).(*sns.ListTagsForResourcesOutput), nil
	case args.Get(0) == nil && args.Get(1) != nil:
		return nil, args.Get(1).(error)
	default:
		return args.Get(0).(*sns.ListTagsForResourcesOutput), args.Get(1).(error)
	}
}
