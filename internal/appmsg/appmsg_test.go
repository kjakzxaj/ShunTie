package appmsg

import "strings"
import "testing"

func TestStartupFailureRtlGetVersion(t *testing.T) {
	got := StartupFailure("Failed to find RtlGetVersion procedure in kernel32.dll: The specified procedure could not be found.")
	if !strings.Contains(got, "启动失败") || !strings.Contains(got, "系统功能") {
		t.Fatalf("expected Chinese explanation, got %q", got)
	}
	if !strings.Contains(got, "RtlGetVersion") {
		t.Fatal("technical detail should remain")
	}
}

func TestStartupFailureWebView(t *testing.T) {
	got := StartupFailure("Creating environment failed with 80070002")
	if !strings.Contains(got, "WebView2") || !strings.Contains(got, "80070002") {
		t.Fatalf("got %q", got)
	}
}

func TestStartupFailureKeepsFriendlyChinese(t *testing.T) {
	in := "未检测到 Microsoft Edge WebView2 运行时，无法显示界面。\n\n请安装后再打开瞬贴：\nhttps://example"
	if StartupFailure(in) != in {
		t.Fatalf("should pass through: %q", StartupFailure(in))
	}
}

func TestStartupFailureGeneric(t *testing.T) {
	got := StartupFailure("runtime error: invalid memory address")
	if !strings.Contains(got, "启动失败") || !strings.Contains(got, "invalid memory address") {
		t.Fatalf("got %q", got)
	}
}
