# ChronoLog Stage 1 Server Enhancements & Insights Verification Script
# Covers: S-E01 (Multi-channel & Timezone), Time Capsule (unlock_at), Mood, Hierarchical Tags,
#         S-E02 (AI Quota & Account Disable/Enable), S-E03 (FileWatcher), S-E04 (Docker Setup),
#         Heatmap / Serendipity / Insights APIs.
param(
    [int]$Port = 18091
)

$ErrorActionPreference = "Stop"

$RepoRoot = Split-Path -Parent $PSScriptRoot
$ServerDir = Join-Path $RepoRoot "server"
$ListenAddr = "127.0.0.1:$Port"
$BaseUrl = "http://$ListenAddr/api/v1"

$TempRoot = Join-Path ([System.IO.Path]::GetTempPath()) ("chronolog-verify-" + [Guid]::NewGuid().ToString("N").Substring(0, 8))
$TempDataDir = Join-Path $TempRoot "data"
$TempExe = Join-Path $TempRoot "chronolog-verify-dev.exe"
$StdoutLog = Join-Path $TempRoot "server-stdout.log"
$StderrLog = Join-Path $TempRoot "server-stderr.log"

$EnvBackup = @{}
$ManagedEnvVars = @(
    "HTTP_ADDR",
    "CHRONOLOG_CONFIG",
    "PROMPTS_FILE",
    "DATA_DIR",
    "JWT_SECRET",
    "ADMIN_SETUP_KEY",
    "ADMIN_EMAILS",
    "AI_MODE",
    "NOTIFICATION_MODE",
    "GOMAXPROCS",
    "GOMODCACHE"
)
foreach ($name in $ManagedEnvVars) {
    $EnvBackup[$name] = [Environment]::GetEnvironmentVariable($name, "Process")
}

function Assert-True([bool]$Condition, [string]$Message) {
    if (-not $Condition) {
        throw "ASSERTION FAILED: $Message"
    }
}

function Invoke-Api {
    param(
        [string]$Method,
        [string]$Path,
        [string]$Token = "",
        [object]$Body = $null
    )

    $uri = "$BaseUrl$Path"
    $headers = @{}
    if (-not [string]::IsNullOrEmpty($Token)) {
        $headers["Authorization"] = "Bearer $Token"
    }

    $params = @{
        Method          = $Method
        Uri             = $uri
        Headers         = $headers
        UseBasicParsing = $true
        TimeoutSec      = 15
    }

    if ($null -ne $Body) {
        $json = if ($Body -is [string]) { $Body } else { $Body | ConvertTo-Json -Depth 10 -Compress }
        $params["Body"] = [System.Text.Encoding]::UTF8.GetBytes($json)
        $params["ContentType"] = "application/json; charset=utf-8"
    }

    try {
        $resp = Invoke-WebRequest @params
        $raw = $resp.Content
        $parsed = $null
        if (-not [string]::IsNullOrWhiteSpace($raw)) {
            try { $parsed = $raw | ConvertFrom-Json } catch { $parsed = $null }
        }
        return @{
            StatusCode = [int]$resp.StatusCode
            Raw        = $raw
            Data       = $parsed
        }
    } catch {
        $statusCode = 0
        $raw = ""
        $ex = $_.Exception
        if ($null -ne $ex.Response) {
            try { $statusCode = [int]$ex.Response.StatusCode } catch {}
            try {
                $stream = $ex.Response.GetResponseStream()
                if ($null -ne $stream) {
                    $reader = New-Object System.IO.StreamReader($stream, [System.Text.Encoding]::UTF8)
                    $raw = $reader.ReadToEnd()
                    $reader.Dispose()
                }
            } catch {}
        }
        if ([string]::IsNullOrWhiteSpace($raw) -and $null -ne $_.ErrorDetails) {
            $raw = $_.ErrorDetails.Message
        }
        if ($statusCode -eq 0) {
            throw "HTTP request failed ($Method $Path): $($ex.Message)"
        }
        $parsed = $null
        if (-not [string]::IsNullOrWhiteSpace($raw)) {
            try { $parsed = $raw | ConvertFrom-Json } catch { $parsed = $null }
        }
        return @{
            StatusCode = $statusCode
            Raw        = $raw
            Data       = $parsed
        }
    }
}

function Wait-NoteSettled {
    param(
        [string]$Token,
        [string]$NoteId,
        [int]$TimeoutSec = 10
    )
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        $res = Invoke-Api -Method "GET" -Path "/notes/$NoteId" -Token $Token
        if ($res.StatusCode -eq 200 -and $null -ne $res.Data -and $res.Data.processing_status -ne "processing") {
            return $res.Data
        }
        Start-Sleep -Milliseconds 150
    }
    throw "Timed out waiting for note $NoteId to finish processing"
}

$ServerProc = $null
$Results = New-Object System.Collections.Generic.List[object]

function Record-Step([string]$Id, [string]$Detail) {
    $Results.Add([PSCustomObject]@{ Case = $Id; Status = "PASS"; Detail = $Detail })
    Write-Host "  [PASS] $Id - $Detail" -ForegroundColor Green
}

