// Package syncdata 提供同步表要求校验。
package syncdata

import (
	"errors"
	"fmt"
	"strings"
)

// 表要求校验错误
var (
	ErrTableNotFound      = errors.New("table not found")
	ErrTableMissingFields = errors.New("table missing required fields")
	ErrTableInvalidType   = errors.New("table field type invalid")
)

// TableRequirement 表要求定义。
type TableRequirement struct {
	// 表名
	TableName string
	
	// 必需字段
	RequiredFields []FieldRequirement
	
	// 可选字段
	OptionalFields []FieldRequirement
}

// FieldRequirement 字段要求。
type FieldRequirement struct {
	// 字段名
	Name string
	
	// 字段类型
	Type string // string, int, float, bool, timestamp, blob
	
	// 是否可为空
	Nullable bool
	
	// 默认值
	DefaultValue interface{}
	
	// 描述
	Description string
}

// TableSchema 表 Schema。
type TableSchema struct {
	// 表名
	TableName string
	
	// 字段列表
	Fields []FieldSchema
}

// FieldSchema 字段 Schema。
type FieldSchema struct {
	// 字段名
	Name string
	
	// 字段类型
	Type string
	
	// 是否可为空
	Nullable bool
}

// DefaultSyncTableRequirements 返回默认同步表要求。
func DefaultSyncTableRequirements() []*TableRequirement {
	return []*TableRequirement{
		{
			TableName: "_ot_outbox",
			RequiredFields: []FieldRequirement{
				{Name: "id", Type: "string", Description: "变更 ID"},
				{Name: "plugin_id", Type: "string", Description: "插件 ID"},
				{Name: "table_name", Type: "string", Description: "表名"},
				{Name: "operation", Type: "string", Description: "操作类型"},
				{Name: "record_id", Type: "string", Description: "记录 ID"},
				{Name: "data", Type: "blob", Description: "变更数据"},
				{Name: "timestamp", Type: "timestamp", Description: "时间戳"},
				{Name: "device_id", Type: "string", Description: "设备 ID"},
			},
		},
		{
			TableName: "_ot_conflicts",
			RequiredFields: []FieldRequirement{
				{Name: "id", Type: "string", Description: "冲突 ID"},
				{Name: "plugin_id", Type: "string", Description: "插件 ID"},
				{Name: "table_name", Type: "string", Description: "表名"},
				{Name: "record_id", Type: "string", Description: "记录 ID"},
				{Name: "local_data", Type: "blob", Description: "本地数据"},
				{Name: "remote_data", Type: "blob", Description: "远程数据"},
				{Name: "created_at", Type: "timestamp", Description: "创建时间"},
			},
		},
		{
			TableName: "_ot_pending",
			RequiredFields: []FieldRequirement{
				{Name: "id", Type: "string", Description: "待同步 ID"},
				{Name: "plugin_id", Type: "string", Description: "插件 ID"},
				{Name: "table_name", Type: "string", Description: "表名"},
				{Name: "record_id", Type: "string", Description: "记录 ID"},
				{Name: "operation", Type: "string", Description: "操作类型"},
				{Name: "data", Type: "blob", Description: "数据"},
				{Name: "created_at", Type: "timestamp", Description: "创建时间"},
			},
		},
	}
}

// ValidateTableSchema 验证表 Schema 是否满足要求。
func ValidateTableSchema(schema *TableSchema, requirement *TableRequirement) []error {
	var errs []error
	
	// 检查必需字段
	for _, reqField := range requirement.RequiredFields {
		found := false
		for _, schemaField := range schema.Fields {
			if schemaField.Name == reqField.Name {
				found = true
				
				// 检查类型
				if schemaField.Type != reqField.Type {
					errs = append(errs, fmt.Errorf(
						"field %s: expected type %s, got %s",
						reqField.Name, reqField.Type, schemaField.Type,
					))
				}
				
				// 检查可空性
				if !reqField.Nullable && schemaField.Nullable {
					errs = append(errs, fmt.Errorf(
						"field %s: should not be nullable",
						reqField.Name,
					))
				}
				
				break
			}
		}
		
		if !found {
			errs = append(errs, fmt.Errorf(
				"missing required field: %s (%s)",
				reqField.Name, reqField.Description,
			))
		}
	}
	
	return errs
}

