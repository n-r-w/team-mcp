package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config contains validated application settings loaded from environment.
type Config struct {
	MessageDir                string
	SessionTTL                time.Duration
	MaxTitleLength            int
	ToolDeskCreateDesc        string
	ToolTopicCreateDesc       string
	ToolTopicListDesc         string
	ToolMessageCreateDesc     string
	ToolMessageListDesc       string
	ToolMessageGetDesc        string
	ToolSaveMessageToFileDesc string
	SystemPrompt              string
	LogLevel                  string
	LifecycleCollectInterval  time.Duration
}

// envConfig is raw env schema for caarlos0/env parsing.
type envConfig struct {
	MessageDir                string        `env:"TEAM_MCP_MESSAGE_DIR"`
	SessionTTL                time.Duration `env:"TEAM_MCP_SESSION_TTL" envDefault:"168h"`
	MaxTitleLength            int           `env:"TEAM_MCP_MAX_TITLE_LENGTH" envDefault:"200"`
	ToolDeskCreateDesc        string        `env:"TEAM_MCP_TOOL_DESK_CREATE_DESC"`
	ToolTopicCreateDesc       string        `env:"TEAM_MCP_TOOL_TOPIC_CREATE_DESC"`
	ToolTopicListDesc         string        `env:"TEAM_MCP_TOOL_TOPIC_LIST_DESC"`
	ToolMessageCreateDesc     string        `env:"TEAM_MCP_TOOL_MESSAGE_CREATE_DESC"`
	ToolMessageListDesc       string        `env:"TEAM_MCP_TOOL_MESSAGE_LIST_DESC"`
	ToolMessageGetDesc        string        `env:"TEAM_MCP_TOOL_MESSAGE_GET_DESC"`
	ToolSaveMessageToFileDesc string        `env:"TEAM_MCP_TOOL_SAVE_MESSAGE_TO_FILE_DESC"`
	SystemPrompt              string        `env:"TEAM_MCP_SYSTEM_PROMPT"`
	LogLevel                  string        `env:"TEAM_MCP_LOG_LEVEL" envDefault:"info"`
	LifecycleCollectInterval  time.Duration `env:"TEAM_MCP_LIFECYCLE_COLLECT_INTERVAL" envDefault:"1h"`
}

// Load parses environment variables once and validates lifecycle/config invariants.
func Load() (*Config, error) {
	return load(os.UserCacheDir)
}

// load parses environment variables once and resolves the default message directory via userCacheDir.
func load(userCacheDir func() (string, error)) (*Config, error) {
	var parsed envConfig
	if err := env.Parse(&parsed); err != nil {
		return nil, fmt.Errorf("parse env config: %w", err)
	}

	messageDir := parsed.MessageDir
	if messageDir == "" {
		cacheDir, err := userCacheDir()
		if err != nil {
			return nil, fmt.Errorf("resolve user cache dir: %w", err)
		}

		messageDir = filepath.Join(cacheDir, messageDirectoryName)
	}

	cfg := &Config{
		MessageDir:                messageDir,
		SessionTTL:                parsed.SessionTTL,
		MaxTitleLength:            parsed.MaxTitleLength,
		ToolDeskCreateDesc:        parsed.ToolDeskCreateDesc,
		ToolTopicCreateDesc:       parsed.ToolTopicCreateDesc,
		ToolTopicListDesc:         parsed.ToolTopicListDesc,
		ToolMessageCreateDesc:     parsed.ToolMessageCreateDesc,
		ToolMessageListDesc:       parsed.ToolMessageListDesc,
		ToolMessageGetDesc:        parsed.ToolMessageGetDesc,
		ToolSaveMessageToFileDesc: parsed.ToolSaveMessageToFileDesc,
		SystemPrompt:              parsed.SystemPrompt,
		LogLevel:                  parsed.LogLevel,
		LifecycleCollectInterval:  parsed.LifecycleCollectInterval,
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validate enforces configuration ranges and lifecycle invariants.
func validate(cfg *Config) error {
	if cfg.SessionTTL < minimumSessionTTL {
		return newValidationError("TEAM_MCP_SESSION_TTL", fmt.Sprintf("must be >= %s", minimumSessionTTL))
	}

	if cfg.MaxTitleLength < minimumPositiveInteger {
		return newValidationError("TEAM_MCP_MAX_TITLE_LENGTH", "must be >= 1")
	}

	if cfg.LifecycleCollectInterval <= 0 {
		return newValidationError("TEAM_MCP_LIFECYCLE_COLLECT_INTERVAL", "must be greater than 0")
	}

	if !isSupportedLogLevel(cfg.LogLevel) {
		return newValidationError("TEAM_MCP_LOG_LEVEL", "must be debug, info, warn, or error")
	}

	return nil
}

// isSupportedLogLevel verifies accepted slog level value.
func isSupportedLogLevel(level string) bool {
	switch level {
	case logLevelDebug, logLevelInfo, logLevelWarn, logLevelError:
		return true
	default:
		return false
	}
}
