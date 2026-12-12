// Package main 导出函数文件
// 提供供其他插件调用的函数接口
package main

import "encoding/json"

// funcAdd 加法函数
func funcAdd(args json.RawMessage) (json.RawMessage, error) {
	var req struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, _ := json.Marshal(map[string]int{"result": req.A + req.B})
	return result, nil
}

// funcMultiply 乘法函数
func funcMultiply(args json.RawMessage) (json.RawMessage, error) {
	var req struct {
		A int `json:"a"`
		B int `json:"b"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	result, _ := json.Marshal(map[string]int{"result": req.A * req.B})
	return result, nil
}

// funcGetCounter 获取计数器值
func funcGetCounter(args json.RawMessage) (json.RawMessage, error) {
	result, _ := json.Marshal(map[string]int{"value": counter})
	return result, nil
}

// funcSetCounter 设置计数器值
func funcSetCounter(args json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Value int `json:"value"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		return nil, err
	}
	counter = req.Value
	recordCounter()
	renderCounter()
	result, _ := json.Marshal(map[string]any{"ok": true, "value": counter})
	return result, nil
}
