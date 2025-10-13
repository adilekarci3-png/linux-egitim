package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Shell komutlarını güvenli bir şekilde (kısıtlı) çalıştırır.
func runShell(ctx context.Context, job *Job) RunResult {
	start := time.Now()

	cmd := strings.TrimSpace(job.Cmd)
	if cmd == "" {
		return RunResult{Status: "runtime_error", Stderr: "empty command"}
	}

	// Basit güvenlik: bazı tehlikeli kalıpları blokla.
	// (Daha güvenlisi: whitelist yaklaşımı.)
	bad := []string{
		" rm -rf", "rm -rf /", " mkfs", "mkfs.", "dd if=", "> /dev/",
		":(){:|:&};:", " shutdown", " reboot", " useradd ", " adduser ",
		" chown ", " chmod 777 ", " mount ", " umount ",
	}
	lower := " " + strings.ToLower(cmd) + " "
	for _, x := range bad {
		if strings.Contains(lower, x) {
			return RunResult{Status: "blocked", Stderr: "blocked command"}
		}
	}

	// çalışma/tmp
	baseTmp := os.Getenv("TMPDIR")
	if baseTmp == "" {
		baseTmp = "/work"
	}
	if err := ensureWritableDir(baseTmp); err != nil {
		return RunResult{Status: "runtime_error", Stderr: "tmp not writable: " + err.Error()}
	}
	tmp, err := os.MkdirTemp(baseTmp, "shjob-*")
	if err != nil {
		return RunResult{Status: "runtime_error", Stderr: err.Error()}
	}
	defer os.RemoveAll(tmp)

	// timeout
	tctx, cancel := context.WithTimeout(ctx, time.Duration(job.Timeout)*time.Millisecond)
	defer cancel()

	c := exec.CommandContext(tctx, "sh", "-lc", cmd)
	c.Dir = tmp
	c.Env = append(os.Environ(),
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/bin",
	)

	out, err := c.CombinedOutput()
	dur := time.Since(start).Milliseconds()

	if errors.Is(tctx.Err(), context.DeadlineExceeded) {
		return RunResult{Status: "timeout", Stderr: "time limit exceeded", DurationMS: dur}
	}
	if err != nil {
		// Exit code istersen burada parse edip writeResult'a ek alan olarak koyabilirsin.
		return RunResult{Status: "runtime_error", Stderr: trimBytes(string(out), maxOutBytes), DurationMS: dur}
	}
	return RunResult{Status: "ok", Stdout: trimBytes(string(out), maxOutBytes), DurationMS: dur}
}
