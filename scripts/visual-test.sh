#!/usr/bin/env bash
# openTools UI 验证一键脚本 (Linux/macOS 版本)
# 用法: ./visual-test.sh [子命令] [选项...]
#
# 示例:
#   ./visual-test.sh verify "主面板" light     执行验证
#   ./visual-test.sh analyze design.fig         分析设计规范
#   ./visual-test.sh diff v1.fig v2.fig         对比设计文件
#   ./visual-test.sh tokens design.fig          导出设计令牌
#   ./visual-test.sh export design.fig          导出设计规格

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$SCRIPT_DIR/.."
SPEC_FILE="$PROJECT_DIR/internal/uitest/testdata/design-spec.json"
OUTPUT_DIR="$PROJECT_DIR/internal/uitest/testdata/reports"

echo "=========================================="
echo "  openTools UI 验证工具"
echo "=========================================="
echo ""

# 子命令
CMD="${1:-verify}"

case "$CMD" in
  verify|v)
    echo "子命令: 验证"
    IFACE="${2:-主面板}"
    THEME="${3:-light}"
    echo "界面: $IFACE"
    echo "主题: $THEME"
    echo ""

    if [ ! -f "$SPEC_FILE" ]; then
      echo "[错误] 设计规格文件不存在: $SPEC_FILE"
      echo "请先运行: ./visual-test.sh export design.fig"
      exit 1
    fi

    mkdir -p "$OUTPUT_DIR"

    echo "运行验证..."
    cd "$PROJECT_DIR"
    go run ./cmd/uitest verify -iface "$IFACE" -theme "$THEME" -out "$OUTPUT_DIR"
    ;;

  analyze|a)
    FILE="${2:?请指定设计文件路径}"
    GRID="${3:-8}"
    echo "子命令: 分析"
    echo "设计文件: $FILE"
    echo "网格大小: ${GRID}px"
    echo ""

    cd "$PROJECT_DIR"
    go run ./cmd/uitest analyze -file "$FILE" -grid "$GRID"
    ;;

  diff|d)
    BEFORE="${2:?请指定旧版设计文件}"
    AFTER="${3:?请指定新版设计文件}"
    PAGE="${4:-}"
    echo "子命令: 对比"
    echo "旧版: $BEFORE"
    echo "新版: $AFTER"
    [ -n "$PAGE" ] && echo "页面: $PAGE"
    echo ""

    cd "$PROJECT_DIR"
    go run ./cmd/uitest diff -before "$BEFORE" -after "$AFTER" -page "$PAGE"
    ;;

  tokens|t)
    FILE="${2:?请指定设计文件路径}"
    FORMAT="${3:-css}"
    echo "子命令: 导出令牌"
    echo "设计文件: $FILE"
    echo "格式: $FORMAT"
    echo ""

    cd "$PROJECT_DIR"
    go run ./cmd/uitest tokens -file "$FILE" -format "$FORMAT"
    ;;

  export|e)
    FILE="${2:?请指定设计文件路径}"
    echo "子命令: 导出规格"
    echo "设计文件: $FILE"
    echo ""

    cd "$PROJECT_DIR"
    go run ./cmd/uitest export -file "$FILE" -out "$SPEC_FILE"
    ;;

  help|h|--help|-help)
    echo "用法: ./visual-test.sh [子命令] [选项...]"
    echo ""
    echo "子命令:"
    echo "  verify [界面] [主题]    执行 UI 验证（默认: 主面板 light）"
    echo "  analyze [文件] [网格]   分析设计规范（默认网格: 8px）"
    echo "  diff [旧版] [新版]      对比设计文件"
    echo "  tokens [文件] [格式]    导出设计令牌（默认: css）"
    echo "  export [文件]           导出设计规格 JSON"
    echo "  help                    显示此帮助"
    echo ""
    echo "示例:"
    echo "  ./visual-test.sh verify \"主面板\" light"
    echo "  ./visual-test.sh analyze design.fig 8"
    echo "  ./visual-test.sh diff v1.fig v2.fig \"首页\""
    echo "  ./visual-test.sh tokens design.fig tailwind"
    echo "  ./visual-test.sh export design.fig"
    exit 0
    ;;

  *)
    echo "[错误] 未知子命令: $CMD"
    echo "可用子命令: verify, analyze, diff, tokens, export"
    exit 2
    ;;
esac

EXIT_CODE=$?
echo ""
echo "=========================================="
if [ $EXIT_CODE -eq 0 ]; then
  echo "[成功] 操作完成"
else
  echo "[失败] 操作失败（退出码: $EXIT_CODE）"
fi
echo "=========================================="
exit $EXIT_CODE
