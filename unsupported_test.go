package main

import (
	"strings"
	"testing"
)

func TestUnsupportedLinkReason(t *testing.T) {
	cases := []struct {
		in      string
		wantSub string
	}{
		{"thunder://QUFodHRwOi8vZXhhbXBsZS5jb20vYS56aXA=", "迅雷"},
		{"ed2k://|file|x.iso|1|hash|/", "ed2k"},
		{"https://pan.baidu.com/s/1abc", "网盘"},
		{"https://www.aliyundrive.com/s/x", "网盘"},
		{"https://example.com/file.zip", ""},
		{"magnet:?xt=urn:btih:abc", ""},
		{"https://www.baidu.com/s?wd=iso", ""},
	}
	for _, c := range cases {
		got := unsupportedLinkReason(c.in)
		if c.wantSub == "" {
			if got != "" {
				t.Fatalf("%s: unexpected %q", c.in, got)
			}
			continue
		}
		if !strings.Contains(got, c.wantSub) {
			t.Fatalf("%s: got %q, want substring %q", c.in, got, c.wantSub)
		}
	}
}
