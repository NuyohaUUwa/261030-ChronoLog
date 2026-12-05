# ChronoLog Windows 本机开发指南

更新：2026-12-05。当前版本 **`v1.2.0`**（`versionCode 3`）。已有 server、web、Android（Capacitor）工程、配置加载器及应用测试。PowerShell 在项目根目录执行以下命令；不连接 N100。

## 首次配置

保留已有本地配置，不覆盖。新环境先复制 config/config.example.yaml、config/prompts.example.yaml 为同目录的 config.local.yaml、prompts.local.yaml。JWT 密钥和管理员初始化密钥在本机随机生成，真实值不提交。普通注册无需管理员密钥；管理员候选邮箱注册必须提供与 ADMIN_SETUP_KEY 相符的密钥。旧账号不会被自动删除或重置。

依赖按锁文件安装：在 web 执行 npm ci，在 server 执行 go mod download。已有 Go、Node.js、Git；Android JDK／SDK 以专门计划为准，日常不要求 Docker、WSL 或 Make。

## 本机运行

终端 A，根目录：

```powershell
$env:CHRONOLOG_CONFIG = Join-Path $PWD 'config/config.local.yaml'
$env:PROMPTS_FILE = Join-Path $PWD 'config/prompts.local.yaml'
$env:DATA_DIR = Join-Path $PWD 'data-dev'
$env:AI_MODE = 'mock'
$env:NOTIFICATION_MODE = 'mock'
$env:GOMAXPROCS = '2'
$env:GOMODCACHE = Join-Path $env:LOCALAPPDATA 'ChronoLog/go-mod'
Set-Location server
go run -tags dev .
```

独立缓存避免本机旧 GOPATH 目录权限问题；限制并发避免页面文件不足。只影响当前终端，无需改全局环境。

终端 B，根目录：

```powershell
Set-Location web
npm run dev
```

访问 http://127.0.0.1:5173，Vite 代理到本机 8080。mock AI 回显原稿、空标签／提醒；以 [fail] 开头可模拟失败。mock 通知不对外推送。需要模拟复杂 AI 协议时使用独立本机服务，不指向 N100 或正式域名。

## 验证与恢复

server 目录运行 go test -count=1 -p 1 -tags dev ./...；web 目录运行 npm run build（包含类型检查）。登录、保存、刷新查看、跨账号隔离、AI 失败保留原稿是核心检查。数据恢复实证运行 powershell -ExecutionPolicy Bypass -File scripts/verify-backup-restore.ps1。手机端不重复整套后端验证。

## Android 签名构建与 MuMu 模拟器调试

工程已接入 Capacitor 8.6.2 + Gradle 9.1.0 + AGP 9.0.1（`compileSdk/targetSdk=36`，兼容 `JAVA_HOME` 指向的 JBR OpenJDK 25.0.4）。WebView Origin 为 `https://localhost`（已与服务端 `allowed_origins` 默认白名单对齐）。

- **日常发包默认仅产出正式签名 Release APK**（不再默认交付实体机 USB 联调 Debug 包）：

```powershell
Set-Location web
npm run android:apk:release
# 产物：web/android/app/build/outputs/apk/release/app-release.apk
```

- **本机调试统一使用 MuMu 模拟器**（如需在 MuMu 模拟器中对接本机 8080 mock Go 服务，仍保留 `android:apk:debug` 脚本供按需编译并通过 `adb reverse` 映射端口）：

```powershell
Set-Location web
npm run android:apk:debug
# 连接 MuMu 模拟器（常见端口 127.0.0.1:16384）并映射端口
adb connect 127.0.0.1:16384
adb reverse tcp:18080 tcp:8080
adb install -r android/app/build/outputs/apk/debug/app-debug.apk
# 调试结束后移除端口映射
adb reverse --remove tcp:18080
```

启动时在接受请求前从 Markdown 重建所有账号索引，包括非空索引的外部修改和删除，再恢复 processing 任务。运行期间外部编辑不会实时监听；管理员可在停止业务写入后调用 POST /api/v1/system/rebuild-index 或重启服务同步。损坏的笔记不会被静默忽略后重建为空。

## 配置补充

Env > YAML > 默认值。ADMIN_SETUP_KEY 对应 auth.admin_setup_key。AI_MODE 和 NOTIFICATION_MODE 仅接受 mock／remote，remote AI 必须提供有效 HTTP(S) base URL 和模型，密钥只留服务端；不得把凭据放入 URL。AI 超时必须大于零。

提示词 temperature 支持 0–2（0 会保留），max_tokens 为 1–16000，默认 0.2／1500；few-shot 按独立参考时间组成 user／assistant 消息。错误不回传上游原文，响应最大 1 MiB，同时最多 4 个真实 AI 请求，繁忙时保留原稿并提示重试。

## 发布

正式部署遵循 [部署与运维](部署与运维.md)。Windows 构建前端并内嵌，交叉编译 linux/amd64，提交源码和发布分支，N100 通过 Git 拉取固定版本。日常禁止随意连接 N100，历史地址与既往授权不是新任务许可。

Android 日常交付仅产出正式签名 Release APK；本机联调统一使用 MuMu 模拟器，不再维护实体机 USB 联调包交付流程。

## 文档同步

配置键及默认值统一见 [技术契约](全栈开发实战手册.md)。工具、环境变量、启动／检查脚本改变时同步本指南；实际验证结果与剩余缺口写 [开发实施状态](开发实施状态.md)。本文操作说明不表示每次整理文档都已运行这些命令。
