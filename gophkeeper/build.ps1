# Скрипт для сборки клиентского приложения GophKeeper под разные платформы

# Версия, можно вынести в аргументы скрипта в будущем
$version = "1.0.0"

# Путь к главному файлу клиента
$clientMain = "./cmd/client"

# Директория для собранных файлов
$outputDir = "./bin"

# Целевые платформы (OS/ARCH)
$targets = @{
    "windows" = "amd64"
    "linux"   = "amd64"
    "darwin"  = "amd64" # macOS (Intel)
}

# --- Начало скрипта ---

Write-Host "Starting GophKeeper client build..."

# Создаем директорию для бинарников, если ее нет
if (-not (Test-Path $outputDir)) {
    New-Item -ItemType Directory -Path $outputDir
}

# Получаем текущую дату для информации о сборке
$buildDate = Get-Date -Format "yyyy-MM-dd-HH:mm:ss"

# Пакет, где находятся переменные version и buildDate
$ldFlagsPackage = "gophkeeper/cmd/client/cmd"

# Собираем приложение для каждой целевой платформы
foreach ($os in $targets.Keys) {
    $arch = $targets[$os]
    $outputName = "gophkeeper"
    if ($os -eq "windows") {
        $outputName += ".exe"
    }

    $outputPath = Join-Path $outputDir "$($os)_$($arch)"
    if (-not (Test-Path $outputPath)) {
        New-Item -ItemType Directory -Path $outputPath
    }
    
    $finalPath = Join-Path $outputPath $outputName

    Write-Host "Building for $($os)/$($arch)..."

    # Устанавливаем переменные окружения для кросс-компиляции
    $env:GOOS = $os
    $env:GOARCH = $arch

    # Формируем флаги для линковщика
    $ldflags = "-X '$($ldFlagsPackage).version=$($version)' -X '$($ldFlagsPackage).buildDate=$($buildDate)'"

    # Запускаем сборку
    go build -ldflags $ldflags -o $finalPath $clientMain

    if ($LASTEXITCODE -eq 0) {
        Write-Host "Successfully built for $($os)/$($arch) -> $($finalPath)" -ForegroundColor Green
    } else {
        Write-Host "Failed to build for $($os)/$($arch)" -ForegroundColor Red
    }
}

# Сбрасываем переменные окружения
$env:GOOS = $null
$env:GOARCH = $null

Write-Host "Build process finished." 