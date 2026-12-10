// Package main 提供基准测试回归检查。
// 比较当前基准结果与基线文件，回归超过 20% 则失败。
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Benchmark 表示一个基准测试结果。
type Benchmark struct {
	Name     string
	Ops      int
	NsPerOp  float64
	BytesPer int64
	AllocsPer int64
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("用法: benchcheck <当前结果> <基线文件>")
		os.Exit(1)
	}

	current, err := parseBenchmark(os.Args[1])
	if err != nil {
		fmt.Printf("解析当前结果失败: %v\n", err)
		os.Exit(1)
	}

	baseline, err := parseBenchmark(os.Args[2])
	if err != nil {
		fmt.Printf("解析基线文件失败: %v\n", err)
		os.Exit(1)
	}

	// 比较
	hasRegression := false
	fmt.Println("基准测试结果对比:")
	fmt.Println("=" + strings.Repeat("=", 79))
	fmt.Printf("%-40s %15s %15s %10s\n", "基准测试", "当前", "基线", "变化")
	fmt.Println("-" + strings.Repeat("-", 79))

	for name, curr := range current {
		base, ok := baseline[name]
		if !ok {
			fmt.Printf("%-40s %15s %15s %10s\n", name, formatNs(curr.NsPerOp), "N/A", "新增")
			continue
		}

		change := (curr.NsPerOp - base.NsPerOp) / base.NsPerOp * 100
		status := "✓"
		if change > 20 {
			status = "✗ 回归"
			hasRegression = true
		} else if change < -10 {
			status = "↑ 改进"
		}

		fmt.Printf("%-40s %15s %15s %+9.1f%% %s\n",
			truncate(name, 40),
			formatNs(curr.NsPerOp),
			formatNs(base.NsPerOp),
			change,
			status,
		)
	}

	fmt.Println("=" + strings.Repeat("=", 79))

	if hasRegression {
		fmt.Println("\n❌ 基准测试回归超过 20%，请检查性能问题")
		os.Exit(1)
	}
	fmt.Println("\n✓ 基准测试通过")
}

func parseBenchmark(path string) (map[string]Benchmark, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	results := make(map[string]Benchmark)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		name := fields[0]
		// 去掉 -N 后缀
		if idx := strings.LastIndex(name, "-"); idx > 0 {
			name = name[:idx]
		}

		b := Benchmark{Name: name}
		b.Ops, _ = strconv.Atoi(fields[1])

		for i := 2; i < len(fields); i += 2 {
			if i+1 >= len(fields) {
				break
			}
			val := fields[i]
			unit := fields[i+1]

			switch unit {
			case "ns/op":
				b.NsPerOp, _ = strconv.ParseFloat(val, 64)
			case "B/op":
				b.BytesPer, _ = strconv.ParseInt(val, 10, 64)
			case "allocs/op":
				b.AllocsPer, _ = strconv.ParseInt(val, 10, 64)
			}
		}
		results[name] = b
	}
	return results, scanner.Err()
}

func formatNs(ns float64) string {
	if ns < 1000 {
		return fmt.Sprintf("%.0f ns", ns)
	}
	if ns < 1000000 {
		return fmt.Sprintf("%.2f µs", ns/1000)
	}
	return fmt.Sprintf("%.2f ms", ns/1000000)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
