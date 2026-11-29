package main

import "testing"

func ticks(task *btTask, pending, n int) {
	for i := 0; i < n; i++ {
		stepStartupRecheck(task, pending)
	}
}

func TestStepStartupRecheck(t *testing.T) {
	t.Run("new download first pieces must not look like resume", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: false, speed: 0}
		ticks(task, 1, 5)
		if task.checking || task.startupRecheck {
			t.Fatalf("new download hashing 1 piece: checking=%v startup=%v", task.checking, task.startupRecheck)
		}
		task = &btTask{sawData: true, openedWithData: false, speed: 0}
		ticks(task, 20, 5)
		if task.checking || task.startupRecheck {
			t.Fatalf("new download hash backlog without openedWithData: checking=%v", task.checking)
		}
	})

	t.Run("fast download hash backlog is not recheck", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: false, gotUsefulData: true, speed: 50 << 20}
		stepStartupRecheck(task, 800)
		if task.checking || task.startupRecheck {
			t.Fatal("useful data + high speed must not show recheck")
		}
	})

	t.Run("mid-download dip below 128KiB/s is not recheck", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: true, gotUsefulData: true, speed: 64 << 10, recheckDecided: true}
		ticks(task, 40, 5)
		if task.checking || task.startupRecheck {
			t.Fatal("after useful data, a speed dip must not re-enter recheck")
		}
	})

	t.Run("speed just under old 128KiB/s threshold is not enough", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: true, speed: 100 << 10}
		ticks(task, 5000, 5)
		if task.checking || task.startupRecheck {
			t.Fatal("100KiB/s with a hash batch is live download, not startup recheck")
		}
		if !task.recheckDecided {
			t.Fatal("live speed should decide this session is not a recheck")
		}
	})

	t.Run("restart leftover hash batch becomes recheck after slow ticks", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: true, speed: 0}
		ticks(task, 5000, 2)
		if task.checking {
			t.Fatal("must not flip on a single slow tick")
		}
		stepStartupRecheck(task, 5000)
		if !task.checking || !task.startupRecheck {
			t.Fatal("bulk leftover hash at ~0 B/s for 3s should show recheck")
		}
		if task.checkGoal != 5000 || task.checkLeft != 5000 {
			t.Fatalf("check progress not set: goal=%d left=%d", task.checkGoal, task.checkLeft)
		}
	})

	t.Run("small leftover batch after open can still show recheck", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: true, speed: 0}
		ticks(task, 5, 3)
		if !task.startupRecheck {
			t.Fatal("opened-with-data leftover pieces at 0 B/s should show recheck")
		}
	})

	t.Run("clears when hash pending hits 0 and does not re-enter", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: true, speed: 0}
		ticks(task, 5000, 3)
		if !task.startupRecheck {
			t.Fatal("expected startup recheck")
		}
		stepStartupRecheck(task, 0)
		if task.checking || task.startupRecheck || !task.recheckDecided {
			t.Fatalf("pending 0 should clear recheck: checking=%v startup=%v decided=%v", task.checking, task.startupRecheck, task.recheckDecided)
		}
		task.speed = 0
		ticks(task, 12, 5)
		if task.checking || task.startupRecheck {
			t.Fatal("must not re-enter recheck mid-download after pending hit 0")
		}
	})

	t.Run("useful data this session blocks entering", func(t *testing.T) {
		task := &btTask{sawData: true, openedWithData: true, gotUsefulData: true, speed: 0}
		ticks(task, 5000, 5)
		if task.checking || task.startupRecheck {
			t.Fatal("gotUsefulData must block startup recheck")
		}
	})
}