try {
    Write-Host ">>> Preparing isolated test environment at $TempRoot ..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force -Path $TempDataDir | Out-Null

    $randSecret = ([Guid]::NewGuid().ToString("N") + [Guid]::NewGuid().ToString("N")).Substring(0, 48)
    $env:HTTP_ADDR = $ListenAddr
    $env:CHRONOLOG_CONFIG = Join-Path $RepoRoot "config/config.example.yaml"
    $env:PROMPTS_FILE = Join-Path $RepoRoot "config/prompts.example.yaml"
    $env:DATA_DIR = $TempDataDir
    $env:JWT_SECRET = $randSecret
    $env:ADMIN_SETUP_KEY = "verify-admin-key"
    $env:ADMIN_EMAILS = "434322037@qq.com,admin-test@chronolog.local"
    $env:AI_MODE = "mock"
    $env:NOTIFICATION_MODE = "mock"
    $env:GOMAXPROCS = "2"
    $env:GOMODCACHE = Join-Path $env:LOCALAPPDATA "ChronoLog/go-mod"

    Write-Host ">>> Building isolated dev test server (-tags dev)..." -ForegroundColor Cyan
    Push-Location $ServerDir
    try {
        & go build -tags dev -o $TempExe .
        Assert-True ($LASTEXITCODE -eq 0) "go build -tags dev failed"
    } finally {
        Pop-Location
    }

    Write-Host ">>> Starting isolated test server on http://$ListenAddr ..." -ForegroundColor Cyan
    $ServerProc = Start-Process -FilePath $TempExe -WorkingDirectory $ServerDir -RedirectStandardOutput $StdoutLog -RedirectStandardError $StderrLog -PassThru -WindowStyle Hidden

    $healthy = $false
    $healthDeadline = (Get-Date).AddSeconds(15)
    while ((Get-Date) -lt $healthDeadline) {
        if ($ServerProc.HasExited) {
            $errText = if (Test-Path $StderrLog) { Get-Content -Raw $StderrLog } else { "" }
            throw "Test server exited prematurely with code $($ServerProc.ExitCode): $errText"
        }
        try {
            $h = Invoke-Api -Method "GET" -Path "/health"
            if ($h.StatusCode -eq 200 -and $h.Data.status -eq "ok") {
                $healthy = $true
                break
            }
        } catch {}
        Start-Sleep -Milliseconds 250
    }
    Assert-True $healthy "Test server healthcheck did not become ready within 15s"
    Record-Step "BOOT" "Isolated dev server listening on $ListenAddr (mock AI & mock notifications)"

    # 1. Account registration (normal user + admin with security gate)
    $userEmail = "test-enhance@chronolog.local"
    $userPass = "EnhancePass123!"
    $adminEmail = "admin-test@chronolog.local"
    $adminPass = "AdminEnhance123!"

    $regUser = Invoke-Api -Method "POST" -Path "/auth/register" -Body @{ email = $userEmail; password = $userPass }
    Assert-True ($regUser.StatusCode -eq 200) "Register test-enhance failed: $($regUser.StatusCode) $($regUser.Raw)"
    Assert-True (-not $regUser.Data.is_admin) "test-enhance must not be admin"
    Assert-True ($regUser.Data.notify_channel -eq "bark") "default notify_channel expected bark"
    Assert-True ($regUser.Data.notify_channel_mode -eq "inherit") "default notify_channel_mode expected inherit"
    Assert-True ($regUser.Data.default_notify_channel -eq "bark") "default_notify_channel expected bark"
    Assert-True ($regUser.Data.timezone -eq "Asia/Shanghai") "default timezone expected Asia/Shanghai"
    Assert-True ($regUser.Data.daily_ai_quota -eq 50) "default daily_ai_quota expected 50"
    $userToken = $regUser.Data.token

    # Negative check: admin email without admin_key must be rejected 403
    $regAdminNoKey = Invoke-Api -Method "POST" -Path "/auth/register" -Body @{ email = $adminEmail; password = $adminPass }
    Assert-True ($regAdminNoKey.StatusCode -eq 403 -and $regAdminNoKey.Data.error.code -eq "ADMIN_KEY_REQUIRED") "Admin register without key should return 403 ADMIN_KEY_REQUIRED"

    $regAdmin = Invoke-Api -Method "POST" -Path "/auth/register" -Body @{ email = $adminEmail; password = $adminPass; admin_key = "verify-admin-key" }
    Assert-True ($regAdmin.StatusCode -eq 200 -and $regAdmin.Data.is_admin) "Register admin-test failed: $($regAdmin.StatusCode) $($regAdmin.Raw)"
    $adminToken = $regAdmin.Data.token
    Record-Step "AUTH" "Registered test-enhance & admin-test; verified ADMIN_KEY_REQUIRED guard"

    # 2. S-E02: AI quota deduction (quota=1), overflow protection, disable & re-enable
    $nonAdminUsers = Invoke-Api -Method "GET" -Path "/system/users" -Token $userToken
    Assert-True ($nonAdminUsers.StatusCode -eq 403) "Non-admin GET /system/users should return 403"

    $listUsers1 = Invoke-Api -Method "GET" -Path "/system/users" -Token $adminToken
    Assert-True ($listUsers1.StatusCode -eq 200 -and $listUsers1.Data.total -ge 2) "Admin GET /system/users failed"

    $setQuota1 = Invoke-Api -Method "PUT" -Path "/system/users/quota" -Token $adminToken -Body @{
        email          = $userEmail
        daily_ai_quota = 1
        is_disabled    = $false
    }
    Assert-True ($setQuota1.StatusCode -eq 200 -and $setQuota1.Data.daily_ai_quota -eq 1) "Set daily_ai_quota=1 failed: $($setQuota1.Raw)"

    $qNote1Create = Invoke-Api -Method "POST" -Path "/notes" -Token $userToken -Body @{ raw_content = "Quota test note 1 (should succeed)" }
    Assert-True ($qNote1Create.StatusCode -eq 202) "Create quota note 1 failed"
    $qNote1 = Wait-NoteSettled -Token $userToken -NoteId $qNote1Create.Data.id
    Assert-True ($qNote1.processing_status -eq "ready") "Quota note 1 expected ready, got $($qNote1.processing_status) ($($qNote1.failure_reason))"

    $qNote2Create = Invoke-Api -Method "POST" -Path "/notes" -Token $userToken -Body @{ raw_content = "Quota test note 2 (raw must stay safe on quota limit)" }
    Assert-True ($qNote2Create.StatusCode -eq 202) "Create quota note 2 failed"
    $qNote2 = Wait-NoteSettled -Token $userToken -NoteId $qNote2Create.Data.id
    Assert-True ($qNote2.processing_status -eq "failed") "Quota note 2 expected failed when exceeding quota=1, got $($qNote2.processing_status)"
    Assert-True ($qNote2.raw_content -eq "Quota test note 2 (raw must stay safe on quota limit)") "Quota note 2 raw_content must be preserved"
    $quotaWord = ([string][char]0x914D + [char]0x989D) # 配额
    Assert-True ($qNote2.failure_reason -like "*$quotaWord*") "Quota note 2 failure_reason should mention quota: $($qNote2.failure_reason)"

    # Disable user -> verify login and /auth/me return 403 ACCOUNT_DISABLED
    $disableRes = Invoke-Api -Method "PUT" -Path "/system/users/quota" -Token $adminToken -Body @{
        email       = $userEmail
        is_disabled = $true
    }
    Assert-True ($disableRes.StatusCode -eq 200 -and $disableRes.Data.is_disabled -eq $true) "Disable account failed"

    $disabledLogin = Invoke-Api -Method "POST" -Path "/auth/login" -Body @{ email = $userEmail; password = $userPass }
    Assert-True ($disabledLogin.StatusCode -eq 403 -and $disabledLogin.Data.error.code -eq "ACCOUNT_DISABLED") "Disabled login expected 403 ACCOUNT_DISABLED, got $($disabledLogin.StatusCode) $($disabledLogin.Raw)"

    $disabledMe = Invoke-Api -Method "GET" -Path "/auth/me" -Token $userToken
    Assert-True ($disabledMe.StatusCode -eq 403 -and $disabledMe.Data.error.code -eq "ACCOUNT_DISABLED") "Disabled /auth/me expected 403 ACCOUNT_DISABLED, got $($disabledMe.StatusCode)"

    # Re-enable user and restore quota=50 -> verify login works again
    $enableRes = Invoke-Api -Method "PUT" -Path "/system/users/quota" -Token $adminToken -Body @{
        email          = $userEmail
        daily_ai_quota = 50
        is_disabled    = $false
    }
    Assert-True ($enableRes.StatusCode -eq 200 -and $enableRes.Data.is_disabled -eq $false -and $enableRes.Data.daily_ai_quota -eq 50) "Restore account failed"

    $reLogin = Invoke-Api -Method "POST" -Path "/auth/login" -Body @{ email = $userEmail; password = $userPass }
    Assert-True ($reLogin.StatusCode -eq 200 -and -not [string]::IsNullOrEmpty($reLogin.Data.token)) "Login after re-enable failed: $($reLogin.StatusCode)"
    $userToken = $reLogin.Data.token

    # Clean up the 2 quota test notes so subsequent heatmap/serendipity/insights assertions stay deterministic
    Assert-True ((Invoke-Api -Method "DELETE" -Path "/notes/$($qNote1.id)" -Token $userToken).StatusCode -eq 200) "Delete quota note 1 failed"
    Assert-True ((Invoke-Api -Method "DELETE" -Path "/notes/$($qNote2.id)" -Token $userToken).StatusCode -eq 200) "Delete quota note 2 failed"
    Record-Step "S-E02" "Verified /system/users, quota=1 enforcement + raw preservation, 403 ACCOUNT_DISABLED & restore"

    # 3. S-E01: Multi-channel settings (webhook/email/bark/ntfy), SSRF guard, notify_channel_mode, timezone toggle, and test-notify
    $badTz = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ timezone = "Invalid/Timezone" }
    Assert-True ($badTz.StatusCode -eq 400) "Invalid timezone should return 400"
    $badHook = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ webhook_url = "ftp://invalid.example/hook" }
    Assert-True ($badHook.StatusCode -eq 400) "Non-HTTP(S) webhook_url should return 400"
    $badHookHost = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ webhook_url = "http://:8080/hook" }
    Assert-True ($badHookHost.StatusCode -eq 400) "Empty-host webhook_url should return 400"
    $badHookUser = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ webhook_url = "http://user:pass@example.com/hook" }
    Assert-True ($badHookUser.StatusCode -eq 400) "Credential-embedded webhook_url should return 400"
    $badCh = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ notify_channel = "sms" }
    Assert-True ($badCh.StatusCode -eq 400) "Unsupported notify_channel should return 400"

    # SSRF block checks on settings save and test-notify
    $ssrfTargets = @(
        "http://127.0.0.1:8080/hook",
        "http://169.254.169.254/latest/meta-data/",
        "http://10.0.0.1/hook",
        "http://[::1]:8080/hook",
        "http://localhost:8080/hook",
        "https://hooks.verify.local/hook"
    )
    foreach ($ssrfUrl in $ssrfTargets) {
        $ssrfSet = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ webhook_url = $ssrfUrl }
        Assert-True ($ssrfSet.StatusCode -eq 400) "SSRF target '$ssrfUrl' must be rejected (400) on PUT /auth/settings, got $($ssrfSet.StatusCode)"
        $ssrfTest = Invoke-Api -Method "POST" -Path "/auth/settings/test-notify" -Token $userToken -Body @{ notify_channel = "webhook"; webhook_url = $ssrfUrl }
        Assert-True ($ssrfTest.StatusCode -eq 400) "SSRF target '$ssrfUrl' must be rejected (400) on test-notify, got $($ssrfTest.StatusCode)"
    }

    # Channel 1: webhook + timezone Asia/Tokyo
    $setWebhook = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{
        notify_channel = "webhook"
        webhook_url    = "https://hooks.example.com/endpoint?token=canary_webhook_secret_xyz"
        timezone       = "Asia/Tokyo"
    }
    Assert-True ($setWebhook.StatusCode -eq 200 -and $setWebhook.Data.notify_channel -eq "webhook" -and $setWebhook.Data.notify_channel_mode -eq "custom" -and $setWebhook.Data.default_notify_channel -eq "bark" -and $setWebhook.Data.timezone -eq "Asia/Tokyo") "Update webhook + Asia/Tokyo failed: $($setWebhook.Raw)"
    $tnWebhook = Invoke-Api -Method "POST" -Path "/auth/settings/test-notify" -Token $userToken -Body @{}
    Assert-True ($tnWebhook.StatusCode -eq 200 -and $tnWebhook.Data.status -eq "ok" -and $tnWebhook.Data.channel -eq "webhook") "test-notify webhook failed"

    # Channel 2: email
    $setEmail = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{
        notify_channel = "email"
        notify_email   = "canary-notify@chronolog.local"
    }
    Assert-True ($setEmail.StatusCode -eq 200 -and $setEmail.Data.notify_channel -eq "email" -and $setEmail.Data.notify_channel_mode -eq "custom") "Update email channel failed"
    $tnEmail = Invoke-Api -Method "POST" -Path "/auth/settings/test-notify" -Token $userToken -Body @{}
    Assert-True ($tnEmail.StatusCode -eq 200 -and $tnEmail.Data.status -eq "ok" -and $tnEmail.Data.channel -eq "email") "test-notify email failed"

    # Channel 3: bark
    $setBark = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{
        notify_channel = "bark"
        ntfy_topic     = "canary_bark_device_key_123"
    }
    Assert-True ($setBark.StatusCode -eq 200 -and $setBark.Data.notify_channel -eq "bark" -and $setBark.Data.notify_channel_mode -eq "custom") "Update bark channel failed"
    $tnBark = Invoke-Api -Method "POST" -Path "/auth/settings/test-notify" -Token $userToken -Body @{}
    Assert-True ($tnBark.StatusCode -eq 200 -and $tnBark.Data.status -eq "ok" -and $tnBark.Data.channel -eq "bark") "test-notify bark failed"

    # Revert to inherit ("inherit" & "") and verify admin summary + /auth/me mode
    $setInherit = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ notify_channel = "inherit" }
    Assert-True ($setInherit.StatusCode -eq 200 -and $setInherit.Data.notify_channel -eq "bark" -and $setInherit.Data.notify_channel_mode -eq "inherit" -and $setInherit.Data.default_notify_channel -eq "bark") "Revert to inherit via 'inherit' failed: $($setInherit.Raw)"
    $setEmptyRevert = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ notify_channel = "" }
    Assert-True ($setEmptyRevert.StatusCode -eq 200 -and $setEmptyRevert.Data.notify_channel -eq "bark" -and $setEmptyRevert.Data.notify_channel_mode -eq "inherit") "Revert to inherit via empty string failed"

    $adminUsersCheck = Invoke-Api -Method "GET" -Path "/system/users" -Token $adminToken
    $enhUserSummary = $adminUsersCheck.Data.users | Where-Object { $_.email -eq $userEmail } | Select-Object -First 1
    Assert-True ($null -ne $enhUserSummary -and $enhUserSummary.notify_channel_mode -eq "inherit" -and $enhUserSummary.default_notify_channel -eq "bark") "Admin /system/users notify_channel_mode mismatch"

    # Channel 4: ntfy + reset timezone to Asia/Shanghai
    $setNtfy = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{
        notify_channel = "ntfy"
        ntfy_topic     = "canary_ntfy_topic_456"
        timezone       = "Asia/Shanghai"
    }
    Assert-True ($setNtfy.StatusCode -eq 200 -and $setNtfy.Data.notify_channel -eq "ntfy" -and $setNtfy.Data.notify_channel_mode -eq "custom" -and $setNtfy.Data.timezone -eq "Asia/Shanghai") "Update ntfy + reset timezone failed"
    $tnNtfy = Invoke-Api -Method "POST" -Path "/auth/settings/test-notify" -Token $userToken -Body @{}
    Assert-True ($tnNtfy.StatusCode -eq 200 -and $tnNtfy.Data.status -eq "ok" -and $tnNtfy.Data.channel -eq "ntfy") "test-notify ntfy failed"

    $meAfter = Invoke-Api -Method "GET" -Path "/auth/me" -Token $userToken
    Assert-True ($meAfter.StatusCode -eq 200 -and $meAfter.Data.timezone -eq "Asia/Shanghai" -and $meAfter.Data.notify_channel -eq "ntfy" -and $meAfter.Data.notify_channel_mode -eq "custom" -and $meAfter.Data.default_notify_channel -eq "bark") "GET /auth/me settings persistence check failed"
    Record-Step "S-E01" "Verified webhook(example.com)/email/bark/ntfy, SSRF block(127.0.0.1/169.254.169.254/10.0.0.1/[::1]/localhost/.local), inherit/custom mode & timezone"

    # 4. Time Capsule (unlock_at), Mood, Hierarchical Tags, and Fun APIs
    $capsuleCreate = Invoke-Api -Method "POST" -Path "/notes" -Token $userToken -Body @{
        raw_content = "Future time capsule note: stay curious and keep shipping."
        unlock_at   = "2099-01-01T00:00:00+08:00"
        mood        = "focus"
    }
    Assert-True ($capsuleCreate.StatusCode -eq 202) "Create capsule note failed"
    $capsuleNote = Wait-NoteSettled -Token $userToken -NoteId $capsuleCreate.Data.id
    Assert-True ($capsuleNote.unlock_at -eq "2099-01-01T00:00:00+08:00" -and $capsuleNote.mood -eq "focus") "Capsule unlock_at or mood mismatch"

    # Verify serendipity skips locked future capsule and /notes/serendipity is not shadowed by /notes/:id
    $serenLockedOnly = Invoke-Api -Method "GET" -Path "/notes/serendipity" -Token $userToken
    Assert-True ($serenLockedOnly.StatusCode -eq 200 -and $null -eq $serenLockedOnly.Data.note) "Locked capsule must not be returned by serendipity"

    $tagWork = ([string][char]0x5DE5 + [char]0x4F5C)                 # 工作
    $tagProj = ([string][char]0x9879 + [char]0x76EE)                 # 项目
    $tagWorkSub = "$tagWork/$tagProj"                                # 工作/项目
    $tagWorkLeaf = "$tagWorkSub/A"                                   # 工作/项目/A
    $tagTechLeaf = ([string][char]0x6280 + [char]0x672F + "/" + [char]0x540E + [char]0x7AEF) # 技术/后端

    $workNoteCreate = Invoke-Api -Method "POST" -Path "/notes" -Token $userToken -Body @{
        raw_content = "Hierarchical tag & architecture review note for stage verification."
        mood        = "sunny"
    }
    Assert-True ($workNoteCreate.StatusCode -eq 202) "Create hierarchical tag note failed"
    $workNote = Wait-NoteSettled -Token $userToken -NoteId $workNoteCreate.Data.id

    $updWork = Invoke-Api -Method "PUT" -Path "/notes/$($workNote.id)" -Token $userToken -Body @{
        tags      = @($tagWorkLeaf, $tagTechLeaf)
        mood      = "focus"
        reminders = @(
            @{
                id                  = "rem_verify_1"
                title               = "Complete enhancement verification"
                remind_at           = "2026-11-19T12:00:00+08:00"
                status              = "completed"
                notification_status = "sent"
            }
        )
    }
    Assert-True ($updWork.StatusCode -eq 200 -and $updWork.Data.mood -eq "focus") "PUT /notes/:id failed"

    $escapedParentTag = [System.Uri]::EscapeDataString($tagWork)
    $tagQuery = Invoke-Api -Method "GET" -Path "/notes?tag=$escapedParentTag" -Token $userToken
    Assert-True ($tagQuery.StatusCode -eq 200 -and $tagQuery.Data.total -eq 1 -and $tagQuery.Data.items[0].id -eq $workNote.id) "Parent tag '$tagWork' should match '$tagWorkLeaf'"
    Assert-True ($tagQuery.Data.items[0].tags -contains $tagWorkLeaf) "Returned note missing tag '$tagWorkLeaf'"
    Assert-True ($tagQuery.Data.items[0].mood -eq "focus") "Returned note missing mood 'focus'"

    $escapedSubTag = [System.Uri]::EscapeDataString($tagWorkSub)
    $subTagQuery = Invoke-Api -Method "GET" -Path "/notes?tag=$escapedSubTag" -Token $userToken
    Assert-True ($subTagQuery.StatusCode -eq 200 -and $subTagQuery.Data.total -eq 1 -and $subTagQuery.Data.items[0].id -eq $workNote.id) "Prefix tag '$tagWorkSub' should match '$tagWorkLeaf'"
    Record-Step "CAPSULE_MOOD_TAGS" "Verified unlock_at, mood, PUT tags '$tagWorkLeaf' & GET /notes?tag=$tagWork hierarchical match"

    # Fun APIs: heatmap, serendipity, insights
    $curYear = (Get-Date).Year
    $heatmap = Invoke-Api -Method "GET" -Path "/calendar/heatmap?year=$curYear" -Token $userToken
    Assert-True ($heatmap.StatusCode -eq 200 -and $heatmap.Data.year -eq $curYear -and $heatmap.Data.total_notes -eq 2 -and $heatmap.Data.active_days -ge 1 -and $heatmap.Data.days.Count -ge 365) "Heatmap assertions failed: $($heatmap.Raw)"

    $seren = Invoke-Api -Method "GET" -Path "/notes/serendipity" -Token $userToken
    Assert-True ($seren.StatusCode -eq 200 -and $null -ne $seren.Data.note -and $seren.Data.note.id -eq $workNote.id -and -not [string]::IsNullOrWhiteSpace($seren.Data.prompt_hint)) "Serendipity assertions failed: $($seren.Raw)"

    $insights = Invoke-Api -Method "GET" -Path "/stats/insights" -Token $userToken
    Assert-True ($insights.StatusCode -eq 200 -and -not [string]::IsNullOrWhiteSpace($insights.Data.persona_title)) "Insights missing persona_title"
    Assert-True ($insights.Data.badges.Count -eq 6) "Insights expected 6 badges, got $($insights.Data.badges.Count)"
    Assert-True ($insights.Data.total_notes -eq 2 -and $insights.Data.time_capsule_total -eq 1 -and $insights.Data.time_capsule_locked -eq 1) "Insights counts mismatch: $($insights.Raw)"
    Record-Step "FUN_APIS" "Verified heatmap (year=$curYear, days=$($heatmap.Data.days.Count)), serendipity, insights (persona=$($insights.Data.persona_title), badges=6)"

    # 5. S-E03: FileWatcher live external create / modify / delete without server restart
    $extTagInit = ([string][char]0x5916 + [char]0x90E8 + [char]0x540C + [char]0x6B65 + "/init")
    $extTagMod = ([string][char]0x5916 + [char]0x90E8 + [char]0x540C + [char]0x6B65 + "/updated")
    $extId = "20261119_235900_extf"
    $extPath = Join-Path $TempDataDir "users\$userEmail\notes\$extId.md"
    $extInitial = @"
