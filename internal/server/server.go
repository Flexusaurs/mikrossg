package server

import (
	"log"
	"mikrossg/internal/builder"

	"github.com/fsnotify/fsnotify"
)

func Serve() {
	builder.Build(true)
	go watch()
}

func watch() {
	watcher, _ := fsnotify.NewWatcher()
	watcher.Add("content")
	watcher.Add("themes")

	for {
		select {
		case event, ok := <-watcher.Events:
			builder.Build(true)
			if !ok {
				return
			}
			log.Println("event:", event)
			if event.Has(fsnotify.Write) {
				log.Println("modified file:", event.Name)
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Println("error:", err)
		}
	}
}
