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

const statsEvery = 30 * time.Minute

func main() {
	startPopup()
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

	systray.SetOnTapped(togglePopup)

	client := &http.Client{Timeout: 30 * time.Second}
	updateStats := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s, err := fetchStats(ctx, client)
		current.Lock()
		if err == nil {
			current.Stats, current.StatsErr = s, false
		} else if current.Stats == nil {
			current.StatsErr = true
		}
		current.Unlock()
		refreshPopup()
	}
	update := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		u, err := fetchUsage(ctx, client)
		if err != nil {
			// Keep the last numbers in the menu, but make the failure visible on the icon.
			systray.SetIcon(errorIcon())
			at := macauClock(time.Now())
			systray.SetTooltip("澳大健身房：更新失敗（" + at + "）")
			mTime.SetTitle("更新失敗：" + at)
			current.Lock()
			current.FailAt = at
			current.Unlock()
			refreshPopup()
			return
		}
		current.Lock()
		current.Usage, current.HasUsage, current.FailAt = u, true, ""
		current.Unlock()
		refreshPopup()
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
		for {
			updateStats()
			time.Sleep(statsEvery)
		}
	}()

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
				go updateStats()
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
