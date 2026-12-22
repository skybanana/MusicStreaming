@echo off
setlocal
for /f "delims=" %%i in ('node -p "require(process.argv[1]).K6_WEB_DASHBOARD" "%~dp0playback-config.json"') do set "K6_WEB_DASHBOARD=%%i"
for /f "delims=" %%i in ('node -p "require(process.argv[1]).K6_WEB_DASHBOARD_EXPORT" "%~dp0playback-config.json"') do set "K6_WEB_DASHBOARD_EXPORT=%%i"
k6 run --out "json=%~dp0results.json" "%~dp0playback-load.js"
set "K6_EXIT_CODE=%errorlevel%"
echo HTTP status counts:
node -e "const fs=require('fs'),rl=require('readline');const counts={};rl.createInterface({input:fs.createReadStream(process.argv[1])}).on('line',line=>{const item=JSON.parse(line);if(item.type==='Point'&&item.metric==='http_reqs'){const status=item.data.tags.status;counts[status]=(counts[status]||0)+1}}).on('close',()=>console.log(counts));" "%~dp0results.json"
exit /b %K6_EXIT_CODE%
