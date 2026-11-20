# Android 本机开发计划

更新：2026-11-20。按照最新规划，Android 移动端开发处于 **阶段三**；本文维护移动端原生适配范围与实际操作步骤；状态统一在 [进度表](开发实施状态.md)。核心闭环（A01–A03）及候选增强（A-E01–A-E04，提交 `59fe61f` / `8818401` / `5ae715e`）均已完成编码、双 APK 签名构建及真机 USB 闭环实测（Vivo V2509A / `10AFA40H2B002QN`，Debug APK 对接本机隔离 mock 后端）；`app-release.apk` 对接正式服的实装验证待本轮修订部署 N100 后按需执行。

## 首包与后续边界

首包为带调试签名的 Debug APK，能安装、启动、注册／登录、保存和查看笔记。依赖 Windows 本机 Go 服务，AI／通知用 mock，交付说明必须写清。只做一次可用设备的安装、启动和核心流程检查；无设备时先交构建产物并注明未实测，不反复要求连接手机。

Release 签名、多机型、长时间稳定性、后台通知、深链、离线缓存和完整升级验证不阻塞首包。收到反馈后再安排，不能因文档列有完整目标而扩大首包验收。

## 环境准备（A01·已全部就绪）

2026-11-13 本机实测检查结果（A01 准出完成）：
- **Android Studio**：已安装，路径 `D:\Applications\Android Studio`（版本 2026.2.2，Build AI-262.10968.63.2622.16730706，代号 Rabbit 2）。
- **Java 运行环境**：复用 Android Studio 内置 JBR（`D:\Applications\Android Studio\jbr`），实测为 OpenJDK 25.0.4 64-Bit；用户级环境变量 `JAVA_HOME` 已正确指向该目录（注意 `PATH` 中可能优先存在旧 JDK 11，Gradle 会按 `JAVA_HOME` 使用 JBR 25）。
- **Android SDK 根目录**：位于 `D:\Applications\Android\Sdk`；用户级环境变量 `ANDROID_HOME` 已正确配置。
- **SDK 平台（Platforms）**：已就绪 `platforms/android-34`、`platforms/android-35`、`platforms/android-36`（Gradle 首次构建按已接受协议自动补齐）及 `platforms/android-37.0`。
- **构建工具（Build-Tools）**：已下载就绪 `build-tools/36.0.0` 及 `37.0.0`。
- **命令行工具（Cmdline-Tools）**：已安装 `cmdline-tools/latest`（包含 sdkmanager 1.1.16919734 及 avdmanager 等）。
- **ADB 与 Platform-Tools**：`platform-tools` 已就绪（版本 37.0.1，ADB 1.0.41），`adb.exe` 已在用户 PATH 中直接可用。
- **官方协议（Licenses）**：已包含 `licenses/android-sdk-license`，构建协议授权已就绪。
- **真机连接状态**：实测检测到一台已授权 USB 设备 `10AFA40H2B002QN`（型号 Vivo V2509A / PD2509），真机环境已就绪。

项目终端环境变量核验命令（日常直接可用）：

```powershell
# 验证 Java (JBR 25)
java -version
# 验证 ADB 与真机识别
adb version
adb devices -l
# 验证 Android CLI
& "$env:ANDROID_HOME\cmdline-tools\latest\bin\sdkmanager.bat" --version
```

工具链与环境底座已 100% 具备，即刻推进 **A02：Capacitor 与 Android 工程建立**。保留默认 GRADLE_USER_HOME 以复用本地 Gradle 缓存。在后续初始化 Android 工程后，`local.properties` 写入 `sdk.dir=D:/Applications/Android/Sdk`（该文件已在 .gitignore 中，不提交 Git）。

## 工程接入（A02·已完成）

2026-11-18 已完成工程接入并锁定依赖：
- **Capacitor 锁定版本**：`@capacitor/core@8.6.2`、`@capacitor/android@8.6.2`、`@capacitor/cli@8.6.2`（`--save-exact` 锁定）。
- **配置与工程**：`web/capacitor.config.ts` 配置 `appId: 'space.uufang.chronolog'`、`appName: 'ChronoLog'`、`webDir: 'dist'`、`server.androidScheme: 'https'`，未配置 `server.url`（页面完全由 APK 内嵌 `dist` 资源提供）。`web/android/local.properties` 指向 `D:/Applications/Android/Sdk`（不提交 Git）。
- **Gradle 与 SDK 适配**：升级 Wrapper 至 `gradle-9.1.0-bin.zip` 并配合 `com.android.tools.build:gradle:9.0.1`（兼容 JBR 25，`compileSdk=36` / `targetSdk=36` / `minSdk=24`，`gradle.properties` 设置 `android.newDsl=false` 兼容 Capacitor 8 子模块）。
- **API、网络安全与 CORS**：Web 运行时默认保持 `/api/v1`；Android 原生（`Capacitor.isNativePlatform()`）优先读取 `VITE_API_BASE_URL`，Debug 未配置时默认 `http://127.0.0.1:18080/api/v1`（经 `adb reverse` 映射至 Windows 8080），Release 模式未配置则拒绝回退（绝不回退 N100/正式域名）。`web/android/app/src/debug/` 配置专属 `network_security_config.xml` 仅放行 `127.0.0.1`/`localhost` 明文，Release 默认全 HTTPS。服务端 `allowed_origins` 与 `config/config.example.yaml` 已对齐放行 `https://localhost`、`http://localhost`、`capacitor://localhost` 并拒绝白名单外 Origin。
- **断连明确提示（PT-03）**：`web/src/api/client.ts` 统一识别无响应/断网/超时错误并提示“无法连接到服务端，请检查本机服务与 USB 端口映射或网络连接”，覆盖登录页、笔记流、快录提交与编辑场景；401 失效跳转改用 Vue Router `router.replace('/login')`。

