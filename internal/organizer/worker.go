package organizer

import (
	"fmt"

	"github.com/Santakros2/folder-organizer/internal/config"
	"github.com/Santakros2/folder-organizer/internal/watcher"
)

func StartWorker(setting *config.Config, jobs <-chan watcher.Job) {
	for i := 0; i < setting.Settings.Workers; i++ {
		go worker(i, jobs, *setting)
	}
}

func worker(i int, jobs <-chan watcher.Job, setting config.Config) {
	for job := range jobs {
		fmt.Println("worker ", i, "started ", job.Name)
		Organizer(job, setting)
	}
}
