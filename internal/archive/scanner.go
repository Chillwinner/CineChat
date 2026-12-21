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

var ignoredDirNames = map[string]bool{
	"node_modules":        true,
	"appwebcache":         true,
	"cache":               true,
	"code cache":          true,
	"offlinepackage":      true,
	"cloudres":            true,
	"wmpf":                true,
	"applet":              true,
	"vasscupdate":         true,
	"ads":                 true,
	"gpu_cache":           true,
	"crashpad":            true,
	"logs":                true,
	"log":                 true,
	"log-cache":           true,
	"temp":                true,
	"nt_temp":             true,
	"tempfromphone":       true,
	"thumb":               true,
	"thumbs":              true,
	"thumbnail":           true,
	"thumbnails":          true,
	"avatar":              true,
	"avatars":             true,
	"emoji":               true,
	"customemotion":       true,
	"expressionrecommend": true,
	"mppagefastload":      true,
	"pag":                 true,
	"xeditor":             true,
	"mmkv":                true,
	"msf":                 true,
	"ams":                 true,
	"unitedconfig":        true,
	"onlinestatus":        true,
	"resupdatev2":         true,
	"backup":              true,
	"backupfiles":         true,
	"nt_db":               true,
	"skins":               true,
	"qqface":              true,
	"pushhead":            true,
	"hotfriendinfores":    true,
	"webcache":            true,
	"blob_storage":        true,
	"dawngraphitecache":   true,
	"dawnwebgpucache":     true,
	"dynamic_module":      true,
	"dynamic_package":     true,
	"global":              true,
	"vasupdatesystem":     true,
	"weatherbgcache":      true,
	"qqexbrowser":         true,
	"favicons":            true,
	"emotionicon":         true,
	"general":             true,
	"config":              true,
	"all users":           true,
	"napcat":              true,
	"qqguild":             true,
}

func isIgnoredDir(name string) bool {
	low := strings.ToLower(strings.TrimSpace(name))
	if low == "" || strings.HasPrefix(low, ".") {
		return true
	}
	return ignoredDirNames[low]
}

func looksLikeNativeCacheDir(rootDir string) bool {
	low := strings.ToLower(filepath.Clean(rootDir))
	markers := []string{
		"wechat files", "xwechat_files", "filestorage", "msgattach",
		"tencent files", "nt_qq", "nt_data",
	}
	for _, m := range markers {
		if strings.Contains(low, m) {
			return true
		}
	}
	// Check immediate children for QQ/WeChat native structure
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		n := strings.ToLower(e.Name())
		if n == "nt_qq" || n == "filestorage" || n == "msgattach" || strings.HasPrefix(n, "wxid_") {
			return true
		}
	}
	return false
}

