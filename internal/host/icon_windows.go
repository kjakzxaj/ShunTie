//go:build windows

package host

import (
	"encoding/binary"
	"unsafe"

	"golang.org/x/sys/windows"
)

func loadIconsFromICO(data []byte, sm, lg int) (small, large windows.Handle) {
	if sm <= 0 {
		sm = 16
	}
	if lg <= 0 {
		lg = 32
	}
	small = createIconFromICO(data, sm)
	large = createIconFromICO(data, lg)
	return
}

func createIconFromICO(data []byte, want int) windows.Handle {
	img, ok := pickICOImage(data, want)
	if !ok {
		return 0
	}
	h, _, _ := procCreateIconFromResourceEx.Call(
		uintptr(unsafe.Pointer(&img[0])),
		uintptr(len(img)),
		1,
		0x00030000,
		uintptr(want),
		uintptr(want),
		0,
	)
	return windows.Handle(h)
}

func pickICOImage(data []byte, want int) ([]byte, bool) {
	if len(data) < 6 {
		return nil, false
	}
	if binary.LittleEndian.Uint16(data[2:4]) != 1 {
		return nil, false
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	bestOff, bestSize, bestScore := 0, 0, int(^uint(0)>>1)
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(data) {
			return nil, false
		}
		w := int(data[off])
		if w == 0 {
			w = 256
		}
		size := int(binary.LittleEndian.Uint32(data[off+8 : off+12]))
		imgOff := int(binary.LittleEndian.Uint32(data[off+12 : off+16]))
		score := w - want
		if score < 0 {
			score = -score + 1000
		}
		if score < bestScore && imgOff >= 0 && imgOff+size <= len(data) && size > 0 {
			bestScore = score
			bestOff = imgOff
			bestSize = size
		}
	}
	if bestSize == 0 {
		return nil, false
	}
	return data[bestOff : bestOff+bestSize], true
}
