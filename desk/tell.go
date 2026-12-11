package desk

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Tell says what happened out of the user's sight: in a toast when win is
// in front, where a notification would cover the window, and in a
// notification otherwise. id names the notification, so that a newer one
// replaces it.
func Tell(win *mygo.Window, id, title, body string) {
	if win != nil && win.IsVisible() && !win.IsMinimized() && win.IsFocused() {
		win.Update(func() { ui.Current().AddToast(ui.Toast{ID: id, Title: title, Description: body}) })
		return
	}
	n := mygo.NewNotification(mygo.NotificationOptions{ID: id, Title: title, Body: body})
	// macOS asks the user the first time, and Show waits.
	go func() {
		if err := n.Show(); err != nil {
			log.Printf("notification: %v", err)
		}
	}()
}
