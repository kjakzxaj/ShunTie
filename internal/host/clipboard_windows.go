//go:build windows

package host

import (
	"image"

	"shuntie/internal/cliputil"
	"shuntie/internal/privacy"
	"shuntie/internal/winclip"
)

func (a *App) initClipboard() {
	seq := winclip.SequenceNumber()
	a.clipSeq.Reset(seq)
	if a.log != nil {
		if winclip.SequenceNumberAvailable() {
			a.log.Info("剪贴板序列号 %d，将以 %dms 间隔轮询作为备份", seq, clipPollIntervalMS)
		} else {
			a.log.Error("GetClipboardSequenceNumber 不可用，无法启用序列号轮询备份")
		}
	}
	if err := winclip.AddListener(a.hostHWND); err != nil {
		if a.log != nil {
			a.log.Error("注册剪贴板监听失败（将改用定时轮询）：%v", err)
		}
	} else if a.log != nil {
		a.log.Info("已注册剪贴板格式监听")
	}
	procSetTimer.Call(uintptr(a.hostHWND), timerClipPoll, uintptr(clipPollIntervalMS), 0)
	procSetTimer.Call(uintptr(a.hostHWND), timerClipInitial, uintptr(clipInitialDelayMS), 0)
}

func (a *App) onClipboardUpdate() {
	a.clipSeq.Sync(winclip.SequenceNumber())
	if a.clipTimer != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), timerClip)
	}
	// Debounce burst writes from a single copy.
	h, _, _ := procSetTimer.Call(uintptr(a.hostHWND), timerClip, 60, 0)
	a.clipTimer = h
}

func (a *App) onClipboardPoll() {
	if a.clipSeq.Changed(winclip.SequenceNumber()) {
		if a.log != nil {
			a.log.Info("序列号轮询检测到剪贴板变化")
		}
		a.onClipboardUpdate()
	}
}

func (a *App) onClipboardInitial() {
	procKillTimer.Call(uintptr(a.hostHWND), timerClipInitial)
	if a.log != nil {
		a.log.Info("启动后抓取一次当前剪贴板")
	}
	a.captureClipboard()
}

func (a *App) onClipboardDebounce() {
	if a.clipTimer != 0 {
		procKillTimer.Call(uintptr(a.hostHWND), timerClip)
		a.clipTimer = 0
	}
	if a.ignoreClipboard > 0 {
		a.ignoreClipboard--
		return
	}
	a.captureClipboard()
}

func (a *App) captureClipboard() {
	formats, text, img, ok := a.readClipboard()
	if !ok {
		return
	}
	src := getForegroundWindow()
	if src == a.panelHWND || src == a.hostHWND {
		src = a.prevForeground
	}
	if privacy.ShouldIgnore(formats, a.cfg.Get().IgnorePassword, focusedPasswordField(), foregroundProcessPath(src), windowTitle(src)) {
		if a.log != nil {
			a.log.Info("已跳过一笔剪贴板（隐私规则）")
		}
		return
	}
	if text == "" && img == nil {
		if a.log != nil {
			a.log.Info("收到剪贴板更新，但未能读取到可记录的文本或图片（已注册格式 %d）", len(formats))
		}
		return
	}
	limit := a.cfg.Get().HistoryLimit
	var err error
	if text != "" {
		_, err = a.hist.AddText(text, limit)
	} else if img != nil {
		png, encErr := cliputil.EncodePNG(img)
		if encErr != nil {
			return
		}
		b := img.Bounds()
		thumb, _ := cliputil.MakeThumbPNG(img, cliputil.DefaultThumbEdge)
		_, err = a.hist.AddImage(png, b.Dx(), b.Dy(), thumb, limit)
	}
	if err != nil {
		if a.log != nil {
			a.log.Error("写入历史失败: %v", err)
		}
		return
	}
	if a.log != nil {
		if text != "" {
			a.log.Info("已记录文本")
		} else {
			a.log.Info("已记录图片")
		}
	}
	if a.panelVisible && a.browser != nil {
		a.pushListToUI()
		a.evalJS(`window.__shuntieEvent && window.__shuntieEvent("history-updated")`)
	}
}

func (a *App) readClipboard() (formats map[string][]byte, text string, img image.Image, ok bool) {
	c, err := winclip.Read(a.hostHWND)
	if err != nil {
		if a.log != nil {
			a.log.Error("无法打开剪贴板: %v", err)
		}
		return nil, "", nil, false
	}
	formats = c.Formats
	if privacy.HasAppExclusion(formats) {
		return formats, "", nil, true
	}
	text, img = c.Text, c.Image
	// Prefer text when both are present (Office / browsers often attach a preview bitmap).
	if text != "" {
		img = nil
	}
	return formats, text, img, true
}

func (a *App) writeClipboardText(text string) error {
	if err := winclip.WriteUnicodeText(a.hostHWND, text); err != nil {
		if a.log != nil {
			a.log.Error("写入剪贴板文本失败: %v", err)
		}
		return err
	}
	return nil
}

func (a *App) writeClipboardImage(png []byte, img image.Image) error {
	if err := winclip.WriteImage(a.hostHWND, png, img); err != nil {
		if a.log != nil {
			a.log.Error("写入剪贴板图片失败: %v", err)
		}
		return err
	}
	return nil
}
