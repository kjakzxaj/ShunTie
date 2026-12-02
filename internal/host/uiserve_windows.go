//go:build windows

package host

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"time"

	"shuntie/internal/uiapi"
)

func (a *App) startUIServer() (string, error) {
	mux := http.NewServeMux()
	html := a.uiHTML
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, html)
	})
	uiapi.Hooks{
		List: func(q string) (uiapi.ListResult, error) {
			return a.listItemsResult(q)
		},
		Paste: func(id int64) error {
			return a.callOnUI(func() error { return a.pasteItem(id) })
		},
		Copy: func(id int64) error {
			return a.callOnUI(func() error { return a.copyItem(id) })
		},
		Pin: func(id int64, pinned bool) error {
			return a.callOnUI(func() error { return a.hist.Pin(id, pinned) })
		},
		Delete: func(id int64) error {
			return a.callOnUI(func() error { return a.hist.Delete(id) })
		},
		Clear: func() error {
			return a.callOnUI(func() error { return a.hist.ClearUnpinned() })
		},
		Close: func() error {
			return a.callOnUI(func() error {
				a.hidePanel(true)
				return nil
			})
		},
		Settings: func() (map[string]any, error) {
			return a.settingsView(), nil
		},
		SaveSettings: func(raw json.RawMessage) error {
			return a.callOnUI(func() error { return a.saveSettingsJSON(raw) })
		},
		UILog: func(message string) {
			if a.log != nil {
				a.log.Error("界面: %s", message)
			}
		},
		LogInfo: func(format string, args ...any) {
			if a.log != nil {
				a.log.Info(format, args...)
			}
		},
		LogError: func(format string, args ...any) {
			if a.log != nil {
				a.log.Error(format, args...)
			}
		},
	}.Register(mux)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	a.uiServer = &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second}
	go func() { _ = a.uiServer.Serve(ln) }()
	return "http://" + ln.Addr().String() + "/index.html", nil
}

func (a *App) stopUIServer() {
	if a.uiServer == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = a.uiServer.Shutdown(ctx)
	a.uiServer = nil
}