---
id: $extId
created_at: 2026-11-19T12:00:00+08:00
updated_at: 2026-11-19T12:00:00+08:00
revision: 1
raw_content: FileWatcher external raw draft
processing_status: ready
tags:
  - $extTagInit
reminders: []
mood: calm
---

ExternalWatcherCreateKeywordAlpha
"@
    [System.IO.File]::WriteAllText($extPath, $extInitial, [System.Text.UTF8Encoding]::new($false))

    $foundCreate = $false
    $kwCreate = [System.Uri]::EscapeDataString("ExternalWatcherCreateKeywordAlpha")
    $fwDeadline = (Get-Date).AddSeconds(8)
    while ((Get-Date) -lt $fwDeadline) {
        Start-Sleep -Milliseconds 600
        $q = Invoke-Api -Method "GET" -Path "/notes?keyword=$kwCreate" -Token $userToken
        if ($q.StatusCode -eq 200 -and $q.Data.total -eq 1 -and $q.Data.items[0].id -eq $extId -and $q.Data.items[0].mood -eq "calm") {
            $foundCreate = $true
            break
        }
    }
    Assert-True $foundCreate "FileWatcher failed to index externally created .md file within 8s"

    # Modify externally
    Start-Sleep -Milliseconds 100
    $extUpdated = @"
