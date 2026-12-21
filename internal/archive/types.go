package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ChatSession struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Platform   string `json:"platform"` // "wechat" | "qq" | "folder"
	SourceFile string `json:"source_file,omitempty"`
	MediaCount int    `json:"media_count"`
	PhotoCount int    `json:"photo_count"`
	VideoCount int    `json:"video_count"`
	LatestTime int64  `json:"latest_time,omitempty"`
}

type MediaItem struct {
	RefID          string   `json:"ref_id"`
	SessionID      string   `json:"session_id"`
	SessionTitle   string   `json:"session_title"`
	Platform       string   `json:"platform"`
	Title          string   `json:"title"`
	Kind           string   `json:"kind"` // "image" | "video"
	AbsPath        string   `json:"abs_path"`
	IsWeChatDat    bool     `json:"is_wechat_dat,omitempty"`
	SizeBytes      int64    `json:"size_bytes"`
	Timestamp      int64    `json:"timestamp"`
	Sender         string   `json:"sender,omitempty"`
	Caption        string   `json:"caption,omitempty"`
	Context        string   `json:"context,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	ThumbDataURL   string   `json:"thumb_data_url,omitempty"`
	AlreadyImported bool    `json:"already_imported,omitempty"`
}

type RawMessage struct {
	Sender    string
	Text      string
	Timestamp int64
	MediaPath string
	MediaKind string // "image" | "video" | ""
}

type ScanCache struct {
	RootDir       string                 `json:"root_dir"`
	SourceMode    string                 `json:"source_mode"`
	ContextWindow int                    `json:"context_window"`
	ScannedAt     int64                  `json:"scanned_at"`
	Sessions      []ChatSession          `json:"sessions"`
	ItemsByChat   map[string][]MediaItem `json:"items_by_chat"`
}

var imageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
	".gif": true, ".bmp": true, ".heic": true, ".avif": true,
}

var videoExts = map[string]bool{
	".mp4": true, ".mov": true, ".mkv": true, ".webm": true,
	".avi": true, ".m4v": true, ".flv": true, ".ts": true, ".3gp": true,
}

func ClassifyMediaExt(path string) (kind string, isDat bool) {
	ext := strings.ToLower(filepath.Ext(path))
	if imageExts[ext] {
		return "image", false
	}
	if videoExts[ext] {
		return "video", false
	}
	if ext == ".dat" {
		return "image", true
	}
	return "", false
}

func ShortHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

// FastFileFingerprint computes a zero-disk-I/O deterministic fingerprint for rapid directory scanning.
func FastFileFingerprint(absPath string, size int64, modUnix int64) string {
	return ShortHash(fmt.Sprintf("%s|%d|%d", filepath.Clean(absPath), size, modUnix))
}

func FileContentHash(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ShortHash(path)
	}
	defer f.Close()
	h := sha256.New()
	// Hash up to first 2MB + file size for fast, reliable deduplication even on large videos
	_, _ = io.CopyN(h, f, 2*1024*1024)
	if st, err := f.Stat(); err == nil {
		_, _ = fmt.Fprintf(h, "|%d", st.Size())
	}
	return hex.EncodeToString(h.Sum(nil)[:8])
}

func ParseFlexibleTime(raw any) int64 {
	switch v := raw.(type) {
	case float64:
		n := int64(v)
		if n > 1e12 {
			return n / 1000
		}
		return n
	case int64:
		if v > 1e12 {
			return v / 1000
		}
		return v
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return 0
		}
		layouts := []string{
			time.RFC3339,
			"2006-01-02 15:04:05",
			"2006/01/02 15:04:05",
			"2006-01-02T15:04:05",
			"2006-01-02 15:04",
			"2006/01/02 15:04",
			"2006-01-02",
		}
		for _, layout := range layouts {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				return t.Unix()
			}
		}
	}
	return 0
}

func cleanText(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.Join(strings.Fields(s), " ")
	return s
}

func formatContextLine(sender, text string) string {
	text = cleanText(text)
	if text == "" {
		return ""
	}
	if len([]rune(text)) > 160 {
		text = string([]rune(text)[:160]) + "…"
	}
	sender = cleanText(sender)
	if sender != "" {
		return fmt.Sprintf("[%s] %s", sender, text)
	}
	return text
}

// BuildContext attaches up to `window` adjacent non-empty text messages before and after msgIdx.
func BuildContext(msgs []RawMessage, msgIdx int, window int) string {
	if msgIdx < 0 || msgIdx >= len(msgs) {
		return ""
	}
	var parts []string
	if window > 0 {
		var before []string
		for i := msgIdx - 1; i >= 0 && len(before) < window; i-- {
			if line := formatContextLine(msgs[i].Sender, msgs[i].Text); line != "" {
				before = append(before, line)
			}
		}
		for i := len(before) - 1; i >= 0; i-- {
			parts = append(parts, before[i])
		}
	}
	if self := formatContextLine(msgs[msgIdx].Sender, msgs[msgIdx].Text); self != "" {
		parts = append(parts, self)
	}
	if window > 0 {
		collected := 0
		for i := msgIdx + 1; i < len(msgs) && collected < window; i++ {
			if line := formatContextLine(msgs[i].Sender, msgs[i].Text); line != "" {
				parts = append(parts, line)
				collected++
			}
		}
	}
	out := strings.Join(parts, " | ")
	if len([]rune(out)) > 500 {
		out = string([]rune(out)[:500]) + "…"
	}
	return out
}

func BuildDescription(item MediaItem) string {
	var parts []string
	if item.SessionTitle != "" {
		parts = append(parts, fmt.Sprintf("会话: %s", item.SessionTitle))
	}
	if item.Sender != "" {
		parts = append(parts, fmt.Sprintf("发送者: %s", item.Sender))
	}
	if item.Context != "" {
		parts = append(parts, item.Context)
	} else if item.Caption != "" {
		parts = append(parts, item.Caption)
	}
	return strings.Join(parts, "\n")
}

func BuildTags(platform, sessionTitle, sender string, defaults []string) []string {
	seen := make(map[string]bool)
	var out []string
	add := func(t string) {
		t = strings.TrimSpace(t)
		if t == "" {
			return
		}
		key := strings.ToLower(t)
		if !seen[key] {
			seen[key] = true
			out = append(out, t)
		}
	}
	if platform != "" {
		add(platform)
	}
	if sessionTitle != "" && len([]rune(sessionTitle)) <= 32 {
		add(sessionTitle)
	}
	if sender != "" && len([]rune(sender)) <= 24 {
		add(sender)
	}
	for _, d := range defaults {
		add(d)
	}
	return out
}
