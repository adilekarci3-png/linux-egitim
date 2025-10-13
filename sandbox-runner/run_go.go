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

// Go kodunu derleyip çalıştırır.
func runGo(ctx context.Context, job *Job) RunResult {
	start := time.Now()

	// go var mı?
	if _, err := exec.LookPath("go"); err != nil {
		return RunResult{Status: "compile_error", Stderr: "go toolchain not found in PATH: " + err.Error()}
	}

	// çalışma/temp
	baseTmp := os.Getenv("TMPDIR")
	if baseTmp == "" {
		baseTmp = "/work"
	}
	if err := ensureWritableDir(baseTmp); err != nil {
		return RunResult{Status: "runtime_error", Stderr: "tmp not writable: " + err.Error()}
	}
	tmp, err := os.MkdirTemp(baseTmp, "gojob-*")
	if err != nil {
		return RunResult{Status: "runtime_error", Stderr: err.Error()}
	}
	defer os.RemoveAll(tmp)

	// cache dizinleri (read_only root ortamında kritik)
	goBuildCache := filepath.Join(tmp, "gobuildcache")
	goModCache := filepath.Join(tmp, "gomodcache")
	_ = os.MkdirAll(goBuildCache, 0o777)
	_ = os.MkdirAll(goModCache, 0o777)

	// kaynak dosya
	src := filepath.Join(tmp, "main.go")
	if err := os.WriteFile(src, []byte(job.Code), 0o644); err != nil {
		return RunResult{Status: "runtime_error", Stderr: err.Error()}
	}

	// derle
	buildCmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", "main", src)
	buildCmd.Dir = tmp
	buildCmd.Env = append(os.Environ(),
		"GOCACHE="+goBuildCache,
		"GOMODCACHE="+goModCache,
		"GOFLAGS=-mod=mod",   // istersen: -mod=readonly
		"GO111MODULE=auto",
	)
	buildOut, err := buildCmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(buildOut))
		if msg == "" {
			msg = err.Error()
		}
		return RunResult{Status: "compile_error", Stderr: trimBytes(msg, maxOutBytes)}
	}

	// timeout ile çalıştır
	tctx, cancel := context.WithTimeout(ctx, time.Duration(job.Timeout)*time.Millisecond)
	defer cancel()

	runCmd := exec.CommandContext(tctx, filepath.Join(tmp, "main"))
	runCmd.Dir = tmp
	out, err := runCmd.CombinedOutput()
	dur := time.Since(start).Milliseconds()

	if errors.Is(tctx.Err(), context.DeadlineExceeded) {
		return RunResult{Status: "timeout", Stderr: "time limit exceeded", DurationMS: dur}
	}
	if err != nil {
		return RunResult{Status: "runtime_error", Stderr: trimBytes(string(out), maxOutBytes), DurationMS: dur}
	}
	return RunResult{Status: "ok", Stdout: trimBytes(string(out), maxOutBytes), DurationMS: dur}
}
