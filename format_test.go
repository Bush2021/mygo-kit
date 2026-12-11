package kit

import "testing"

func TestSize(t *testing.T) {
	of := func(v float64, shift uint) int64 { return int64(v * float64(int64(1)<<shift)) }
	for _, c := range []struct {
		in   int64
		want string
	}{
		{0, "0 B"}, {1023, "1023 B"}, {1024, "1 KB"}, {1048063, "1023 KB"}, {1048575, "1.0 MB"},
		{640 << 20, "640.0 MB"}, {1073699, "1.0 MB"},
		{of(1023.96, 20), "1.00 GB"}, {of(9.996, 30), "10.0 GB"},
		{of(12.34, 30), "12.3 GB"}, {of(1.5, 40), "1.50 TB"},
	} {
		if got := Size(c.in); got != c.want {
			t.Errorf("Size(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRate(t *testing.T) {
	for _, c := range []struct {
		in   float64
		want string
	}{
		{0, "0 KB/s"}, {0.5, "0 KB/s"}, {1, "1 KB/s"}, {300, "1 KB/s"}, {184 * 1024, "184 KB/s"},
		{1023.6 * 1024, "1.0 MB/s"}, {5.25 * (1 << 20), "5.3 MB/s"}, {1.5 * (1 << 30), "1.50 GB/s"},
	} {
		if got := Rate(c.in); got != c.want {
			t.Errorf("Rate(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
