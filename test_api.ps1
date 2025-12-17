# Email Queue Service - API Test Script
# Run this script while the server is running to test the API

Write-Host "🧪 Email Queue Service API Tests" -ForegroundColor Green
Write-Host "=================================" -ForegroundColor Green

$baseUrl = "http://localhost:8080"

# Test 1: Health Check
Write-Host "`n1. Testing Health Check..." -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$baseUrl/health" -Method GET
    Write-Host "✅ Health Check Success:" -ForegroundColor Green
    Write-Host "   Status: $($health.status)" -ForegroundColor White
    Write-Host "   Queue Size: $($health.queue_size)" -ForegroundColor White
    Write-Host "   Timestamp: $($health.timestamp)" -ForegroundColor White
} catch {
    Write-Host "❌ Health Check Failed: $_" -ForegroundColor Red
    Write-Host "Make sure the server is running with: go run cmd/main.go" -ForegroundColor Yellow
    exit 1
}

# Test 2: API Info
Write-Host "`n2. Testing API Info..." -ForegroundColor Yellow
try {
    $info = Invoke-RestMethod -Uri "$baseUrl/" -Method GET
    Write-Host "✅ API Info Success:" -ForegroundColor Green
    Write-Host "   Message: $($info.message)" -ForegroundColor White
    Write-Host "   Version: $($info.version)" -ForegroundColor White
} catch {
    Write-Host "❌ API Info Failed: $_" -ForegroundColor Red
}

# Test 3: Submit Email Job
Write-Host "`n3. Testing Email Job Submission..." -ForegroundColor Yellow
$emailData = @{
    to = @("test@example.com", "user@example.com")
    subject = "Test Email from PowerShell"
    body = "This is a test email submitted via the Email Queue Service API."
    html = "<h1>Test Email</h1><p>This is a <strong>test email</strong> submitted via the Email Queue Service API.</p>"
} | ConvertTo-Json

try {
    $jobResponse = Invoke-RestMethod -Uri "$baseUrl/api/v1/send-email" -Method POST -Body $emailData -ContentType "application/json"
    Write-Host "✅ Email Job Submitted Successfully:" -ForegroundColor Green
    Write-Host "   Job ID: $($jobResponse.job_id)" -ForegroundColor White
    Write-Host "   Status: $($jobResponse.status)" -ForegroundColor White
    
    $jobId = $jobResponse.job_id
    
    # Test 4: Check Job Status
    Write-Host "`n4. Testing Job Status Check..." -ForegroundColor Yellow
    Start-Sleep -Seconds 1
    
    try {
        $statusResponse = Invoke-RestMethod -Uri "$baseUrl/api/v1/status/$jobId" -Method GET
        Write-Host "✅ Job Status Retrieved:" -ForegroundColor Green
        Write-Host "   Job ID: $($statusResponse.job_id)" -ForegroundColor White
        Write-Host "   Status: $($statusResponse.status)" -ForegroundColor White
        Write-Host "   Retries: $($statusResponse.retries)" -ForegroundColor White
        Write-Host "   Created: $($statusResponse.created_at)" -ForegroundColor White
        
        if ($statusResponse.error_msg) {
            Write-Host "   Error: $($statusResponse.error_msg)" -ForegroundColor Red
        }
    } catch {
        Write-Host "❌ Job Status Check Failed: $_" -ForegroundColor Red
    }
    
} catch {
    Write-Host "❌ Email Job Submission Failed: $_" -ForegroundColor Red
}

# Test 5: List All Jobs
Write-Host "`n5. Testing Job Listing..." -ForegroundColor Yellow
try {
    $jobs = Invoke-RestMethod -Uri "$baseUrl/api/v1/jobs" -Method GET
    Write-Host "✅ Job List Retrieved:" -ForegroundColor Green
    Write-Host "   Total Jobs: $($jobs.Count)" -ForegroundColor White
    
    if ($jobs.Count -gt 0) {
        Write-Host "   Recent Jobs:" -ForegroundColor White
        foreach ($job in $jobs | Select-Object -First 3) {
            Write-Host "     - ID: $($job.job_id.Substring(0,8))... | Status: $($job.status) | To: $($job.to)" -ForegroundColor Gray
        }
    }
} catch {
    Write-Host "❌ Job Listing Failed: $_" -ForegroundColor Red
}

Write-Host "`n🎉 API Testing Complete!" -ForegroundColor Green
Write-Host "`nNote: SMTP is not configured, so emails won't actually be sent." -ForegroundColor Yellow
Write-Host "To configure SMTP, edit the .env file with your email credentials." -ForegroundColor Yellow
