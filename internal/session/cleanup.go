package session

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"tilcode/internal/compact"
)

func CleanExpired(sessionsDir string, maxAge time.Duration) error {
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	now := time.Now()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		created, err := compact.ParseSessionTime(entry.Name())
		if err != nil {
			continue
		}
		if now.Sub(created) <= maxAge {
			continue
		}
		if err := os.RemoveAll(filepath.Join(sessionsDir, entry.Name())); err != nil {
			log.Printf("session: clean expired %s: %v", entry.Name(), err)
		}
	}
	return nil
}
