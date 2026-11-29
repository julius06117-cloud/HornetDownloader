package main

import "testing"

func TestFormatTrayTipAndMessages(t *testing.T) {
	tip := formatTrayTip(1500, 200, 2)
	if !containsAll(tip, "Hornet 下载器", "↓", "↑", "下载中 2 个") {
		t.Fatalf("tip = %q", tip)
	}
	title, body := formatTrayComplete("debian.iso")
	if title != "下载完成" || body != "debian.iso 已下载完成" {
		t.Fatalf("complete: %q %q", title, body)
	}
	title, body = formatTrayFail("movie.mp4", "404")
	if title != "下载失败" || body != "movie.mp4 下载失败：404" {
		t.Fatalf("fail: %q %q", title, body)
	}
}

func TestObserveTaskNotificationsPrimesWithoutBalloon(t *testing.T) {
	var balloons []string
	registerTrayHooks(&trayHooks{
		updateTip: func(string) {},
		balloon: func(title, info string, fail bool) {
			balloons = append(balloons, title+":"+info)
		},
		setLastComplete: func(string) {},
	})
	t.Cleanup(func() { registerTrayHooks(nil) })

	a := &App{}
	done := map[string]any{"gid": "g1", "status": "complete", "files": []map[string]any{{"path": "/tmp/x.bin"}}}
	res := []any{
		[]map[string]any{},
		[]map[string]any{},
		[]map[string]any{done},
		map[string]any{"downloadSpeed": "0", "uploadSpeed": "0", "numActive": "0"},
	}
	a.observeTaskNotifications(res)
	if len(balloons) != 0 {
		t.Fatalf("priming should not notify: %v", balloons)
	}
	// still complete: no new balloon
	a.observeTaskNotifications(res)
	if len(balloons) != 0 {
		t.Fatalf("stable complete should not notify: %v", balloons)
	}
	// g2 first seen as active, then fails
	errTaskActive := map[string]any{"gid": "g2", "status": "active", "files": []map[string]any{{"path": "/tmp/y.bin"}}}
	resMid := []any{
		[]map[string]any{errTaskActive},
		[]map[string]any{},
		[]map[string]any{done},
		map[string]any{"downloadSpeed": "0", "uploadSpeed": "0", "numActive": "1"},
	}
	a.cfg.TrayNotify = true
	a.observeTaskNotifications(resMid)
	errTask := map[string]any{"gid": "g2", "status": "error", "errorMessage": "磁盘已满", "files": []map[string]any{{"path": "/tmp/y.bin"}}}
	res2 := []any{
		[]map[string]any{},
		[]map[string]any{},
		[]map[string]any{done, errTask},
		map[string]any{"downloadSpeed": "0", "uploadSpeed": "0", "numActive": "0"},
	}
	a.observeTaskNotifications(res2)
	if len(balloons) != 1 || balloons[0] != "下载失败:y.bin 下载失败：磁盘已满" {
		t.Fatalf("expected one fail balloon, got %v", balloons)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !containsStr(s, p) {
			return false
		}
	}
	return true
}

func containsStr(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})())
}
