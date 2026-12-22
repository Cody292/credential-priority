package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// PluginID 是 CPA 宿主识别该插件的固定 ID。
	PluginID = "credential-priority"
	// DirectoryName 是源码目录和插件目录约定名。
	DirectoryName = "credential-priority"
	// DynamicLibraryBaseName 是构建动态库时不含平台扩展名的文件名。
	DynamicLibraryBaseName = "credential-priority"
	// CPAConfigKey 是 `plugins.configs` 下该插件的配置键。
	CPAConfigKey = "credential-priority"
	// DefaultStateCachePath 是探测状态缓存落盘路径（包内常量，不可配置）。
	DefaultStateCachePath = DirectoryName + "/refresh-cache.json"
)

// ErrInvalidConfig 标识配置解析或校验失败。
var ErrInvalidConfig = errors.New("config: invalid")

// Config 是插件自有配置的已校验形态。
//
// Enabled 为顶层插件开关；PriorityRules.Enabled 为自定义排序规则开关，二者语义独立。
// DisabledGroupSize / DisabledProbeInterval 仍可从旧配置解析进字段，但不再驱动探测调度
// （调度使用 Interval 与 ActiveGroupSize）。
// 探测缓存路径与 freshness TTL 为包内常量，不暴露为可配置字段。
type Config struct {
	Enabled               bool
	AutoApply             bool
	ProviderScope         ProviderScope
	SelectedProviders     []string
	AntigravityModelGroup AntigravityModelGroup
	Interval              time.Duration
	ImmediateProbeLimit   int
	MaxConcurrency        int
	MinChange             int
	TopPriorityProbeCount int
	ActiveGroupSize       int
	ActiveGroupJitter     time.Duration
	// DisabledGroupSize 兼容旧键 disabled_group_size；不再驱动调度。
	DisabledGroupSize int
	// DisabledProbeInterval 兼容旧键 disabled_probe_interval；不再驱动 1h 冷冻调度。
	DisabledProbeInterval time.Duration
	// PreserveExternalDisabled：开启后只写 priority、不改 Disabled；默认关闭时仍可按规则改 Disabled，
	// 但恢复时仅解禁本插件拥有的禁用。
	PreserveExternalDisabled bool
	ProviderOverrides        map[string]ProviderOverride
	PriorityRules            PriorityRules
}

// ProviderOverride 是按 provider 覆盖的可选配置。
type ProviderOverride struct {
	Enabled        *bool
	AutoApply      *bool
	Interval       time.Duration
	MaxConcurrency int
}

// PriorityRules 是管理页可编辑的 provider 独立排序规则草稿。
type PriorityRules struct {
	Enabled     bool
	Antigravity AntigravityPriorityRules
	Codex       CodexPriorityRules
	XAI         XAIPriorityRules
}

// AntigravityPriorityRules 是 Antigravity 排序规则的可配置部分。
type AntigravityPriorityRules struct {
	StartPriority int
	// DepletedDisabled：fresh Remaining<=0 时是否硬禁用本轮目标；默认 false（不禁用）。
	// 显式 true 才硬禁用；显式/默认 false 时不新增硬禁用，仍写 priority=-1，且不清除用户原有 Disabled=true。
	DepletedDisabled bool
}

// CodexPriorityRules 是 Codex 排序规则的可配置部分。
type CodexPriorityRules struct {
	StartPriority        int
	FreeDepletedPriority int
	FreeDepletedDisabled bool
	// PaidDepletedDisabled：Plus/Pro/Team 耗尽时是否禁用；true=禁用，false=保持启用。
	PaidDepletedDisabled bool
}

// XAIPriorityRules 是 xAI 排序规则的可配置部分。
type XAIPriorityRules struct {
	StartPriority        int
	FreeDepletedPriority int
	FreeDepletedDisabled bool
	// FreeParticipatesPriority：true 时 free 参与正优先级/free-first；false（默认）时仅保留耗尽/冷却/401。
	FreeParticipatesPriority         bool
	WeeklyDepletedPriority           int
	MonthlyAndWeeklyDepletedPriority int
	MonthlyAndWeeklyDepletedDisabled bool
}

