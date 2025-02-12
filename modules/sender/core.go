package sender

import (
	"SimpleNotificationService/modules/sender/common"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"go.uber.org/zap"
)

type SenderTemplate struct {
	BaseTemplate *template.Template
}

func NewSenderTemplate() *SenderTemplate {
	return &SenderTemplate{
		BaseTemplate: template.New("SimpleNotificationService").Funcs(sprig.GenericFuncMap()).Funcs(common.SenderFuncs),
	}
}

func (st *SenderTemplate) Export(ctx context.Context, templateStr string, data []byte) (string, error) {
	zap.L().With(
		zap.String("sender", "(st *SenderTemplate) Export(...)"),
	).Debug("")

	var err error
	// _, f := tracer.StartWithContext(ctx, tkUtils.NameOfFunction().Name())
	// defer f(tracer.Attributes{
	// 	"templateStr":  templateStr,
	// 	"data":         string(data),
	// 	"response.err": &err,
	// })

	dataMap := map[string]interface{}{}
	if err := json.Unmarshal(data, &dataMap); err != nil {
		zap.L().With(
			zap.String("exporter", "json.Unmarshal(...)"),
			zap.String("data", string(data)),
		).Error(fmt.Sprintf("json unmarshal failed (%s)", err.Error()))
		return "", err
	}

	var subTpl *template.Template
	if subTpl, err = st.BaseTemplate.Parse(templateStr); err != nil {
		zap.L().With(
			zap.String("exporter", "exporter.Parse(...)"),
		).Error(fmt.Sprintf("parse template failed (%s)", err.Error()))
		return "", err
	}
	var report bytes.Buffer
	if err := subTpl.Execute(&report, dataMap); err != nil {
		zap.L().With(
			zap.String("exporter", "subTpl.Execute(...)"),
			zap.Any("dataMap", dataMap),
		).Error(fmt.Sprintf("execute template failed (%s)", err.Error()))
		return "", err
	}
	return report.String(), nil
}
