package gutil

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCheckPidInvalidContent(t *testing.T) {
	tests := []struct{ name, content, want string }{
		{"non-numeric", "abc", `Convert pid "abc" failed:`},
		{"empty", "", `Convert pid "" failed:`},
		{"whitespace", " \tabc\r\n", `Convert pid "abc" failed:`},
		{"overflow", "9999999999999999999999999", `Convert pid "9999999999999999999999999" failed:`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "programRunPID.pid")
			if err := os.WriteFile(path, []byte(tt.content), 0600); err != nil {
				t.Fatal(err)
			}
			defer func() {
				r := recover()
				msg, ok := r.(string)
				if !ok {
					t.Fatalf("want string panic, got %v", r)
				}
				t.Log(msg)
				if !strings.HasPrefix(msg, tt.want) || strings.Contains(msg, "%!") {
					t.Errorf("want prefix %q without format errors, got %q", tt.want, msg)
				}
			}()
			CheckPid(path)
		})
	}
}

func TestCheckPidExistingAndMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "programRunPID.pid")
	if CheckPid(path) {
		t.Fatal("missing PID file must return false")
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
		t.Fatal(err)
	}
	if !CheckPid(path) {
		t.Fatal("current PID must be detected")
	}
}