// ValidateAllTables 验证所有表是否满足同步要求。
func ValidateAllTables(schemas []*TableSchema) map[string][]error {
	requirements := DefaultSyncTableRequirements()
	results := make(map[string][]error)
	
	for _, req := range requirements {
		var schema *TableSchema
		for _, s := range schemas {
			if s.TableName == req.TableName {
				schema = s
				break
			}
		}
		
		if schema == nil {
			results[req.TableName] = []error{
				fmt.Errorf("table %s not found", req.TableName),
			}
			continue
		}
		
		errors := ValidateTableSchema(schema, req)
		if len(errors) > 0 {
			results[req.TableName] = errors
		}
	}
	
	return results
}

// GenerateTableSQL 生成表创建 SQL。
func GenerateTableSQL(requirement *TableRequirement) string {
	var sb strings.Builder
	
	sb.WriteString(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n", requirement.TableName))
	
	for i, field := range requirement.RequiredFields {
		sb.WriteString(fmt.Sprintf("  %s %s", field.Name, sqlType(field.Type)))
		
		if !field.Nullable {
			sb.WriteString(" NOT NULL")
		}
		
		if field.DefaultValue != nil {
			sb.WriteString(fmt.Sprintf(" DEFAULT %v", field.DefaultValue))
		}
		
		if i < len(requirement.RequiredFields)-1 || len(requirement.OptionalFields) > 0 {
			sb.WriteString(",")
		}
		
		sb.WriteString("\n")
	}
	
	for i, field := range requirement.OptionalFields {
		sb.WriteString(fmt.Sprintf("  %s %s", field.Name, sqlType(field.Type)))
		
		if !field.Nullable {
			sb.WriteString(" NOT NULL")
		}
		
		if field.DefaultValue != nil {
			sb.WriteString(fmt.Sprintf(" DEFAULT %v", field.DefaultValue))
		}
		
		if i < len(requirement.OptionalFields)-1 {
			sb.WriteString(",")
		}
		
		sb.WriteString("\n")
	}
	
	sb.WriteString(");\n")
	
	return sb.String()
}

// sqlType 将字段类型转换为 SQL 类型。
func sqlType(fieldType string) string {
	switch fieldType {
	case "string":
		return "TEXT"
	case "int":
		return "INTEGER"
	case "float":
		return "REAL"
	case "bool":
		return "INTEGER" // SQLite 没有原生 bool
	case "timestamp":
		return "INTEGER" // Unix timestamp
	case "blob":
		return "BLOB"
	default:
		return "TEXT"
	}
}

// GenerateAllTablesSQL 生成所有同步表的 SQL。
func GenerateAllTablesSQL() string {
	requirements := DefaultSyncTableRequirements()
	var sb strings.Builder
	
	sb.WriteString("-- 同步表创建脚本\n")
	sb.WriteString("-- 由 otp check 自动生成\n\n")
	
	for _, req := range requirements {
		sb.WriteString(GenerateTableSQL(req))
		sb.WriteString("\n")
	}
	
	return sb.String()
}

// CheckSyncTables 检查同步表是否满足要求（用于 otp check）。
func CheckSyncTables(getSchema func(tableName string) *TableSchema) []string {
	requirements := DefaultSyncTableRequirements()
	var warnings []string
	
	for _, req := range requirements {
		schema := getSchema(req.TableName)
		
		if schema == nil {
			warnings = append(warnings, fmt.Sprintf(
				"缺少同步表: %s", req.TableName,
			))
			continue
		}
		
		errors := ValidateTableSchema(schema, req)
		for _, err := range errors {
			warnings = append(warnings, fmt.Sprintf(
				"表 %s: %v", req.TableName, err,
			))
		}
	}
	
	return warnings
}
