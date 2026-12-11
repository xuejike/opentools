// Package syncdata 提供同步表要求校验测试。
package syncdata

import (
	"strings"
	"testing"
)

// TestDefaultSyncTableRequirements 测试默认同步表要求。
func TestDefaultSyncTableRequirements(t *testing.T) {
	requirements := DefaultSyncTableRequirements()
	
	if len(requirements) != 3 {
		t.Errorf("expected 3 requirements, got %d", len(requirements))
	}
	
	// 检查 _ot_outbox
	var outbox *TableRequirement
	for _, req := range requirements {
		if req.TableName == "_ot_outbox" {
			outbox = req
			break
		}
	}
	
	if outbox == nil {
		t.Fatal("_ot_outbox requirement not found")
	}
	
	if len(outbox.RequiredFields) != 8 {
		t.Errorf("expected 8 required fields for _ot_outbox, got %d", len(outbox.RequiredFields))
	}
}

// TestValidateTableSchema 测试表 Schema 验证。
func TestValidateTableSchema(t *testing.T) {
	requirement := &TableRequirement{
		TableName: "test_table",
		RequiredFields: []FieldRequirement{
			{Name: "id", Type: "string"},
			{Name: "data", Type: "blob"},
		},
	}
	
	// 正确的 Schema
	schema := &TableSchema{
		TableName: "test_table",
		Fields: []FieldSchema{
			{Name: "id", Type: "string"},
			{Name: "data", Type: "blob"},
		},
	}
	
	errors := ValidateTableSchema(schema, requirement)
	if len(errors) > 0 {
		t.Errorf("expected no errors, got %d: %v", len(errors), errors)
	}
	
	// 缺少字段
	schema = &TableSchema{
		TableName: "test_table",
		Fields: []FieldSchema{
			{Name: "id", Type: "string"},
		},
	}
	
	errors = ValidateTableSchema(schema, requirement)
	if len(errors) == 0 {
		t.Error("expected errors for missing field")
	}
	
	// 类型不匹配
	schema = &TableSchema{
		TableName: "test_table",
		Fields: []FieldSchema{
			{Name: "id", Type: "int"},
			{Name: "data", Type: "blob"},
		},
	}
	
	errors = ValidateTableSchema(schema, requirement)
	if len(errors) == 0 {
		t.Error("expected errors for type mismatch")
	}
}

// TestValidateAllTables 测试所有表验证。
func TestValidateAllTables(t *testing.T) {
	schemas := []*TableSchema{
		{
			TableName: "_ot_outbox",
			Fields: []FieldSchema{
				{Name: "id", Type: "string"},
				{Name: "plugin_id", Type: "string"},
				{Name: "table_name", Type: "string"},
				{Name: "operation", Type: "string"},
				{Name: "record_id", Type: "string"},
				{Name: "data", Type: "blob"},
				{Name: "timestamp", Type: "timestamp"},
				{Name: "device_id", Type: "string"},
			},
		},
		// 缺少 _ot_conflicts 和 _ot_pending
	}
	
	results := ValidateAllTables(schemas)
	
	// 应该有两个表缺失
	if len(results) != 2 {
		t.Errorf("expected 2 missing tables, got %d", len(results))
	}
}

// TestGenerateTableSQL 测试 SQL 生成。
func TestGenerateTableSQL(t *testing.T) {
	requirement := &TableRequirement{
		TableName: "test_table",
		RequiredFields: []FieldRequirement{
			{Name: "id", Type: "string", Nullable: false},
			{Name: "data", Type: "blob", Nullable: true},
		},
	}
	
	sql := GenerateTableSQL(requirement)
	
	if !strings.Contains(sql, "CREATE TABLE IF NOT EXISTS test_table") {
		t.Error("SQL should contain CREATE TABLE statement")
	}
	
	if !strings.Contains(sql, "id TEXT NOT NULL") {
		t.Error("SQL should contain id field with NOT NULL")
	}
	
	if !strings.Contains(sql, "data BLOB") {
		t.Error("SQL should contain data field")
	}
}

// TestGenerateAllTablesSQL 测试所有表 SQL 生成。
func TestGenerateAllTablesSQL(t *testing.T) {
	sql := GenerateAllTablesSQL()
	
	if !strings.Contains(sql, "_ot_outbox") {
		t.Error("SQL should contain _ot_outbox table")
	}
	
	if !strings.Contains(sql, "_ot_conflicts") {
		t.Error("SQL should contain _ot_conflicts table")
	}
	
	if !strings.Contains(sql, "_ot_pending") {
		t.Error("SQL should contain _ot_pending table")
	}
}

// TestCheckSyncTables 测试同步表检查。
func TestCheckSyncTables(t *testing.T) {
	// 模拟获取 Schema
	getSchema := func(tableName string) *TableSchema {
		if tableName == "_ot_outbox" {
			return &TableSchema{
				TableName: "_ot_outbox",
				Fields: []FieldSchema{
					{Name: "id", Type: "string"},
					{Name: "plugin_id", Type: "string"},
					{Name: "table_name", Type: "string"},
					{Name: "operation", Type: "string"},
					{Name: "record_id", Type: "string"},
					{Name: "data", Type: "blob"},
					{Name: "timestamp", Type: "timestamp"},
					{Name: "device_id", Type: "string"},
				},
			}
		}
		return nil
	}
	
	warnings := CheckSyncTables(getSchema)
	
	// 应该有两个表缺失的警告
	if len(warnings) < 2 {
		t.Errorf("expected at least 2 warnings, got %d", len(warnings))
	}
}

// TestSqlType 测试 SQL 类型转换。
func TestSqlType(t *testing.T) {
	tests := []struct {
		fieldType string
		expected  string
	}{
		{"string", "TEXT"},
		{"int", "INTEGER"},
		{"float", "REAL"},
		{"bool", "INTEGER"},
		{"timestamp", "INTEGER"},
		{"blob", "BLOB"},
		{"unknown", "TEXT"},
	}
	
	for _, tt := range tests {
		result := sqlType(tt.fieldType)
		if result != tt.expected {
			t.Errorf("sqlType(%s): expected %s, got %s", tt.fieldType, tt.expected, result)
		}
	}
}
