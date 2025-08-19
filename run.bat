@echo off
echo 🚀 Build Go project...
go build -o main.exe .\cmd\app\main.go

if %errorlevel% neq 0 (
    echo ❌ Build failed!
    exit /b %errorlevel%
)

echo ✅ Build success, running app...
.\main.exe
if %errorlevel% neq 0 (
    echo ❌ Application failed to run!
    exit /b %errorlevel%
)