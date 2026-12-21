package archive

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func strVal(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func extractSender(m map[string]any) string {
	for _, k := range []string{"Remark", "remark", "NickName", "nickname", "nick", "sender_name", "senderName", "from_name", "author"} {
		if s := strVal(m, k); s != "" {
			return s
		}
	}
	if s, ok := m["sender"].(string); ok && strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	if obj, ok := m["sender"].(map[string]any); ok {
		if s := strVal(obj, "remark", "nick", "nickname", "name", "uin", "uid"); s != "" {
			return s
		}
	}
	if s := strVal(m, "from", "user", "talker"); s != "" {
		return s
	}
	return ""
}

func extractTextAndMedia(m map[string]any) (text string, mediaPaths []string) {
	// Direct text keys
	text = strVal(m, "StrContent", "text", "message", "msg", "caption", "plain")
	if text == "" {
		if c, ok := m["content"].(string); ok {
			text = strings.TrimSpace(c)
		}
	}

	// Direct media keys
	for _, k := range []string{"src", "localPath", "local_path", "filePath", "file_path", "file", "media", "media_path", "image", "photo", "video", "path"} {
		if p := strVal(m, k); p != "" {
			mediaPaths = append(mediaPaths, p)
		}
	}

	// Nested content object (common in qq-chat-exporter / QCE & WeFlow)
	if cobj, ok := m["content"].(map[string]any); ok {
		if text == "" {
			text = strVal(cobj, "text", "plain", "caption")
		}
		for _, k := range []string{"localPath", "src", "file", "path", "image", "video"} {
			if p := strVal(cobj, k); p != "" {
				mediaPaths = append(mediaPaths, p)
			}
		}
		for _, arrKey := range []string{"resources", "attachments", "media", "files", "images", "videos", "elements"} {
			if arr, ok := cobj[arrKey].([]any); ok {
				for _, el := range arr {
					if em, ok := el.(map[string]any); ok {
						if p := strVal(em, "localPath", "local_path", "path", "src", "file", "fileName", "filename", "url"); p != "" {
							mediaPaths = append(mediaPaths, p)
						}
					}
				}
			}
		}
	}

	// Top-level resources / attachments arrays
	for _, arrKey := range []string{"resources", "attachments", "media_files", "files"} {
		if arr, ok := m[arrKey].([]any); ok {
			for _, el := range arr {
				if em, ok := el.(map[string]any); ok {
					if p := strVal(em, "localPath", "local_path", "path", "src", "file", "fileName", "filename"); p != "" {
						mediaPaths = append(mediaPaths, p)
					}
				} else if s, ok := el.(string); ok && strings.TrimSpace(s) != "" {
					mediaPaths = append(mediaPaths, strings.TrimSpace(s))
				}
			}
		}
	}

	// Filter out placeholder text like "[图片]" / "[视频]" / "<msg>..."
	trimmed := strings.TrimSpace(text)
	if trimmed == "[图片]" || trimmed == "[视频]" || trimmed == "[Image]" || trimmed == "[Video]" || strings.HasPrefix(trimmed, "<msg>") || strings.HasPrefix(trimmed, "<?xml") {
		text = ""
	}
	return text, dedupeStrings(mediaPaths)
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func resolveMediaPath(rawRef string, fileDir string, rootDir string) string {
	ref := strings.TrimSpace(rawRef)
	if ref == "" || strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") || strings.HasPrefix(ref, "data:") {
		return ""
	}
	if u, err := url.PathUnescape(ref); err == nil && u != "" {
		ref = u
	}
	ref = strings.TrimPrefix(ref, "file:///")
	ref = strings.TrimPrefix(ref, "./")
	ref = strings.TrimPrefix(ref, ".\\")
	norm := filepath.FromSlash(strings.ReplaceAll(ref, "\\", "/"))

	candidates := []string{}
	if filepath.IsAbs(norm) {
		candidates = append(candidates, norm)
	} else {
		candidates = append(candidates,
			filepath.Join(fileDir, norm),
			filepath.Join(rootDir, norm),
		)
		base := filepath.Base(norm)
		for _, sub := range []string{"image", "images", "img", "photos", "video", "videos", "media", "files", "resources", "Image", "Video"} {
			candidates = append(candidates,
				filepath.Join(fileDir, sub, base),
				filepath.Join(rootDir, sub, base),
			)
		}
	}
	for _, cand := range candidates {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand
		}
	}
	return ""
}

