$ErrorActionPreference = "Stop"

$composeFile = Join-Path $env:GITHUB_WORKSPACE "deploy\docker-compose.yml"
$projectName = "familyplace-$env:FAMILYPLACE_ENVIRONMENT"
$envFile = Join-Path $env:RUNNER_TEMP "familyplace-$env:FAMILYPLACE_ENVIRONMENT.env"

$required = @(
    "FAMILYPLACE_IMAGE",
    "FAMILYPLACE_IMAGE_TAG",
    "FAMILYPLACE_ENVIRONMENT",
    "FAMILYPLACE_PORT",
    "FAMILYPLACE_BASE_URL",
    "POSTGRES_PASSWORD",
    "FAMILYPLACE_SESSION_SECRET",
    "GHCR_USERNAME",
    "GHCR_PASSWORD"
)

foreach ($name in $required) {
    if ([string]::IsNullOrWhiteSpace([Environment]::GetEnvironmentVariable($name))) {
        throw "Missing required variable: $name"
    }
}

$envContent = @(
    "FAMILYPLACE_IMAGE=$env:FAMILYPLACE_IMAGE",
    "FAMILYPLACE_IMAGE_TAG=$env:FAMILYPLACE_IMAGE_TAG",
    "FAMILYPLACE_ENVIRONMENT=$env:FAMILYPLACE_ENVIRONMENT",
    "FAMILYPLACE_PORT=$env:FAMILYPLACE_PORT",
    "FAMILYPLACE_BASE_URL=$env:FAMILYPLACE_BASE_URL",
    "POSTGRES_PASSWORD=$env:POSTGRES_PASSWORD",
    "FAMILYPLACE_SESSION_SECRET=$env:FAMILYPLACE_SESSION_SECRET",
    "FAMILYPLACE_GOOGLE_CLIENT_ID=$env:FAMILYPLACE_GOOGLE_CLIENT_ID",
    "FAMILYPLACE_GOOGLE_CLIENT_SECRET=$env:FAMILYPLACE_GOOGLE_CLIENT_SECRET",
    "FAMILYPLACE_SMTP_HOST=$env:FAMILYPLACE_SMTP_HOST",
    "FAMILYPLACE_SMTP_PORT=$env:FAMILYPLACE_SMTP_PORT",
    "FAMILYPLACE_SMTP_USERNAME=$env:FAMILYPLACE_SMTP_USERNAME",
    "FAMILYPLACE_SMTP_PASSWORD=$env:FAMILYPLACE_SMTP_PASSWORD",
    "FAMILYPLACE_SMTP_FROM=$env:FAMILYPLACE_SMTP_FROM"
) -join "`r`n"

$utf8WithoutBom = New-Object System.Text.UTF8Encoding($false)
[System.IO.File]::WriteAllText($envFile, $envContent, $utf8WithoutBom)

function Invoke-Compose {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
    & docker compose --project-name $projectName --env-file $envFile -f $composeFile @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "Docker Compose command failed: $($Arguments -join ' ')"
    }
}

$passwordFile = Join-Path $env:RUNNER_TEMP "familyplace-ghcr-password"
[IO.File]::WriteAllText($passwordFile, $env:GHCR_PASSWORD, [Text.UTF8Encoding]::new($false))
$loginCommand = 'docker login ghcr.io --username ' + $env:GHCR_USERNAME + ' --password-stdin < "' + $passwordFile + '"'
& cmd.exe /d /c $loginCommand
$loginExitCode = $LASTEXITCODE
Remove-Item -LiteralPath $passwordFile -Force
if ($loginExitCode -ne 0) {
    throw "GHCR login failed."
}

Invoke-Compose pull
Invoke-Compose run --rm migration
Invoke-Compose up '-d' --remove-orphans app db

for ($attempt = 1; $attempt -le 30; $attempt++) {
    try {
        Invoke-WebRequest -Uri "http://127.0.0.1:$env:FAMILYPLACE_PORT/health/ready" -UseBasicParsing | Out-Null
        Write-Host "FamilyPlace is healthy."
        exit 0
    }
    catch {
        Start-Sleep -Seconds 2
    }
}

throw "FamilyPlace health check failed."
