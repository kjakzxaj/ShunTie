package cliputil

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	KindText  = "text"
	KindImage = "image"

	DefaultPreviewRunes = 160
	DefaultThumbEdge    = 160
)

// PreviewText collapses whitespace and truncates to maxRunes (Unicode runes).
func PreviewText(s string, maxRunes int) string {
	if maxRunes <= 0 {
		maxRunes = DefaultPreviewRunes
	}
	var b strings.Builder
	b.Grow(min(len(s), maxRunes*4))
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if b.Len() == 0 || prevSpace {
				continue
			}
			prevSpace = true
			b.WriteByte(' ')
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	runes := []rune(out)
	if len(runes) > maxRunes {
		if maxRunes == 1 {
			return "…"
		}
		return string(runes[:maxRunes-1]) + "…"
	}
	return out
}

// HashText returns a stable content hash for a text clip.
func HashText(s string) string {
	return HashBytes(KindText, []byte(s))
}

// HashBytes returns sha256 hex of kind + NUL + payload.
func HashBytes(kind string, payload []byte) string {
	sum := sha256.New()
	sum.Write([]byte(kind))
	sum.Write([]byte{0})
	sum.Write(payload)
	return hex.EncodeToString(sum.Sum(nil))
}

// Thumbnail resizes src so the longer edge is at most maxEdge, keeping aspect ratio.
func Thumbnail(src image.Image, maxEdge int) image.Image {
	if maxEdge <= 0 {
		maxEdge = DefaultThumbEdge
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return src
	}
	if w <= maxEdge && h <= maxEdge {
		return cloneRGBA(src)
	}
	scale := float64(maxEdge) / float64(w)
	if h > w {
		scale = float64(maxEdge) / float64(h)
	}
	nw := max(1, int(float64(w)*scale+0.5))
	nh := max(1, int(float64(h)*scale+0.5))
	return resizeBilinear(src, nw, nh)
}

func cloneRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func resizeBilinear(src image.Image, nw, nh int) *image.RGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		sy := (float64(y)+0.5)*float64(sh)/float64(nh) - 0.5
		y0 := int(sy)
		fy := sy - float64(y0)
		if y0 < 0 {
			y0, fy = 0, 0
		}
		y1 := y0 + 1
		if y0 >= sh {
			y0 = sh - 1
		}
		if y1 >= sh {
			y1 = sh - 1
		}
		for x := 0; x < nw; x++ {
			sx := (float64(x)+0.5)*float64(sw)/float64(nw) - 0.5
			x0 := int(sx)
			fx := sx - float64(x0)
			if x0 < 0 {
				x0, fx = 0, 0
			}
			x1 := x0 + 1
			if x0 >= sw {
				x0 = sw - 1
			}
			if x1 >= sw {
				x1 = sw - 1
			}
			c00 := src.At(b.Min.X+x0, b.Min.Y+y0)
			c10 := src.At(b.Min.X+x1, b.Min.Y+y0)
			c01 := src.At(b.Min.X+x0, b.Min.Y+y1)
			c11 := src.At(b.Min.X+x1, b.Min.Y+y1)
			r00, g00, b00, a00 := c00.RGBA()
			r10, g10, b10, a10 := c10.RGBA()
			r01, g01, b01, a01 := c01.RGBA()
			r11, g11, b11, a11 := c11.RGBA()
			r0 := lerp(r00, r10, fx)
			g0 := lerp(g00, g10, fx)
			bl0 := lerp(b00, b10, fx)
			a0 := lerp(a00, a10, fx)
			r1 := lerp(r01, r11, fx)
			g1 := lerp(g01, g11, fx)
			bl1 := lerp(b01, b11, fx)
			a1 := lerp(a01, a11, fx)
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(lerp(r0, r1, fy) >> 8),
				G: uint8(lerp(g0, g1, fy) >> 8),
				B: uint8(lerp(bl0, bl1, fy) >> 8),
				A: uint8(lerp(a0, a1, fy) >> 8),
			})
		}
	}
	return dst
}

func lerp(a, b uint32, t float64) uint32 {
	return uint32(float64(a)*(1-t) + float64(b)*t + 0.5)
}

