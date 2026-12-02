package uiapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// Hooks wires the HTTP API to the host. List may run on any goroutine.
// Mutation hooks should hop to the UI thread when they touch windows or WebView2.
type Hooks struct {
	List         func(q string) (ListResult, error)
	Paste        func(id int64) error
	Copy         func(id int64) error
	Pin          func(id int64, pinned bool) error
	Delete       func(id int64) error
	Clear        func() error
	Close        func() error
	Settings     func() (map[string]any, error)
	SaveSettings func(raw json.RawMessage) error
	UILog        func(message string)
	LogInfo      func(format string, args ...any)
	LogError     func(format string, args ...any)
}

func (h Hooks) info(format string, args ...any) {
	if h.LogInfo != nil {
		h.LogInfo(format, args...)
	}
}

func (h Hooks) errorf(format string, args ...any) {
	if h.LogError != nil {
		h.LogError(format, args...)
	}
}

// Register attaches /api/* endpoints to mux.
func (h Hooks) Register(mux *http.ServeMux) {
	mux.HandleFunc("/api/list", h.handleList)
	mux.HandleFunc("/api/paste", h.handlePaste)
	mux.HandleFunc("/api/copy", h.handleCopy)
	mux.HandleFunc("/api/pin", h.handlePin)
	mux.HandleFunc("/api/delete", h.handleDelete)
	mux.HandleFunc("/api/clear", h.handleClear)
	mux.HandleFunc("/api/close", h.handleClose)
	mux.HandleFunc("/api/settings", h.handleSettings)
	mux.HandleFunc("/api/saveSettings", h.handleSaveSettings)
	mux.HandleFunc("/api/ui-log", h.handleUILog)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func writeOK(w http.ResponseWriter, result any) {
	payload := map[string]any{"ok": true}
	if result != nil {
		payload["result"] = result
	}
	writeJSON(w, http.StatusOK, payload)
}

func readJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	return dec.Decode(dst)
}

func (h Hooks) handleList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 GET")
		return
	}
	if h.List == nil {
		writeErr(w, http.StatusNotImplemented, "无法读取历史")
		return
	}
	q := r.URL.Query().Get("q")
	res, err := h.List(q)
	if err != nil {
		h.errorf("API /api/list 失败: %v", err)
		writeErr(w, http.StatusInternalServerError, "无法读取历史")
		return
	}
	res.OK = true
	if res.Items == nil {
		res.Items = []ListItem{}
	}
	h.info("API /api/list 返回 %d 条", len(res.Items))
	writeJSON(w, http.StatusOK, res)
}

func (h Hooks) handleCopy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	if h.Copy == nil {
		writeErr(w, http.StatusNotImplemented, "不支持复制")
		return
	}
	var in struct {
		ID int64 `json:"id"`
	}
	if err := readJSON(r, &in); err != nil || in.ID == 0 {
		writeErr(w, http.StatusBadRequest, "缺少条目")
		return
	}
	if err := h.Copy(in.ID); err != nil {
		h.errorf("API /api/copy 失败: %v", err)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (h Hooks) handlePaste(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	if h.Paste == nil {
		writeErr(w, http.StatusNotImplemented, "不支持粘贴")
		return
	}
	var in struct {
		ID int64 `json:"id"`
	}
	if err := readJSON(r, &in); err != nil || in.ID == 0 {
		writeErr(w, http.StatusBadRequest, "缺少条目")
		return
	}
	if err := h.Paste(in.ID); err != nil {
		h.errorf("API /api/paste 失败: %v", err)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (h Hooks) handlePin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	if h.Pin == nil {
		writeErr(w, http.StatusNotImplemented, "不支持固定")
		return
	}
	var in struct {
		ID     int64 `json:"id"`
		Pinned bool  `json:"pinned"`
	}
	if err := readJSON(r, &in); err != nil || in.ID == 0 {
		writeErr(w, http.StatusBadRequest, "缺少条目")
		return
	}
	if err := h.Pin(in.ID, in.Pinned); err != nil {
		h.errorf("API /api/pin 失败: %v", err)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (h Hooks) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	if h.Delete == nil {
		writeErr(w, http.StatusNotImplemented, "不支持删除")
		return
	}
	var in struct {
		ID int64 `json:"id"`
	}
	if err := readJSON(r, &in); err != nil || in.ID == 0 {
		writeErr(w, http.StatusBadRequest, "缺少条目")
		return
	}
	if err := h.Delete(in.ID); err != nil {
		h.errorf("API /api/delete 失败: %v", err)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (h Hooks) handleClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	if h.Clear == nil {
		writeErr(w, http.StatusNotImplemented, "不支持清空")
		return
	}
	if err := h.Clear(); err != nil {
		h.errorf("API /api/clear 失败: %v", err)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (h Hooks) handleClose(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	if h.Close != nil {
		if err := h.Close(); err != nil {
			h.errorf("API /api/close 失败: %v", err)
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	writeOK(w, nil)
}

func (h Hooks) handleSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if h.Settings == nil {
			writeErr(w, http.StatusNotImplemented, "无法读取设置")
			return
		}
		s, err := h.Settings()
		if err != nil {
			h.errorf("API GET /api/settings 失败: %v", err)
			writeErr(w, http.StatusInternalServerError, "无法读取设置")
			return
		}
		writeOK(w, s)
	case http.MethodPost:
		h.handleSaveSettings(w, r)
	default:
		writeErr(w, http.StatusMethodNotAllowed, "只支持 GET 或 POST")
	}
}

func (h Hooks) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	if h.SaveSettings == nil {
		writeErr(w, http.StatusNotImplemented, "无法保存设置")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	_ = r.Body.Close()
	if err != nil || len(strings.TrimSpace(string(raw))) == 0 {
		writeErr(w, http.StatusBadRequest, "缺少设置")
		return
	}
	if err := h.SaveSettings(json.RawMessage(raw)); err != nil {
		h.errorf("API /api/settings 保存失败: %v", err)
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeOK(w, nil)
}

func (h Hooks) handleUILog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "只支持 POST")
		return
	}
	var in struct {
		Message string `json:"message"`
	}
	_ = readJSON(r, &in)
	msg := strings.TrimSpace(in.Message)
	if len(msg) > 500 {
		msg = msg[:500]
	}
	if msg != "" && h.UILog != nil {
		h.UILog(msg)
	} else if msg != "" {
		h.errorf("界面: %s", msg)
	}
	writeOK(w, nil)
}
