// Package logx 提供 opentools 全局统一日志入口。
//
// 基于标准库 log/slog 实现，项目内所有日志必须通过本包输出，
// 禁止直接使用标准库 log 或 fmt.Fprint(os.Stderr, ...) 打印日志。
//
// 环境变量:
//
//	OPENTOOLS_LOG_LEVEL     日志级别 debug|info|warn|error，默认 info
//	OPENTOOLS_LOG_FORMAT    输出格式 text|json，默认 text
//	OPENTOOLS_LOG_FILE      日志文件基础路径，设置后同时写入标准错误与按日切割的文件，
//	                        如 logs/app.log 实际写入 logs/app-2025-01-31.log
//	OPENTOOLS_LOG_KEEP_DAYS 日志文件保留天数，默认 0 表示不清理
package logx

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
)

// Options 是日志初始化选项。
type Options struct {
	Level    string    // 日志级别：debug|info|warn|error
	Format   string    // 输出格式：text|json
	File     string    // 日志文件基础路径，空表示不写文件；按自然日切割
	KeepDays int       // 日志文件保留天数，<=0 表示不清理
	Writer   io.Writer // 主输出目标，nil 时使用 os.Stderr
}

var (
	mu       sync.RWMutex
	logger   *slog.Logger
	levelVar = new(slog.LevelVar)
	closer   io.Closer
)

func init() {
	// 包加载时按环境变量完成默认初始化，保证任何位置都可直接使用。
	keep, _ := strconv.Atoi(strings.TrimSpace(os.Getenv("OPENTOOLS_LOG_KEEP_DAYS")))
	_ = Init(Options{
		Level:    os.Getenv("OPENTOOLS_LOG_LEVEL"),
		Format:   os.Getenv("OPENTOOLS_LOG_FORMAT"),
		File:     os.Getenv("OPENTOOLS_LOG_FILE"),
		KeepDays: keep,
	})
}

// Init 按选项（重新）初始化全局日志，同时接管标准库 log 的输出。
// 文件无法打开时仍会使用标准错误输出，并返回错误。
func Init(opts Options) error {
	levelVar.Set(parseLevel(opts.Level))

	var out io.Writer = opts.Writer
	if out == nil {
		out = os.Stderr
	}

	var ferr error
	var newCloser io.Closer
	if opts.File != "" {
		if w, err := newDailyWriter(opts.File, opts.KeepDays); err != nil {
			ferr = err
		} else {
			out = io.MultiWriter(out, w)
			newCloser = w
		}
	}

	hopts := &slog.HandlerOptions{Level: levelVar}
	var h slog.Handler
	if strings.EqualFold(opts.Format, "json") {
		h = slog.NewJSONHandler(out, hopts)
	} else {
		h = slog.NewTextHandler(out, hopts)
	}
	l := slog.New(h)

	mu.Lock()
	old := closer
	logger, closer = l, newCloser
	mu.Unlock()
	if old != nil {
		_ = old.Close()
	}

	// 同步设为 slog 默认实例，标准库 log 的输出也会被转发到此处。
	slog.SetDefault(l)
	return ferr
}

// Close 关闭日志文件（如有）。
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if closer == nil {
		return nil
	}
	err := closer.Close()
	closer = nil
	return err
}

// SetLevel 动态调整日志级别。
func SetLevel(level string) { levelVar.Set(parseLevel(level)) }

// L 返回全局 slog.Logger。
func L() *slog.Logger {
	mu.RLock()
	defer mu.RUnlock()
	return logger
}

// With 返回附带固定属性的子 Logger，常用于按模块区分：logx.With("module", "shell")。
func With(args ...any) *slog.Logger { return L().With(args...) }

// Debug 输出调试日志，args 为 key-value 结构化属性。
func Debug(msg string, args ...any) { L().Debug(msg, args...) }

// Info 输出信息日志。
func Info(msg string, args ...any) { L().Info(msg, args...) }

// Warn 输出警告日志。
func Warn(msg string, args ...any) { L().Warn(msg, args...) }

// Error 输出错误日志。
func Error(msg string, args ...any) { L().Error(msg, args...) }

// Debugf 输出格式化调试日志。
func Debugf(format string, args ...any) { logf(slog.LevelDebug, format, args...) }

// Infof 输出格式化信息日志。
func Infof(format string, args ...any) { logf(slog.LevelInfo, format, args...) }

// Warnf 输出格式化警告日志。
func Warnf(format string, args ...any) { logf(slog.LevelWarn, format, args...) }

// Errorf 输出格式化错误日志。
func Errorf(format string, args ...any) { logf(slog.LevelError, format, args...) }

// Fatalf 输出错误日志并以状态码 1 退出进程。
func Fatalf(format string, args ...any) {
	logf(slog.LevelError, format, args...)
	_ = Close()
	os.Exit(1)
}

// Fatal 输出错误日志并以状态码 1 退出进程。
func Fatal(args ...any) {
	logf(slog.LevelError, "%s", strings.TrimSuffix(fmt.Sprintln(args...), "\n"))
	_ = Close()
	os.Exit(1)
}

func logf(level slog.Level, format string, args ...any) {
	l := L()
	ctx := context.Background()
	if !l.Enabled(ctx, level) {
		return
	}
	l.Log(ctx, level, fmt.Sprintf(format, args...))
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
