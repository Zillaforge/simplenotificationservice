package common

import (
	"fmt"
	"time"

	"github.com/dustin/go-humanize"
)

var SenderFuncs = map[string]interface{}{
	"Unix2RFC3339": func(u float64) string { return time.Unix(int64(u), 0).Format(time.RFC3339) },
	"RFC3339InZone": func(s string, z int) string {
		t, e := time.Parse(time.RFC3339, s)
		if e != nil {
			return ""
		}

		t = t.In(time.FixedZone("UTC", z*60*60))
		return t.Format(time.RFC3339)
	},
	"Map2Slice": func(m map[string]interface{}) (s []interface{}) {
		for _, itm := range m {
			s = append(s, itm)
		}
		return
	},
	"SortSliceMap": func(slice []interface{}, sortField1, sortField2 string, asc bool) []multiSortInterface {
		multiSortResponse, err := MultiSorted(slice, sortField1, sortField2, true)
		if err != nil {
			fmt.Println("ERROR =>", err.Error())
		}
		return multiSortResponse
	},
	"Comma": func(v interface{}) string {
		switch t := v.(type) {
		case int:
			return humanize.Comma(int64(t))
		case int64:
			return humanize.Comma(t)
		case float32:
			return humanize.Commaf(float64(t))
		case float64:
			return humanize.Commaf(t)
		}
		return "invalid"
	},
}
