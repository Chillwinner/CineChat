package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Chillwinner/CineChat/internal/archive"
	"github.com/Chillwinner/CineChat/internal/cinevec"
	"github.com/Chillwinner/CineChat/internal/protocol"
)

func strField(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func intField(m map[string]any, key string, def int) int {
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return def
}

func strSliceField(m map[string]any, key string) []string {
	arr, ok := m[key].([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, el := range arr {
		if s, ok := el.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

func main() {
	if len(os.Args) < 2 {
		protocol.EmitError("missing action argument")
		os.Exit(1)
	}
	action := os.Args[1]
	cfg := protocol.LoadConfig()
	payload := protocol.ReadPayload()

	switch action {
	case "pick_directory":
		handlePickDirectory(cfg, payload)
	case "scan_source":
		handleScanSource(cfg, payload)
	case "list_media":
		handleListMedia(cfg, payload)
	case "import_media":
		handleImportMedia(cfg, payload)
	default:
		protocol.EmitError("unknown action: " + action)
		os.Exit(1)
	}
}

func handlePickDirectory(cfg protocol.Config, payload map[string]any) {
	platform := strings.ToLower(strField(payload, "platform"))
	if platform != "qq" && platform != "wechat" {
		platform = "wechat"
	}
	saved := archive.LoadSavedDirs(cfg.DataDir)
	initialDir := strField(payload, "initial_dir")
	if initialDir == "" {
		initialDir = saved[platform]
	}
	title := "请选择微信聊天记录导出或本地文件夹"
	if platform == "qq" {
		title = "请选择 QQ 聊天记录导出或本地文件夹"
	}
	picked, err := archive.PickDirectory(title, initialDir)
	if err != nil {
		protocol.EmitError(err.Error())
		os.Exit(1)
	}
	if picked == "" {
		protocol.EmitResult(map[string]any{
			"picked":     false,
			"platform":   platform,
			"path":       "",
			"saved_dirs": saved,
		})
		return
	}
	saved = archive.SaveDirForPlatform(cfg.DataDir, platform, picked)
	protocol.EmitResult(map[string]any{
		"picked":     true,
		"platform":   platform,
		"path":       picked,
		"saved_dirs": saved,
	})
}

func handleScanSource(cfg protocol.Config, payload map[string]any) {
	rootDir := strField(payload, "root_dir")
	platform := strings.ToLower(strField(payload, "platform"))
	sourceMode := strField(payload, "source_mode")
	if platform == "" && (sourceMode == "wechat" || sourceMode == "qq") {
		platform = sourceMode
	}
	if sourceMode == "" && (platform == "wechat" || platform == "qq") {
		sourceMode = platform
	}

	savedDirs := archive.LoadSavedDirs(cfg.DataDir)
	if rootDir == "" {
		// Return cached scan for the requested platform so switching tabs or refreshing restores immediately
		if cached, err := archive.LoadPlatformCache(cfg.DataDir, platform); err == nil {
			protocol.EmitResult(map[string]any{
				"platform":       platform,
				"root_dir":       cached.RootDir,
				"source_mode":    cached.SourceMode,
				"context_window": cached.ContextWindow,
				"sessions":       cached.Sessions,
				"saved_dirs":     savedDirs,
				"cached":         true,
			})
			return
		}
		dir := ""
		if platform != "" {
			dir = savedDirs[platform]
		}
		protocol.EmitResult(map[string]any{
			"platform":       platform,
			"root_dir":       dir,
			"source_mode":    sourceMode,
			"context_window": cfg.ContextWindow,
			"sessions":       []archive.ChatSession{},
			"saved_dirs":     savedDirs,
			"cached":         false,
		})
		return
	}

	scanned, err := archive.ScanDirectory(rootDir, sourceMode, cfg.ContextWindow, cfg.DefaultTags)
	if err != nil {
		protocol.EmitError(err.Error())
		os.Exit(1)
	}
	if platform != "" {
		savedDirs = archive.SaveDirForPlatform(cfg.DataDir, platform, scanned.RootDir)
	}
	if err := archive.SavePlatformCache(cfg.DataDir, platform, scanned); err != nil {
		protocol.EmitLog("保存扫描缓存失败: " + err.Error())
	}
	protocol.EmitResult(map[string]any{
		"platform":       platform,
		"root_dir":       scanned.RootDir,
		"source_mode":    scanned.SourceMode,
		"context_window": scanned.ContextWindow,
		"sessions":       scanned.Sessions,
		"saved_dirs":     savedDirs,
		"cached":         false,
	})
}

func handleListMedia(cfg protocol.Config, payload map[string]any) {
	platform := strings.ToLower(strField(payload, "platform"))
	cache, err := archive.LoadPlatformCache(cfg.DataDir, platform)
	if err != nil {
		protocol.EmitError("请先选择并扫描目录")
		os.Exit(1)
	}
	sessionID := strField(payload, "session_id")
	mediaType := strings.ToLower(strField(payload, "media_type"))
	if mediaType == "" {
		mediaType = "all"
	}
	offset := intField(payload, "offset", 0)
	limit := intField(payload, "limit", 36)
	if limit <= 0 || limit > 120 {
		limit = 36
	}

	allItems := cache.ItemsByChat[sessionID]
	var filtered []archive.MediaItem
	for _, it := range allItems {
		if mediaType == "video" && it.Kind != "video" {
			continue
		}
		if mediaType == "image" && it.Kind != "image" {
			continue
		}
		filtered = append(filtered, it)
	}

	total := len(filtered)
	if offset >= total {
		protocol.EmitProgress(1.0, "已加载全部媒体")
		protocol.EmitResult(map[string]any{
			"candidates":  []archive.MediaItem{},
			"next_offset": 0,
			"total":       total,
		})
		return
	}
	end := offset + limit
	nextOffset := end
	if end >= total {
		end = total
		nextOffset = 0
	}

	page := make([]archive.MediaItem, end-offset)
	copy(page, filtered[offset:end])

	// Check already imported status against CineVec
	refIDs := make([]string, len(page))
	for i, it := range page {
		refIDs[i] = it.RefID
	}
	cv := cinevec.New(cfg.APIURL, cfg.APIToken)
	existing := cv.CheckExisting(refIDs)
	for i := range page {
		page[i].AlreadyImported = existing[page[i].RefID]
	}

	// Emit initial list immediately before generating image & video thumbnails
	protocol.EmitProgress(0.25, fmt.Sprintf("正在生成缩略图 (%d 条)...", len(page)))
	protocol.EmitResult(map[string]any{
		"candidates":  page,
		"next_offset": nextOffset,
		"total":       total,
	})

	// Generate lightweight thumbnails concurrently (max 4 workers to stay low-CPU)
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	var mu sync.Mutex
	lastEmit := time.Now()
	for i := range page {
		if page[i].Kind != "image" && page[i].Kind != "video" {
			continue
		}
		idx := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var thumb string
			if page[idx].Kind == "video" {
				thumb = archive.GenerateVideoThumbDataURL(page[idx].AbsPath)
			} else {
				thumb = archive.GenerateImageThumbDataURL(page[idx].AbsPath, page[idx].IsWeChatDat)
			}
			if thumb == "" {
				return
			}
			mu.Lock()
			page[idx].ThumbDataURL = thumb
			if time.Since(lastEmit) >= 180*time.Millisecond {
				lastEmit = time.Now()
				protocol.EmitResult(map[string]any{
					"candidates":  page,
					"next_offset": nextOffset,
					"total":       total,
				})
			}
			mu.Unlock()
		}()
	}
	wg.Wait()

	protocol.EmitProgress(1.0, fmt.Sprintf("已加载 %d / %d 条媒体", end, total))
	protocol.EmitResult(map[string]any{
		"candidates":  page,
		"next_offset": nextOffset,
		"total":       total,
	})
}

func handleImportMedia(cfg protocol.Config, payload map[string]any) {
	platform := strings.ToLower(strField(payload, "platform"))
	cache, err := archive.LoadPlatformCache(cfg.DataDir, platform)
	if err != nil {
		protocol.EmitError("请先选择并扫描目录")
		os.Exit(1)
	}
	sessionID := strField(payload, "session_id")
	mediaType := strings.ToLower(strField(payload, "media_type"))
	if mediaType == "" {
		mediaType = "all"
	}
	recentDays := intField(payload, "recent_days", 0)
	pickedRefs := strSliceField(payload, "ref_ids")
	explicitMode := len(pickedRefs) > 0

	// If context_window changed in config since scan, rescan once transparently
	if cache.ContextWindow != cfg.ContextWindow && cache.RootDir != "" {
		if refreshed, err := archive.ScanDirectory(cache.RootDir, cache.SourceMode, cfg.ContextWindow, cfg.DefaultTags); err == nil {
			cache = refreshed
			_ = archive.SaveCache(cfg.DataDir, cache)
		}
	}

	pickedSet := make(map[string]bool, len(pickedRefs))
	for _, r := range pickedRefs {
		pickedSet[r] = true
	}

	var cutoff int64
	if recentDays > 0 {
		cutoff = time.Now().AddDate(0, 0, -recentDays).Unix()
	}
	minBytes := int64(cfg.MinFileKB) * 1024

	var queue []archive.MediaItem
	for _, it := range cache.ItemsByChat[sessionID] {
		if explicitMode {
			if !pickedSet[it.RefID] {
				continue
			}
		} else {
			if mediaType == "video" && it.Kind != "video" {
				continue
			}
			if mediaType == "image" && it.Kind != "image" {
				continue
			}
			if cutoff > 0 && it.Timestamp > 0 && it.Timestamp < cutoff {
				continue
			}
			if it.Kind == "image" && minBytes > 0 && it.SizeBytes < minBytes {
				continue
			}
		}
		queue = append(queue, it)
	}

	if len(queue) == 0 {
		protocol.EmitProgress(1.0, "没有符合条件的图片或视频需要导入")
		protocol.EmitResult(map[string]any{"imported": 0, "skipped": 0})
		return
	}

	cv := cinevec.New(cfg.APIURL, cfg.APIToken)
	refIDs := make([]string, len(queue))
	for i, it := range queue {
		refIDs[i] = it.RefID
	}
	existing := cv.CheckExisting(refIDs)

	var todo []archive.MediaItem
	for _, it := range queue {
		if !existing[it.RefID] {
			todo = append(todo, it)
		}
	}
	skipped := len(queue) - len(todo)
	if len(todo) == 0 {
		protocol.EmitProgress(1.0, fmt.Sprintf("全部 %d 条媒体均已入库，已自动去重跳过", len(queue)))
		protocol.EmitResult(map[string]any{"imported": 0, "skipped": skipped})
		return
	}

	imported := 0
	for i, it := range todo {
		pct := 0.05 + 0.92*float64(i)/float64(len(todo))
		protocol.EmitProgress(pct, fmt.Sprintf("导入 %d/%d: %s", i+1, len(todo), it.Title))

		uploadName := it.Title
		meta := cinevec.ImportMeta{
			RelativePath:  uploadName,
			DisplayName:   uploadName,
			RefID:         it.RefID,
			SourceURL:     "",
			Description:   archive.BuildDescription(it),
			Tags:          it.Tags,
			PluginID:      cfg.PluginID,
			StoreOriginal: cfg.StoreOriginal,
			Vectorize:     true,
			IsPrivate:     cfg.DefaultPrivate,
		}

		var upErr error
		if it.IsWeChatDat {
			decoded, ext, err := archive.ReadMediaBytes(it.AbsPath, true)
			if err != nil {
				protocol.EmitLog(fmt.Sprintf("解码微信 .dat 失败 %s: %v", it.Title, err))
				continue
			}
			base := strings.TrimSuffix(it.Title, filepath.Ext(it.Title))
			meta.RelativePath = base + ext
			meta.DisplayName = base + ext
			upErr = cv.UploadBytes(decoded, meta.RelativePath, meta)
		} else {
			upErr = cv.UploadImport(it.AbsPath, meta)
		}

		if upErr != nil {
			protocol.EmitLog(fmt.Sprintf("导入失败 %s: %v", it.Title, upErr))
		} else {
			imported++
			protocol.EmitLog(fmt.Sprintf("已导入: %s", meta.DisplayName))
		}
	}

	protocol.EmitProgress(1.0, fmt.Sprintf("导入完成：成功 %d 条（跳过已存在 %d 条）", imported, skipped))
	protocol.EmitResult(map[string]any{"imported": imported, "skipped": skipped})
}
