@echo off
REM 视觉回归测试脚本 (Windows 版本)
REM 用法: visual-test.bat [test-name]

setlocal enabledelayedexpansion

set "SCRIPT_DIR=%~dp0"
set "PROJECT_DIR=%SCRIPT_DIR%.."
set "TESTDATA_DIR=%PROJECT_DIR%\internal\uitest\testdata"
set "DESIGNS_DIR=%TESTDATA_DIR%\designs"
set "DIFFS_DIR=%TESTDATA_DIR%\diffs"

echo ==========================================
echo   openTools 视觉回归测试
echo ==========================================
echo.

REM 检查设计稿目录
if not exist "%DESIGNS_DIR%" (
    echo [警告] 设计稿目录不存在: %DESIGNS_DIR%
    echo.
    echo 请按照以下步骤导出设计稿：
    echo.
    echo 1. 打开 Figma 文件: %PROJECT_DIR%\docs\UI.fig
    echo 2. 选择要导出的画板（页面）
    echo 3. 在右侧面板中找到 "Export" 部分
    echo 4. 选择导出格式为 PNG
    echo 5. 设置导出比例为 1x
    echo 6. 点击 "Export" 按钮
    echo 7. 将导出的 PNG 文件保存到: %DESIGNS_DIR%
    echo.
    echo 建议的文件命名：
    echo   - 主面板亮色: panel_light.png
    echo   - 主面板暗色: panel_dark.png
    echo.
    set /p CONTINUE="是否继续运行测试（跳过视觉测试）? [y/N] "
    if /i not "!CONTINUE!"=="y" exit /b 1
)

REM 创建差异输出目录
if not exist "%DIFFS_DIR%" mkdir "%DIFFS_DIR%"

REM 运行测试
echo 运行视觉回归测试...
echo.

cd /d "%PROJECT_DIR%"

if "%~1"=="" (
    REM 运行所有视觉测试
    go test -v ./internal/uitest/
) else (
    REM 运行指定测试
    echo 运行测试: %~1
    go test -v -run "%~1" ./internal/uitest/
)

set "TEST_EXIT_CODE=%ERRORLEVEL%"

echo.
echo ==========================================

if %TEST_EXIT_CODE% EQU 0 (
    echo [成功] 所有视觉测试通过
) else (
    echo [失败] 视觉测试失败
    echo.
    echo 差异图像已保存到: %DIFFS_DIR%
    echo.
    echo 查看差异：
    if exist "%DIFFS_DIR%" (
        dir /b "%DIFFS_DIR%" 2>nul
    )
)

echo ==========================================

exit /b %TEST_EXIT_CODE%
