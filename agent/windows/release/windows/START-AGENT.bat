@echo off
setlocal EnableExtensions
cd /d "%~dp0"

set "EXE=%PROGRAMDATA%\Ruki-Q\Ruki-Q-Agent.exe"
set "CFG=%PROGRAMDATA%\Ruki-Q\config.yaml"
set "LOG_DIR=%PROGRAMDATA%\Ruki-Q\data\logs"
if exist "%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe" (
  set "EXE=%LOCALAPPDATA%\Ruki-Q\Ruki-Q-Agent.exe"
  set "CFG=%LOCALAPPDATA%\Ruki-Q\config.yaml"
  set "LOG_DIR=%LOCALAPPDATA%\Ruki-Q\data\logs"
)

if not exist "%EXE%" (
  echo Agent not installed. Run INSTALL.bat first.
  pause
  exit /b 1
)

if not exist "%LOG_DIR%" mkdir "%LOG_DIR%"
echo %date% %time% START-AGENT.bat manual start>>"%LOG_DIR%\install.log"

echo Starting Ruki-Q Agent (hidden)...
"%EXE%" -launch-background -config "%CFG%"

set /a WAIT_SEC=0
:wait_loop
tasklist /FI "IMAGENAME eq Ruki-Q-Agent.exe" /NH 2>nul | findstr /I /C:"Ruki-Q-Agent.exe" >nul
if not errorlevel 1 goto :ok
echo %date% %time% wait %WAIT_SEC%s no process>>"%LOG_DIR%\install.log"
timeout /t 1 /nobreak >nul
set /a WAIT_SEC+=1
if %WAIT_SEC% lss 15 goto :wait_loop

echo [FAIL] Process not running. Logs: %LOG_DIR%
"%EXE%" -diagnose -config "%CFG%"
pause
exit /b 1

:ok
echo [OK] Agent running. Logs: %LOG_DIR%
"%EXE%" -status
pause
exit /b 0
