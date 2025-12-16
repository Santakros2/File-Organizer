package main

import (
	"github.com/Santakros2/folder-organizer/internal/config"
	"github.com/Santakros2/folder-organizer/internal/organizer"
	"github.com/Santakros2/folder-organizer/internal/watcher"
)

func main() {

	jobs := make(chan watcher.Job, 10)

	config, _ := config.LoadConfig()
	if config.Settings.WatchMode {
		go watcher.Watcher("", jobs)
	}

	organizer.StartWorker(config, jobs)
}
