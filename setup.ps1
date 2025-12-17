# Email Queue Service Setup Script
# This script helps set up and run the Email Queue Service

Write-Host "Email Queue Service Setup" -ForegroundColor Green
Write-Host "=========================" -ForegroundColor Green

# Check if Go is installed
Write-Host "`nChecking Go installation..." -ForegroundColor Yellow
try {
    $goVersion = go version 2>$null
    if ($goVersion) {
        Write-Host "✓ Go is installed: $goVersion" -ForegroundColor Green
    } else {
        throw "Go not found"
    }
} catch {
    Write-Host "✗ Go is not installed or not in PATH" -ForegroundColor Red
    Write-Host "Please install Go from: https://golang.org/dl/" -ForegroundColor Yellow
    Write-Host "Make sure to add Go to your PATH environment variable" -ForegroundColor Yellow
    exit 1
}

# Change to project directory
$projectDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $projectDir

Write-Host "`nProject directory: $projectDir" -ForegroundColor Cyan

# Initialize Go modules
Write-Host "`nInitializing Go modules..." -ForegroundColor Yellow
try {
    go mod tidy
    Write-Host "✓ Go modules initialized successfully" -ForegroundColor Green
} catch {
    Write-Host "✗ Failed to initialize Go modules" -ForegroundColor Red
    Write-Host "Error: $_" -ForegroundColor Red
    exit 1
}

# Check if .env file exists
Write-Host "`nChecking configuration..." -ForegroundColor Yellow
if (Test-Path ".env") {
    Write-Host "✓ .env file found" -ForegroundColor Green
} else {
    Write-Host "! .env file not found, copying from .env.example" -ForegroundColor Yellow
    Copy-Item ".env.example" ".env"
    Write-Host "✓ .env file created from template" -ForegroundColor Green
    Write-Host "Please edit .env file with your SMTP credentials before running" -ForegroundColor Yellow
}

# Display next steps
Write-Host "`nSetup completed successfully!" -ForegroundColor Green
Write-Host "`nNext steps:" -ForegroundColor Cyan
Write-Host "1. Edit .env file with your SMTP credentials" -ForegroundColor White
Write-Host "2. Run the application:" -ForegroundColor White
Write-Host "   go run cmd/main.go" -ForegroundColor Gray
Write-Host "3. Test the API:" -ForegroundColor White
Write-Host "   curl http://localhost:8080/health" -ForegroundColor Gray
Write-Host "`nFor Docker deployment:" -ForegroundColor Cyan
Write-Host "   docker-compose up --build" -ForegroundColor Gray

Write-Host "`nDocumentation: See README.md for detailed usage instructions" -ForegroundColor Yellow
