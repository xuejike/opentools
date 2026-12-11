@echo off
REM UI 视觉验证脚本 (Windows 版本)
REM 用法: visual-test.bat [界面名] [主题]
REM 示例: visual-test.bat "主面板" light

setlocal enabledelayedexpansion

set "SCRIPT_DIR=%~dp0"
set "PROJECT_DIR=%SCRIPT_DIR%.."
set "SPEC_FILE=%PROJECT_DIR%\internal\uitest\testdata\design-spec.json"
set "OUTPUT_DIR=%PROJECT_DIR%\internal\uitest\testdata\reports"

echo ==========================================
echo   openTools UI 视觉验证
echo ==========================================
echo.

REM 参数
set "IFACE=%~1"
set "THEME=%~2"
if "%IFACE%"=="" set "IFACE=主面板"
if "%THEME%"=="" set "THEME=light"

echo 界面: %IFACE%
echo 主题: %THEME%
echo.

REM 检查设计规格文件
if not exist "%SPEC_FILE%" (
    echo [错误] 设计规格文件不存在: %SPEC_FILE%
    echo 请先运行: node scripts/export-design-spec.mjs
    exit /b 1
)

REM 创建输出目录
if not exist "%OUTPUT_DIR%" mkdir "%OUTPUT_DIR%"

REM 运行验证
echo 运行验证...
echo.

cd /d "%PROJECT_DIR%"
go run ./cmd/uitest -iface "%IFACE%" -theme "%THEME%" -out "%OUTPUT_DIR%"

set "TEST_EXIT_CODE=%ERRORLEVEL%"

echo.
echo ==========================================

if %TEST_EXIT_CODE% EQU 0 (
    echo [成功] 验证通过
) else (
    echo [失败] 验证失败
    echo.
    echo 查看报告: %OUTPUT_DIR%
)

echo ==========================================

exit /b %TEST_EXIT_CODE%
