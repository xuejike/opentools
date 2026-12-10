// Package migrate 提供插件迁移工具。
// 用于将插件从一个版本迁移到另一个版本。
package migrate

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 错误定义
var (
	ErrNoMigrationNeeded = errors.New("no migration needed")
	ErrMigrationNotFound = errors.New("migration not found")
	ErrInvalidManifest   = errors.New("invalid manifest")
	ErrMigrationFailed   = errors.New("migration failed")
)

// Migration 迁移定义。
type Migration struct {
	// 迁移 ID
	ID string `json:"id"`
	
	// 源版本
	FromVersion string `json:"fromVersion"`
	
	// 目标版本
	ToVersion string `json:"toVersion"`
	
	// 描述
	Description string `json:"description"`
	
	// 迁移步骤
	Steps []MigrationStep `json:"steps"`
	
	// 创建时间
	CreatedAt time.Time `json:"createdAt"`
}

// MigrationStep 迁移步骤。
type MigrationStep struct {
	// 步骤类型
	Type StepType `json:"type"`
	
	// 步骤描述
	Description string `json:"description"`
	
	// 配置
	Config map[string]interface{} `json:"config"`
}

// StepType 步骤类型。
type StepType string

const (
	StepRenameFile     StepType = "rename_file"
	StepDeleteFile     StepType = "delete_file"
	StepUpdateManifest StepType = "update_manifest"
	StepRunScript      StepType = "run_script"
	StepUpdateConfig   StepType = "update_config"
	StepMigrateData    StepType = "migrate_data"
)

// Migrator 迁移器。
type Migrator struct {
	// 迁移目录
	migrationsDir string
	
	// 已注册的迁移
	migrations map[string]*Migration
}

// NewMigrator 创建迁移器。
func NewMigrator(migrationsDir string) *Migrator {
	return &Migrator{
		migrationsDir: migrationsDir,
		migrations:    make(map[string]*Migration),
	}
}

// Register 注册迁移。
func (m *Migrator) Register(migration *Migration) error {
	if migration.ID == "" {
		return errors.New("migration ID is required")
	}
	if migration.FromVersion == "" || migration.ToVersion == "" {
		return errors.New("from and to versions are required")
	}
	
	m.migrations[migration.ID] = migration
	return nil
}

// FindMigration 查找迁移。
func (m *Migrator) FindMigration(fromVersion, toVersion string) (*Migration, error) {
	for _, migration := range m.migrations {
		if migration.FromVersion == fromVersion && migration.ToVersion == toVersion {
			return migration, nil
		}
	}
	return nil, ErrMigrationNotFound
}

// FindMigrationPath 查找迁移路径。
func (m *Migrator) FindMigrationPath(fromVersion, toVersion string) ([]*Migration, error) {
	if fromVersion == toVersion {
		return nil, ErrNoMigrationNeeded
	}
	
	// 简单实现：直接查找
	migration, err := m.FindMigration(fromVersion, toVersion)
	if err == nil {
		return []*Migration{migration}, nil
	}
	
	// TODO: 实现多步迁移路径查找
	return nil, ErrMigrationNotFound
}

// Execute 执行迁移。
func (m *Migrator) Execute(pluginDir string, fromVersion, toVersion string) error {
	migrations, err := m.FindMigrationPath(fromVersion, toVersion)
	if err != nil {
		return err
	}
	
	for _, migration := range migrations {
		if err := m.executeMigration(pluginDir, migration); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrMigrationFailed, migration.ID, err)
		}
	}
	
	return nil
}

// executeMigration 执行单个迁移。
func (m *Migrator) executeMigration(pluginDir string, migration *Migration) error {
	for i, step := range migration.Steps {
		if err := m.executeStep(pluginDir, &step); err != nil {
			return fmt.Errorf("step %d (%s): %w", i+1, step.Description, err)
		}
	}
	return nil
}

// executeStep 执行迁移步骤。
func (m *Migrator) executeStep(pluginDir string, step *MigrationStep) error {
	switch step.Type {
	case StepRenameFile:
		return m.stepRenameFile(pluginDir, step.Config)
	case StepDeleteFile:
		return m.stepDeleteFile(pluginDir, step.Config)
	case StepUpdateManifest:
		return m.stepUpdateManifest(pluginDir, step.Config)
	case StepUpdateConfig:
		return m.stepUpdateConfig(pluginDir, step.Config)
	case StepMigrateData:
		return m.stepMigrateData(pluginDir, step.Config)
	default:
		return fmt.Errorf("unknown step type: %s", step.Type)
	}
}

