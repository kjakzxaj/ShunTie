package selfcheck

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	"shuntie/internal/store"
	"shuntie/internal/uiapi"
	"shuntie/internal/winclip"
)

// Options controls where the combined self-test log is written.
type Options struct {
	LogPath   string
	HistoryDB string
	SkipClip  bool
	TempDir   string
}

// Run exercises store.List, the HTTP /api/list endpoint, and (on Windows)
// the shared clipboard listen/read path. Results go to stdout and selftest.log.
func Run(stdout io.Writer, opts Options) error {
	if stdout == nil {
		stdout = io.Discard
	}
	logPath := opts.LogPath
	if logPath == "" {
		logPath = winclip.DefaultSelfTestLogPath()
	}
	logFile, logErr := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	writers := []io.Writer{stdout}
	if logErr == nil {
		defer logFile.Close()
		writers = append(writers, logFile)
	}
	out := io.MultiWriter(writers...)
	step := 0
	say := func(format string, args ...any) {
		step++
		_, _ = fmt.Fprintf(out, "[%d] "+format+"\n", append([]any{step}, args...)...)
	}

	if logErr != nil {
		say("警告：无法写入日志文件 %s：%v（仅输出到 stdout）", logPath, logErr)
	} else {
		say("日志文件：%s", logPath)
	}

	tmp := opts.TempDir
	if tmp == "" {
		var err error
		tmp, err = os.MkdirTemp("", "shuntie-selftest-")
		if err != nil {
			say("无法创建临时目录：%v", err)
			_, _ = io.WriteString(out, "FAIL\n")
			return err
		}
		defer os.RemoveAll(tmp)
	}

	var failed error

	src := opts.HistoryDB
	if src == "" {
		src = FindFixture()
	}
	if src != "" {
		say("找到历史库副本路径，使用 store.List 校验条数（不输出条目内容）")
		if err := VerifyFixtureList(src, filepath.Join(tmp, "fixture")); err != nil {
			say("store.List 校验失败：%v", err)
			failed = err
		} else {
			say("store.List 读出 %d 条（文本 %d，图片 %d）", FixtureTotal, FixtureText, FixtureImages)
		}
		if failed == nil {
			copyPath, err := CopyDB(src, filepath.Join(tmp, "fixture-api"))
			if err != nil {
				say("复制历史库供 API 测试失败：%v", err)
				failed = err
			} else if err := verifyHTTPList(copyPath, FixtureTotal, say); err != nil {
				say("针对历史库的 GET /api/list 失败：%v", err)
				failed = err
			} else {
				say("GET /api/list 返回 %d 条，与 store.List 一致", FixtureTotal)
			}
		}
	} else {
		say("未找到用户历史库副本，跳过 31 条固定校验（可设置 SHUNTIE_SELFTEST_HISTORY）")
	}

	injectDir := filepath.Join(tmp, "inject")
	if err := os.MkdirAll(injectDir, 0o700); err != nil {
		say("无法创建注入测试目录：%v", err)
		failed = err
	} else {
		db := filepath.Join(injectDir, "history.db")
		n, err := seedTestDB(db, 5)
		if err != nil {
			say("写入临时测试库失败：%v", err)
			failed = err
		} else if err := verifyHTTPList(db, n, say); err != nil {
			say("临时库 GET /api/list 失败：%v", err)
			failed = err
		} else {
			say("临时库 GET /api/list 返回 %d 条", n)
		}
	}

	if !opts.SkipClip && clipboardProbe != nil {
		say("开始剪贴板监听/读取自检（与正式应用同一路径）")
		if err := clipboardProbe(say); err != nil {
			say("剪贴板自检失败：%v", err)
			failed = err
		} else {
			say("剪贴板监听与读取通过")
		}
	} else if !opts.SkipClip {
		say("当前平台不运行真实剪贴板监听（仅在 Windows 上执行）")
	}

	if failed != nil {
		_, _ = io.WriteString(out, "FAIL\n")
		return failed
	}
	_, _ = io.WriteString(out, "PASS\n")
	return nil
}

func seedTestDB(path string, n int) (int, error) {
	s, err := store.Open(path)
	if err != nil {
		return 0, err
	}
	defer s.Close()
	for i := 0; i < n; i++ {
		// Synthetic marker text, not user clipboard content.
		if _, err := s.AddText(fmt.Sprintf("shuntie-api-selftest-%d-%d", time.Now().UnixNano(), i), 100); err != nil {
			return 0, err
		}
	}
	return n, nil
}

func verifyHTTPList(dbPath string, want int, say func(string, ...any)) error {
	s, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	defer s.Close()
	mux := http.NewServeMux()
	uiapi.Hooks{
		List: func(q string) (uiapi.ListResult, error) {
			items, err := s.List(q, 2000)
			if err != nil {
				return uiapi.ListResult{}, err
			}
			return uiapi.BuildList(items, "Ctrl+Shift+V"), nil
		},
		LogInfo:  func(format string, args ...any) {},
		LogError: func(format string, args ...any) { say("API 日志："+format, args...) },
	}.Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/list")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var body uiapi.ListResult
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}
	if !body.OK {
		return fmt.Errorf("响应 ok=false")
	}
	if len(body.Items) != want {
		return fmt.Errorf("API 返回 %d 条，期望 %d 条", len(body.Items), want)
	}
	return nil
}

// clipboardProbe is set on Windows to the shared listen/read probe.
var clipboardProbe func(func(string, ...any)) error
