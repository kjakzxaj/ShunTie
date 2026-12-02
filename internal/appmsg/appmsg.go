package appmsg

import "strings"

// StartupFailure turns a raw error or panic value into a Chinese explanation
// the user can act on, while keeping the technical detail for diagnosis.
func StartupFailure(detail string) string {
	detail = strings.TrimSpace(detail)
	if isAlreadyFriendly(detail) {
		return detail
	}
	lead := "启动失败，程序在初始化时异常退出。请稍后重试；若反复出现，可查看本机日志。"
	low := strings.ToLower(detail)
	switch {
	case strings.Contains(low, "rtlgetversion") || (strings.Contains(low, "procedure could not be found") && strings.Contains(low, "dll")):
		lead = "启动失败，无法调用所需的系统功能。这通常是程序把系统函数绑到了错误的组件上，或当前系统缺少对应接口。请换用修复后的版本。"
	case strings.Contains(low, "webview") || strings.Contains(low, "creating environment failed") || strings.Contains(low, "creating controller failed"):
		lead = "启动失败，无法初始化界面。请先安装 Microsoft Edge WebView2 运行时，然后再打开瞬贴。\nhttps://go.microsoft.com/fwlink/p/?LinkId=2124703"
	}
	if detail == "" {
		return lead
	}
	return lead + "\n\n技术细节：\n" + detail
}

func isAlreadyFriendly(s string) bool {
	if s == "" {
		return false
	}
	prefixes := []string{"启动失败", "无法读取", "无法打开", "无法创建", "无法监听", "无法注册", "未能初始化", "未检测到", "检查 WebView2"}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
