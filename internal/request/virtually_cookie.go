// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: VirtuallyCookie 模拟命令行模式Cookie参数
// |              传参格式为: -cookies=cookiename1[value:any,path:string,domain:string,maxAge:int,secure:bool,httpOnly:bool,sameSite:int];cookiename2[...];...
// |              参数实现 flag.Value 接口
// +----------------------------------------------------------------------
package request

import "strings"

type VirtuallyCookie map[string]map[string]any

func (vc *VirtuallyCookie) Set(val string) error {
	format := make(map[string]map[string]any)
	parts := strings.SplitSeq(val, ";")
	for part := range parts {
		// 取出cookiename
		cookienameIndex := strings.Index(part, "[")
		if cookienameIndex < 0 {
			continue
		}
		cookiename := strings.TrimSpace(part[:cookienameIndex])
		cookieitem := strings.TrimRight(strings.TrimLeft(part[cookienameIndex:], "["), "]")
		itemParts := strings.SplitSeq(cookieitem, ",")
		cookieattr := make(map[string]any)
		// 加入cookie name
		cookieattr["name"] = cookiename
		for itemPart := range itemParts {
			kv := strings.SplitN(itemPart, ":", 2)
			if len(kv) != 2 {
				continue
			}
			cookieattr[kv[0]] = kv[1]
		}
		format[cookiename] = cookieattr
	}
	*vc = format
	return nil
}
func (vc *VirtuallyCookie) Get(key string) map[string]any {
	if val, ok := (*vc)[key]; ok {
		return val
	}
	return nil
}
func (vc *VirtuallyCookie) String() string {
	var str string
	for key, val := range *vc {
		str = str + key + "["
		var itemString string
		for i, v := range val {
			itemString = itemString + (i + ":" + v.(string)) + ","
		}
		str = str + strings.TrimRight(itemString, ",") + "];"
	}
	return str
}
