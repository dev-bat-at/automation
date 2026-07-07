@echo off
setlocal
set "DEST=%USERPROFILE%\go\bin\automation.exe"
echo Installing automation to %DEST%
go build -o "%DEST%" "%~dp0.."
if errorlevel 1 exit /b 1
echo.
echo Done. Run from any Flutter project:
echo   automation doctor
echo   automation build
echo.
where automation
automation --version
