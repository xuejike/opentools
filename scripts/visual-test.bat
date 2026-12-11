@echo off
REM openTools UI 验证一键脚本 (Windows 版本)
REM 用法: visual-test.bat [子命令] [选项...]
REM
REM 示例:
REM   visual-test.bat verify "主面板" light     执行验证
REM   visual-test.bat analyze design.fig         分析设计规范
REM   visual-test.bat diff v1.fig v2.fig         对比设计文件
REM   visual-test.bat tokens design.fig          导出设计令牌
REM   visual-test.bat export design.fig          导出设计规格

setlocal enabledelayedexpansion

set "SCRIPT_DIR=%~dp0"
set "PROJECT_DIR=%SCRIPT_DIR%.."
set "SPEC_FILE=%PROJECT_DIR%\internal\uitest\testdata\design-spec.json"
set "OUTPUT_DIR=%PROJECT_DIR%\internal\uitest\testdata\reports"

echo ==========================================
echo   openTools UI 验证工具
echo ==========================================
echo.

REM 子命令
set "CMD=%~1"
if "%CMD%"=="" set "CMD=verify"

if /i "%CMD%"=="verify" goto :verify
if /i "%CMD%"=="analyze" goto :analyze
if /i "%CMD%"=="diff" goto :diff
if /i "%CMD%"=="tokens" goto :tokens
if /i "%CMD%"=="export" goto :export
if /i "%CMD%"=="help" goto :help

echo [错误] 未知子命令: %CMD%
echo 可用子命令: verify, analyze, diff, tokens, export
exit /b 2

:verify
REM 验证模式
set "IFACE=%~2"
set "THEME=%~3"
if "%IFACE%"=="" set "IFACE=主面板"
if "%THEME%"=="" set "THEME=light"

echo 子命令: 验证
echo 界面: %IFACE%
echo 主题: %THEME%
echo.

if not exist "%SPEC_FILE%" (
    echo [错误] 设计规格文件不存在: %SPEC_FILE%
    echo 请先运行: uitest export -file design.fig
    exit /b 1
)

if not exist "%OUTPUT_DIR%" mkdir "%OUTPUT_DIR%"

echo 运行验证...
cd /d "%PROJECT_DIR%"
go run ./cmd/uitest verify -iface "%IFACE%" -theme "%THEME%" -out "%OUTPUT_DIR%"

set "TEST_EXIT_CODE=%ERRORLEVEL%"
goto :finish

:analyze
REM 分析模式
set "FILE=%~2"
set "GRID=%~3"
if "%FILE%"=="" (
    echo [错误] 请指定设计文件路径
    echo 用法: visual-test.bat analyze <design.fig> [grid]
    exit /b 2
)
if "%GRID%"=="" set "GRID=8"

echo 子命令: 分析
echo 设计文件: %FILE%
echo 网格大小: %GRID%px
echo.

cd /d "%PROJECT_DIR%"
go run ./cmd/uitest analyze -file "%FILE%" -grid %GRID%

set "TEST_EXIT_CODE=%ERRORLEVEL%"
goto :finish

:diff
REM 对比模式
set "BEFORE=%~2"
set "AFTER=%~3"
set "PAGE=%~4"
if "%BEFORE%"=="" (
    echo [错误] 请指定旧版设计文件
    echo 用法: visual-test.bat diff <before.fig> <after.fig> [page]
    exit /b 2
)

echo 子命令: 对比
echo 旧版: %BEFORE%
echo 新版: %AFTER%
if not "%PAGE%"=="" echo 页面: %PAGE%
echo.

cd /d "%PROJECT_DIR%"
go run ./cmd/uitest diff -before "%BEFORE%" -after "%AFTER%" -page "%PAGE%"

set "TEST_EXIT_CODE=%ERRORLEVEL%"
goto :finish

:tokens
REM 令牌导出模式
set "FILE=%~2"
set "FORMAT=%~3"
if "%FILE%"=="" (
    echo [错误] 请指定设计文件路径
    echo 用法: visual-test.bat tokens <design.fig> [css^|tailwind^|dtcg]
    exit /b 2
)
if "%FORMAT%"=="" set "FORMAT=css"

echo 子命令: 导出令牌
echo 设计文件: %FILE%
echo 格式: %FORMAT%
echo.

cd /d "%PROJECT_DIR%"
go run ./cmd/uitest tokens -file "%FILE%" -format "%FORMAT%"

set "TEST_EXIT_CODE=%ERRORLEVEL%"
goto :finish

:export
REM 规格导出模式
set "FILE=%~2"
if "%FILE%"=="" (
    echo [错误] 请指定设计文件路径
    echo 用法: visual-test.bat export <design.fig>
    exit /b 2
)

echo 子命令: 导出规格
echo 设计文件: %FILE%
echo.

cd /d "%PROJECT_DIR%"
go run ./cmd/uitest export -file "%FILE%" -out "%SPEC_FILE%"

set "TEST_EXIT_CODE=%ERRORLEVEL%"
goto :finish

:help
echo 用法: visual-test.bat [子命令] [选项...]
echo.
echo 子命令:
echo   verify [界面] [主题]    执行 UI 验证（默认: 主面板 light）
echo   analyze [文件] [网格]   分析设计规范（默认网格: 8px）
echo   diff [旧版] [新版]      对比设计文件
echo   tokens [文件] [格式]    导出设计令牌（默认: css）
echo   export [文件]           导出设计规格 JSON
echo   help                    显示此帮助
echo.
echo 示例:
echo   visual-test.bat verify "主面板" light
echo   visual-test.bat analyze design.fig 8
echo   visual-test.bat diff v1.fig v2.fig "首页"
echo   visual-test.bat tokens design.fig tailwind
echo   visual-test.bat export design.fig
exit /b 0

:finish
echo.
echo ==========================================
if %TEST_EXIT_CODE% EQU 0 (
    echo [成功] 操作完成
) else (
    echo [失败] 操作失败（退出码: %TEST_EXIT_CODE%）
)
echo ==========================================
exit /b %TEST_EXIT_CODE%
