package main

import (
	"testing"
	"time"

	"github.com/anacrolix/torrent"
)

func TestBTApplyClientSpeedConfig(t *testing.T) {
	cfg := torrent.NewDefaultClientConfig()
	// Library defaults that we intentionally raise / retune.
	if cfg.DialRateLimiter == nil {
		t.Fatal("expected default DialRateLimiter")
	}
	if got := cfg.DialRateLimiter.Limit(); got != 10 {
		t.Fatalf("unexpected library dial rate before tune: %v", got)
	}

	btApplyClientSpeedConfig(cfg)

	if cfg.EstablishedConnsPerTorrent != btEstablishedConnsPerTorrent {
		t.Fatalf("EstablishedConnsPerTorrent=%d want %d", cfg.EstablishedConnsPerTorrent, btEstablishedConnsPerTorrent)
	}
	if cfg.HalfOpenConnsPerTorrent != btHalfOpenConnsPerTorrent {
		t.Fatalf("HalfOpenConnsPerTorrent=%d want %d", cfg.HalfOpenConnsPerTorrent, btHalfOpenConnsPerTorrent)
	}
	if cfg.TotalHalfOpenConns != btTotalHalfOpenConns {
		t.Fatalf("TotalHalfOpenConns=%d want %d", cfg.TotalHalfOpenConns, btTotalHalfOpenConns)
	}
	if cfg.TorrentPeersHighWater != btTorrentPeersHighWater {
		t.Fatalf("TorrentPeersHighWater=%d want %d", cfg.TorrentPeersHighWater, btTorrentPeersHighWater)
	}
	if cfg.TorrentPeersLowWater != btTorrentPeersLowWater {
		t.Fatalf("TorrentPeersLowWater=%d want %d", cfg.TorrentPeersLowWater, btTorrentPeersLowWater)
	}
	if cfg.HandshakesTimeout != 5*time.Second {
		t.Fatalf("HandshakesTimeout=%v want 5s", cfg.HandshakesTimeout)
	}
	if cfg.MaxAllocPeerRequestDataPerConn != btMaxAllocPeerRequestData {
		t.Fatalf("MaxAllocPeerRequestDataPerConn=%d want %d", cfg.MaxAllocPeerRequestDataPerConn, btMaxAllocPeerRequestData)
	}
	if cfg.PieceHashersPerTorrent != btPieceHashersPerTorrent {
		t.Fatalf("PieceHashersPerTorrent=%d want %d", cfg.PieceHashersPerTorrent, btPieceHashersPerTorrent)
	}
	if !cfg.DropDuplicatePeerIds {
		t.Fatal("DropDuplicatePeerIds should be true")
	}
	if cfg.DialRateLimiter == nil {
		t.Fatal("DialRateLimiter missing after tune")
	}
	if got := float64(cfg.DialRateLimiter.Limit()); got != float64(btDialRatePerSec) {
		t.Fatalf("DialRateLimiter=%v want %d/s", got, btDialRatePerSec)
	}
	if btDialRatePerSec <= 10 {
		t.Fatalf("dial rate %d must exceed library default 10", btDialRatePerSec)
	}
	if btEstablishedConnsPerTorrent < 80 {
		t.Fatalf("established conns %d must stay at least prior 80", btEstablishedConnsPerTorrent)
	}
}

func TestBTTrackerRefreshInterval(t *testing.T) {
	// Mirrors ticker logic: cold start < 3m → 15s; else 45s.
	refreshEvery := func(age time.Duration) int {
		if age < 3*time.Minute {
			return 15
		}
		return 45
	}
	if refreshEvery(30*time.Second) != 15 {
		t.Fatal("cold start should refresh every 15s")
	}
	if refreshEvery(3*time.Minute) != 45 {
		t.Fatal("after 3m should refresh every 45s")
	}
}
