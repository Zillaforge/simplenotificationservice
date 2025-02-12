package utility

import (
	"SimpleNotificationService/utility/cipher"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"
)

const (
	//CBC_CTKN_BLOCK_SIZE 加密長度，最大支援MaxUint32的長度
	CBC_CTKN_BLOCK_SIZE = 128
	// 長度須為16字元
	CBC_CTKN_KEY = "ABCDEFGHIJKLMNOP"
	//CBC_CTKN_BREAK_CHAR 結尾符號
	CBC_CTKN_BREAK_CHAR = ":"
)

type ConfirmTokenInfo struct {
	version     string
	TopicID     string
	ProjectID   string
	SubscribeID string
}

func (c *ConfirmTokenInfo) marshal() string {
	return strings.Join([]string{"v1", c.TopicID, c.ProjectID, c.SubscribeID}, CBC_CTKN_BREAK_CHAR) + CBC_CTKN_BREAK_CHAR
}

func (c *ConfirmTokenInfo) unmarshal(d string) error {
	arr := strings.Split(d, CBC_CTKN_BREAK_CHAR)
	if len(arr) == 5 && arr[0] == "v1" {
		c.version = arr[0]
		c.TopicID = arr[1]
		c.ProjectID = arr[2]
		c.SubscribeID = arr[3]
		return nil
	}
	return errors.New("struct ConfirmTokenInfo unmarshal fail")
}

var (
	ctknCBC = cipher.NewCBC(CBC_CTKN_KEY, CBC_CTKN_BLOCK_SIZE)
)

func GetConfirmToken(info *ConfirmTokenInfo) (token string, err error) {
	token, err = ctknCBC.Encrypt(info.marshal())
	if err != nil {
		zap.L().Debug(fmt.Sprintf("calculation of CBC encrypt have error : %s", err))
	}
	return
}

func GetSubscriptionID(token string) (info *ConfirmTokenInfo, err error) {
	var decStr string
	decStr, err = ctknCBC.Decrypt(token)
	if err != nil {
		zap.L().Debug(fmt.Sprintf("calculation of CBC decrypt have error : %s", err))
		return nil, err
	}

	info = &ConfirmTokenInfo{}
	if err := info.unmarshal(decStr); err != nil {
		return nil, err
	}

	return info, nil
}
