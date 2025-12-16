package watcher

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// creating job for workers
type Job struct {
	Path  string
	Name  string
	isDir bool
}

func BuildJob(path string, info os.FileInfo) Job {
	job := Job{
		Path:  path,
		Name:  info.Name(),
		isDir: info.IsDir(),
	}

	return job
}

func Watcher(dir string, jobs chan<- Job) {

	processed := make(map[string]bool)

	for {
		entries, err := os.ReadDir(dir)

		if err != nil {
			fmt.Println("read error: ", err)
			time.Sleep(1 * time.Minute)
			continue
		}

		for _, entry := range entries {
			fullPath := filepath.Join(dir, entry.Name())

			if processed[fullPath] {
				continue
			}

			info, err := entry.Info()

			if err != nil {
				fmt.Println("Error in ", entry.Name())
				continue
			}

			job := BuildJob(fullPath, info)

			jobs <- job
			processed[fullPath] = true
		}

		time.Sleep(2 * time.Minute)
	}
}