type rawConfig struct {
	Enabled                  *bool                          `json:"enabled"`
	AutoApply                *bool                          `json:"auto_apply"`
	ProviderScope            *string                        `json:"provider_scope"`
	SelectedProviders        selectedProviderList           `json:"selected_providers"`
	AntigravityModelGroup    *string                        `json:"antigravity_model_group"`
	Interval                 *rawDuration                   `json:"interval"`
	ImmediateProbeLimit      *int                           `json:"immediate_probe_limit"`
	MaxConcurrency           *int                           `json:"max_concurrency"`
	MinChange                *int                           `json:"min_change"`
	TopPriorityProbeCount    *int                           `json:"top_priority_probe_count"`
	ActiveGroupSize          *int                           `json:"active_group_size"`
	ActiveGroupJitter        *rawDuration                   `json:"active_group_jitter"`
	DisabledGroupSize        *int                           `json:"disabled_group_size"`
	DisabledProbeInterval    *rawDuration                   `json:"disabled_probe_interval"`
	PreserveExternalDisabled *bool                          `json:"preserve_external_disabled"`
	ProviderOverrides        map[string]rawProviderOverride `json:"provider_overrides"`
	PriorityRules            *rawPriorityRules              `json:"priority_rules"`
}

type rawProviderOverride struct {
	Enabled        *bool        `json:"enabled"`
	AutoApply      *bool        `json:"auto_apply"`
	Interval       *rawDuration `json:"interval"`
	MaxConcurrency *int         `json:"max_concurrency"`
}

type rawPriorityRules struct {
	Enabled     *bool                   `json:"enabled"`
	Antigravity *rawAntigravityPriority `json:"antigravity"`
	Codex       *rawCodexPriority       `json:"codex"`
	XAI         *rawXAIPriority         `json:"xai"`
	Unsupported map[string]json.RawMessage
}

type rawAntigravityPriority struct {
	StartPriority    *int  `json:"start_priority"`
	DepletedDisabled *bool `json:"depleted_disabled"`
}

type rawCodexPriority struct {
	StartPriority            *int  `json:"start_priority"`
	FreeDepletedPriority     *int  `json:"free_depleted_priority"`
	FreeDepletedDisabled     *bool `json:"free_depleted_disabled"`
	PaidDepletedDisabled     *bool `json:"paid_depleted_disabled"`
	PaidDepletedKeepsEnabled *bool `json:"paid_depleted_keeps_enabled"` // 兼容旧键：true=保持启用 → disabled=false
}

type rawXAIPriority struct {
	StartPriority                    *int  `json:"start_priority"`
	FreeDepletedPriority             *int  `json:"free_depleted_priority"`
	FreeDepletedDisabled             *bool `json:"free_depleted_disabled"`
	FreeParticipatesPriority         *bool `json:"free_participates_priority"`
	WeeklyDepletedPriority           *int  `json:"weekly_depleted_priority"`
	MonthlyAndWeeklyDepletedPriority *int  `json:"monthly_and_weekly_depleted_priority"`
	MonthlyAndWeeklyDepletedDisabled *bool `json:"monthly_and_weekly_depleted_disabled"`
}

func (raw *rawPriorityRules) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var encoded string
		if err := json.Unmarshal(trimmed, &encoded); err != nil {
			return err
		}
		inner := strings.TrimSpace(encoded)
		if inner == "" {
			*raw = rawPriorityRules{}
			return nil
		}
		if strings.HasPrefix(inner, "{") {
			return json.Unmarshal([]byte(inner), raw)
		}
		fields, err := parseYAMLMap(inner)
		if err != nil {
			return err
		}
		encodedFields, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		return json.Unmarshal(encodedFields, raw)
	}
	type alias rawPriorityRules
	var decoded alias
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return err
	}
	for _, allowed := range []string{"enabled", "antigravity", "codex", "xai"} {
		delete(fields, allowed)
	}
	*raw = rawPriorityRules(decoded)
	raw.Unsupported = fields
	return nil
}

type selectedProviderList struct {
	values []string
	set    bool
}

type rawDuration string

func (duration *rawDuration) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" {
		return nil
	}
	var text string
	if len(trimmed) > 0 && trimmed[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
	} else {
		text = trimmed
	}
	*duration = rawDuration(text)
	return nil
}

