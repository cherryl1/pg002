@echo off
setlocal
cd /d "%~dp0"
if not defined PG002_API_TARGET set "PG002_API_TARGET=http://127.0.0.1:8081"
if not exist "node_modules\vite\bin\vite.js" (
    echo Missing Vite. Run pnpm install --frozen-lockfile in the web folder.
    exit /b 1
)
set "NODE_BIN="
for %%N in (node.exe) do set "NODE_BIN=%%~$PATH:N"
if defined NODE_BIN goto run
set "RUNTIME_FILE=%USERPROFILE%\.cache\codex-runtimes\codex-primary-runtime\selected-framework"
if not exist "%RUNTIME_FILE%" goto missing
set "FRAMEWORK="
set /p "FRAMEWORK="<"%RUNTIME_FILE%"
if not defined FRAMEWORK goto missing
set "NODE_BIN=%FRAMEWORK%\dependencies\node\bin\node.exe"
if not exist "%NODE_BIN%" goto missing
:run
"%NODE_BIN%" node_modules\vite\bin\vite.js --host 127.0.0.1 --port 5173 --strictPort
exit /b %ERRORLEVEL%
:missing
echo Node.js not found. Install Node.js 22.12+ or 24 and restart the terminal.
exit /b 1
