// Package calc 提供单位换算功能。
package calc

import (
	"fmt"
	"strings"
)

// UnitRegistry 单位注册表。
type UnitRegistry struct {
	// 单位类别：类别名 -> 单位表
	categories map[string]*UnitCategory
}

// UnitCategory 单位类别。
type UnitCategory struct {
	Name  string
	Units map[string]*Unit
}

// Unit 单位定义。
type Unit struct {
	Name       string
	Symbol     string
	ToBase     func(float64) float64 // 转换到基准单位
	FromBase   func(float64) float64 // 从基准单位转换
}

// NewUnitRegistry 创建单位注册表。
func NewUnitRegistry() *UnitRegistry {
	r := &UnitRegistry{
		categories: make(map[string]*UnitCategory),
	}
	
	// 初始化内置单位
	r.registerBuiltinUnits()
	
	return r
}

// registerBuiltinUnits 注册内置单位。
func (r *UnitRegistry) registerBuiltinUnits() {
	// 长度
	length := &UnitCategory{
		Name:  "length",
		Units: make(map[string]*Unit),
	}
	
	// 基准单位：米
	length.Units["m"] = &Unit{
		Name:     "meter",
		Symbol:   "m",
		ToBase:   func(v float64) float64 { return v },
		FromBase: func(v float64) float64 { return v },
	}
	length.Units["km"] = &Unit{
		Name:     "kilometer",
		Symbol:   "km",
		ToBase:   func(v float64) float64 { return v * 1000 },
		FromBase: func(v float64) float64 { return v / 1000 },
	}
	length.Units["cm"] = &Unit{
		Name:     "centimeter",
		Symbol:   "cm",
		ToBase:   func(v float64) float64 { return v / 100 },
		FromBase: func(v float64) float64 { return v * 100 },
	}
	length.Units["mm"] = &Unit{
		Name:     "millimeter",
		Symbol:   "mm",
		ToBase:   func(v float64) float64 { return v / 1000 },
		FromBase: func(v float64) float64 { return v * 1000 },
	}
	length.Units["mi"] = &Unit{
		Name:     "mile",
		Symbol:   "mi",
		ToBase:   func(v float64) float64 { return v * 1609.344 },
		FromBase: func(v float64) float64 { return v / 1609.344 },
	}
	length.Units["yd"] = &Unit{
		Name:     "yard",
		Symbol:   "yd",
		ToBase:   func(v float64) float64 { return v * 0.9144 },
		FromBase: func(v float64) float64 { return v / 0.9144 },
	}
	length.Units["ft"] = &Unit{
		Name:     "foot",
		Symbol:   "ft",
		ToBase:   func(v float64) float64 { return v * 0.3048 },
		FromBase: func(v float64) float64 { return v / 0.3048 },
	}
	length.Units["in"] = &Unit{
		Name:     "inch",
		Symbol:   "in",
		ToBase:   func(v float64) float64 { return v * 0.0254 },
		FromBase: func(v float64) float64 { return v / 0.0254 },
	}
	
	r.categories["length"] = length
	
	// 重量
	weight := &UnitCategory{
		Name:  "weight",
		Units: make(map[string]*Unit),
	}
	
	// 基准单位：千克
	weight.Units["kg"] = &Unit{
		Name:     "kilogram",
		Symbol:   "kg",
		ToBase:   func(v float64) float64 { return v },
		FromBase: func(v float64) float64 { return v },
	}
	weight.Units["g"] = &Unit{
		Name:     "gram",
		Symbol:   "g",
		ToBase:   func(v float64) float64 { return v / 1000 },
		FromBase: func(v float64) float64 { return v * 1000 },
	}
	weight.Units["mg"] = &Unit{
		Name:     "milligram",
		Symbol:   "mg",
		ToBase:   func(v float64) float64 { return v / 1000000 },
		FromBase: func(v float64) float64 { return v * 1000000 },
	}
	weight.Units["t"] = &Unit{
		Name:     "ton",
		Symbol:   "t",
		ToBase:   func(v float64) float64 { return v * 1000 },
		FromBase: func(v float64) float64 { return v / 1000 },
	}
	weight.Units["lb"] = &Unit{
		Name:     "pound",
		Symbol:   "lb",
		ToBase:   func(v float64) float64 { return v * 0.45359237 },
		FromBase: func(v float64) float64 { return v / 0.45359237 },
	}
	weight.Units["oz"] = &Unit{
		Name:     "ounce",
		Symbol:   "oz",
		ToBase:   func(v float64) float64 { return v * 0.028349523125 },
		FromBase: func(v float64) float64 { return v / 0.028349523125 },
	}
	
	r.categories["weight"] = weight
	
	// 温度
	temp := &UnitCategory{
		Name:  "temperature",
		Units: make(map[string]*Unit),
	}
	
	// 基准单位：开尔文
	temp.Units["K"] = &Unit{
		Name:     "kelvin",
		Symbol:   "K",
		ToBase:   func(v float64) float64 { return v },
		FromBase: func(v float64) float64 { return v },
	}
	temp.Units["C"] = &Unit{
		Name:     "celsius",
		Symbol:   "°C",
		ToBase:   func(v float64) float64 { return v + 273.15 },
		FromBase: func(v float64) float64 { return v - 273.15 },
	}
	temp.Units["F"] = &Unit{
		Name:     "fahrenheit",
		Symbol:   "°F",
		ToBase:   func(v float64) float64 { return (v - 32) * 5 / 9 + 273.15 },
		FromBase: func(v float64) float64 { return (v - 273.15) * 9 / 5 + 32 },
	}
	
	r.categories["temperature"] = temp
	
	// 时间
	time := &UnitCategory{
		Name:  "time",
		Units: make(map[string]*Unit),
	}
	
	// 基准单位：秒
	time.Units["s"] = &Unit{
		Name:     "second",
		Symbol:   "s",
		ToBase:   func(v float64) float64 { return v },
		FromBase: func(v float64) float64 { return v },
	}
	time.Units["ms"] = &Unit{
		Name:     "millisecond",
		Symbol:   "ms",
		ToBase:   func(v float64) float64 { return v / 1000 },
		FromBase: func(v float64) float64 { return v * 1000 },
	}
	time.Units["min"] = &Unit{
		Name:     "minute",
		Symbol:   "min",
		ToBase:   func(v float64) float64 { return v * 60 },
		FromBase: func(v float64) float64 { return v / 60 },
	}
	time.Units["h"] = &Unit{
		Name:     "hour",
		Symbol:   "h",
		ToBase:   func(v float64) float64 { return v * 3600 },
		FromBase: func(v float64) float64 { return v / 3600 },
	}
	time.Units["d"] = &Unit{
		Name:     "day",
		Symbol:   "d",
		ToBase:   func(v float64) float64 { return v * 86400 },
		FromBase: func(v float64) float64 { return v / 86400 },
	}
	
	r.categories["time"] = time
	
	// 面积
	area := &UnitCategory{
		Name:  "area",
		Units: make(map[string]*Unit),
	}
	
	// 基准单位：平方米
	area.Units["m2"] = &Unit{
		Name:     "square_meter",
		Symbol:   "m²",
		ToBase:   func(v float64) float64 { return v },
		FromBase: func(v float64) float64 { return v },
	}
	area.Units["km2"] = &Unit{
		Name:     "square_kilometer",
		Symbol:   "km²",
		ToBase:   func(v float64) float64 { return v * 1000000 },
		FromBase: func(v float64) float64 { return v / 1000000 },
	}
	area.Units["cm2"] = &Unit{
		Name:     "square_centimeter",
		Symbol:   "cm²",
		ToBase:   func(v float64) float64 { return v / 10000 },
		FromBase: func(v float64) float64 { return v * 10000 },
	}
	area.Units["ha"] = &Unit{
		Name:     "hectare",
		Symbol:   "ha",
		ToBase:   func(v float64) float64 { return v * 10000 },
		FromBase: func(v float64) float64 { return v / 10000 },
	}
	area.Units["acre"] = &Unit{
		Name:     "acre",
		Symbol:   "acre",
		ToBase:   func(v float64) float64 { return v * 4046.8564224 },
		FromBase: func(v float64) float64 { return v / 4046.8564224 },
	}
	
	r.categories["area"] = area
	
	// 体积
	volume := &UnitCategory{
		Name:  "volume",
		Units: make(map[string]*Unit),
	}
	
	// 基准单位：升
	volume.Units["L"] = &Unit{
		Name:     "liter",
		Symbol:   "L",
		ToBase:   func(v float64) float64 { return v },
		FromBase: func(v float64) float64 { return v },
	}
	volume.Units["mL"] = &Unit{
		Name:     "milliliter",
		Symbol:   "mL",
		ToBase:   func(v float64) float64 { return v / 1000 },
		FromBase: func(v float64) float64 { return v * 1000 },
	}
	volume.Units["gal"] = &Unit{
		Name:     "gallon",
		Symbol:   "gal",
		ToBase:   func(v float64) float64 { return v * 3.785411784 },
		FromBase: func(v float64) float64 { return v / 3.785411784 },
	}
	
	r.categories["volume"] = volume
	
	// 速度
	speed := &UnitCategory{
		Name:  "speed",
		Units: make(map[string]*Unit),
	}
	
	// 基准单位：米/秒
	speed.Units["m/s"] = &Unit{
		Name:     "meter_per_second",
		Symbol:   "m/s",
		ToBase:   func(v float64) float64 { return v },
		FromBase: func(v float64) float64 { return v },
	}
	speed.Units["km/h"] = &Unit{
		Name:     "kilometer_per_hour",
		Symbol:   "km/h",
		ToBase:   func(v float64) float64 { return v / 3.6 },
		FromBase: func(v float64) float64 { return v * 3.6 },
	}
	speed.Units["mph"] = &Unit{
		Name:     "mile_per_hour",
		Symbol:   "mph",
		ToBase:   func(v float64) float64 { return v * 0.44704 },
		FromBase: func(v float64) float64 { return v / 0.44704 },
	}
	speed.Units["kn"] = &Unit{
		Name:     "knot",
		Symbol:   "kn",
		ToBase:   func(v float64) float64 { return v * 0.514444 },
		FromBase: func(v float64) float64 { return v / 0.514444 },
	}
	
	r.categories["speed"] = speed
}

