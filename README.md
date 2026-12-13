# um-gym-tracker

澳門大學綜合體育館健身室實時人數與歷史趨勢。

- `collect.py`：抓取官方公開接口（健身室、游泳館），追加到 CSV。
- `.github/workflows/collect.yml`：每 5 分鐘運行一次，數據提交到 `data` 分支。
- `index.html`：GitHub Pages 靜態頁面，從 `data` 分支讀取 CSV。

本地運行：

```
python3 collect.py data
python3 -m http.server 8000
```

## Windows 托盤小程序

`tray/` 是一個 Windows 系統托盤程序：圖標顯示健身室在場人數（綠 / 橙 / 紅表示擁擠程度），
懸停或右鍵可看輪候人數、校隊名額和更新時間，每 5 分鐘刷新一次。即時人數直接請求官方公開接口。

左鍵點擊圖標彈出浮窗：即時人數，加上近 30 天按星期 × 小時的平均人數和當天人較少的時段。
這部分歷史統計讀取本倉庫 `data` 分支的 `stats30.json`（由 `collect.py` 生成）；讀不到時浮窗仍顯示即時人數。

編譯（任意系統上，需要 Go）：

```
cd tray
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o um-gym-tray.exe .
```

雙擊 `um-gym-tray.exe` 運行。