## 构建和最少检查（A03·已完成）

以下为 2026-11-18 实测通过的构建与真机联调命令（PowerShell 从项目根目录开始，先按 [Windows 指南](Windows本机开发指南.md) 启动本机 8080 mock Go 服务）：

```powershell
Set-Location web
npm ci
npm run build
npm run android:sync:debug
Set-Location android
.\gradlew.bat assembleDebug --no-daemon
$adb = Join-Path $env:ANDROID_HOME 'platform-tools/adb.exe'
& $adb devices -l
# 仅有一台已授权设备时执行；多设备必须增加 -s 指定设备
& $adb reverse tcp:18080 tcp:8080
& $adb install -r app/build/outputs/apk/debug/app-debug.apk
# 完成设备检查后移除映射
& $adb reverse --remove tcp:18080
```

2026-11-18 真机实测（`10AFA40H2B002QN` / Vivo V2509A / Android 16）：已验证冷启动、注册/登录、快录保存、刷新查看、401 跳转及断开 `adb reverse` 后三处明确断连提示，随后已清理端口映射与临时服务。

## 候选增强（A-E01 ~ A-E04·已完成编码、双包构建签名与离线模拟核验）

2026-11-20 已落地 A-E01 ~ A-E04（提交 `59fe61f` / 复审修复 `8818401`），版本升级至 `versionCode=2`、`versionName="1.1.0"`：
- **A-E01（离线缓存与安全草稿箱）**：`web/src/utils/offlineCache.ts` 按账号邮箱隔离缓存与离线草稿队列；登出保留本地未发草稿并在同账号重登恢复；断网无筛选首页保留 PT-03 提示并加载只读缓存；快录防丢暂存与一键同步上云（完整保留 `mood` / `unlock_at`）。
- **A-E02（原生状态栏与悬浮 FAB）**：`MainActivity.ChronoLogNativeBridge.setStatusBarTheme` 与 `theme.ts` 联动切换三套主题状态栏/导航栏底色及亮暗图标（兼容 API 24~36），配合 `env(safe-area-inset-*)` 与移动端右下角悬浮快录 FAB。
- **A-E03（原生通知栏与深链直达）**：`AndroidManifest.xml` 声明 `POST_NOTIFICATIONS` 与 `chronolog://note` / `https://chronolog.uufang.space` 深链；`MainActivity.java` 创建 `chronolog_reminders` 渠道、安全转义 `evaluateJavascript` 派发 `chronolog:deeplink`（含冷启动缓存消费与 `onNewIntent` 热启动）、使用 `PendingIntent.FLAG_IMMUTABLE`。
- **A-E04（Release 签名与环境隔离）**：`web/.env.android-release.example` 为模板，本机 `.env.android-release`、`keystore.properties`、`*.jks` 严格忽略不入库；`web/package.json` 提供独立分步构建命令，确保 Debug 与 Release 不混用同一 `assets/public`：

```powershell
# 在 web/ 目录执行环境隔离的 APK 独立构建（Windows 环境下使用 gradlew.bat）
Set-Location web
npm run android:apk:debug    # 内嵌 http://127.0.0.1:18080/api/v1 -> app-debug.apk
npm run android:apk:release  # 内嵌 https://chronolog.uufang.space/api/v1 -> app-release.apk
npm run build:android:apks   # 依次分步构建 Debug 与 Release 双包
```

2026-11-20 真机实测（`10AFA40H2B002QN` / Vivo V2509A / `app-debug.apk` 4,535,663 B）：已在隔离本机 mock 后端（`127.0.0.1:18098` 经 `adb reverse tcp:18080 tcp:18098`）完整跑通冷启动、`ChronoLogNative` 桥接注册、账号注册与 `chronolog_cache_v2_` 双维缓存、`aurora`/`midnight` 原生状态栏底色与亮暗图标联动、断连 `PT-03` + 只读缓存 + 离线草稿箱保存与恢复联网一键同步、`chronolog_reminders` 原生通知栏弹出及 `chronolog://note?note_id=...` 冷/热启动深链直达（0 未捕获 JS 异常，测试后已清理端口映射与临时后端；详见 [增强功能评审与测试记录](增强功能评审与测试记录.md)）。`app-release.apk` 对接线上 N100 的实装测试待本轮修订上线后按需补验。

环境变化时更新实际版本和路径；工程建立后将规划命令核实为真实命令；交付时同步进度表与验证记录。不要再维护第二份勾选进度清单。
