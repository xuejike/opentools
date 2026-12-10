package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// DeviceID 返回本机的设备 ID。
// 首次调用时生成并持久化，之后返回相同的值。
func (db *DB) DeviceID() (string, error) {
	var deviceID string
	err := db.conn.QueryRow("SELECT device_id FROM device WHERE id = 1").Scan(&deviceID)
	if err == nil {
		return deviceID, nil
	}

	// 生成新的设备 ID
	deviceID, err = generateDeviceID()
	if err != nil {
		return "", fmt.Errorf("生成设备 ID 失败: %w", err)
	}

	_, err = db.conn.Exec(
		"INSERT INTO device (id, device_id) VALUES (1, ?)",
		deviceID,
	)
	if err != nil {
		return "", fmt.Errorf("保存设备 ID 失败: %w", err)
	}
	return deviceID, nil
}

// generateDeviceID 生成一个随机的设备 ID。
// 格式：16 字节随机数的十六进制表示（32 字符）。
func generateDeviceID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GetSetting 获取设置值。
// 如果键不存在，返回空字符串和 false。
func (db *DB) GetSetting(key string) (string, bool, error) {
	var value string
	err := db.conn.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return "", false, nil
		}
		return "", false, err
	}
	return value, true, nil
}

// SetSetting 设置一个键值对。
// 同时更新修改时间和设备 ID。
func (db *DB) SetSetting(key, value string) error {
	deviceID, err := db.DeviceID()
	if err != nil {
		return err
	}

	_, err = db.conn.Exec(`
		INSERT INTO settings (key, value, updated_at, device_id)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = excluded.updated_at,
			device_id = excluded.device_id
	`, key, value, NowUnix(), deviceID)
	return err
}

// GetSettingWithDefault 获取设置值，如果不存在则返回默认值并保存。
func (db *DB) GetSettingWithDefault(key, defaultValue string) (string, error) {
	value, exists, err := db.GetSetting(key)
	if err != nil {
		return "", err
	}
	if !exists {
		if err := db.SetSetting(key, defaultValue); err != nil {
			return "", err
		}
		return defaultValue, nil
	}
	return value, nil
}
