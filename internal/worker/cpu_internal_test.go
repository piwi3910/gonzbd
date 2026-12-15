package worker

import (
	"context"
	"testing"
	"time"
)

func TestParseProcStat(t *testing.T) {
	// Fields after the command: state ppid pgrp session tty tpgid flags minflt
	// cminflt majflt cmajflt utime stime cutime cstime ...
	tail := " S 1 4242 4242 0 -1 4194560 100 200 0 0 1500 250 30 7 20 0 1 0 12345 1000 50 18446744073709551615"
	want := procStat{PGrp: 4242, UTime: 1500, STime: 250, CUTime: 30, CSTime: 7}
	cases := []struct {
		name, line string
		want       procStat
		bad        bool
	}{
		{"plain", "4242 (gonzbd)" + tail, want, false},
		{"comm with spaces", "4242 (my worker)" + tail, want, false},
		{"comm with parentheses and spaces", "4242 (a) b (c d))" + tail, want, false},
		{"comm that looks like fields", "4242 (1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16)" + tail, want, false},
		{"no parenthesis", "4242 gonzbd S 1", procStat{}, true},
		{"short", "4242 (x) S 1 4242", procStat{}, true},
		{"not a number", "4242 (x) S 1 4242 4242 0 -1 0 0 0 0 0 abc 250 30 7 20", procStat{}, true},
	}
	for _, c := range cases {
		got, err := parseProcStat(c.line)
		if (err != nil) != c.bad {
			t.Errorf("%s: err = %v, want error %v", c.name, err, c.bad)
			continue
		}
		if !c.bad && got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

// TestWorkerCPUMonotonicAcrossExit checks the hand-over from the live set to
// the finished total: the exported figure never drops and the worker is not
// counted twice. A fake sampler reports a fixed 2 s user and 1 s system for the
// running worker; the real worker (a sleep) ends with almost no CPU of its own.
func TestWorkerCPUMonotonicAcrossExit(t *testing.T) {
	s := NewSupervisor(Options{Grace: time.Second})
	s.sample = func(pgids []int) map[int]CPUTimes {
		m := map[int]CPUTimes{}
		for _, g := range pgids {
			m[g] = CPUTimes{User: 2, System: 1}
		}
		return m
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		if _, err := s.Run(context.Background(), Task{Kind: "tool", Command: []string{"sh", "-c", "sleep 0.6"}}); err != nil {
			t.Error(err)
		}
	}()

	var prev CPUTimes
	check := func() CPUTimes {
		c := s.CPUTimes()
		if c.User < prev.User || c.System < prev.System {
			t.Errorf("CPU time went backwards: %+v after %+v", c, prev)
		}
		prev = c
		return c
	}
	sawLive := false
	for finished := false; !finished; {
		select {
		case <-done:
			finished = true
		case <-time.After(10 * time.Millisecond):
			if c := check(); c.User == 2 && c.System == 1 {
				sawLive = true
			}
		}
	}
	if !sawLive {
		t.Fatal("the running worker's CPU time was never counted")
	}
	final := check()
	if final.User < 2 || final.User > 2.5 || final.System < 1 || final.System > 1.5 {
		t.Fatalf("after exit got %+v, want about {2 1} (a double count would be about {4 2})", final)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.live) != 0 {
		t.Fatalf("live set not emptied: %v", s.live)
	}
}

// TestWorkerCPUWithoutLiveSource covers platforms without /proc: the worker
// counts 0 while it runs and its reaped time is counted once it ends.
func TestWorkerCPUWithoutLiveSource(t *testing.T) {
	s := NewSupervisor(Options{})
	s.sample = nil
	if _, err := s.Run(context.Background(), Task{Kind: "tool", Command: []string{"sh", "-c", "i=0; while [ $i -lt 20000 ]; do i=$((i+1)); done"}}); err != nil {
		t.Fatal(err)
	}
	if c := s.CPUTimes(); c.User+c.System <= 0 {
		t.Fatalf("reaped worker CPU not counted: %+v", c)
	}
}
