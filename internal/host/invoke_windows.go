//go:build windows

package host

import (
	"fmt"
	"time"
)

type uiJob struct {
	fn   func() error
	done chan error
}

// callOnUI runs fn on the host window's OS thread, where HWND / WebView2 / SendInput are safe.
func (a *App) callOnUI(fn func() error) error {
	if a == nil || a.hostHWND == 0 {
		return fn()
	}
	job := &uiJob{fn: fn, done: make(chan error, 1)}
	a.uiJobsMu.Lock()
	a.uiJobs = append(a.uiJobs, job)
	a.uiJobsMu.Unlock()
	procPostMessageW.Call(uintptr(a.hostHWND), wmInvoke, 0, 0)
	select {
	case err := <-job.done:
		return err
	case <-time.After(8 * time.Second):
		return fmt.Errorf("操作超时")
	}
}

func (a *App) runUIJobs() {
	a.uiJobsMu.Lock()
	jobs := a.uiJobs
	a.uiJobs = nil
	a.uiJobsMu.Unlock()
	for _, job := range jobs {
		var err error
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					err = fmt.Errorf("%v", rec)
				}
			}()
			err = job.fn()
		}()
		job.done <- err
	}
}
