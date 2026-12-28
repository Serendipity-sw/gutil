/*
*
时间处理类
创建人：邵炜
创建时间：2017年03月21日20:53:46
*/
package gutil

import (
	"strings"
	"time"
)

/*
*
时间格式化处理
创建人:邵炜
创建时间:2017年3月22日09:13:01
输入参数:需要格式化的时间 格式化方式 示例yyyy-MM-dd hh:mm:ss.tttttt   2017-03-22 10:21:55.379415
*/
func DateFormat(timeDate time.Time, layerout string) string {
	// Use six fixed-width microsecond digits, including leading and trailing zeros.
	microsecond := timeDate.Format(".000000")[1:]

	// NewReplacer matches tokens in priority order; longer fractional tokens
	// must precede their prefixes so each occurrence is replaced exactly once.
	replacer := strings.NewReplacer(
		"yyyy", timeDate.Format("2006"),
		"MM", timeDate.Format("01"),
		"dd", timeDate.Format("02"),
		"hh", timeDate.Format("15"),
		"mm", timeDate.Format("04"),
		"ss", timeDate.Format("05"),
		"tttttt", microsecond,
		"ttttt", microsecond[:5],
		"tttt", microsecond[:4],
		"ttt", microsecond[:3],
		"tt", microsecond[:2],
		"t", microsecond[:1],
	)
	return replacer.Replace(layerout)
}