---
id: $extId
created_at: 2026-11-19T12:00:00+08:00
updated_at: 2026-11-19T12:05:00+08:00
revision: 2
raw_content: FileWatcher external raw draft
processing_status: ready
tags:
  - $extTagMod
reminders: []
mood: joyful
---

ExternalWatcherModifyKeywordBeta
"@
    [System.IO.File]::WriteAllText($extPath, $extUpdated, [System.Text.UTF8Encoding]::new($false))

    $foundModify = $false
    $kwModify = [System.Uri]::EscapeDataString("ExternalWatcherModifyKeywordBeta")
    $fwDeadline = (Get-Date).AddSeconds(8)
    while ((Get-Date) -lt $fwDeadline) {
        Start-Sleep -Milliseconds 600
        $q = Invoke-Api -Method "GET" -Path "/notes?keyword=$kwModify" -Token $userToken
        if ($q.StatusCode -eq 200 -and $q.Data.total -eq 1 -and $q.Data.items[0].mood -eq "joyful" -and ($q.Data.items[0].tags -contains $extTagMod)) {
            $foundModify = $true
            break
        }
    }
    Assert-True $foundModify "FileWatcher failed to re-index externally modified .md file within 8s"

    # Delete externally
    Remove-Item -Force $extPath
    $deletedSynced = $false
    $fwDeadline = (Get-Date).AddSeconds(8)
    while ((Get-Date) -lt $fwDeadline) {
        Start-Sleep -Milliseconds 600
        $q = Invoke-Api -Method "GET" -Path "/notes?keyword=$kwModify" -Token $userToken
        $g = Invoke-Api -Method "GET" -Path "/notes/$extId" -Token $userToken
        if ($q.StatusCode -eq 200 -and $q.Data.total -eq 0 -and $g.StatusCode -eq 404) {
            $deletedSynced = $true
            break
        }
    }
    Assert-True $deletedSynced "FileWatcher failed to remove deleted .md file from index within 8s"

    # Also verify external .md without YAML id field cleans up properly without ghost index entry
    $noIdStem = "20261119_235950_noid"
    $noIdPath = Join-Path $TempDataDir "users\$userEmail\notes\$noIdStem.md"
    $noIdContent = @"
