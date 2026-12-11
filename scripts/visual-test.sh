#!/bin/bash
# UI 视觉验证脚本
# 用法: ./scripts/visual-test.sh [界面名] [主题]
# 示例: ./scripts/visual-test.sh "主面板" light

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
SPEC_FILE="$PROJECT_DIR/internal/uitest/testdata/design-spec.json"
OUTPUT_DIR="$PROJECT_DIR/internal/uitest/testdata/reports"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=========================================="
echo "  openTools UI 视觉验证"
echo "=========================================="
echo ""

# 参数
IFACE="${1:-主面板}"
THEME="${2:-light}"

echo "界面: $IFACE"
echo "主题: $THEME"
echo ""

# 检查设计规格文件
if [ ! -f "$SPEC_FILE" ]; then
    echo -e "${RED}[错误] 设计规格文件不存在: $SPEC_FILE${NC}"
    echo "请先运行: node scripts/export-design-spec.mjs"
    exit 1
fi

# 创建输出目录
mkdir -p "$OUTPUT_DIR"

# 运行验证
echo "运行验证..."
echo ""

cd "$PROJECT_DIR"
go run ./cmd/uitest -iface "$IFACE" -theme "$THEME" -out "$OUTPUT_DIR"

TEST_EXIT_CODE=$?

echo ""
echo "=========================================="

if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo -e "${GREEN}✓ 验证通过${NC}"
else
    echo -e "${RED}✗ 验证失败${NC}"
    echo ""
    echo "查看报告: $OUTPUT_DIR"
fi

echo "=========================================="

exit $TEST_EXIT_CODE
