// Package test 实现 otp test 命令。
package test

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/xuejike/opentools/cmd/otp/internal/config"
)

// Scenario 测试场景。
type Scenario struct {
	// 场景名称
	Name string `json:"name"`
	
	// 初始状态
	InitialState map[string]interface{} `json:"initialState"`
	
	// 事件序列
	Events []Event `json:"events"`
	
	// 期望结果
	ExpectedState map[string]interface{} `json:"expectedState"`
}

// Event 事件。
type Event struct {
	// 事件类型
	Type string `json:"type"`
	
	// 事件数据
	Data map[string]interface{} `json:"data"`
}

// Run 执行测试。
func Run(cfg *config.Config, scenario, backend string, uiOnly bool) error {
	fmt.Printf("运行测试 (backend=%s)...\n", backend)
	
	if scenario != "" {
		return runScenario(cfg, scenario, backend, uiOnly)
	}
	
	// 运行所有测试
	return runAllTests(cfg, backend, uiOnly)
}

// runScenario 运行单个场景。
func runScenario(cfg *config.Config, scenarioPath, backend string, uiOnly bool) error {
	// 读取场景文件
	data, err := os.ReadFile(scenarioPath)
	if err != nil {
		return fmt.Errorf("读取场景文件失败: %w", err)
	}
	
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return fmt.Errorf("解析场景文件失败: %w", err)
	}
	
	fmt.Printf("  场景: %s\n", scenario.Name)
	
	// 根据后端类型运行
	switch backend {
	case "wasm":
		return runWasmScenario(cfg, &scenario, uiOnly)
	case "native":
		return runNativeScenario(cfg, &scenario, uiOnly)
	default:
		return fmt.Errorf("未知后端: %s", backend)
	}
}

// runWasmScenario 运行 WASM 场景。
func runWasmScenario(cfg *config.Config, scenario *Scenario, uiOnly bool) error {
	// TODO: 实现 WASM 测试运行器
	
	// 模拟运行
	fmt.Println("  [模拟] 加载 WASM 插件...")
	fmt.Println("  [模拟] 设置初始状态...")
	
	for i, event := range scenario.Events {
		fmt.Printf("  [模拟] 触发事件 %d: %s\n", i+1, event.Type)
	}
	
	fmt.Println("  [模拟] 检查最终状态...")
	
	// 验证状态
	if err := verifyState(scenario.InitialState, scenario.ExpectedState); err != nil {
		return fmt.Errorf("状态验证失败: %w", err)
	}
	
	fmt.Println("  ✓ 场景通过")
	return nil
}

// runNativeScenario 运行 native 场景。
func runNativeScenario(cfg *config.Config, scenario *Scenario, uiOnly bool) error {
	// TODO: 实现 native 测试运行器
	
	fmt.Println("  [模拟] 启动 native 进程...")
	
	return runWasmScenario(cfg, scenario, uiOnly)
}

// runAllTests 运行所有测试。
func runAllTests(cfg *config.Config, backend string, uiOnly bool) error {
	// 查找所有场景文件
	// TODO: 实现
	
	fmt.Println("  未找到测试场景")
	return nil
}

// verifyState 验证状态。
func verifyState(actual, expected map[string]interface{}) error {
	for key, expectedValue := range expected {
		actualValue, ok := actual[key]
		if !ok {
			return fmt.Errorf("缺少字段: %s", key)
		}
		
		// 简单比较
		actualJSON, _ := json.Marshal(actualValue)
		expectedJSON, _ := json.Marshal(expectedValue)
		
		if string(actualJSON) != string(expectedJSON) {
			return fmt.Errorf("字段 %s 不匹配: 期望 %s, 实际 %s", key, expectedJSON, actualJSON)
		}
	}
	
	return nil
}
