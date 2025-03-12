package log

import (
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	logger *zap.Logger
	sugar  *zap.SugaredLogger
)

// Config 日志配置
type Config struct {
	Level      string // 日志级别
	Format     string // 输出格式(json/console)
	Output     string // 输出目标
	MaxSize    int    // 单个文件最大尺寸,单位MB
	MaxBackups int    // 最多保留多少个备份
	MaxAge     int    // 最多保留多少天
	Compress   bool   // 是否压缩归档
}

// RegisterHook 注册日志钩子
func RegisterHook(hook func(zapcore.Entry) error) {
	if logger != nil {
		logger = logger.WithOptions(zap.Hooks(hook))
		sugar = logger.Sugar()
	}
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Level:      "info",
		Format:     "console",
		Output:     "stdout",
		MaxSize:    500,
		MaxBackups: 30,
		MaxAge:     90,
		Compress:   true,
	}
}

// 添加一个init函数,确保logger总是有值
func init() {
	// 如果logger未初始化,使用默认配置初始化
	if logger == nil {
		// 使用开发模式配置,方便调试
		cfg := zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

		l, err := cfg.Build(zap.AddCaller(), zap.AddCallerSkip(1))
		if err != nil {
			panic(err)
		}
		logger = l
		sugar = logger.Sugar()
	}
}

// Init 初始化日志
func Init(cfg *Config) error {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// 解析日志级别
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return fmt.Errorf("无效的日志级别: %w", err)
	}

	// 创建编码器配置
	encoderConfig := zap.NewProductionEncoderConfig()
	// 使用更友好的时间格式: 2006-01-02 15:04:05.000
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05.000")

	// 根据输出格式配置日志级别的显示
	if cfg.Format == "console" {
		// 控制台模式下使用彩色日志
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		// JSON模式下使用大写无颜色
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	}

	// 创建编码器
	var encoder zapcore.Encoder
	switch cfg.Format {
	case "json":
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	case "console":
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	default:
		return fmt.Errorf("无效的日志格式: %s", cfg.Format)
	}

	// 创建输出
	var output zapcore.WriteSyncer
	switch cfg.Output {
	case "stdout":
		output = zapcore.AddSync(os.Stdout)
	case "stderr":
		output = zapcore.AddSync(os.Stderr)
	default:
		// 检查目录是否存在,不存在则创建
		dir := filepath.Dir(cfg.Output)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			// 创建目录,包括所有必需的父目录
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("创建日志目录失败: %s, 错误: %v", dir, err)
			}
		}

		// 使用 lumberjack 进行日志轮转
		output = zapcore.AddSync(&lumberjack.Logger{
			Filename:   cfg.Output,
			MaxSize:    cfg.MaxSize,    // 每个日志文件最大尺寸，单位MB
			MaxBackups: cfg.MaxBackups, // 保留的旧日志文件最大数量
			MaxAge:     cfg.MaxAge,     // 保留的旧日志文件最大天数
			Compress:   cfg.Compress,   // 是否压缩旧日志文件
		})
	}

	// 创建核心
	core := zapcore.NewCore(encoder, output, level)

	// 创建日志器
	logger = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	sugar = logger.Sugar()

	return nil
}

// Debug 输出调试日志
func Debug(msg string, fields ...zap.Field) {
	logger.Debug(msg, fields...)
}

// Info 输出信息日志
func Info(msg string, fields ...zap.Field) {
	logger.Info(msg, fields...)
}

// Warn 输出警告日志
func Warn(msg string, fields ...zap.Field) {
	logger.Warn(msg, fields...)
}

// Error 输出错误日志
func Error(msg string, fields ...zap.Field) {
	logger.Error(msg, fields...)
}

// Fatal 输出致命错误日志
func Fatal(msg string, fields ...zap.Field) {
	logger.Fatal(msg, fields...)
}

// Debugf 输出格式化调试日志
func Debugf(format string, args ...interface{}) {
	sugar.Debugf(format, args...)
}

// Infof 输出格式化信息日志
func Infof(format string, args ...interface{}) {
	sugar.Infof(format, args...)
}

// Warnf 输出格式化警告日志
func Warnf(format string, args ...interface{}) {
	sugar.Warnf(format, args...)
}

// Errorf 输出格式化错误日志
func Errorf(format string, args ...interface{}) {
	sugar.Errorf(format, args...)
}

// Fatalf 输出格式化致命错误日志
func Fatalf(format string, args ...interface{}) {
	sugar.Fatalf(format, args...)
}

// GetLogger 获取日志实例
func GetLogger() *zap.SugaredLogger {
	return sugar
}

// Sync 同步日志
func Sync() error {
	return logger.Sync()
}