---
created_at: 2026-11-19T12:10:00+08:00
updated_at: 2026-11-19T12:10:00+08:00
raw_content: No-ID external file probe
processing_status: ready
tags: []
reminders: []
---

ExternalWatcherNoIdKeywordGamma
"@
    [System.IO.File]::WriteAllText($noIdPath, $noIdContent, [System.Text.UTF8Encoding]::new($false))
    $kwGamma = [System.Uri]::EscapeDataString("ExternalWatcherNoIdKeywordGamma")
    $foundNoId = $false
    $fwDeadline = (Get-Date).AddSeconds(8)
    while ((Get-Date) -lt $fwDeadline) {
        Start-Sleep -Milliseconds 600
        $q = Invoke-Api -Method "GET" -Path "/notes?keyword=$kwGamma" -Token $userToken
        if ($q.StatusCode -eq 200 -and $q.Data.total -eq 1 -and $q.Data.items[0].id -eq $noIdStem) {
            $foundNoId = $true
            break
        }
    }
    Assert-True $foundNoId "FileWatcher failed to index external .md without id field using filename stem"
    Remove-Item -Force $noIdPath
    $deletedNoId = $false
    $fwDeadline = (Get-Date).AddSeconds(8)
    while ((Get-Date) -lt $fwDeadline) {
        Start-Sleep -Milliseconds 600
        $q = Invoke-Api -Method "GET" -Path "/notes?keyword=$kwGamma" -Token $userToken
        if ($q.StatusCode -eq 200 -and $q.Data.total -eq 0) {
            $deletedNoId = $true
            break
        }
    }
    Assert-True $deletedNoId "FileWatcher left ghost index after deleting external .md without id field"
    Record-Step "S-E03" "Verified live FileWatcher create, modify, delete & no-id ghost-index guard without restart"

    # 5.5 Review Fixes: client_request_id idempotency & timezone-change date index rebuild
    $badClientId = Invoke-Api -Method "POST" -Path "/notes" -Token $userToken -Body @{
        raw_content       = "Invalid client_request_id test"
        client_request_id = "../bad id"
    }
    Assert-True ($badClientId.StatusCode -eq 400) "Invalid client_request_id expected 400, got $($badClientId.StatusCode)"

    $sharedClientReqId = "verify_idem_req_001"
    $meBeforeIdem = Invoke-Api -Method "GET" -Path "/auth/me" -Token $userToken
    $callsBeforeIdem = [int]$meBeforeIdem.Data.ai_calls_today

    $idemFirst = Invoke-Api -Method "POST" -Path "/notes" -Token $userToken -Body @{
        raw_content       = "Idempotent verification note payload"
        client_request_id = $sharedClientReqId
    }
    Assert-True ($idemFirst.StatusCode -eq 202 -and -not [string]::IsNullOrEmpty($idemFirst.Data.id)) "First client_request_id POST expected 202, got $($idemFirst.StatusCode) $($idemFirst.Raw)"
    $idemNote = Wait-NoteSettled -Token $userToken -NoteId $idemFirst.Data.id

    $idemDup = Invoke-Api -Method "POST" -Path "/notes" -Token $userToken -Body @{
        raw_content       = "Idempotent verification note payload"
        client_request_id = $sharedClientReqId
    }
    Assert-True ($idemDup.StatusCode -eq 200 -and $idemDup.Data.id -eq $idemNote.id -and $idemDup.Data.deduplicated -eq $true) "Duplicate client_request_id expected 200 with same id and deduplicated=true: $($idemDup.Raw)"

    $meAfterIdem = Invoke-Api -Method "GET" -Path "/auth/me" -Token $userToken
    Assert-True ([int]$meAfterIdem.Data.ai_calls_today -eq ($callsBeforeIdem + 1)) "Duplicate client_request_id must only consume AI quota once"

    # Cross-account same client_request_id must remain isolated
    $idemAdmin = Invoke-Api -Method "POST" -Path "/notes" -Token $adminToken -Body @{
        raw_content       = "Admin independent note with same client_request_id"
        client_request_id = $sharedClientReqId
    }
    Assert-True ($idemAdmin.StatusCode -eq 202 -and $idemAdmin.Data.id -ne $idemNote.id) "Cross-account same client_request_id must create independent note"
    $null = Wait-NoteSettled -Token $adminToken -NoteId $idemAdmin.Data.id

    Assert-True ((Invoke-Api -Method "DELETE" -Path "/notes/$($idemNote.id)" -Token $userToken).StatusCode -eq 200) "Cleanup idemNote failed"
    Assert-True ((Invoke-Api -Method "DELETE" -Path "/notes/$($idemAdmin.Data.id)" -Token $adminToken).StatusCode -eq 200) "Cleanup idemAdmin note failed"
    Record-Step "IDEMPOTENCY" "Verified POST /notes client_request_id (400 guard, 202->200 deduplicated, single AI quota, cross-user isolation)"

    # Timezone change rebuilds date index & calendar/heatmap across UTC boundary
    $tzProbeId = "20261119_183000_tzps"
    $tzProbePath = Join-Path $TempDataDir "users\$userEmail\notes\$tzProbeId.md"
    $tzProbeContent = @"
