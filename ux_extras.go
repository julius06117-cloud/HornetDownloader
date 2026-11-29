package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (a *App) ytdlpBinDir() string {
	if a.yt != nil && a.yt.binDir != "" {
		return a.yt.binDir
	}
	return filepath.Join(a.dataDir, "bin")
}

func (a *App) handleYTDLPDir(w http.ResponseWriter, r *http.Request) {
	dir := a.ytdlpBinDir()
	_ = os.MkdirAll(dir, 0700)
	if err := revealInFolder(dir); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "path": dir})
}

func (a *App) handleFirstRun(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DownloadDir    string `json:"downloadDir"`
		CloseToTray    *bool  `json:"closeToTray"`
		ClipboardWatch *bool  `json:"clipboardWatch"`
		TrayNotify     *bool  `json:"trayNotify"`
		RegisterAssoc  bool   `json:"registerAssoc"`
		AddFirewall    bool   `json:"addFirewall"`
		FirewallPublic bool   `json:"firewallPublic"`
		Skip           bool   `json:"skip"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, fmt.Errorf("参数错误"))
		return
	}
	a.mu.Lock()
	c := a.cfg
	a.mu.Unlock()
	if d := strings.TrimSpace(req.DownloadDir); d != "" && !req.Skip {
		d = filepath.Clean(d)
		if !filepath.IsAbs(d) {
			writeErr(w, fmt.Errorf("下载目录必须是完整路径"))
			return
		}
		if err := os.MkdirAll(d, 0755); err != nil {
			writeErr(w, fmt.Errorf("无法创建下载目录: %v", err))
			return
		}
		c.DownloadDir = d
	}
	if req.CloseToTray != nil {
		c.CloseToTray = *req.CloseToTray
	}
	if req.ClipboardWatch != nil {
		c.ClipboardWatch = *req.ClipboardWatch
	}
	if req.TrayNotify != nil {
		c.TrayNotify = *req.TrayNotify
	}
	a.normalize(&c)
	a.mu.Lock()
	a.cfg = c
	err := a.saveConfig()
	a.mu.Unlock()
	if err != nil {
		writeErr(w, fmt.Errorf("保存设置失败: %v", err))
		return
	}
	assocOK := false
	if !req.Skip && req.RegisterAssoc && runtimeIsWindows {
		if err := registerAssociations(); err != nil {
			log.Println("首次运行注册关联失败:", err)
		} else {
			assocOK = true
			_ = os.WriteFile(filepath.Join(a.dataDir, assocMarker), []byte("1"), 0600)
		}
	}
	fwOK := false
	if !req.Skip && req.AddFirewall && firewallSupported {
		aria2 := ""
		if a.aria != nil && a.aria.cmd != nil {
			aria2 = a.aria.cmd.Path
		}
		if err := requestFirewallRules("add", req.FirewallPublic, aria2); err != nil {
			log.Println("首次运行添加防火墙规则失败:", err)
		} else {
			fwOK = true
		}
	}
	markFirstRunDone(a.dataDir)
	writeJSON(w, 200, map[string]any{"ok": true, "assoc": assocOK, "firewall": fwOK, "config": c})
}

func (a *App) annotateListExtras(lists ...[]map[string]any) {
	for _, l := range lists {
		for _, t := range l {
			gid := fmt.Sprint(t["gid"])
			if t["addedAt"] == nil {
				if at := a.createdAt(gid); !at.IsZero() {
					t["addedAt"] = at.UnixMilli()
				}
			}
			st := fmt.Sprint(t["status"])
			if st == "complete" || st == "error" || st == "removed" || st == "paused" {
				p := snapshotFilePath(t)
				if p == "" || hasMetaPrefix(p) {
					continue
				}
				if _, err := os.Stat(p); err != nil {
					t["fileMissing"] = true
				}
			}
		}
	}
}

func snapshotFilePath(t map[string]any) string {
	return taskFilePath(t)
}
