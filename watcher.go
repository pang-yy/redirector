package main

import (
	"bufio"
	"bytes"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Watcher struct {
	targetsC chan map[string]string
	stopC    chan struct{}
}

func NewWatcher(filename string, interval time.Duration, wg *sync.WaitGroup) *Watcher {
	absFilename, err := filepath.Abs(filepath.Clean(filename))
	if err != nil {
		slog.Error("Watcher failed to resolve filename", "file", err)
		return nil
	}

	stopChan := make(chan struct{}, 1)
	resChan := make(chan map[string]string, 3)
	watcher := &Watcher{
		targetsC: resChan,
		stopC: stopChan,
	}
	targets, lastModTime, err := reloadTargetsIfChange(absFilename, time.Time{})
	if err != nil {
		slog.Error("Watcher failed to reload target list file", "error", err)
		resChan <- nil
	} else {
		resChan <- targets
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		var targets map[string]string
		var lastModTime time.Time = lastModTime
		var newLastModTime time.Time
		ticker := time.NewTicker(interval)
		for {
			select {
			case <-ticker.C:
				targets, newLastModTime, err = reloadTargetsIfChange(absFilename, lastModTime)

				// If error, pass empty Target list
				// If no new update, do nothing
				// If has new update, pass new Target list
				if err != nil {
					slog.Error("Watcher failed to reload target list file", "error", err)
					resChan <- nil
				} else if newLastModTime.After(lastModTime) {
					lastModTime = newLastModTime
					resChan <- targets
				}
			case <-watcher.stopC:
				return
			}
		}
	}()

	return watcher
}

func reloadTargetsIfChange(filename string, lastModTime time.Time) (map[string]string, time.Time, error) {
	slog.Info("Reloading target list file", "file", filename)
	info, err := os.Stat(filename)
	if err != nil {
		slog.Error("Failed to obtain stats of target list file", "file", filename)
		return nil, lastModTime, err
	}

	if !info.ModTime().After(lastModTime) {
		slog.Info("Target list file unchanged", "file", filename)
		return nil, lastModTime, nil
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		slog.Error("Failed to read target list file", "file", filename, "error", err)
	}

	targets := parseFile(content)

	slog.Info("Succesfully parse target list file", "file", filename)
	return targets, info.ModTime(), nil
}

func parseFile(content []byte) map[string]string {
	targets := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(content))

	lineNum := 0
	for scanner.Scan() {
		lineNum += 1
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		
		parts := bytes.Fields(line)
		if len(parts) != 2 {
			slog.Warn("Skipped malformed entry", "line number", lineNum, "number of tokens", len(parts))
			continue
		}

		rawURL := string(parts[1])
		u, err := url.ParseRequestURI(rawURL)
		if err != nil || u.Scheme == "" || u.Host == "" {
			slog.Warn("Skipped malformed entry", "error", "invalid URL", "url", rawURL)
			continue
		}

		targets[string(parts[0])] = rawURL
	}

	if err := scanner.Err(); err != nil {
		slog.Error("Error reading byte slice", "error", err)
	}

	return targets
}
