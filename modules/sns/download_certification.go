package sns

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"

	"go.uber.org/zap"
)

type (
	DownloadCertificationInput struct {
		InputBase
		TopicID string
		_       struct{}
	}

	DownloadCertificationOutput struct {
		Certification string
		_             struct{}
	}
)

func (s *SNS) DownloadCertification(input *DownloadCertificationInput) (output *DownloadCertificationOutput, err error) {
	var topic *common.GetTopicOutput
	topic, err = storage.Use().GetTopic(&common.GetTopicInput{ID: &input.TopicID})
	if err != nil {

		zap.L().With(
			zap.String(cnt.ModuleSNS, "storage.Use().GetTopic(...)"),
			zap.String(cnt.RequestID, input.BaseInfo.RequestID),
			zap.Any("input", input),
		).Error(err.Error())
		return nil, err
	}

	return &DownloadCertificationOutput{
		Certification: topic.Certificate,
	}, nil
}
