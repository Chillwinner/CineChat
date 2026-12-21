package archive

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
)

type datSignature struct {
	magic []byte
	ext   string
}

var wechatImageSigs = []datSignature{
	{[]byte{0xFF, 0xD8, 0xFF}, ".jpg"},       // JPEG (3-byte strict)
	{[]byte{0x89, 0x50, 0x4E, 0x47}, ".png"}, // PNG  (4-byte strict)
	{[]byte{0x47, 0x49, 0x46, 0x38}, ".gif"}, // GIF  (4-byte strict)
	{[]byte{0x52, 0x49, 0x46, 0x46}, ".webp"}, // RIFF/WEBP (4-byte strict)
}

// DecodeWeChatDat detects the single-byte XOR key from WeChat PC 3.x .dat image files and decodes them.
// WeChat 4.0 (Weixin 4.x) V1/V2 AES-encrypted .dat files (07 08 56 31 / 07 08 56 32) are explicitly rejected
// so users are not shown broken thumbnails (export via MemoTrace / WeFlow for WeChat 4.0 images).
func DecodeWeChatDat(raw []byte) (decoded []byte, ext string, err error) {
	if len(raw) < 4 {
		return nil, "", fmt.Errorf("dat file too short")
	}
	// Explicitly reject WeChat 4.0 V1/V2 AES-encrypted .dat headers (\x07\x08V1 / \x07\x08V2)
	if raw[0] == 0x07 && raw[1] == 0x08 && raw[2] == 0x56 && (raw[3] == 0x31 || raw[3] == 0x32) {
		return nil, "", fmt.Errorf("wechat 4.0 encrypted .dat requires export tool (WeFlow/MemoTrace)")
	}
	var xorKey byte
	found := false
	for _, sig := range wechatImageSigs {
		if len(raw) < len(sig.magic) {
			continue
		}
		k := raw[0] ^ sig.magic[0]
		match := true
		for i := 1; i < len(sig.magic); i++ {
			if (raw[i] ^ sig.magic[i]) != k {
				match = false
				break
			}
		}
		if match {
			xorKey = k
			ext = sig.ext
			found = true
			break
		}
	}
	if !found {
		return nil, "", fmt.Errorf("unrecognized WeChat .dat image signature")
	}
	out := make([]byte, len(raw))
	for i, b := range raw {
		out[i] = b ^ xorKey
	}
	return out, ext, nil
}

// ReadMediaBytes reads either a normal file or decodes a WeChat .dat file in memory.
func ReadMediaBytes(path string, isDat bool) ([]byte, string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	if !isDat {
		return raw, "", nil
	}
	return DecodeWeChatDat(raw)
}

// GenerateImageThumbDataURL produces a lightweight JPEG data URL (max width 240px) using only Go stdlib.
func GenerateImageThumbDataURL(path string, isDat bool) string {
	var raw []byte
	var err error
	if isDat {
		raw, _, err = ReadMediaBytes(path, true)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil || len(raw) == 0 {
		return ""
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ""
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return ""
	}
	const maxDim = 240
	tw, th := w, h
	if w > maxDim || h > maxDim {
		if w >= h {
			tw = maxDim
			th = max(1, h*maxDim/w)
		} else {
			th = maxDim
			tw = max(1, w*maxDim/h)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	if tw == w && th == h {
		draw.Draw(dst, dst.Bounds(), img, bounds.Min, draw.Src)
	} else {
		// Fast nearest-box downscale (zero external dependencies)
		for y := 0; y < th; y++ {
			sy := bounds.Min.Y + y*h/th
			for x := 0; x < tw; x++ {
				sx := bounds.Min.X + x*w/tw
				dst.Set(x, y, img.At(sx, sy))
			}
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 72}); err != nil {
		return ""
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}
