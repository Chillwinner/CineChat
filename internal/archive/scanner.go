package archive

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ScanDirectory scans a WeChat/QQ export folder or local media cache directory into structured sessions.
func ScanDirectory(rootDir string, sourceMode string, contextWindow int, defaultTags []string) (*ScanCache, error) {
	cleaned := strings.TrimSpace(rootDir)
	if cleaned == "" {
		return nil, fmt.Errorf("请先填写导出包或本地缓存目录路径")
	}
	st, err := os.Stat(cleaned)
	if err != nil {
		return nil, fmt.Errorf("目录不存在或无法访问: %w", err)
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("请填写文件夹路径（不是单个文件）")
	}

	mode := strings.ToLower(strings.TrimSpace(sourceMode))
	if mode == "" {
		mode = "auto"
	}

	cache := &ScanCache{
		RootDir:       cleaned,
		SourceMode:    mode,
		ContextWindow: contextWindow,
		ScannedAt:     time.Now().Unix(),
		Sessions:      []ChatSession{},
		ItemsByChat:   make(map[string][]MediaItem),
	}

	if mode != "folder" {
		scanStructuredExports(cleaned, mode, contextWindow, defaultTags, cache)
	}

	// Fallback to local cache / generic folder scan if requested or no structured export files yielded media
	if mode == "folder" || len(cache.Sessions) == 0 {
		scanRawFolders(cleaned, mode, defaultTags, cache)
	}

	sort.Slice(cache.Sessions, func(i, j int) bool {
		if cache.Sessions[i].MediaCount != cache.Sessions[j].MediaCount {
			return cache.Sessions[i].MediaCount > cache.Sessions[j].MediaCount
		}
		return cache.Sessions[i].Title < cache.Sessions[j].Title
	})
	return cache, nil
}

func scanStructuredExports(rootDir, mode string, contextWindow int, defaultTags []string, cache *ScanCache) {
	var exportFiles []string
	_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if strings.HasPrefix(name, ".") || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".json" || ext == ".jsonl" || ext == ".csv" || ext == ".html" || ext == ".htm" {
			exportFiles = append(exportFiles, path)
		}
		return nil
	})

	for _, fp := range exportFiles {
		ext := strings.ToLower(filepath.Ext(fp))
		var title, plat string
		var msgs []RawMessage
		switch ext {
		case ".json", ".jsonl":
			title, plat, msgs = parseJSONMessages(fp, rootDir, mode)
		case ".csv":
			title, plat, msgs = parseCSVMessages(fp, rootDir, mode)
		case ".html", ".htm":
			title, plat, msgs = parseHTMLMessages(fp, rootDir, mode)
		}
		if len(msgs) == 0 {
			continue
		}

		sessionID := fmt.Sprintf("%s_%s", plat, ShortHash(fp))
		seenMedia := make(map[string]bool)
		var items []MediaItem
		var photos, videos int
		var latest int64

		for i, m := range msgs {
			if m.MediaPath == "" || m.MediaKind == "" {
				continue
			}
			if seenMedia[m.MediaPath] {
				continue
			}
			seenMedia[m.MediaPath] = true

			info, err := os.Stat(m.MediaPath)
			if err != nil || info.IsDir() {
				continue
			}
			_, isDat := ClassifyMediaExt(m.MediaPath)
			ts := m.Timestamp
			if ts == 0 {
				ts = info.ModTime().Unix()
			}
			if ts > latest {
				latest = ts
			}
			if m.MediaKind == "video" {
				videos++
			} else {
				photos++
			}
			ctxText := BuildContext(msgs, i, contextWindow)
			refID := fmt.Sprintf("cinechat_%s_%s_%s", plat, ShortHash(title), FileContentHash(m.MediaPath))
			items = append(items, MediaItem{
				RefID:        refID,
				SessionID:    sessionID,
				SessionTitle: title,
				Platform:     plat,
				Title:        filepath.Base(m.MediaPath),
				Kind:         m.MediaKind,
				AbsPath:      m.MediaPath,
				IsWeChatDat:  isDat,
				SizeBytes:    info.Size(),
				Timestamp:    ts,
				Sender:       m.Sender,
				Caption:      m.Text,
				Context:      ctxText,
				Tags:         BuildTags(plat, title, m.Sender, defaultTags),
			})
		}

		if len(items) == 0 {
			continue
		}
		sort.Slice(items, func(i, j int) bool {
			return items[i].Timestamp > items[j].Timestamp
		})
		cache.Sessions = append(cache.Sessions, ChatSession{
			ID:         sessionID,
			Title:      title,
			Platform:   plat,
			SourceFile: fp,
			MediaCount: len(items),
			PhotoCount: photos,
			VideoCount: videos,
			LatestTime: latest,
		})
		cache.ItemsByChat[sessionID] = items
	}
}