func (list *selectedProviderList) UnmarshalJSON(data []byte) error {
	list.set = true
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "null" {
		list.values = nil
		return nil
	}
	var values []string
	if err := json.Unmarshal(data, &values); err == nil {
		list.values = values
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if strings.TrimSpace(value) == "" {
		list.values = nil
		return nil
	}
	list.values = []string{value}
	return nil
}

// Default 返回稳定的插件配置默认值。
func Default() Config {
	return Config{
		Enabled:               true,
		AutoApply:             false,
		ProviderScope:         ProviderScopeAll,
		AntigravityModelGroup: AntigravityModelGroupGemini,
		Interval:              15 * time.Minute,
		ImmediateProbeLimit:   30,
		MaxConcurrency:        6,
		MinChange:             1,
		TopPriorityProbeCount: 10,
		ActiveGroupSize:       10,
		ActiveGroupJitter:     10 * time.Minute,
		// DisabledGroupSize / DisabledProbeInterval：保留字段以兼容旧配置解析；
		// 不再作为默认 1h 冷冻调度语义（调度改用 Interval + ActiveGroupSize）。
		DisabledGroupSize:     5,
		DisabledProbeInterval: 0,
		// PreserveExternalDisabled 默认 false：可按规则改 Disabled，但恢复时仅解禁本插件拥有的禁用。
		PreserveExternalDisabled: false,
		PriorityRules:            defaultPriorityRules(),
	}
}

func defaultPriorityRules() PriorityRules {
	return PriorityRules{
		Enabled: false,
		Antigravity: AntigravityPriorityRules{
			StartPriority:    100,
			DepletedDisabled: false,
		},
		Codex: CodexPriorityRules{
			StartPriority:        100,
			FreeDepletedPriority: -1,
			FreeDepletedDisabled: false,
			PaidDepletedDisabled: false,
		},
		XAI: XAIPriorityRules{
			StartPriority:        100,
			FreeDepletedPriority: -1,
			// 默认不新增硬禁用，仅降 priority；恢复流程可解除历史禁用，401 仍硬禁用。
			FreeDepletedDisabled: false,
			// Free 默认不参与正优先级排序；显式 free_participates_priority: true 才 opt-in。
			FreeParticipatesPriority:         false,
			WeeklyDepletedPriority:           -1,
			MonthlyAndWeeklyDepletedPriority: -1,
			MonthlyAndWeeklyDepletedDisabled: false,
		},
	}
}

// LoadBytes 将 CPA 传入的插件配置字节解析为 Config。
func LoadBytes(data []byte) (Config, error) {
	raw, err := decodeRaw(data)
	if err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return raw.apply(Default())
}

func decodeRaw(data []byte) (rawConfig, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return rawConfig{}, nil
	}
	var raw rawConfig
	if trimmed[0] == '{' {
		var generic map[string]any
		if err := json.Unmarshal(trimmed, &generic); err != nil {
			return rawConfig{}, invalid("config", "json", "must be valid JSON")
		}
		normalizePriorityRulesKeys(generic)
		encoded, err := json.Marshal(generic)
		if err != nil {
			return rawConfig{}, invalid("config", "json", "must be encodable")
		}
		if err := json.Unmarshal(encoded, &raw); err != nil {
			return rawConfig{}, invalid("config", err.Error(), "must match config schema")
		}
		return raw, nil
	}
	yamlMap, err := parseYAMLMap(extractPluginConfigYAML(string(trimmed)))
	if err != nil {
		return rawConfig{}, err
	}
	encoded, err := json.Marshal(yamlMap)
	if err != nil {
		return rawConfig{}, invalid("config", "yaml", "must be encodable")
	}
	if err := json.Unmarshal(encoded, &raw); err != nil {
		return rawConfig{}, invalid("config", err.Error(), "must match config schema")
	}
	return raw, nil
}

