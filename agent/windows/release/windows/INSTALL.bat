@echo off
setlocal EnableExtensions
title Ruki-Q - Install
cd /d "%~dp0"

set "AGENT_DIR=%~dp0"
set "AGENT_EXE=%AGENT_DIR%Ruki-Q-Agent.exe"
set "INSTALLER=%AGENT_DIR%InstallAgent.exe"
set "CONFIG_SRC=%AGENT_DIR%configs\config.yaml"
set "INSTALL_DIR=%LOCALAPPDATA%\Ruki-Q"
set "INSTALLED_EXE=%INSTALL_DIR%\Ruki-Q-Agent.exe"
set "AUTOSTART_CONFIG=%INSTALL_DIR%\config.yaml"
set "LOG_DIR=%INSTALL_DIR%\data\logs"
set "LOG_INSTALL=%LOG_DIR%\install.log"
set "LOG_AGENT=%LOG_DIR%\agent.log"
set "LOG_BOOT=%LOG_DIR%\bootstrap.log"
set "QUEUE_FILE=%INSTALL_DIR%\data\queue.json"

if not exist "%INSTALL_DIR%\data" mkdir "%INSTALL_DIR%\data"
if not exist "%LOG_DIR%" mkdir "%LOG_DIR%"
call :log_install "=== INSTALL started folder=%AGENT_DIR% ==="

echo.
echo  ============================================================
echo   Ruki-Q Agent - Install
echo  ============================================================
echo   Folder: %AGENT_DIR%
echo   Install to: %INSTALL_DIR%
echo   Install log: %LOG_INSTALL%
echo.

if not exist "%AGENT_EXE%" (
    call :log_install "FAIL Ruki-Q-Agent.exe not found in zip folder"
    echo [FAIL] Ruki-Q-Agent.exe not found.
    goto :failed
)
if not exist "%CONFIG_SRC%" (
    call :log_install "FAIL configs\config.yaml not found"
    echo [FAIL] configs\config.yaml not found.
    goto :failed
)

echo   Server URL in config:
findstr /I /C:"base_url" "%CONFIG_SRC%" 2>nul
call :log_install "base_url from config shown above"
echo.

net session >nul 2>&1
if errorlevel 1 (
    call :log_install "NOTE non-admin LocalAppData install"
) else (
    call :log_install "OK running as Administrator"
)

echo [Step 1/3] Stopping old agent...
call :log_install "Step1 before stop: tasklist"
tasklist /FI "IMAGENAME eq Ruki-Q-Agent.exe" /NH 2>nul >>"%LOG_INSTALL%"
powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-Process -Name Ruki-Q-Agent -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue" >nul 2>&1
schtasks /Delete /TN "Ruki-Q-Agent" /F >nul 2>&1
if exist "%INSTALLER%" (
    "%INSTALLER%" -uninstall-service >nul 2>&1
) else (
    "%AGENT_EXE%" -uninstall-service >nul 2>&1
)
timeout /t 2 /nobreak >nul
call :log_install "Step1 after stop: tasklist"
tasklist /FI "IMAGENAME eq Ruki-Q-Agent.exe" /NH 2>nul >>"%LOG_INSTALL%"
echo   [OK] Cleanup done.
echo.

echo [Step 2/3] Copying files to %INSTALL_DIR% ...
if not exist "%INSTALL_DIR%" mkdir "%INSTALL_DIR%"
copy /Y "%CONFIG_SRC%" "%AUTOSTART_CONFIG%" >nul
if errorlevel 1 (
    call :log_install "FAIL cannot copy config"
    goto :failed
)
copy /Y "%AGENT_EXE%" "%INSTALLED_EXE%" >nul
if errorlevel 1 (
    call :log_install "FAIL cannot copy exe"
    goto :failed
)
if exist "%QUEUE_FILE%" (
    del /F /Q "%QUEUE_FILE%" >nul 2>&1
    call :log_install "OK cleared queue.json"
)
call :log_install "Step2 OK config and exe copied"
echo   [OK] Config and agent copied.
echo.

echo [Step 3/3] Hidden autostart on login + start agent...
call :log_install "Step3 register-logon-task"
"%INSTALLED_EXE%" -register-logon-task -config "%AUTOSTART_CONFIG%"
if errorlevel 1 (
    call :log_install "WARN register-logon-task failed"
) else (
    call :log_install "OK register-logon-task"
)

call :log_install "Step3 launch-background"
"%INSTALLED_EXE%" -launch-background -config "%AUTOSTART_CONFIG%"
if errorlevel 1 (
    call :log_install "WARN launch-background returned error"
) else (
    call :log_install "OK launch-background returned success"
)

echo   Waiting up to 15s for Ruki-Q-Agent.exe ...
set /a WAIT_SEC=0
:wait_loop
tasklist /FI "IMAGENAME eq Ruki-Q-Agent.exe" /NH 2>nul | findstr /I /C:"Ruki-Q-Agent.exe" >nul
if not errorlevel 1 goto :proc_running
call :log_install "wait second=%WAIT_SEC% tasklist=missing"
timeout /t 1 /nobreak >nul
set /a WAIT_SEC+=1
if %WAIT_SEC% lss 15 goto :wait_loop
goto :proc_missing

:proc_running
call :log_install "OK process RUNNING after %WAIT_SEC%s"
echo.
echo --- Status ---
echo [OK] Ruki-Q-Agent.exe is RUNNING (waited %WAIT_SEC%s)
echo   Task Manager: Details tab -^> Ruki-Q-Agent.exe
echo   Logs: %LOG_DIR%
echo     install.log  spawn.log  agent.log  crash.log  bootstrap.log
"%INSTALLED_EXE%" -status 2>nul
echo.
goto :done

:proc_missing
call :log_install "WARN process missing after 15s — retry launch-background"
"%INSTALLED_EXE%" -launch-background -config "%AUTOSTART_CONFIG%"
timeout /t 5 /nobreak >nul
tasklist /FI "IMAGENAME eq Ruki-Q-Agent.exe" /NH 2>nul | findstr /I /C:"Ruki-Q-Agent.exe" >nul
if not errorlevel 1 goto :proc_running
call :log_install "FAIL process still missing after retry"
echo.
echo [FAIL] Ruki-Q-Agent.exe is NOT running.
echo.
echo   Log files:
echo     %LOG_INSTALL%
echo     %LOG_DIR%\spawn.log
echo     %LOG_AGENT%
echo     %LOG_DIR%\crash.log
echo     %LOG_BOOT%
echo.
echo   Debug: "%INSTALLED_EXE%" -foreground -config "%AUTOSTART_CONFIG%"
echo   Diagnose: "%INSTALLED_EXE%" -diagnose -config "%AUTOSTART_CONFIG%"
"%INSTALLED_EXE%" -diagnose -config "%AUTOSTART_CONFIG%"
goto :showlogs

:showlogs
goto :install_fail

:failed
call :log_install "FAIL install aborted"
pause
exit /b 1

:done
if exist "%AGENT_DIR%BUILD_ID.txt" type "%AGENT_DIR%BUILD_ID.txt"
call :log_install "=== INSTALL complete OK ==="
echo === Install complete ===
pause
exit /b 0

:install_fail
if exist "%AGENT_DIR%BUILD_ID.txt" type "%AGENT_DIR%BUILD_ID.txt"
call :log_install "=== INSTALL FAILED ==="
echo === Install FAILED — see logs above ===
pause
exit /b 1

:log_install
echo %date% %time% %~1>>"%LOG_INSTALL%"
exit /b 0
