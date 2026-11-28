// um-gym-tray shows the UM fitness room head count in the system tray.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"fyne.io/systray"
)

const refreshEvery = 5 * time.Minute

func main() {
	systray.Run(onReady, func() {})
}

func onReady() {
	systray.SetIcon(errorIcon())
	systray.SetTooltip("澳大健身房：載入中…")

	mUsers := systray.AddMenuItem("在場人數：—", "")
	mWait := systray.AddMenuItem("輪候人數：—", "")
	mTeam := systray.AddMenuItem("校隊名額：—", "")
	mTime := systray.AddMenuItem("更新時間：—", "")
	for _, m := range []*systray.MenuItem{mUsers, mWait, mTeam, mTime} {
		m.Disable()
	}
	systray.AddSeparator()
	mRefresh := systray.AddMenuItem("立即刷新", "")
	mOpen := systray.AddMenuItem("打開官方頁面", "")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "")

	client := &http.Client{Timeout: 30 * time.Second}
	update := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		u, err := fetchUsage(ctx, client)
		if err != nil {
			// Keep the last numbers in the menu, but make the failure visible on the icon.
			systray.SetIcon(errorIcon())
			systray.SetTooltip("澳大健身房：更新失敗（" + time.Now().Format("15:04") + "）")
			mTime.SetTitle("更新失敗：" + err.Error())
			return
		}
		systray.SetIcon(usageIcon(u))
		systray.SetTooltip(u.tooltip())
		mUsers.SetTitle(fmt.Sprintf("在場人數：%d / %d", u.Users, u.Cap))
		if u.HasWait {
			mWait.SetTitle(fmt.Sprintf("輪候人數：%d", u.Waiting))
		} else {
			mWait.SetTitle("輪候人數：—")
		}
		if u.HasTeam {
			mTeam.SetTitle(fmt.Sprintf("校隊名額：%d / %d", u.Team, u.TeamCap))
		} else {
			mTeam.SetTitle("校隊名額：—")
		}
		mTime.SetTitle("更新時間：" + u.Time)
	}

	go func() {
		update()
		ticker := time.NewTicker(refreshEvery)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				update()
			case <-mRefresh.ClickedCh:
				update()
			case <-mOpen.ClickedCh:
				openBrowser(pageURL)
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func openBrowser(url string) {
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
		return
	}
	exec.Command("xdg-open", url).Start()
}