func (raw rawConfig) apply(cfg Config) (Config, error) {
	if raw.Enabled != nil {
		cfg.Enabled = *raw.Enabled
	}
	if raw.AutoApply != nil {
		cfg.AutoApply = *raw.AutoApply
	}
	if raw.PreserveExternalDisabled != nil {
		cfg.PreserveExternalDisabled = *raw.PreserveExternalDisabled
	}
	if raw.ProviderScope != nil {
		providerScope, selectedFromScope, err := ParseProviderScopeValue(*raw.ProviderScope)
		if err != nil {
			return Config{}, err
		}
		cfg.ProviderScope = providerScope
		if len(selectedFromScope) > 0 {
			cfg.SelectedProviders = selectedFromScope
		}
	}
	if raw.SelectedProviders.set {
		providers, err := NormalizeSelectedProviders(raw.SelectedProviders.values)
		if err != nil {
			return Config{}, err
		}
		// 旧 selected_providers 仅在 provider_scope 未直接给出列表时生效。
		if raw.ProviderScope == nil || (cfg.ProviderScope == ProviderScopeSelected && len(cfg.SelectedProviders) == 0) {
			cfg.SelectedProviders = providers
			if len(providers) > 0 {
				cfg.ProviderScope = ProviderScopeSelected
			}
		}
	}
	if raw.AntigravityModelGroup != nil {
		modelGroup, err := ParseAntigravityModelGroup(*raw.AntigravityModelGroup)
		if err != nil {
			return Config{}, err
		}
		cfg.AntigravityModelGroup = modelGroup
	}
	if cfg.ProviderScope == ProviderScopeSelected && len(cfg.SelectedProviders) == 0 {
		cfg.ProviderScope = ProviderScopeAll
		cfg.SelectedProviders = nil
	}
	if raw.PriorityRules != nil {
		priorityRules, err := raw.PriorityRules.apply(cfg.PriorityRules)
		if err != nil {
			return Config{}, err
		}
		cfg.PriorityRules = priorityRules
	}
	for _, item := range []struct {
		field  string
		raw    *rawDuration
		target *time.Duration
	}{
		{"interval", raw.Interval, &cfg.Interval},
		{"active_group_jitter", raw.ActiveGroupJitter, &cfg.ActiveGroupJitter},
		{"disabled_probe_interval", raw.DisabledProbeInterval, &cfg.DisabledProbeInterval},
	} {
		if item.raw != nil {
			parsed, err := parseDuration(item.field, string(*item.raw))
			if err != nil {
				return Config{}, err
			}
			*item.target = parsed
		}
	}
	for _, item := range []struct {
		field  string
		raw    *int
		target *int
		min    int
	}{
		{"max_concurrency", raw.MaxConcurrency, &cfg.MaxConcurrency, 1},
		{"min_change", raw.MinChange, &cfg.MinChange, 0},
		{"immediate_probe_limit", raw.ImmediateProbeLimit, &cfg.ImmediateProbeLimit, 1},
		{"top_priority_probe_count", raw.TopPriorityProbeCount, &cfg.TopPriorityProbeCount, 1},
		{"active_group_size", raw.ActiveGroupSize, &cfg.ActiveGroupSize, 1},
		{"disabled_group_size", raw.DisabledGroupSize, &cfg.DisabledGroupSize, 1},
	} {
		if item.raw != nil {
			*item.target = *item.raw
		}
		if *item.target < item.min {
			return Config{}, invalid(item.field, fmt.Sprint(*item.target), fmt.Sprintf("must be at least %d", item.min))
		}
	}
	if raw.ProviderOverrides == nil {
		return cfg, nil
	}
	cfg.ProviderOverrides = make(map[string]ProviderOverride, len(raw.ProviderOverrides))
	for providerName, rawOverride := range raw.ProviderOverrides {
		override, err := rawOverride.apply(providerName)
		if err != nil {
			return Config{}, err
		}
		cfg.ProviderOverrides[providerName] = override
	}
	return cfg, nil
}

func (raw rawPriorityRules) apply(rules PriorityRules) (PriorityRules, error) {
	for provider := range raw.Unsupported {
		return PriorityRules{}, invalid("priority_rules."+provider, provider, "only antigravity, codex and xai are supported")
	}
	if raw.Enabled != nil {
		rules.Enabled = *raw.Enabled
	}
	if raw.Antigravity != nil {
		updated, err := raw.Antigravity.apply(rules.Antigravity)
		if err != nil {
			return PriorityRules{}, err
		}
		rules.Antigravity = updated
	}
	if raw.Codex != nil {
		updated, err := raw.Codex.apply(rules.Codex)
		if err != nil {
			return PriorityRules{}, err
		}
		rules.Codex = updated
	}
	if raw.XAI != nil {
		updated, err := raw.XAI.apply(rules.XAI)
		if err != nil {
			return PriorityRules{}, err
		}
		rules.XAI = updated
	}
	return rules, nil
}