---
id: $tzProbeId
created_at: 2026-11-19T18:30:00Z
updated_at: 2026-11-19T18:30:00Z
revision: 1
raw_content: Cross-UTC timezone boundary note
processing_status: ready
tags: []
reminders:
  - id: rem_tz_ps_1
    title: Cross-UTC reminder
    remind_at: 2026-11-20T20:00:00Z
    status: pending
    notification_status: pending
---

Cross-UTC timezone boundary body
"@
    [System.IO.File]::WriteAllText($tzProbePath, ($tzProbeContent -replace "`r`n", "`n"), [System.Text.UTF8Encoding]::new($false))

    $tzIndexed = $false
    $tzDeadline = (Get-Date).AddSeconds(8)
    while ((Get-Date) -lt $tzDeadline) {
        Start-Sleep -Milliseconds 500
        $qSh = Invoke-Api -Method "GET" -Path "/notes?date=2026-11-20" -Token $userToken
        if ($qSh.StatusCode -eq 200 -and @($qSh.Data.items | Where-Object { $_.id -eq $tzProbeId }).Count -eq 1) {
            $tzIndexed = $true
            break
        }
    }
    Assert-True $tzIndexed "Cross-UTC note was not indexed under Asia/Shanghai date 2026-11-20"

    $switchNy = Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ timezone = "America/New_York" }
    Assert-True ($switchNy.StatusCode -eq 200 -and $switchNy.Data.timezone -eq "America/New_York") "Switch timezone to America/New_York failed"

    $nyDay19 = Invoke-Api -Method "GET" -Path "/notes?date=2026-11-19" -Token $userToken
    $nyDay20 = Invoke-Api -Method "GET" -Path "/notes?date=2026-11-20" -Token $userToken
    $nyDay21 = Invoke-Api -Method "GET" -Path "/notes?date=2026-11-21" -Token $userToken
    Assert-True (@($nyDay19.Data.items | Where-Object { $_.id -eq $tzProbeId }).Count -eq 1) "After America/New_York switch, note should appear on 2026-11-19"
    Assert-True (@($nyDay20.Data.items | Where-Object { $_.id -eq $tzProbeId }).Count -eq 1) "After America/New_York switch, reminder should match 2026-11-20"
    Assert-True (@($nyDay21.Data.items | Where-Object { $_.id -eq $tzProbeId }).Count -eq 0) "After America/New_York switch, old Shanghai reminder date 2026-11-21 must not match"

    $calNy = Invoke-Api -Method "GET" -Path "/calendar/summary?year=2026&month=11" -Token $userToken
    Assert-True ($calNy.StatusCode -eq 200 -and ($calNy.Data.active_dates -contains "2026-11-19") -and -not ($calNy.Data.active_dates -contains "2026-11-20")) "Calendar summary active_dates mismatch after timezone rebuild: $($calNy.Raw)"
    $remNy20 = $calNy.Data.reminder_dates | Where-Object { $_.date -eq "2026-11-20" } | Select-Object -First 1
    Assert-True ($null -ne $remNy20) "Calendar summary reminder_dates missing 2026-11-20 after timezone rebuild"

    $hmNy = Invoke-Api -Method "GET" -Path "/calendar/heatmap?year=2026" -Token $userToken
    $hm19 = $hmNy.Data.days | Where-Object { $_.date -eq "2026-11-19" } | Select-Object -First 1
    $hm20 = $hmNy.Data.days | Where-Object { $_.date -eq "2026-11-20" } | Select-Object -First 1
    Assert-True ($null -ne $hm19 -and $hm19.notes_count -ge 1) "Heatmap 2026-11-19 notes_count mismatch after timezone rebuild"
    Assert-True ($null -ne $hm20 -and $hm20.reminders_count -ge 1) "Heatmap 2026-11-20 reminders_count mismatch after timezone rebuild"

    Assert-True ((Invoke-Api -Method "DELETE" -Path "/notes/$tzProbeId" -Token $userToken).StatusCode -eq 200) "Cleanup tzProbe note failed"
    Assert-True ((Invoke-Api -Method "PUT" -Path "/auth/settings" -Token $userToken -Body @{ timezone = "Asia/Shanghai" }).StatusCode -eq 200) "Restore Asia/Shanghai failed"
    Record-Step "TZ_REBUILD" "Verified PUT /auth/settings timezone change rebuilds date_str & reminder_dates across /notes, /calendar/summary & /calendar/heatmap"

    # 6. Log sanitization check
    $allLogs = ""
    if (Test-Path $StdoutLog) { $allLogs += Get-Content -Raw $StdoutLog }
    if (Test-Path $StderrLog) { $allLogs += Get-Content -Raw $StderrLog }
    foreach ($canary in @("canary_webhook_secret_xyz", "canary-notify@chronolog.local", "canary_bark_device_key_123", "canary_ntfy_topic_456")) {
        Assert-True (-not $allLogs.Contains($canary)) "Server logs leaked sensitive canary value: $canary"
    }
    Record-Step "LOG_SANITIZE" "Confirmed server logs leaked zero notification secrets/emails/topics"

    # 7. S-E04: Docker setup verification script
    & (Join-Path $PSScriptRoot "verify-docker-setup.ps1")
    Assert-True ($LASTEXITCODE -eq 0) "scripts/verify-docker-setup.ps1 failed"
    Record-Step "S-E04" "scripts/verify-docker-setup.ps1 passed"

    Write-Host "`n>>> ALL ENHANCEMENT VERIFICATION CHECKS PASSED ($($Results.Count) steps)" -ForegroundColor Green
} finally {
    if ($null -ne $ServerProc -and -not $ServerProc.HasExited) {
        Write-Host ">>> Stopping isolated test server (PID $($ServerProc.Id))..." -ForegroundColor Yellow
        Stop-Process -Id $ServerProc.Id -Force -ErrorAction SilentlyContinue
        try { $null = $ServerProc.WaitForExit(5000) } catch {}
    }
    if (Test-Path $TempRoot) {
        Remove-Item -Path $TempRoot -Recurse -Force -ErrorAction SilentlyContinue
    }
    foreach ($name in $ManagedEnvVars) {
        [Environment]::SetEnvironmentVariable($name, $EnvBackup[$name], "Process")
    }
}
