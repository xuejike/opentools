#!/bin/bash
# 视觉回归测试脚本
# 用法: ./scripts/visual-test.sh [test-name]

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
TESTDATA_DIR="$PROJECT_DIR/internal/uitest/testdata"
DESIGNS_DIR="$TESTDATA_DIR/designs"
DIFFS_DIR="$TESTDATA_DIR/diffs"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=========================================="
echo "  openTools 视觉回归测试"
echo "=========================================="
echo ""

# 检查设计稿目录
if [ ! -d "$DESIGNS_DIR" ]; then
    echo -e "${YELLOW}设计稿目录不存在: $DESIGNS_DIR${NC}"
    echo ""
    echo "请按照以下步骤导出设计稿："
    echo ""
    echo "1. 打开 Figma 文件: $PROJECT_DIR/docs/UI.fig"
    echo "2. 选择要导出的画板（页面）"
    echo "3. 在右侧面板中找到 'Export' 部分"
    echo "4. 选择导出格式为 PNG"
    echo "5. 设置导出比例为 1x"
    echo "6. 点击 'Export' 按钮"
    echo "7. 将导出的 PNG 文件保存到: $DESIGNS_DIR"
    echo ""
    echo "建议的文件命名："
    echo "  - 主面板亮色: panel_light.png"
    echo "  - 主面板暗色: panel_dark.png"
    echo ""
    read -p "是否继续运行测试（跳过视觉测试）? [y/N] " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
fi

# 创建差异输出目录
mkdir -p "$DIFFS_DIR"

# 运行测试
echo "运行视觉回归测试..."
echo ""

cd "$PROJECT_DIR"

if [ -n "$1" ]; then
    # 运行指定测试
    echo "运行测试: $1"
    go test -v -run "$1" ./internal/uitest/
else
    # 运行所有视觉测试
    go test -v ./internal/uitest/
fi

TEST_EXIT_CODE=$?

echo ""
echo "=========================================="

if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo -e "${GREEN}✓ 所有视觉测试通过${NC}"
else
    echo -e "${RED}✗ 视觉测试失败${NC}"
    echo ""
    echo "差异图像已保存到: $DIFFS_DIR"
    echo ""
    echo "查看差异："
    if [ -d "$DIFFS_DIR" ] && [ "$(ls -A "$DIFFS_DIR" 2>/dev/null)" ]; then
        ls -lh "$DIFFS_DIR"
    fi
fi

echo "=========================================="

exit $TEST_EXIT_CODE
