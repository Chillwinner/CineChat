package archive

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeSampleJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 120, B: 60, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBuildContextWindow(t *testing.T) {
	msgs := []RawMessage{
		{Sender: "Alice", Text: "前面第二句"},
		{Sender: "Bob", Text: "前面第一句"},
		{Sender: "Bob", Text: "", MediaPath: "a.jpg", MediaKind: "image"},
		{Sender: "Carol", Text: "后面第一句"},
		{Sender: "Dave", Text: "后面第二句"},
	}

	if got := BuildContext(msgs, 2, 0); got != "" {
		t.Fatalf("window=0 expected empty, got %q", got)
	}
	got1 := BuildContext(msgs, 2, 1)
	if !strings.Contains(got1, "[Bob] 前面第一句") || !strings.Contains(got1, "[Carol] 后面第一句") || strings.Contains(got1, "前面第二句") {
		t.Fatalf("window=1 unexpected: %q", got1)
	}
	got2 := BuildContext(msgs, 2, 2)
	if !strings.Contains(got2, "前面第二句") || !strings.Contains(got2, "后面第二句") {
		t.Fatalf("window=2 unexpected: %q", got2)
	}
}

func TestDecodeWeChatDatAndThumb(t *testing.T) {
	jpg := makeSampleJPEG(t)
	const xorKey byte = 0x5A
	enc := make([]byte, len(jpg))
	for i, b := range jpg {
		enc[i] = b ^ xorKey
	}

	dec, ext, err := DecodeWeChatDat(enc)
	if err != nil {
		t.Fatalf("DecodeWeChatDat failed: %v", err)
	}
	if ext != ".jpg" {
		t.Fatalf("expected .jpg, got %s", ext)
	}
	if !bytes.Equal(dec, jpg) {
		t.Fatalf("decoded bytes mismatch")
	}

	tmp := filepath.Join(t.TempDir(), "secret.dat")
	if err := os.WriteFile(tmp, enc, 0o644); err != nil {
		t.Fatal(err)
	}
	thumb := GenerateImageThumbDataURL(tmp, true)
	if !strings.HasPrefix(thumb, "data:image/jpeg;base64,") {
		t.Fatalf("expected valid thumbnail data URL, got %q", thumb)
	}
}

func TestScanWeChatAndQQExports(t *testing.T) {
	root := t.TempDir()
	jpg := makeSampleJPEG(t)

	// 1. WeChat JSON export (MemoTrace/WeFlow style)
	wxDir := filepath.Join(root, "wechat_family")
	_ = os.MkdirAll(filepath.Join(wxDir, "images"), 0o755)
	_ = os.WriteFile(filepath.Join(wxDir, "images", "pic1.jpg"), jpg, 0o644)
	wxJSON := `{
		"chatName": "周末聚餐群",
		"platform": "wechat",
		"messages": [
			{"sender": "小明", "time": "2026-12-10 18:00:00", "content": "今晚烤肉太香了"},
			{"sender": "小明", "time": "2026-12-10 18:00:10", "content": "[图片]", "src": "images/pic1.jpg"},
			{"sender": "小红", "time": "2026-12-10 18:00:30", "content": "留一张发朋友圈"}
		]
	}`
	_ = os.WriteFile(filepath.Join(wxDir, "chat.json"), []byte(wxJSON), 0o644)

	// 2. QQ QCE JSON export
	qqDir := filepath.Join(root, "qq_gaming")
	_ = os.MkdirAll(filepath.Join(qqDir, "resources"), 0o755)
	_ = os.WriteFile(filepath.Join(qqDir, "resources", "clip.mp4"), []byte("fake-mp4-payload-123456"), 0o644)
	qqJSON := `{
		"chatInfo": {"name": "开黑小分队"},
		"messages": [
			{"sender": {"name": "老王"}, "timestamp": 1796900000, "content": {"text": "看这波五杀"}},
			{"sender": {"name": "老王"}, "timestamp": 1796900005, "content": {"resources": [{"localPath": "resources/clip.mp4"}]}},
			{"sender": {"name": "阿强"}, "timestamp": 1796900010, "content": {"text": "太秀了"}}
		]
	}`
	_ = os.WriteFile(filepath.Join(qqDir, "qq_export.json"), []byte(qqJSON), 0o644)

	res, err := ScanDirectory(root, "auto", 1, []string{"backup"})
	if err != nil {
		t.Fatalf("ScanDirectory failed: %v", err)
	}
	if len(res.Sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(res.Sessions))
	}

	foundWX, foundQQ := false, false
	for _, s := range res.Sessions {
		items := res.ItemsByChat[s.ID]
		if len(items) != 1 {
			t.Fatalf("session %s expected 1 item, got %d", s.Title, len(items))
		}
		it := items[0]
		if s.Title == "周末聚餐群" && s.Platform == "wechat" {
			foundWX = true
			if !strings.Contains(it.Context, "今晚烤肉太香了") || !strings.Contains(it.Context, "留一张发朋友圈") {
				t.Fatalf("WeChat context missing adjacent text: %q", it.Context)
			}
		}
		if s.Title == "开黑小分队" && s.Platform == "qq" {
			foundQQ = true
			if it.Kind != "video" || !strings.Contains(it.Context, "看这波五杀") || !strings.Contains(it.Context, "太秀了") {
				t.Fatalf("QQ item unexpected: %+v", it)
			}
		}
	}
	if !foundWX || !foundQQ {
		t.Fatalf("missing expected sessions: wx=%v qq=%v", foundWX, foundQQ)
	}
}

func TestScanRawFolderFallback(t *testing.T) {
	root := t.TempDir()
	jpg := makeSampleJPEG(t)
	enc := make([]byte, len(jpg))
	for i, b := range jpg {
		enc[i] = b ^ 0x33
	}
	sub := filepath.Join(root, "2026-12")
	_ = os.MkdirAll(sub, 0o755)
	_ = os.WriteFile(filepath.Join(sub, "img01.dat"), enc, 0o644)
	_ = os.WriteFile(filepath.Join(sub, "junk.dat"), []byte{0x01, 0x02, 0x03, 0x04}, 0o644)
	_ = os.WriteFile(filepath.Join(sub, "demo.mp4"), []byte("video-bytes"), 0o644)

	res, err := ScanDirectory(root, "folder", 1, nil)
	if err != nil {
		t.Fatalf("ScanDirectory folder fallback failed: %v", err)
	}
	if len(res.Sessions) != 1 || res.Sessions[0].MediaCount != 2 {
		t.Fatalf("expected 1 session with 2 valid media items (skipping junk.dat), got %+v", res.Sessions)
	}
}
