# Fofa Viewer (Go)

Go 语言移植版 [wgpsec/fofa_viewer](https://github.com/wgpsec/fofa_viewer)（原版 MIT 许可）。原版为 JavaFX 客户端；本仓库为 Windows 可执行文件，无需安装 Java。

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
wails build -platform windows/amd64
```

产物：`build/bin/FofaViewer.exe`

**运行时**：需要 [Microsoft Edge WebView2 运行时](https://developer.microsoft.com/microsoft-edge/webview2/)（Windows 10/11 通常已预装）。

## 许可

本移植版遵循 MIT 许可；见 [LICENSE](LICENSE)（归功于 Wolf Group Security Team / wgpsec 原版 fofa_viewer）。