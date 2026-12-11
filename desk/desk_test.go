package desk

import "testing"

func TestWantsWindow(t *testing.T) {
	for _, c := range []struct {
		args []string
		want bool
	}{
		{[]string{"app.exe"}, true},
		{[]string{"app.exe", "file.mp4"}, true},
		{[]string{"app.exe", Hidden}, false},
		{[]string{"app.exe", "--mygo-opened-at-login"}, false},
	} {
		if got := WantsWindow(c.args); got != c.want {
			t.Errorf("WantsWindow(%q) = %v", c.args, got)
		}
	}
}
