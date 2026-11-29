package main

import (
	"strings"
	"testing"
)

// aria2 is HTTP-first: it must never open DHT/LPD/PEX sockets or a non-loopback RPC
// listener (those trigger Windows Firewall prompts). BT is handled by the BT engine.
func TestAria2ArgsLoopbackOnly(t *testing.T) {
	a := &App{cfg: defaultConfig(), dataDir: t.TempDir()}
	args := strings.Join(a.ariaArgs(), "\n") + "\n"
	for _, want := range []string{
		"--rpc-listen-all=false\n",
		"--enable-dht=false\n",
		"--enable-dht6=false\n",
		"--bt-enable-lpd=false\n",
		"--enable-peer-exchange=false\n",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("aria2 args missing %q", strings.TrimSpace(want))
		}
	}
	for _, bad := range []string{"--rpc-listen-all=true", "--enable-dht=true", "--enable-dht6=true", "--bt-enable-lpd=true", "--enable-peer-exchange=true", "--dht-listen-port"} {
		if strings.Contains(args, bad) {
			t.Errorf("aria2 args must not contain %q", bad)
		}
	}
}

func TestAria2ArgsHTTPSpeedTuning(t *testing.T) {
	a := &App{cfg: defaultConfig(), dataDir: t.TempDir()}
	args := strings.Join(a.ariaArgs(), "\n") + "\n"
	for _, want := range []string{
		"--disk-cache=128M\n",
		"--min-split-size=1M\n",
		"--http-accept-gzip=true\n",
		"--bt-max-peers=200\n",
		"--split=16\n",
		"--max-connection-per-server=16\n",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("aria2 speed args missing %q", strings.TrimSpace(want))
		}
	}
}

func TestConfigSplitPerTaskNormalize(t *testing.T) {
	a := &App{}
	cases := []struct {
		in, want int
	}{
		{0, 16}, {1, 1}, {16, 16}, {32, 32}, {33, 16}, {-1, 16},
	}
	for _, tc := range cases {
		c := defaultConfig()
		c.SplitPerTask = tc.in
		a.normalize(&c)
		if c.SplitPerTask != tc.want {
			t.Errorf("SplitPerTask %d normalized to %d, want %d", tc.in, c.SplitPerTask, tc.want)
		}
	}
}

func TestConfigBTPortNormalize(t *testing.T) {
	a := &App{}
	for in, want := range map[int]int{0: 0, 6881: 6881, 65535: 65535, 80: 0, -1: 0, 70000: 0} {
		c := defaultConfig()
		c.BTPort = in
		a.normalize(&c)
		if c.BTPort != want {
			t.Errorf("BTPort %d normalized to %d, want %d", in, c.BTPort, want)
		}
	}
}

func TestFirewallNetshCommands(t *testing.T) {
	cmds, err := firewallNetshCommands("add", false, `C:\Apps\HornetDownloader.exe`, "")
	if err != nil || len(cmds) != 2 {
		t.Fatalf("%v %v", cmds, err)
	}
	if !strings.HasPrefix(cmds[0], `advfirewall firewall delete rule name="HornetDownloader"`) {
		t.Fatalf("must delete first (idempotent): %s", cmds[0])
	}
	if !strings.Contains(cmds[1], "profile=private ") || !strings.Contains(cmds[1], `program="C:\Apps\HornetDownloader.exe"`) || !strings.Contains(cmds[1], "dir=in action=allow") {
		t.Fatalf("add rule: %s", cmds[1])
	}
	cmds, _ = firewallNetshCommands("add", true, `C:\x.exe`, "")
	if !strings.Contains(cmds[1], "profile=private,public") {
		t.Fatalf("public: %s", cmds[1])
	}
	if cmds, _ := firewallNetshCommands("remove", false, `C:\x.exe`, ""); len(cmds) != 1 {
		t.Fatalf("remove: %v", cmds)
	}
	if _, err := firewallNetshCommands("add", false, `C:\a"b.exe`, ""); err == nil {
		t.Fatal("quote in path must be rejected")
	}
	if _, err := firewallNetshCommands("bogus", false, `C:\x.exe`, ""); err == nil {
		t.Fatal("unknown action must fail")
	}
}
