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
