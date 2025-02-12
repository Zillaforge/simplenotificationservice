package sns

import (
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	tests "pegasus-cloud.com/aes/toolkits/testing"
)

type mockDownloadCertification struct {
	tests.BaseSuite
}

func TestDownloadCertificationSuite(t *testing.T) {
	s := &mockDownloadCertification{}
	s.Origin = s
	suite.Run(t, s)
}

func (m *mockDownloadCertification) TestSuccess() {
	mockOp := mockOperations{}
	mockOp.On("GetTopic", mock.Anything).Return(&common.GetTopicOutput{
		Certificate: "MOCK_CERTIFICATE",
	}, nil)
	storage.Replace(storage.Provider{
		Op: mockOp,
	})
	output, err := DownloadCertification(&DownloadCertificationInput{})
	m.Nil(err)
	m.NotNil(output)
	m.Equal("MOCK_CERTIFICATE", output.Certification)
}
