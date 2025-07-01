@echo off
echo Starting Financial Record Manager...

REM Build the application with document recognition features
echo Building application...
go build -o finance-manager.exe cmd/app/main.go
if %errorlevel% neq 0 (
    echo Build failed with error code %errorlevel%
    pause
    exit /b %errorlevel%
)

REM Create upload directory if it doesn't exist
if not exist uploads mkdir uploads

echo Build successful, starting application...
finance-manager.exe