func parseJSONMessages(filePath string, rootDir string, defaultPlatform string) (sessionTitle string, platform string, msgs []RawMessage) {
	raw, err := os.ReadFile(filePath)
	if err != nil || len(raw) == 0 {
		return "", defaultPlatform, nil
	}
	fileDir := filepath.Dir(filePath)
	sessionTitle = strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	platform = defaultPlatform

	rawStr := strings.TrimPrefix(string(raw), "\uFEFF")
	var records []map[string]any
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == ".jsonl" {
		sc := bufio.NewScanner(strings.NewReader(rawStr))
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var obj map[string]any
			if err := json.Unmarshal([]byte(line), &obj); err == nil {
				records = append(records, obj)
			}
		}
	} else {
		trimmed := strings.TrimSpace(rawStr)
		if strings.HasPrefix(trimmed, "[") {
			_ = json.Unmarshal([]byte(trimmed), &records)
		} else if strings.HasPrefix(trimmed, "{") {
			var root map[string]any
			if err := json.Unmarshal([]byte(trimmed), &root); err == nil {
				// Detect session title & platform hints
				if s := strVal(root, "chatName", "chat_name", "name", "title", "sessionName", "session"); s != "" {
					sessionTitle = s
				}
				if info, ok := root["chatInfo"].(map[string]any); ok {
					if s := strVal(info, "name", "title", "remark"); s != "" {
						sessionTitle = s
					}
					if platform == "auto" {
						platform = "qq"
					}
				}
				if p := strings.ToLower(strVal(root, "platform", "source")); p == "wechat" || p == "qq" {
					platform = p
				}
				for _, arrKey := range []string{"messages", "records", "data", "list", "chats"} {
					if arr, ok := root[arrKey].([]any); ok {
						for _, el := range arr {
							if em, ok := el.(map[string]any); ok {
								records = append(records, em)
							}
						}
						if len(records) > 0 {
							break
						}
					}
				}
			}
		}
	}

	if platform == "auto" {
		lowPath := strings.ToLower(filePath)
		if strings.Contains(lowPath, "qq") || strings.Contains(lowPath, "ntqq") {
			platform = "qq"
		} else if strings.Contains(lowPath, "wechat") || strings.Contains(lowPath, "weixin") || strings.Contains(lowPath, "memo") || strings.Contains(lowPath, "weflow") {
			platform = "wechat"
		}
	}

	for _, rec := range records {
		sender := extractSender(rec)
		ts := ParseFlexibleTime(firstNonNil(rec, "timestamp", "time", "createTime", "CreateTime", "StrTime", "date", "datetime"))
		text, mediaRefs := extractTextAndMedia(rec)

		if platform == "auto" {
			if _, ok := rec["MsgSvrID"]; ok {
				platform = "wechat"
			} else if _, ok := rec["StrContent"]; ok {
				platform = "wechat"
			} else if _, ok := rec["uin"]; ok {
				platform = "qq"
			}
		}

		if len(mediaRefs) == 0 {
			if text != "" {
				msgs = append(msgs, RawMessage{Sender: sender, Text: text, Timestamp: ts})
			}
			continue
		}
		attached := false
		for _, ref := range mediaRefs {
			abs := resolveMediaPath(ref, fileDir, rootDir)
			if abs == "" {
				continue
			}
			kind, _ := ClassifyMediaExt(abs)
			if kind == "" {
				continue
			}
			msgs = append(msgs, RawMessage{
				Sender:    sender,
				Text:      text,
				Timestamp: ts,
				MediaPath: abs,
				MediaKind: kind,
			})
			attached = true
		}
		if !attached && text != "" {
			msgs = append(msgs, RawMessage{Sender: sender, Text: text, Timestamp: ts})
		}
	}
	if platform == "auto" {
		platform = "wechat"
	}
	return sessionTitle, platform, msgs
}

func firstNonNil(m map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			return v
		}
	}
	return nil
}

