package render

import (
	"encoding/xml"
	"net/http"
	"strings"
)

type CustomXML struct {
	Data interface{}
}

var xmlContentType = []string{"application/xml; charset=utf-8"}

func (r CustomXML) Render(w http.ResponseWriter) error {
	r.WriteContentType(w)
	buf, _ := xml.MarshalIndent(r.Data, "", "  ")
	//buf = []byte(`<?xml version="1.0"?>` + string(buf))
	flags := map[string]string{"&#39;": "'", "&#34": "&quot"}
	for key, value := range flags {
		buf = []byte(strings.Replace(string(buf), key, value, -1))
	}
	_, err := w.Write(buf)
	return err
}

func (r CustomXML) WriteContentType(w http.ResponseWriter) {
	header := w.Header()
	if val := header["Content-Type"]; len(val) == 0 {
		header["Content-Type"] = xmlContentType
	}
}
