package update

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/Bush2021/mygo-kit"
)

// words are the texts of updates, in the languages of the apps.
type words struct {
	check, checking, latest, failed, download, downloading, ready, restart string
	readyTitle, readyBody, availTitle, availBody, backTitle, backBody      string
	trayRestart, trayDownload                                              string
}

// locale is the language the app shows, which comes from its catalogs.
var locale = mygo.App.Locale

var english = words{
	check:        "Check for updates",
	checking:     "Checking…",
	latest:       "Up to date",
	failed:       "Couldn't check for updates",
	download:     "Download %s",
	downloading:  "Downloading %s… %d%%",
	ready:        "%s downloaded",
	restart:      "Restart to update",
	readyTitle:   "%s %s is ready",
	readyBody:    "Restart %s to update.",
	availTitle:   "%s %s is available",
	availBody:    "The network is metered, so it can be downloaded from About.",
	backTitle:    "%s %s couldn't start",
	backBody:     "The previous version is back until a newer one is released.",
	trayRestart:  "Restart to update to %s",
	trayDownload: "Download %s %s",
}

var chinese = words{
	check:        "检查更新",
	checking:     "正在检查…",
	latest:       "已是最新版本",
	failed:       "无法检查更新",
	download:     "下载 %s",
	downloading:  "正在下载 %s… %d%%",
	ready:        "已下载 %s",
	restart:      "重启以完成更新",
	readyTitle:   "%s %s 已下载",
	readyBody:    "重启 %s 即可完成更新。",
	availTitle:   "%s %s 已发布",
	availBody:    "当前网络按流量计费，可在“关于”中下载。",
	backTitle:    "%s %s 无法启动",
	backBody:     "已恢复到之前的版本，有更新的版本时会再次更新。",
	trayRestart:  "重启并更新到 %s",
	trayDownload: "下载 %s %s",
}

// text is the words of the language the app shows. A binding that calls
// it follows the language.
func text() words {
	if strings.HasPrefix(locale(), "zh") {
		return chinese
	}
	return english
}

// Control is what goes beside the version in About: the check, its
// progress, and the restart into the new version. A build that cannot
// update itself shows nothing.
func Control(u *Updater) {
	if !u.Enabled() {
		return
	}
	st := ui.NewSignal(u.Status())
	c := ui.Current()
	ui.OnCleanup(u.Watch(func(x Status) { c.Post(func() { st.Set(x) }) }))
	ui.DynamicOn(st.Get, func(x Status) {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			w := text()
			check := func(note string) {
				if note != "" {
					kit.Muted(note).Selectable()
				}
				ui.Button(w.check).Key("check-updates").OnClick(u.Check)
			}
			switch x.Phase {
			case Idle:
				check("")
			case Checking:
				kit.Muted(w.checking)
			case Latest:
				check(w.latest)
			case Failed:
				check(w.failed)
			case Available:
				ui.Button(fmt.Sprintf(w.download, x.Version)).Key("download-update").OnClick(u.Download)
			case Downloading:
				kit.Figure(kit.Muted(fmt.Sprintf(w.downloading, x.Version, int(x.Progress*100))))
			case Ready:
				kit.Muted(fmt.Sprintf(w.ready, x.Version))
				ui.PrimaryButton(w.restart).Key("restart-update").OnClick(u.Restart)
			}
		})
	})
}

// Message is the toast or notification that tells of version, for the
// app named app.
func (u *Updater) Message(app, version string) (title, body string) {
	w := text()
	u.mu.Lock()
	phase, back := u.status.Phase, u.back
	u.mu.Unlock()
	switch {
	case version == back:
		return fmt.Sprintf(w.backTitle, app, version), w.backBody
	case phase == Available:
		return fmt.Sprintf(w.availTitle, app, version), w.availBody
	}
	return fmt.Sprintf(w.readyTitle, app, version), fmt.Sprintf(w.readyBody, app)
}

// TrayItem is the label of the tray menu's update item for st, and the
// action of a click on it; "" when the menu has none.
func (u *Updater) TrayItem(app string, st Status) (label string, click func()) {
	w := text()
	switch st.Phase {
	case Ready:
		return fmt.Sprintf(w.trayRestart, st.Version), u.Restart
	case Available:
		return fmt.Sprintf(w.trayDownload, app, st.Version), u.Download
	}
	return "", nil
}