func (raw rawAntigravityPriority) apply(rule AntigravityPriorityRules) (AntigravityPriorityRules, error) {
	if raw.StartPriority != nil {
		rule.StartPriority = *raw.StartPriority
	}
	if raw.DepletedDisabled != nil {
		rule.DepletedDisabled = *raw.DepletedDisabled
	}
	if rule.StartPriority < 1 {
		return AntigravityPriorityRules{}, invalid("priority_rules.antigravity.start_priority", fmt.Sprint(rule.StartPriority), "must be at least 1")
	}
	return rule, nil
}

func (raw rawCodexPriority) apply(rule CodexPriorityRules) (CodexPriorityRules, error) {
	if raw.StartPriority != nil {
		rule.StartPriority = *raw.StartPriority
	}
	if raw.FreeDepletedPriority != nil {
		rule.FreeDepletedPriority = *raw.FreeDepletedPriority
	}
	if raw.FreeDepletedDisabled != nil {
		rule.FreeDepletedDisabled = *raw.FreeDepletedDisabled
	}
	// 新键优先；旧 keeps_enabled 取反兼容。
	if raw.PaidDepletedDisabled != nil {
		rule.PaidDepletedDisabled = *raw.PaidDepletedDisabled
	} else if raw.PaidDepletedKeepsEnabled != nil {
		rule.PaidDepletedDisabled = !*raw.PaidDepletedKeepsEnabled
	}
	if rule.StartPriority < 1 {
		return CodexPriorityRules{}, invalid("priority_rules.codex.start_priority", fmt.Sprint(rule.StartPriority), "must be at least 1")
	}
	return rule, nil
}

func (raw rawXAIPriority) apply(rule XAIPriorityRules) (XAIPriorityRules, error) {
	if raw.StartPriority != nil {
		rule.StartPriority = *raw.StartPriority
	}
	if raw.FreeDepletedPriority != nil {
		rule.FreeDepletedPriority = *raw.FreeDepletedPriority
	}
	if raw.FreeDepletedDisabled != nil {
		rule.FreeDepletedDisabled = *raw.FreeDepletedDisabled
	}
	if raw.FreeParticipatesPriority != nil {
		rule.FreeParticipatesPriority = *raw.FreeParticipatesPriority
	}
	if raw.WeeklyDepletedPriority != nil {
		rule.WeeklyDepletedPriority = *raw.WeeklyDepletedPriority
	}
	if raw.MonthlyAndWeeklyDepletedPriority != nil {
		rule.MonthlyAndWeeklyDepletedPriority = *raw.MonthlyAndWeeklyDepletedPriority
	}
	if raw.MonthlyAndWeeklyDepletedDisabled != nil {
		rule.MonthlyAndWeeklyDepletedDisabled = *raw.MonthlyAndWeeklyDepletedDisabled
	}
	if rule.StartPriority < 1 {
		return XAIPriorityRules{}, invalid("priority_rules.xai.start_priority", fmt.Sprint(rule.StartPriority), "must be at least 1")
	}
	return rule, nil
}

func (raw rawProviderOverride) apply(providerName string) (ProviderOverride, error) {
	override := ProviderOverride{Enabled: raw.Enabled, AutoApply: raw.AutoApply}
	if raw.Interval != nil {
		parsed, err := parseDuration("provider_overrides."+providerName+".interval", string(*raw.Interval))
		if err != nil {
			return ProviderOverride{}, err
		}
		override.Interval = parsed
	}
	if raw.MaxConcurrency == nil {
		return override, nil
	}
	if *raw.MaxConcurrency < 1 {
		return ProviderOverride{}, invalid("provider_overrides."+providerName+".max_concurrency", fmt.Sprint(*raw.MaxConcurrency), "must be at least 1")
	}
	override.MaxConcurrency = *raw.MaxConcurrency
	return override, nil
}
