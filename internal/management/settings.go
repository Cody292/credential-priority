package management

// Settings 是 GET /settings 返回的显式 snake_case 配置视图。
//
// 不直接 json.Marshal config.Config（其字段无 json tag，会输出 PascalCase），
// 而以显式 DTO 暴露给 CPAMP 等 Host Bridge 调用方；嵌套 priority_rules
// 与 templates 中 normalizeHostConfig 的结构保持一致。
type Settings struct {
	Enabled                  bool                 `json:"enabled"`
	AutoApply                bool                 `json:"auto_apply"`
	ProviderScope            string               `json:"provider_scope"`
	SelectedProviders        []string             `json:"selected_providers"`
	AntigravityModelGroup    string               `json:"antigravity_model_group"`
	Interval                 string               `json:"interval"`
	ImmediateProbeLimit      int                  `json:"immediate_probe_limit"`
	MaxConcurrency           int                  `json:"max_concurrency"`
	MinChange                int                  `json:"min_change"`
	TopPriorityProbeCount    int                  `json:"top_priority_probe_count"`
	ActiveGroupSize          int                  `json:"active_group_size"`
	PreserveExternalDisabled bool                 `json:"preserve_external_disabled"`
	PriorityRules            SettingsPriorityRule `json:"priority_rules"`
}

// SettingsPriorityRule 是 priority_rules 的显式 snake_case 嵌套 DTO。
type SettingsPriorityRule struct {
	Enabled     bool                    `json:"enabled"`
	Antigravity SettingsAntigravityRule `json:"antigravity"`
	Codex       SettingsCodexRule       `json:"codex"`
	XAI         SettingsXAIRule         `json:"xai"`
}

// SettingsAntigravityRule 是 priority_rules.antigravity 的 DTO。
type SettingsAntigravityRule struct {
	StartPriority    int  `json:"start_priority"`
	DepletedDisabled bool `json:"depleted_disabled"`
}

// SettingsCodexRule 是 priority_rules.codex 的 DTO。
type SettingsCodexRule struct {
	StartPriority        int  `json:"start_priority"`
	FreeDepletedPriority int  `json:"free_depleted_priority"`
	FreeDepletedDisabled bool `json:"free_depleted_disabled"`
	PaidDepletedDisabled bool `json:"paid_depleted_disabled"`
}

// SettingsXAIRule 是 priority_rules.xai 的 DTO。
type SettingsXAIRule struct {
	StartPriority                    int  `json:"start_priority"`
	FreeDepletedPriority             int  `json:"free_depleted_priority"`
	FreeDepletedDisabled             bool `json:"free_depleted_disabled"`
	FreeParticipatesPriority         bool `json:"free_participates_priority"`
	WeeklyDepletedPriority           int  `json:"weekly_depleted_priority"`
	MonthlyAndWeeklyDepletedPriority int  `json:"monthly_and_weekly_depleted_priority"`
	MonthlyAndWeeklyDepletedDisabled bool `json:"monthly_and_weekly_depleted_disabled"`
}

// ProviderSummary 是 summary.providers 中的单个供应商计数项。
type ProviderSummary struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// Summary 是 GET /summary 返回的凭证聚合摘要（不含 raw auth JSON）。
type Summary struct {
	Total     int               `json:"total"`
	Providers []ProviderSummary `json:"providers"`
	Degraded  bool              `json:"degraded"`
	Error     string            `json:"error,omitempty"`
}
