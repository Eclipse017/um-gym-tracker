# um-gym-tracker｜澳大健身房实时人数

把**澳门大学综合体育馆（N8）健身室**的实时人数直接挂在 **Windows 任务栏右下角**，点击即可查看近 30 天热力图与低峰推荐时段；同时提供免安装的**在线网页版**（手机 / Mac 直接打开）。

> **快速入口**
> - **Windows 任务栏托盘版下载**：前往 [Releases 最新版本](https://github.com/Eclipse017/um-gym-tracker/releases/latest) 直接下载 `um-gym-tray.exe`（单文件免安装）
> - **手机 / Mac 在线网页版**：[https://eclipse017.github.io/um-gym-tracker/](https://eclipse017.github.io/um-gym-tracker/)
> - **澳大官方人数页**：[isw.um.edu.mo/cdweb/pages/fitnessRoomUsage](https://isw.um.edu.mo/cdweb/pages/fitnessRoomUsage)

![Windows 任务栏托盘与近 30 天热力图浮窗](docs/media/tray-preview.png)

---

## 核心特性（Windows 托盘版 `um-gym-tray`）

- **任务栏角标实时显数**：免安装、无黑框，每 5 分钟直连澳大公开接口刷新，数字与背景色一眼看清拥挤程度：
  - 绿色（`< 60%`，约 0–17 人）：空闲，直接去练
  - 橙色（`60%–89%`，约 18–26 人）：偏忙，器械可能要等
  - 红色（`≥ 90%`，约 27–30 人）：接近满员 / 排队高峰
  - 灰色 `?`：断网或官方接口超时（恢复联网后自动更新）
- **左键弹出近 30 天热力图浮窗**：展示实时在场人数、轮候人数、校队名额，以及按「星期 × 小时」统计的近 30 天平均人数网格（当前时段带高亮边框）和今天人最少的 3 个推荐时段。
- **右键实用菜单**：快速查看详情读数、点击「立即刷新」、一键「打开官方页面」或「退出」。
- **轻量开源零依赖**：纯 Go 编写编译为单个 Windows 可执行文件（无需安装运行环境、无需登录、不收集任何隐私）。

---

## Windows 快速使用（3 步）

1. 打开 **[Releases 最新版本](https://github.com/Eclipse017/um-gym-tracker/releases/latest)**：
   - 想最省事：直接下载 `um-gym-tray.exe`
   - 想带中文说明备份：下载 `um-gym-tray-v1.0.0-windows-amd64.zip` 并解压
2. 双击运行 `um-gym-tray.exe`，右下角系统托盘就会出现当前健身室人数图标。
   - **提示**：如果系统自动把新图标收进了右下角 `^` 折叠区，按住它拖到任务栏即可常驻显示。
3. **左键**点击图标打开/关闭热力图浮窗，**右键**点击可手动刷新或退出。

<details>
<summary>常见问题（首次运行 SmartScreen 提示 / 设置开机自启 / Mac 与手机怎么用）</summary>

- **Windows 提示“已保护你的电脑”（SmartScreen）怎么办？**
  个人开源工具未购买商业代码签名证书，首次运行可能弹出蓝色提示框。点击「更多信息」→「仍要运行」即可。你也可以查看本仓库全部源码自行编译，或使用 Release 中的 `SHA256SUMS.txt` 校验文件一致性（Release 二进制由 GitHub Actions 自动从本仓库源码构建）。
- **怎么设置开机自动启动？**
  按 `Win + R` 输入 `shell:startup` 回车，把 `um-gym-tray.exe` 的快捷方式拖进打开的「启动」文件夹即可。
- **Mac 或手机能用吗？**
  托盘程序目前仅支持 Windows 64 位（x64）。Mac、iPhone 和 Android 用户可以直接浏览器收藏在线网页版：[https://eclipse017.github.io/um-gym-tracker/](https://eclipse017.github.io/um-gym-tracker/)。

</details>

---

## 在线网页版（手机 / Mac 随时查看）

无需下载任何应用，打开 **[https://eclipse017.github.io/um-gym-tracker/](https://eclipse017.github.io/um-gym-tracker/)** 即可查看：

- 实时在场人数、轮候人数与校队名额
- 当日全天人数走势折线图（07:00–23:00 澳门时间）
- 今天剩余时间按历史平均人数排序的避峰建议时段
- 全周每小时平均人数热力图

![在线网页版预览](docs/media/web-preview.png)

---

## 项目结构与开发者说明

- `tray/`：Windows 系统托盘小程序（Go 实现，无 cgo，直连官方接口获取实时人数，从 `data` 分支拉取 `stats30.json` 显示 30 天统计）。
- `collect.py`：抓取澳大公开接口（健身室、游泳馆），追加 CSV 并生成 `stats30.json`、`latest.json`。
- `.github/workflows/collect.yml`：每 5 分钟在澳门时间 06:00–23:59 自动采集，结果提交到 `data` 分支。
- `index.html` & `.github/workflows/pages.yml`：GitHub Pages 静态前端，直接读取 `data` 分支数据。
- `.github/workflows/release.yml`：推送 `v*` 标签后自动运行 `go vet`、`go test`，交叉编译 Windows 托盘程序并发布 GitHub Release。

### 从源码自行编译 Windows 托盘程序

需要 Go 1.26+（可在 Windows / macOS / Linux 上交叉编译）：

```bash
cd tray
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o um-gym-tray.exe .
```

### 本地运行网页端

```bash
python3 collect.py data
python3 -m http.server 8000
```

---

## 免责声明与开源许可

- 本项目为非官方个人开源工具，仅用于方便校内师生查看健身室拥挤程度，与澳门大学官方无隶属关系。
- 实时人数直接读取澳门大学公开页面接口（`https://isw.um.edu.mo/cdweb/pubapi/usages/fitness-room`），历史统计读取本仓库公开 `data` 分支；不需登录、不上传或采集任何个人数据。
- 开源协议：[MIT License](LICENSE)。
