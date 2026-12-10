# Fofa Viewer (Go)

基于 **[WgpSec / fofa_viewer](https://github.com/wgpsec/fofa_viewer)**（JavaFX，MIT）的 **Go + Wails v2** 移植与功能增强，面向 **Windows 单文件**运行，无需安装 Java。

> **说明**：本项目为社区爱好者维护的 **非官方** 客户端，与 FOFA、WgpSec 无隶属或授权关系。功能与交互尽量对齐原版 FOFA Viewer，并做独立发行与说明。

## 与上游（WgpSec）的关系

| 项目 | 说明 |
|------|------|
| 上游 | [wgpsec/fofa_viewer](https://github.com/wgpsec/fofa_viewer) — *A simple FOFA client written in JavaFX. Made by WgpSec* |
| 许可 | 沿用 MIT，保留原版权与许可正文（见 [LICENSE](LICENSE)） |
| 本仓库 | 使用 Go 重写 UI 与运行时；`config.properties`、`rules.db` 等行为与 Java 版尽量兼容 |

## 相对原版的主要改动

- **技术栈**：Wails v2 + WebView2，产物为 `FofaViewer.exe`
- **界面**：中文 UI；窗口标题等为独立品牌（不含 WgpSec 商标）
- **双引擎根域采集**：同一批根域依次走 **FOFA**（`domain=`）与 **Quake**（`domain:`），各自 API、归一化去重、一张表（`来源` 列）；可选 FOFA 深度扩展、导出分卷（>1 万条）
- **其它**：多标签、去重、导出 xlsx、证书/Favicon 工具、项目与规则库等（对齐或贴近 Java 版能力）

## 配置

将 `config.properties` 放在与 `FofaViewer.exe` 同一目录。键名与 Java 版兼容：

- `email`、`key`、`api`、`maxSize`（亦支持 `max_size`）
- 代理：`proxy_status`、`proxy_type`、`proxy_ip`、`proxy_port`、`proxy_user`、`proxy_password`
- `check_status`：滚动加载后是否查询剩余 API 用量

可参考 `config-example.properties`。

首次运行会在同目录创建 `rules.db`（查询语法规则，与 Java 版默认规则一致）。

## 构建（Windows amd64）

```bash
wails generate module
cp -r frontend/wailsjs frontend/dist/
wails build -platform windows/amd64
```

产物：`build/bin/FofaViewer.exe`

**运行时**：需要 [Microsoft Edge WebView2 运行时](https://developer.microsoft.com/microsoft-edge/webview2/)（Windows 10/11 通常已预装）。

## 致谢

感谢 [WgpSec](https://github.com/wgpsec) 开源 [fofa_viewer](https://github.com/wgpsec/fofa_viewer) 及维护者社区；本仓库在其基础上进行 Go 移植与二次开发。

## 许可

分发与修改时请保留 [LICENSE](LICENSE) 中的 WgpSec 版权声明与 MIT 许可正文。