// stepRenameFile 重命名文件。
func (m *Migrator) stepRenameFile(pluginDir string, config map[string]interface{}) error {
	from, _ := config["from"].(string)
	to, _ := config["to"].(string)
	
	if from == "" || to == "" {
		return errors.New("from and to are required for rename_file")
	}
	
	oldPath := filepath.Join(pluginDir, from)
	newPath := filepath.Join(pluginDir, to)
	
	return os.Rename(oldPath, newPath)
}

// stepDeleteFile 删除文件。
func (m *Migrator) stepDeleteFile(pluginDir string, config map[string]interface{}) error {
	path, _ := config["path"].(string)
	if path == "" {
		return errors.New("path is required for delete_file")
	}
	
	fullPath := filepath.Join(pluginDir, path)
	return os.Remove(fullPath)
}

// stepUpdateManifest 更新清单。
func (m *Migrator) stepUpdateManifest(pluginDir string, config map[string]interface{}) error {
	manifestPath := filepath.Join(pluginDir, "plugin.json")
	
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	
	var manifest map[string]interface{}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}
	
	// 应用更新
	updates, _ := config["updates"].(map[string]interface{})
	for key, value := range updates {
		manifest[key] = value
	}
	
	// 写回
	newData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(manifestPath, newData, 0644)
}

// stepUpdateConfig 更新配置。
func (m *Migrator) stepUpdateConfig(pluginDir string, config map[string]interface{}) error {
	configPath := filepath.Join(pluginDir, "config.json")
	
	// 如果文件不存在，创建新的
	var data map[string]interface{}
	if fileData, err := os.ReadFile(configPath); err == nil {
		json.Unmarshal(fileData, &data)
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	
	// 应用更新
	updates, _ := config["updates"].(map[string]interface{})
	for key, value := range updates {
		data[key] = value
	}
	
	// 写回
	newData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(configPath, newData, 0644)
}

// stepMigrateData 迁移数据。
func (m *Migrator) stepMigrateData(pluginDir string, config map[string]interface{}) error {
	// 这是一个通用的数据迁移步骤
	// 具体实现取决于插件的数据结构
	return nil
}

// SaveMigration 保存迁移定义到文件。
func (m *Migrator) SaveMigration(migration *Migration) error {
	if err := os.MkdirAll(m.migrationsDir, 0755); err != nil {
		return err
	}
	
	data, err := json.MarshalIndent(migration, "", "  ")
	if err != nil {
		return err
	}
	
	filename := fmt.Sprintf("%s.json", migration.ID)
	path := filepath.Join(m.migrationsDir, filename)
	
	return os.WriteFile(path, data, 0644)
}

// LoadMigration 从文件加载迁移。
func (m *Migrator) LoadMigration(id string) (*Migration, error) {
	filename := fmt.Sprintf("%s.json", id)
	path := filepath.Join(m.migrationsDir, filename)
	
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	
	var migration Migration
	if err := json.Unmarshal(data, &migration); err != nil {
		return nil, err
	}
	
	return &migration, nil
}

// ListMigrations 列出所有迁移。
func (m *Migrator) ListMigrations() []*Migration {
	result := make([]*Migration, 0, len(m.migrations))
	for _, migration := range m.migrations {
		result = append(result, migration)
	}
	return result
}

// CompareVersions 比较版本号。
// 返回：-1（v1 < v2）、0（v1 == v2）、1（v1 > v2）
func CompareVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")
	
	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}
	
	for i := 0; i < maxLen; i++ {
		var n1, n2 int
		if i < len(parts1) {
			fmt.Sscanf(parts1[i], "%d", &n1)
		}
		if i < len(parts2) {
			fmt.Sscanf(parts2[i], "%d", &n2)
		}
		
		if n1 < n2 {
			return -1
		}
		if n1 > n2 {
			return 1
		}
	}
	
	return 0
}

// NeedsMigration 检查是否需要迁移。
func NeedsMigration(currentVersion, targetVersion string) bool {
	return CompareVersions(currentVersion, targetVersion) < 0
}
