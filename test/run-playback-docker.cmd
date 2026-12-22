@echo off
setlocal
for /f "delims=" %%i in ('powershell -NoProfile -Command "Get-Date -Format yyyyMMdd-HHmmss-fff"') do set "RUN_ID=%%i"
docker compose -f "%~dp0..\compose.yaml" run --rm -e "K6_WEB_DASHBOARD_PORT=-1" -e "K6_WEB_DASHBOARD_EXPORT=/results/%RUN_ID%.html" k6 run --out "json=/results/%RUN_ID%.json" /scripts/playback-load.js %*
set "K6_EXIT_CODE=%errorlevel%"
echo HTML report: %~dp0load-results\%RUN_ID%.html
echo JSON results: %~dp0load-results\%RUN_ID%.json
exit /b %K6_EXIT_CODE%
