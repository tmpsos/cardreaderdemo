package htlog

import (
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/encoding/gjson"
	"github.com/gogf/gf/frame/g"
)

func Logger(url, serverUrl string, duration time.Duration, method, request, response string) {
	j, err := gjson.DecodeToJson(response)
	if err != nil {
	} else {
		response = j.MustToJsonIndentString()
	}

	j_request, err := gjson.DecodeToJson(request)
	if err != nil {
	} else {
		request = j_request.MustToJsonIndentString()
	}

	var strLog strings.Builder

	strLog.WriteString("\n")
	strLog.WriteString("================================== [HTTP Start] ==================================")
	strLog.WriteString("\n")
	strLog.WriteString("URL      : " + url)
	strLog.WriteString("\n")
	strLog.WriteString("Duration : " + fmt.Sprintf("%dms", duration.Milliseconds()))
	strLog.WriteString("\n")
	strLog.WriteString("Request  : \n" + request)
	if len(request) > 0 {
		strLog.WriteString("\n")
	}
	strLog.WriteString("Response : \n" + response)
	if len(response) > 0 {
		strLog.WriteString("\n")
	}
	strLog.WriteString("=================================== [HTTP End] ===================================")
	s := strLog.String()

	bEnableLog := g.Cfg().GetBool("debug.api-log", false)
	if bEnableLog {
		g.Log().Infof("%v", s)
	}

	// slow api ,unit millisecond
	nSlow := g.Cfg().GetInt64("debug.api-slow", 1*1000)
	if duration.Milliseconds() > nSlow {
		g.Log().Warningf("slow api: %v", s)
	}
}
