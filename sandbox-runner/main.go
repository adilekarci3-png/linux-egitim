package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

/*
	Bu dosya:
	- Ortak tipler (Job, RunResult)
	- Ortam değişkenleri ve yardımcılar (env, must, trimBytes, ensureWritableDir)
	- Redis'e yazma (writeResult)
	- Kuyruk tüketimi (main)
*/

type Job struct {
	ID      string `json:"id"`
	Lang    string `json:"lang"`        // "go" | "sh"
	Code    string `json:"code"`        // Go için
	Cmd     string `json:"cmd"`         // Shell için
	Timeout int    `json:"timeout_ms"`  // ms
}

type RunResult struct {
	Status     string // "ok" | "compile_error" | "runtime_error" | "timeout" | "blocked"
	Stdout     string
	Stderr     string
	DurationMS int64
	// ExitCode istersen ek alanlarla genişletebilirsin
}

var (
	queueKey    = env("GO_QUEUE_KEY", "sandbox:go")           // default: Go kuyruğu
	shellQKey   = env("SH_QUEUE_KEY", "sandbox:sh")           // shell kuyruğu (varsa)
	resultKey   = env("GO_RESULT_PREFIX", "sandbox:result:")  // sonuç prefix'i (Go için)
	shellRPref  = env("SH_RESULT_PREFIX", "sandbox:sh:result:") // sonuç prefix'i (sh için)
	redisURL    = env("REDIS_URL", "redis://redis:6379/0")
	maxOutBytes = int64(256 * 1024) // Redis'e çok büyük çıktı basmamak için limit
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	opt, err := redis.ParseURL(redisURL)
	must(err)
	rdb := redis.NewClient(opt)
	ctx := context.Background()

	fmt.Println("[go-runner] started, listening:",
		queueKey, "(go) |", shellQKey, "(sh)")

	// İki kuyruğu da dinlemek için tek döngü: BLPOP çoklu anahtar destekler.
	// 5s bloklama süresi: 0 bazı sürümlerde sorunlu olabilir.
	for {
		vals, err := rdb.BLPop(ctx, 5*time.Second, shellQKey, queueKey).Result()
		if err == redis.Nil {
			continue // timeout: kuyruk boş
		}
		if err != nil {
			fmt.Println("BLPOP error:", err)
			time.Sleep(time.Second)
			continue
		}
		if len(vals) < 2 {
			continue
		}
		listName := vals[0]
		payload := vals[1]

		var job Job
		if err := json.Unmarshal([]byte(payload), &job); err != nil {
			fmt.Println("bad job json:", err)
			continue
		}
		if job.ID == "" {
			sum := sha256.Sum256([]byte(payload))
			job.ID = fmt.Sprintf("%x", sum[:8])
		}
		if job.Timeout <= 0 {
			job.Timeout = 3000
		}

		// Kuyruğa göre default lang varsayımı
		if job.Lang == "" {
			if listName == shellQKey {
				job.Lang = "sh"
			} else {
				job.Lang = "go"
			}
		}

		fmt.Println("processing job:", job.ID, "lang:", job.Lang)
		var res RunResult
		switch job.Lang {
		case "go":
			res = runGo(ctx, &job)
			writeResult(ctx, rdb, resultKey, job.ID, res)
		case "sh":
			res = runShell(ctx, &job)
			writeResult(ctx, rdb, shellRPref, job.ID, res)
		default:
			res = RunResult{Status: "runtime_error", Stderr: "unsupported lang: " + job.Lang}
			// Hangi prefix'e yazacağımız belirsiz; Go prefix'ine yazalım.
			writeResult(ctx, rdb, resultKey, job.ID, res)
		}
		fmt.Println("done job:", job.ID, "status:", res.Status)
	}
}

func writeResult(ctx context.Context, rdb *redis.Client, prefix, id string, res RunResult) {
	key := prefix + id
	_, _ = rdb.HSet(ctx, key, map[string]string{
		"status":   res.Status,
		"stdout":   res.Stdout,
		"stderr":   res.Stderr,
		"duration": fmt.Sprintf("%d", res.DurationMS),
	}).Result()
	_ = rdb.Expire(ctx, key, 10*time.Minute).Err()
}