func isHexHashDir(s string) bool {
	if len(s) != 32 && len(s) != 40 {
		return false
	}
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

// friendlyFolderGroup collapses noisy nested cache segments (like 32-char MD5 dirs, FileStorage, Ori)
// into clean, readable session group names (e.g. "wxid_xxx / Image / 2026-12" or "2739531832 / Pic / 2026-12").
func friendlyFolderGroup(rootDir, filePath string) string {
	relDir, err := filepath.Rel(rootDir, filepath.Dir(filePath))
	if err != nil || relDir == "." || relDir == "" {
		return filepath.Base(rootDir)
	}
	parts := strings.Split(filepath.ToSlash(relDir), "/")
	var clean []string
	for _, p := range parts {
		if p == "" || p == "." {
			continue
		}
		low := strings.ToLower(p)
		if low == "filestorage" || low == "msgattach" || low == "nt_qq" || low == "nt_data" || low == "ori" {
			continue
		}
		if isHexHashDir(p) {
			continue
		}
		clean = append(clean, p)
	}
	if len(clean) == 0 {
		return filepath.Base(rootDir)
	}
	if len(clean) > 3 {
		clean = append(clean[:2], clean[len(clean)-1])
	}
	return strings.Join(clean, " / ")
}

func isLikelyThumbFilename(base string) bool {
	low := strings.ToLower(base)
	if strings.HasSuffix(low, "_t.dat") || strings.HasSuffix(low, "_thumb.jpg") || strings.HasSuffix(low, "_thumb.png") {
		return true
	}
	if strings.Contains(low, "_thumb_") || strings.HasPrefix(low, "thumb_") {
		return true
	}
	return false
}

// ScanDirectory scans a WeChat/QQ export folder or local media cache directory into structured sessions.
func ScanDirectory(rootDir string, sourceMode string, contextWindow int, defaultTags []string) (*ScanCache, error) {
	// Strip surrounding quotes commonly copied via Windows "Copy as path"
	cleaned := strings.TrimSpace(rootDir)
	cleaned = strings.Trim(cleaned, "\"'")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return nil, fmt.Errorf("请先填写导出包或本地缓存目录路径")
	}
	cleaned = filepath.Clean(cleaned)
	st, err := os.Stat(cleaned)
	if err != nil {
		return nil, fmt.Errorf("目录不存在或无法访问 (%s): %w", cleaned, err)
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("请填写文件夹路径（不是单个文件）: %s", cleaned)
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

	// Skip slow structured-export JSON/HTML walk when clearly scanning native WeChat/QQ client cache folders
	if mode != "folder" && !looksLikeNativeCacheDir(cleaned) {
		scanStructuredExports(cleaned, mode, contextWindow, defaultTags, cache)
	}

	// Fallback to local cache / generic folder scan if requested or no structured export files yielded media
	if mode == "folder" || len(cache.Sessions) == 0 {
		scanRawFolders(cleaned, mode, defaultTags, cache)
	}

	sort.Slice(cache.Sessions, func(i, j int) bool {
		if cache.Sessions[i].LatestTime != cache.Sessions[j].LatestTime {
			return cache.Sessions[i].LatestTime > cache.Sessions[j].LatestTime
		}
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
			if path != rootDir && isIgnoredDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".json" || ext == ".jsonl" || ext == ".csv" || ext == ".html" || ext == ".htm" {
			if info, statErr := d.Info(); statErr == nil && info.Size() > 0 && info.Size() <= 32*1024*1024 {
				exportFiles = append(exportFiles, path)
				if len(exportFiles) >= 500 {
					return fs.SkipAll
				}
			}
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
			if err != nil || info.IsDir() || info.Size() == 0 {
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
			refID := fmt.Sprintf("cinechat_%s_%s_%s", plat, ShortHash(title), FastFileFingerprint(m.MediaPath, info.Size(), info.ModTime().Unix()))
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
		if strings.Contains(low, "wechat") || strings.Contains(low, "weixin") || strings.Contains(low, "filestorage") || strings.Contains(low, "wxid_") {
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
			if path != rootDir && isIgnoredDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if isLikelyThumbFilename(d.Name()) {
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
			// Verify valid WeChat .dat image signature (4 bytes only — ultra fast)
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

		groupTitle := friendlyFolderGroup(rootDir, path)
		sessionID := fmt.Sprintf("%s_%s", plat, ShortHash(groupTitle))
		titles[sessionID] = groupTitle

		ts := info.ModTime().Unix()
		refID := fmt.Sprintf("cinechat_%s_%s_%s", plat, ShortHash(groupTitle), FastFileFingerprint(path, info.Size(), ts))
		grouped[sessionID] = append(grouped[sessionID], MediaItem{
			RefID:        refID,
			SessionID:    sessionID,
			SessionTitle: groupTitle,
			Platform:     plat,
			Title:        d.Name(),
			Kind:         kind,
			AbsPath:      path,
			IsWeChatDat:  isDat,
			SizeBytes:    info.Size(),
			Timestamp:    ts,
			Tags:         BuildTags(plat, groupTitle, "", defaultTags),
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

func normalizePlatformKey(platform string) string {
	p := strings.ToLower(strings.TrimSpace(platform))
	if p == "qq" {
		return "qq"
	}
	if p == "wechat" || p == "weixin" {
		return "wechat"
	}
	return ""
}

func cacheFilePath(dataDir, platform string) string {
	if pk := normalizePlatformKey(platform); pk != "" {
		return filepath.Join(dataDir, "scan_cache_"+pk+".json")
	}
	return filepath.Join(dataDir, "scan_cache.json")
}

func SaveCache(dataDir string, c *ScanCache) error {
	return SavePlatformCache(dataDir, "", c)
}

func LoadCache(dataDir string) (*ScanCache, error) {
	return LoadPlatformCache(dataDir, "")
}

func SavePlatformCache(dataDir, platform string, c *ScanCache) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	// Always keep platform-specific cache and fallback default cache in sync
	if pk := normalizePlatformKey(platform); pk != "" {
		if err := os.WriteFile(cacheFilePath(dataDir, pk), b, 0o600); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dataDir, "scan_cache.json"), b, 0o600)
}

func LoadPlatformCache(dataDir, platform string) (*ScanCache, error) {
	p := cacheFilePath(dataDir, platform)
	raw, err := os.ReadFile(p)
	if err != nil && normalizePlatformKey(platform) != "" {
		// Do not cross-contaminate wechat/qq caches if requested platform hasn't been scanned yet
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	var c ScanCache
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func LoadSavedDirs(dataDir string) map[string]string {
	out := map[string]string{"wechat": "", "qq": ""}
	raw, err := os.ReadFile(filepath.Join(dataDir, "saved_dirs.json"))
	if err != nil {
		return out
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err == nil {
		for k, v := range m {
			if pk := normalizePlatformKey(k); pk != "" {
				out[pk] = strings.TrimSpace(v)
			}
		}
	}
	return out
}

func SaveDirForPlatform(dataDir, platform, dir string) map[string]string {
	dirs := LoadSavedDirs(dataDir)
	if pk := normalizePlatformKey(platform); pk != "" {
		dirs[pk] = strings.TrimSpace(dir)
	}
	if b, err := json.MarshalIndent(dirs, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(dataDir, "saved_dirs.json"), b, 0o600)
	}
	return dirs
}