func scanRawFolders(rootDir, mode string, defaultTags []string, cache *ScanCache) {
	plat := mode
	if plat == "auto" || plat == "folder" {
		low := strings.ToLower(rootDir)
		if strings.Contains(low, "wechat") || strings.Contains(low, "weixin") || strings.Contains(low, "filestorage") {
			plat = "wechat"
		} else if strings.Contains(low, "tencent") || strings.Contains(low, "qq") || strings.Contains(low, "nt_data") {
			plat = "qq"
		} else {
			plat = "folder"
		}
	}

	grouped := make(map[string][]MediaItem)
	titles := make(map[string]string)

	_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if strings.HasPrefix(name, ".") || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		kind, isDat := ClassifyMediaExt(path)
		if kind == "" {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() == 0 {
			return nil
		}
		if isDat {
			// Verify valid WeChat .dat image signature before including
			f, err := os.Open(path)
			if err != nil {
				return nil
			}
			hdr := make([]byte, 4)
			n, _ := f.Read(hdr)
			_ = f.Close()
			if n < 4 {
				return nil
			}
			if _, _, err := DecodeWeChatDat(hdr); err != nil {
				return nil
			}
		}

		relDir, _ := filepath.Rel(rootDir, filepath.Dir(path))
		if relDir == "." || relDir == "" {
			relDir = filepath.Base(rootDir)
		}
		sessionID := fmt.Sprintf("%s_%s", plat, ShortHash(relDir))
		titles[sessionID] = relDir

		ts := info.ModTime().Unix()
		refID := fmt.Sprintf("cinechat_%s_%s_%s", plat, ShortHash(relDir), FileContentHash(path))
		grouped[sessionID] = append(grouped[sessionID], MediaItem{
			RefID:        refID,
			SessionID:    sessionID,
			SessionTitle: relDir,
			Platform:     plat,
			Title:        filepath.Base(path),
			Kind:         kind,
			AbsPath:      path,
			IsWeChatDat:  isDat,
			SizeBytes:    info.Size(),
			Timestamp:    ts,
			Tags:         BuildTags(plat, relDir, "", defaultTags),
		})
		return nil
	})

	for sid, items := range grouped {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Timestamp > items[j].Timestamp
		})
		var photos, videos int
		var latest int64
		for _, it := range items {
			if it.Kind == "video" {
				videos++
			} else {
				photos++
			}
			if it.Timestamp > latest {
				latest = it.Timestamp
			}
		}
		cache.Sessions = append(cache.Sessions, ChatSession{
			ID:         sid,
			Title:      titles[sid],
			Platform:   plat,
			MediaCount: len(items),
			PhotoCount: photos,
			VideoCount: videos,
			LatestTime: latest,
		})
		cache.ItemsByChat[sid] = items
	}
}

func SaveCache(dataDir string, c *ScanCache) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dataDir, "scan_cache.json"), b, 0o600)
}

func LoadCache(dataDir string) (*ScanCache, error) {
	raw, err := os.ReadFile(filepath.Join(dataDir, "scan_cache.json"))
	if err != nil {
		return nil, err
	}
	var c ScanCache
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