// EncodePNG encodes img as PNG.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EncodeJPEG encodes img as JPEG.
func EncodeJPEG(img image.Image, quality int) ([]byte, error) {
	if quality <= 0 {
		quality = 82
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DecodeImage decodes a PNG or JPEG buffer.
func DecodeImage(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	return img, err
}

// MakeThumbPNG builds a PNG thumbnail with the longer edge at most maxEdge.
func MakeThumbPNG(src image.Image, maxEdge int) ([]byte, error) {
	return EncodePNG(Thumbnail(src, maxEdge))
}

const (
	biRGB       = 0
	biBitfields = 3
)

// DecodeDIB decodes a CF_DIB (BITMAPINFO + bits) buffer into an image.
func DecodeDIB(data []byte) (image.Image, error) {
	if len(data) < 40 {
		return nil, fmt.Errorf("dib too short")
	}
	biSize := binary.LittleEndian.Uint32(data[0:4])
	if biSize < 40 || int(biSize) > len(data) {
		return nil, fmt.Errorf("invalid dib header size")
	}
	width := int(int32(binary.LittleEndian.Uint32(data[4:8])))
	heightRaw := int32(binary.LittleEndian.Uint32(data[8:12]))
	planes := binary.LittleEndian.Uint16(data[12:14])
	bitCount := binary.LittleEndian.Uint16(data[14:16])
	compression := binary.LittleEndian.Uint32(data[16:20])
	if planes != 1 || width <= 0 {
		return nil, fmt.Errorf("unsupported dib geometry")
	}
	bottomUp := true
	height := int(heightRaw)
	if heightRaw < 0 {
		bottomUp = false
		height = int(-heightRaw)
	}
	if height <= 0 {
		return nil, fmt.Errorf("invalid dib height")
	}

	masks := [3]uint32{0x00FF0000, 0x0000FF00, 0x000000FF}
	alphaMask := uint32(0)
	hdrEnd := int(biSize)
	if compression == biBitfields {
		maskOff := int(biSize)
		if biSize >= 52 {
			maskOff = 40
		}
		if len(data) < maskOff+12 {
			return nil, fmt.Errorf("missing bitfields")
		}
		masks[0] = binary.LittleEndian.Uint32(data[maskOff:])
		masks[1] = binary.LittleEndian.Uint32(data[maskOff+4:])
		masks[2] = binary.LittleEndian.Uint32(data[maskOff+8:])
		if biSize == 40 {
			hdrEnd = 52
		}
	}
	if biSize >= 56 && len(data) >= 56 {
		alphaMask = binary.LittleEndian.Uint32(data[52:56])
	}

	paletteColors := 0
	if bitCount <= 8 {
		paletteColors = 1 << bitCount
		used := binary.LittleEndian.Uint32(data[32:36])
		if used != 0 {
			paletteColors = int(used)
		}
	}
	palOff := hdrEnd
	if compression == biBitfields && int(biSize) == 40 {
		palOff = 52
	} else if bitCount <= 8 {
		palOff = int(biSize)
	}
	var palette []color.NRGBA
	if paletteColors > 0 {
		if palOff+paletteColors*4 > len(data) {
			return nil, fmt.Errorf("truncated palette")
		}
		palette = make([]color.NRGBA, paletteColors)
		for i := 0; i < paletteColors; i++ {
			o := palOff + i*4
			palette[i] = color.NRGBA{R: data[o+2], G: data[o+1], B: data[o+0], A: 255}
		}
		hdrEnd = palOff + paletteColors*4
	}

	if compression != biRGB && compression != biBitfields {
		return nil, fmt.Errorf("unsupported dib compression %d", compression)
	}

	rowBytes := ((int(bitCount)*width + 31) / 32) * 4
	if hdrEnd+rowBytes*(height-1)+((int(bitCount)*width+7)/8) > len(data) {
		return nil, fmt.Errorf("truncated dib pixels")
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		srcY := y
		if bottomUp {
			srcY = height - 1 - y
		}
		row := hdrEnd + srcY*rowBytes
		for x := 0; x < width; x++ {
			var r, g, b, a uint8
			a = 255
			switch bitCount {
			case 32:
				if row+x*4+3 >= len(data) {
					return nil, fmt.Errorf("truncated pixel")
				}
				v := binary.LittleEndian.Uint32(data[row+x*4:])
				r = uint8(extractMask(v, masks[0]))
				g = uint8(extractMask(v, masks[1]))
				b = uint8(extractMask(v, masks[2]))
				if alphaMask != 0 {
					a = uint8(extractMask(v, alphaMask))
				} else {
					al := data[row+x*4+3]
					if al != 0 {
						a = al
					}
				}
			case 24:
				o := row + x*3
				if o+2 >= len(data) {
					return nil, fmt.Errorf("truncated pixel")
				}
				b, g, r = data[o], data[o+1], data[o+2]
			case 16:
				if row+x*2+1 >= len(data) {
					return nil, fmt.Errorf("truncated pixel")
				}
				v := uint32(binary.LittleEndian.Uint16(data[row+x*2:]))
				if compression == biRGB && masks[0] == 0x00FF0000 {
					r = uint8(((v >> 10) & 0x1F) * 255 / 31)
					g = uint8(((v >> 5) & 0x1F) * 255 / 31)
					b = uint8((v & 0x1F) * 255 / 31)
				} else {
					r = uint8(extractMask(v, masks[0]))
					g = uint8(extractMask(v, masks[1]))
					b = uint8(extractMask(v, masks[2]))
				}
			case 8:
				if row+x >= len(data) {
					return nil, fmt.Errorf("truncated pixel")
				}
				idx := int(data[row+x])
				if idx >= len(palette) {
					return nil, fmt.Errorf("palette index")
				}
				r, g, b, a = palette[idx].R, palette[idx].G, palette[idx].B, palette[idx].A
			case 4:
				byteI := row + x/2
				if byteI >= len(data) {
					return nil, fmt.Errorf("truncated pixel")
				}
				var idx int
				if x%2 == 0 {
					idx = int(data[byteI] >> 4)
				} else {
					idx = int(data[byteI] & 0x0F)
				}
				if idx >= len(palette) {
					return nil, fmt.Errorf("palette index")
				}
				r, g, b, a = palette[idx].R, palette[idx].G, palette[idx].B, palette[idx].A
			case 1:
				byteI := row + x/8
				if byteI >= len(data) {
					return nil, fmt.Errorf("truncated pixel")
				}
				idx := int((data[byteI] >> (7 - uint(x%8))) & 1)
				if idx >= len(palette) {
					return nil, fmt.Errorf("palette index")
				}
				r, g, b, a = palette[idx].R, palette[idx].G, palette[idx].B, palette[idx].A
			default:
				return nil, fmt.Errorf("unsupported bit count %d", bitCount)
			}
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
		}
	}
	return img, nil
}

func extractMask(v, mask uint32) uint32 {
	if mask == 0 {
		return 0
	}
	shift := 0
	m := mask
	for m&1 == 0 {
		m >>= 1
		shift++
	}
	bits := 0
	for m&1 == 1 {
		m >>= 1
		bits++
	}
	raw := (v & mask) >> shift
	if bits == 0 {
		return 0
	}
	if bits >= 8 {
		return raw >> (bits - 8)
	}
	return raw * 255 / ((1 << bits) - 1)
}

// EncodeDIB encodes img as a 32-bpp BI_RGB CF_DIB (BITMAPINFOHEADER + pixels, bottom-up).
func EncodeDIB(img image.Image) ([]byte, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("empty image")
	}
	rowBytes := w * 4
	buf := make([]byte, 40+rowBytes*h)
	binary.LittleEndian.PutUint32(buf[0:4], 40)
	binary.LittleEndian.PutUint32(buf[4:8], uint32(w))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(h))
	binary.LittleEndian.PutUint16(buf[12:14], 1)
	binary.LittleEndian.PutUint16(buf[14:16], 32)
	binary.LittleEndian.PutUint32(buf[16:20], biRGB)
	binary.LittleEndian.PutUint32(buf[20:24], uint32(rowBytes*h))
	for y := 0; y < h; y++ {
		srcY := b.Max.Y - 1 - y
		row := 40 + y*rowBytes
		for x := 0; x < w; x++ {
			r, g, bl, a := img.At(b.Min.X+x, srcY).RGBA()
			buf[row+x*4+0] = uint8(bl >> 8)
			buf[row+x*4+1] = uint8(g >> 8)
			buf[row+x*4+2] = uint8(r >> 8)
			buf[row+x*4+3] = uint8(a >> 8)
		}
	}
	return buf, nil
}

// LikeEscape escapes %, _ and \ for use in a SQL LIKE pattern with ESCAPE '\'.
func LikeEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// RuneCount is a thin wrapper used by tests and callers.
func RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}
