package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestSetOperations(t *testing.T) {
	s := NewSet()
	if !s.IsEmpty() {
		t.Fatal("new set should be empty")
	}

	s.Add(1)
	s.Add(1)
	if s.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", s.Len())
	}

	s.Remove(1)
	if s.Has(1) {
		t.Fatal("removed item is still present")
	}

	s.Add(2)
	s.Clear()
	if !s.IsEmpty() {
		t.Fatal("cleared set should be empty")
	}
}

func TestSetConcurrentAccess(t *testing.T) {
	s := NewSet()
	var wg sync.WaitGroup
	const workers = 8
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func(worker int) {
			defer wg.Done()
			for n := 0; n < 1000; n++ {
				value := (worker*1000 + n) % 97
				s.Add(value)
				s.Has(value)
				if n%13 == 0 {
					s.Remove(value)
				}
				if n%101 == 0 {
					s.Clear()
				}
				s.Len()
				s.IsEmpty()
				_ = s.List()
			}
		}(worker)
	}
	wg.Wait()
}

func TestParseLocalPort(t *testing.T) {
	tests := []struct {
		name string
		line string
		want int
		ok   bool
	}{
		{
			name: "ipv4 tcp",
			line: "   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 12345 1 0000000000000000 100 0 0 10 0",
			want: 8080,
			ok:   true,
		},
		{
			name: "ipv6 udp",
			line: "  12: 00000000000000000000000000000000:0035 00000000000000000000000000000000:0000 07 00000000:00000000 00:00000000 00000000  1000        0 12346 1 0000000000000000 100 0 0 10 0",
			want: 53,
			ok:   true,
		},
		{name: "header", line: "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt", ok: false},
		{name: "blank", line: "", ok: false},
		{name: "minimal valid line", line: "   0: 0100007F:1F90", want: 8080, ok: true},
		{name: "missing local address", line: "   0:", ok: false},
		{name: "missing port separator", line: "   0: 0100007F 00000000:0000 0A", ok: false},
		{name: "invalid hex port", line: "   0: 0100007F:ZZZZ 00000000:0000 0A", ok: false},
		{name: "port out of range", line: "   0: 0100007F:10000 00000000:0000 0A", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseLocalPort(tt.line)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Fatalf("parseLocalPort(%q) = (%d, %v), want (%d, %v)", tt.line, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestScanFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tcp")
	contents := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n" +
		"   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 12345 1 0000000000000000 100 0 0 10 0\n" +
		"   1: 00000000000000000000000000000000:0035 00000000000000000000000000000000:0000 07 00000000:00000000 00:00000000 00000000  1000        0 12346 1 0000000000000000 100 0 0 10 0\n" +
		"   2: malformed\n"
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}

	ports := NewSet()
	scanFile(path, ports)
	if !ports.Has(8080) || !ports.Has(53) {
		t.Fatalf("expected ports 8080 and 53, got %v", ports.List())
	}
	if ports.Len() != 2 {
		t.Fatalf("Len() = %d, want 2", ports.Len())
	}

	// A missing or unreadable file must not add ports or crash the scan.
	scanFile(filepath.Join(dir, "missing"), ports)
	if ports.Len() != 2 {
		t.Fatalf("scanning a missing file changed the set: %v", ports.List())
	}
}
