package dbapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// 以下方法供“按声明范围访问别的插件数据”的特权能力使用（host.data.*，见 hostapi）。
// 它们不做授权判断，调用方必须先校验权限和声明范围。

// ErrInvalidIdentifier 表示表名或列名不合法。
var ErrInvalidIdentifier = errors.New("invalid identifier")

// ErrTableNotFound 表示目标表不存在。
var ErrTableNotFound = errors.New("table not found")

// MaxTableRows 是单次整表读写的行数上限。
const MaxTableRows = 50000

var identRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// KVEntry 是一条 KV 记录。
type KVEntry struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

// KVList 返回插件全部 KV；表尚未创建时返回空。
func (m *DBManager) KVList(pluginID string) ([]KVEntry, error) {
	db, err := m.GetDB(pluginID)
	if err != nil {
		return nil, err
	}
	if err := ensureKV(db); err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT key, value FROM _kv ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KVEntry
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		var val interface{}
		if err := json.Unmarshal([]byte(v), &val); err != nil {
			return nil, fmt.Errorf("键 %s 的值不是合法 JSON: %w", k, err)
		}
		out = append(out, KVEntry{Key: k, Value: val})
	}
	return out, rows.Err()
}

// TableRead 读取整张表（列名 -> 值）。表不存在返回 ErrTableNotFound。
func (m *DBManager) TableRead(pluginID, table string) ([]map[string]interface{}, error) {
	if !identRe.MatchString(table) {
		return nil, ErrInvalidIdentifier
	}
	db, err := m.GetDB(pluginID)
	if err != nil {
		return nil, err
	}
	if ok, err := tableExists(db, table); err != nil {
		return nil, err
	} else if !ok {
		return nil, ErrTableNotFound
	}
	rows, err := db.Query(fmt.Sprintf(`SELECT * FROM "%s" LIMIT %d`, table, MaxTableRows+1))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]interface{}, len(cols))
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				vals[i] = string(b)
			}
			row[c] = vals[i]
		}
		out = append(out, row)
		if len(out) > MaxTableRows {
			return nil, fmt.Errorf("表 %s 行数超过上限 %d", table, MaxTableRows)
		}
	}
	return out, rows.Err()
}

// TableReplace 在一个事务里用 rows 替换整张表的内容。
// 表必须已存在（表结构属于所属插件，这里不建表）；出错时整体回滚。
func (m *DBManager) TableReplace(pluginID, table string, rows []map[string]interface{}) error {
	if !identRe.MatchString(table) {
		return ErrInvalidIdentifier
	}
	if len(rows) > MaxTableRows {
		return fmt.Errorf("行数超过上限 %d", MaxTableRows)
	}
	return m.Tx(pluginID, func(tx *sql.Tx) error {
		if ok, err := tableExists(tx, table); err != nil {
			return err
		} else if !ok {
			return ErrTableNotFound
		}
		// 目标表的真实列：拒绝不存在的列，避免用列名注入 SQL
		real, err := columnsOf(tx, table)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(fmt.Sprintf(`DELETE FROM "%s"`, table)); err != nil {
			return err
		}
		for _, row := range rows {
			names := make([]string, 0, len(row))
			for c := range row {
				if !identRe.MatchString(c) || !real[c] {
					return fmt.Errorf("%w: 列 %q", ErrInvalidIdentifier, c)
				}
				names = append(names, c)
			}
			sort.Strings(names)
			args := make([]interface{}, len(names))
			quoted := make([]string, len(names))
			marks := make([]string, len(names))
			for i, c := range names {
				quoted[i] = `"` + c + `"`
				marks[i] = "?"
				args[i] = row[c]
			}
			stmt := fmt.Sprintf(`INSERT INTO "%s" (%s) VALUES (%s)`, table, strings.Join(quoted, ","), strings.Join(marks, ","))
			if len(names) == 0 {
				stmt = fmt.Sprintf(`INSERT INTO "%s" DEFAULT VALUES`, table)
			}
			if _, err := tx.Exec(stmt, args...); err != nil {
				return err
			}
		}
		return nil
	})
}

// querier 是 *sql.DB 与 *sql.Tx 共有的查询接口。
type querier interface {
	QueryRow(query string, args ...interface{}) *sql.Row
	Query(query string, args ...interface{}) (*sql.Rows, error)
}

func tableExists(q querier, table string) (bool, error) {
	var n int
	err := q.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&n)
	return n > 0, err
}

func columnsOf(q querier, table string) (map[string]bool, error) {
	rows, err := q.Query(fmt.Sprintf(`PRAGMA table_info("%s")`, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull, pk int
		var dflt interface{}
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols[name] = true
	}
	return cols, rows.Err()
}
