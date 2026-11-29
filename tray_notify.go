package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

// trayHooks 由 Windows 托盘实现注册；其它平台保持空操作。
type trayHooks struct {
	updateTip       func(text string)
	balloon         func(title, info string, fail bool)
	setLastComplete func(path string)
}

var trayHooksPtr atomic.Pointer[trayHooks]

func registerTrayHooks(h *trayHooks) { trayHooksPtr.Store(h) }

func trayUpdateTip(text string) {
	if h := trayHooksPtr.Load(); h != nil && h.updateTip != nil {
		h.updateTip(text)
	}
}

func trayBalloon(title, info string, fail bool) {
	if h := trayHooksPtr.Load(); h != nil && h.balloon != nil {
		h.balloon(title, info, fail)
	}
}

func traySetLastComplete(path string) {
	if h := trayHooksPtr.Load(); h != nil && h.setLastComplete != nil {
		h.setLastComplete(path)
	}
}

func formatTrayTip(dl, ul int64, active int) string {
	line := fmt.Sprintf("%s\n↓ %s/s  ↑ %s/s", appTitle, formatBytes(dl), formatBytes(ul))
	if active > 0 {
		line += fmt.Sprintf("\n下载中 %d 个", active)
	}
	return line
}

func formatTrayComplete(name string) (title, body string) {
	if name == "" {
		name = "任务"
	}
	return "下载完成", name + " 已下载完成"
}

func formatTrayFail(name, errMsg string) (title, body string) {
	if name == "" {
		name = "任务"
	}
	body = name + " 下载失败"
	if errMsg != "" {
		body += "：" + truncateRunes(errMsg, 80)
	}
	return "下载失败", body
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

type notifyWatch struct {
	mu     sync.Mutex
	prev   map[string]string
	primed bool
}

func (a *App) trayNotifyEnabled() bool {
	a.mu.Lock()
	v := a.cfg.TrayNotify
	a.mu.Unlock()
	return v
}

func taskDisplayName(t map[string]any) string {
	if bt, ok := t["bittorrent"].(map[string]any); ok {
		if info, ok := bt["info"].(map[string]any); ok {
			if n := fmt.Sprint(info["name"]); n != "" && n != "<nil>" {
				return n
			}
		}
	}
	if files, ok := t["files"].([]map[string]any); ok && len(files) > 0 {
		if p := fmt.Sprint(files[0]["path"]); p != "" && p != "<nil>" {
			return filepath.Base(p)
		}
	}
	if files, ok := t["files"].([]any); ok && len(files) > 0 {
		if m, ok := files[0].(map[string]any); ok {
			if p := fmt.Sprint(m["path"]); p != "" && p != "<nil>" {
				return filepath.Base(p)
			}
		}
	}
	return fmt.Sprint(t["gid"])
}

func taskFilePath(t map[string]any) string {
	if dir, _ := t["dir"].(string); dir != "" {
		if bt, ok := t["bittorrent"].(map[string]any); ok {
			if info, ok := bt["info"].(map[string]any); ok {
				if n := fmt.Sprint(info["name"]); n != "" && n != "<nil>" {
					return filepath.Join(dir, n)
				}
			}
		}
	}
	if files, ok := t["files"].([]map[string]any); ok && len(files) > 0 {
		if p := fmt.Sprint(files[0]["path"]); p != "" && p != "<nil>" && !hasMetaPrefix(p) {
			return p
		}
	}
	if files, ok := t["files"].([]any); ok && len(files) > 0 {
		if m, ok := files[0].(map[string]any); ok {
			if p := fmt.Sprint(m["path"]); p != "" && p != "<nil>" && !hasMetaPrefix(p) {
				return p
			}
		}
	}
	if dir, _ := t["dir"].(string); dir != "" {
		return dir
	}
	return ""
}

func hasMetaPrefix(p string) bool {
	return len(p) >= 10 && p[:10] == "[METADATA]"
}

func (a *App) observeTaskNotifications(res any) {
	lists, ok := res.([]any)
	if !ok || len(lists) < 3 {
		return
	}
	var all []map[string]any
	var dl, ul int64
	active := 0
	for i, part := range lists {
		if i == 3 {
			if st, ok := part.(map[string]any); ok {
				dl = parseInt64(st["downloadSpeed"])
				ul = parseInt64(st["uploadSpeed"])
				active = int(parseInt64(st["numActive"]))
			}
			continue
		}
		switch rows := part.(type) {
		case []map[string]any:
			all = append(all, rows...)
		}
	}
	trayUpdateTip(formatTrayTip(dl, ul, active))

	cur := map[string]string{}
	for _, t := range all {
		gid := fmt.Sprint(t["gid"])
		st := fmt.Sprint(t["status"])
		cur[gid] = st
	}

	w := a.notifyWatch()
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.primed {
		w.prev = cur
		w.primed = true
		return
	}
	enabled := a.trayNotifyEnabled()
	for gid, st := range cur {
		prev := w.prev[gid]
		if prev == st || prev == "" {
			continue
		}
		if st == "complete" && prev != "complete" {
			t := findTaskMap(all, gid)
			name := taskDisplayName(t)
			path := taskFilePath(t)
			if path != "" {
				if _, err := os.Stat(path); err == nil {
					traySetLastComplete(path)
				}
			}
			if enabled {
				title, body := formatTrayComplete(name)
				trayBalloon(title, body, false)
			}
		}
		if st == "error" && prev != "error" && prev != "removed" {
			t := findTaskMap(all, gid)
			name := taskDisplayName(t)
			errMsg := fmt.Sprint(t["errorMessage"])
			if errMsg == "<nil>" {
				errMsg = ""
			}
			if enabled {
				title, body := formatTrayFail(name, errMsg)
				trayBalloon(title, body, true)
			}
		}
	}
	w.prev = cur
}

func findTaskMap(all []map[string]any, gid string) map[string]any {
	for _, t := range all {
		if fmt.Sprint(t["gid"]) == gid {
			return t
		}
	}
	return map[string]any{"gid": gid}
}

func (a *App) notifyWatch() *notifyWatch {
	a.ensureNotifyWatch()
	return a.noteWatch
}

func formatBytes(n int64) string {
	if n < 0 {
		n = 0
	}
	const u = 1024
	if n < u {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(u), 0
	for v := n / u; v >= u && exp < 3; v /= u {
		div *= u
		exp++
	}
	val := float64(n) / float64(div)
	suffix := []string{"KB", "MB", "GB", "TB"}[exp]
	if val >= 10 {
		return fmt.Sprintf("%.0f %s", val, suffix)
	}
	return fmt.Sprintf("%.1f %s", val, suffix)
}

func (a *App) ensureNotifyWatch() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.noteWatch == nil {
		a.noteWatch = &notifyWatch{prev: map[string]string{}}
	}
}
