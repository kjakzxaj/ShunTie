package uiapi

import (
	"encoding/base64"

	"shuntie/internal/cliputil"
	"shuntie/internal/store"
)

// ListItem is the JSON shape the panel renders. It never includes image
// payloads, only an optional thumbnail data URL and a short text preview.
type ListItem struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Preview   string `json:"preview"`
	Text      string `json:"text,omitempty"`
	ThumbData string `json:"thumbDataUrl,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Pinned    bool   `json:"pinned"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// ListResult is returned by GET /api/list and by the list RPC.
type ListResult struct {
	OK     bool       `json:"ok"`
	Items  []ListItem `json:"items"`
	Hotkey string     `json:"hotkey,omitempty"`
}

// BuildList maps store rows into the panel payload. The caller must not log item text.
func BuildList(items []store.Item, hotkey string) ListResult {
	out := make([]ListItem, 0, len(items))
	for _, it := range items {
		li := ListItem{
			ID:        it.ID,
			Kind:      it.Kind,
			Preview:   it.Preview,
			Pinned:    it.Pinned,
			CreatedAt: it.CreatedAt,
			UpdatedAt: it.UpdatedAt,
			Width:     it.Width,
			Height:    it.Height,
		}
		if it.Kind == cliputil.KindText {
			li.Text = it.Text
		}
		if len(it.Thumb) > 0 {
			li.ThumbData = "data:image/png;base64," + base64.StdEncoding.EncodeToString(it.Thumb)
		}
		out = append(out, li)
	}
	return ListResult{OK: true, Items: out, Hotkey: hotkey}
}