// Convert 单位转换。
func (r *UnitRegistry) Convert(value float64, from, to string) (float64, error) {
	// 查找单位
	var fromUnit, toUnit *Unit
	var category *UnitCategory
	
	for _, cat := range r.categories {
		if u, ok := cat.Units[from]; ok {
			fromUnit = u
			category = cat
		}
		if u, ok := cat.Units[to]; ok {
			toUnit = u
			if category == nil {
				category = cat
			}
		}
	}
	
	if fromUnit == nil {
		return 0, fmt.Errorf("未知单位: %s", from)
	}
	if toUnit == nil {
		return 0, fmt.Errorf("未知单位: %s", to)
	}
	if category == nil || fromUnit == nil || toUnit == nil {
		return 0, fmt.Errorf("无法转换: %s 到 %s", from, to)
	}
	
	// 转换到基准单位，再转换到目标单位
	baseValue := fromUnit.ToBase(value)
	return toUnit.FromBase(baseValue), nil
}

// ParseUnitExpr 解析单位表达式，如 "100 km to m"。
func (r *UnitRegistry) ParseUnitExpr(expr string) (value float64, from, to string, err error) {
	// 简单解析：数字 单位 to 单位
	parts := strings.Fields(expr)
	if len(parts) != 4 || strings.ToLower(parts[2]) != "to" {
		return 0, "", "", fmt.Errorf("无效的单位表达式: %s", expr)
	}
	
	// 解析数字
	_, err = fmt.Sscanf(parts[0], "%f", &value)
	if err != nil {
		return 0, "", "", fmt.Errorf("无效的数字: %s", parts[0])
	}
	
	return value, parts[1], parts[3], nil
}
