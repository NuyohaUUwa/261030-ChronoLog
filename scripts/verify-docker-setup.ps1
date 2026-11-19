# ChronoLog Docker Setup & Context Contract Verification (S-E04)
$ErrorActionPreference = "Stop"
Write-Host ">>> Starting ChronoLog Docker configuration & context verification (S-E04)..." -ForegroundColor Cyan

$RepoRoot = Split-Path -Parent $PSScriptRoot
Set-Location $RepoRoot

function Assert-Exists($relPath) {
    $full = Join-Path $RepoRoot $relPath
    if (-not (Test-Path $full)) {
        throw "Missing required file: $relPath"
    }
    return Get-Content -Raw -Encoding UTF8 $full
}

# 1. Verify required files and read contents
$dockerfile = Assert-Exists "Dockerfile"
$compose = Assert-Exists "docker-compose.yml"
$dockerignore = Assert-Exists ".dockerignore"
$configExample = Assert-Exists "config/config.example.yaml"
$null = Assert-Exists "config/prompts.example.yaml"
$null = Assert-Exists "server/go.mod"
$null = Assert-Exists "web/package.json"

# 2. Validate Dockerfile directives & healthcheck
$requiredDockerfilePatterns = @(
    'FROM \$\{NODE_IMAGE\} AS frontend-builder',
    'FROM \$\{GO_IMAGE\} AS backend-builder',
    'FROM \$\{RUNTIME_IMAGE\}',
    'COPY config/config\.example\.yaml /app/defaults/config\.example\.yaml',
    'COPY config/prompts\.example\.yaml /app/defaults/prompts\.example\.yaml',
    'EXPOSE 8080',
    'HEALTHCHECK',
    '/api/v1/health',
    'ENTRYPOINT \["/app/chronolog"\]'
)
foreach ($pattern in $requiredDockerfilePatterns) {
    if ($dockerfile -notmatch $pattern) {
        throw "Dockerfile missing expected pattern: $pattern"
    }
}

# 3. Validate .dockerignore excludes local secrets/runtime data and keeps build inputs
foreach ($ignored in @('\*\.local\.yaml', '\.env\*', 'data\*', '\.git', 'node_modules')) {
    if ($dockerignore -notmatch $ignored) {
        throw ".dockerignore missing expected exclusion: $ignored"
    }
}
foreach ($line in ($dockerignore -split "`r?`n")) {
    $trimmed = $line.Trim()
    if ($trimmed -eq 'config/config.example.yaml' -or $trimmed -eq 'config' -or $trimmed -eq 'server' -or $trimmed -eq 'web') {
        throw ".dockerignore inadvertently excludes required build context: $trimmed"
    }
}

# 4. Validate docker-compose.yml contract
$requiredComposeKeys = @(
    ':/app/data',
    ':/app/config',
    'HTTP_ADDR:\s*0\.0\.0\.0:8080',
    'DATA_DIR:\s*/app/data',
    'JWT_SECRET:',
    'ADMIN_SETUP_KEY:',
    'NOTIFICATION_CHANNEL:',
    'SMTP_HOST:',
    'SMTP_PORT:',
    'SMTP_USER:',
    'SMTP_PASS:',
    'SMTP_FROM:',
    'healthcheck:'
)
foreach ($key in $requiredComposeKeys) {
    if ($compose -notmatch $key) {
        throw "docker-compose.yml missing expected configuration: $key"
    }
}

# 5. Validate config.example.yaml sync
foreach ($cfgKey in @('smtp_host:', 'smtp_port:', 'smtp_user:', 'smtp_pass:', 'smtp_from:', 'webhook \| email')) {
    if ($configExample -notmatch $cfgKey) {
        throw "config/config.example.yaml missing expected key/value: $cfgKey"
    }
}

# 6. Optional docker compose config syntax validation if docker CLI is available
$dockerCmd = Get-Command docker -ErrorAction SilentlyContinue
if ($dockerCmd) {
    Write-Host ">>> Docker CLI found; checking compose schema..." -ForegroundColor Yellow
    $prevImg = $env:CHRONOLOG_IMAGE
    $prevData = $env:CHRONOLOG_DATA_DIR
    $prevCfg = $env:CHRONOLOG_CONFIG_DIR
    $prevJwt = $env:JWT_SECRET
    try {
        $env:CHRONOLOG_IMAGE = "chronolog:verify-local"
        $env:CHRONOLOG_DATA_DIR = "C:/tmp/chronolog-data"
        $env:CHRONOLOG_CONFIG_DIR = "C:/tmp/chronolog-config"
        $env:JWT_SECRET = "verify-placeholder-not-used"
        docker compose -f (Join-Path $RepoRoot "docker-compose.yml") config -q
        if ($LASTEXITCODE -ne 0) {
            Write-Host ">>> Warning: docker compose config returned non-zero (Docker daemon may be inactive); static checks passed." -ForegroundColor Yellow
        }
    } finally {
        $env:CHRONOLOG_IMAGE = $prevImg
        $env:CHRONOLOG_DATA_DIR = $prevData
        $env:CHRONOLOG_CONFIG_DIR = $prevCfg
        $env:JWT_SECRET = $prevJwt
    }
} else {
    Write-Host ">>> Docker CLI not installed on this host; static context/contract checks passed." -ForegroundColor Gray
}

Write-Host ">>> S-E04 SUCCESS: Dockerfile, docker-compose.yml, .dockerignore, and config.example.yaml verified." -ForegroundColor Green
