package services

import (
	"aoi/utils"
	"fmt"

	"github.com/fsnotify/fsnotify"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Watcher struct {
	watcher *fsnotify.Watcher
	app     *application.App
}

func NewWatcher() *Watcher {
	fmt.Println("attach watcher")
	return &Watcher{}
}

func (w *Watcher) OnStartup(app *application.App) {
	fmt.Println("on startup")
	w.app = app
}

func (w *Watcher) Start(target string) error {
	fmt.Println("start watching", target)
	existed := utils.FolderExists(target)
	if !existed {
		return fmt.Errorf("folder %s does not exist", target)
	}
	fmt.Printf("folder exists %s\n", target)

	return nil
}
