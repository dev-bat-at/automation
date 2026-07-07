@echo off
setlocal
cd /d "%~dp0.."
if exist ".git" (
  echo Updating automation from Git...
  git pull
  if errorlevel 1 (
    echo git pull failed — fix conflicts or check network
    exit /b 1
  )
) else (
  echo Not a git repo — skipping git pull, rebuilding binary only.
  echo To enable updates: git clone ^<repo-url^> submit-automation
)
call "%~dp0install.cmd"