func parseCSVMessages(filePath string, rootDir string, defaultPlatform string) (sessionTitle string, platform string, msgs []RawMessage) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", defaultPlatform, nil
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		return "", defaultPlatform, nil
	}
	fileDir := filepath.Dir(filePath)
	sessionTitle = strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	platform = defaultPlatform
	if platform == "auto" {
		platform = "wechat"
	}

	colIdx := make(map[string]int)
	for i, h := range rows[0] {
		colIdx[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF")))] = i
	}
	getCol := func(row []string, names ...string) string {
		for _, n := range names {
			if idx, ok := colIdx[strings.ToLower(n)]; ok && idx < len(row) {
				if v := strings.TrimSpace(row[idx]); v != "" {
					return v
				}
			}
		}
		return ""
	}

	for _, row := range rows[1:] {
		sender := getCol(row, "remark", "nickname", "nick", "sender", "from")
		text := getCol(row, "strcontent", "content", "text", "message")
		ts := ParseFlexibleTime(getCol(row, "strtime", "time", "createtime", "timestamp", "date"))
		src := getCol(row, "src", "file", "localpath", "path", "media")

		if text == "[图片]" || text == "[视频]" || strings.HasPrefix(text, "<msg>") {
			text = ""
		}
		if src != "" {
			if abs := resolveMediaPath(src, fileDir, rootDir); abs != "" {
				if kind, _ := ClassifyMediaExt(abs); kind != "" {
					msgs = append(msgs, RawMessage{
						Sender:    sender,
						Text:      text,
						Timestamp: ts,
						MediaPath: abs,
						MediaKind: kind,
					})
					continue
				}
			}
		}
		if text != "" {
			msgs = append(msgs, RawMessage{Sender: sender, Text: text, Timestamp: ts})
		}
	}
	return sessionTitle, platform, msgs
}

var (
	htmlTitleRe  = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	htmlMediaRe  = regexp.MustCompile(`(?is)<(?:img|video|source)\b[^>]*?\bsrc\s*=\s*["']([^"']+)["'][^>]*>`)
	htmlTagRe    = regexp.MustCompile(`(?is)<[^>]+>`)
	htmlScriptRe = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
)

func parseHTMLMessages(filePath string, rootDir string, defaultPlatform string) (sessionTitle string, platform string, msgs []RawMessage) {
	raw, err := os.ReadFile(filePath)
	if err != nil || len(raw) == 0 {
		return "", defaultPlatform, nil
	}
	content := htmlScriptRe.ReplaceAllString(strings.TrimPrefix(string(raw), "\uFEFF"), "\n")
	fileDir := filepath.Dir(filePath)
	sessionTitle = strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	if m := htmlTitleRe.FindStringSubmatch(content); len(m) > 1 {
		if t := cleanText(html.UnescapeString(m[1])); t != "" && len([]rune(t)) <= 48 {
			sessionTitle = t
		}
	}
	platform = defaultPlatform
	if platform == "auto" {
		low := strings.ToLower(filePath + " " + sessionTitle)
		if strings.Contains(low, "qq") {
			platform = "qq"
		} else {
			platform = "wechat"
		}
	}

	// Tokenize sequentially between media tags and surrounding text blocks
	locs := htmlMediaRe.FindAllStringSubmatchIndex(content, -1)
	if len(locs) == 0 {
		return sessionTitle, platform, nil
	}

	cursor := 0
	for _, loc := range locs {
		beforeHTML := content[cursor:loc[0]]
		beforeText := cleanText(html.UnescapeString(htmlTagRe.ReplaceAllString(beforeHTML, " ")))
		if beforeText != "" && len([]rune(beforeText)) >= 2 {
			msgs = append(msgs, RawMessage{Text: beforeText})
		}
		src := html.UnescapeString(content[loc[2]:loc[3]])
		if abs := resolveMediaPath(src, fileDir, rootDir); abs != "" {
			if kind, _ := ClassifyMediaExt(abs); kind != "" {
				msgs = append(msgs, RawMessage{MediaPath: abs, MediaKind: kind})
			}
		}
		cursor = loc[1]
	}
	if cursor < len(content) {
		afterText := cleanText(html.UnescapeString(htmlTagRe.ReplaceAllString(content[cursor:], " ")))
		if afterText != "" && len([]rune(afterText)) >= 2 {
			msgs = append(msgs, RawMessage{Text: afterText})
		}
	}
	return sessionTitle, platform, msgs
}
