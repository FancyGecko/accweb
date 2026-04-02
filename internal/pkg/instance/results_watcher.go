package instance

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/assetto-corsa-web/accweb/internal/pkg/event"
	"github.com/assetto-corsa-web/accweb/internal/pkg/helper"
	"github.com/sirupsen/logrus"
)

const resultsDir = "results"

func (s *Instance) watchResults(done <-chan struct{}) {
	startTime := time.Now()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	seen := map[string]struct{}{}

	for {
		select {
		case <-done:
			// Final scan before exit to catch files written just before process stopped
			s.scanAndEmitResults(startTime, seen)
			return
		case <-ticker.C:
			s.scanAndEmitResults(startTime, seen)
		}
	}
}

func (s *Instance) scanAndEmitResults(startTime time.Time, seen map[string]struct{}) {
	dir := path.Join(s.Path, resultsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		// results dir doesn't exist (dumpLeaderboards not enabled) - not an error
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if filepath.Ext(name) != ".json" {
			continue
		}

		if _, ok := seen[name]; ok {
			continue
		}

		info, err := entry.Info()
		if err != nil || info.ModTime().Before(startTime) {
			continue
		}

		data, err := os.ReadFile(path.Join(dir, name))
		if err != nil {
			logrus.WithError(err).WithField("file", name).Warn("failed to read result file")
			continue
		}

		data = helper.NormalizeEncoding(data)

		var results event.SessionResultData
		if err := json.Unmarshal(data, &results); err != nil {
			logrus.WithError(err).WithField("file", name).Warn("failed to parse result file")
			continue
		}

		seen[name] = struct{}{}
		event.EmmitEventInstanceSessionResults(s.ToEIB(), name, results)
	}
}
