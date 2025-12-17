# Windows Setup Guide for Email Queue Service

## Quick Start Options

### Option 1: Install Go (Recommended)

1. **Download Go:**
   - Visit: https://golang.org/dl/
   - Download "go1.21.x.windows-amd64.msi" (latest version)
   - Run the installer and follow the setup wizard

2. **Verify Installation:**
   ```powershell
   go version
   ```

3. **Setup Environment (if needed):**
   - Go should automatically add itself to PATH
   - If not, add `C:\Program Files\Go\bin` to your PATH environment variable

4. **Run the Application:**
   ```powershell
   cd "C:\Users\thega\Downloads\EmailGo"
   go mod tidy
   go run cmd/main.go
   ```

### Option 2: Install Docker (Alternative)

1. **Download Docker Desktop:**
   - Visit: https://www.docker.com/products/docker-desktop/
   - Download Docker Desktop for Windows
   - Install and restart your computer

2. **Run with Docker:**
   ```powershell
   cd "C:\Users\thega\Downloads\EmailGo"
   docker-compose up --build
   ```

### Option 3: Use Pre-compiled Binary (Coming Soon)

If you don't want to install Go or Docker, I can create a pre-compiled binary for you.

## Current Status

❌ Go is not installed
❌ Docker is not installed

**Next Steps:**
1. Choose Option 1 (Go) or Option 2 (Docker) above
2. Follow the installation steps
3. Come back and run the commands

## Configuration Before Running

1. **Copy environment file:**
   ```powershell
   copy .env.example .env
   ```

2. **Edit .env file with your email settings:**
   ```
   SMTP_USERNAME=your_email@gmail.com
   SMTP_PASSWORD=your_app_password
   SMTP_FROM=your_email@gmail.com
   ```

## Testing the Application

Once running, test with:
```powershell
curl http://localhost:8080/health
```

Or use PowerShell:
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/health"
```
