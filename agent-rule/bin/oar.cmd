@echo off
setlocal
powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "%~dp0oar-bootstrap.ps1" %*
exit /b %ERRORLEVEL%
