package state

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"credential-priority/internal/core"
)

// SchemaVersion 是当前缓存条目的结构版本。
const SchemaVersion = 1

// ErrCorruptCache 表示缓存文件不是可解析的状态文档。
var ErrCorruptCache = errors.New("state: corrupt cache")

// Source 标识缓存条目来源，仅用于诊断与节流。
type Source string

const (
	// SourceFreshProbe 表示条目来自 fresh probe 结果。
	SourceFreshProbe Source = "fresh_probe"
)

// Entry 是 refresh-cache.json 内单个 auth_index 的状态条目。
type Entry struct {
	SchemaVersion int           `json:"schema_version"`
	Provider      core.Provider `json:"provider"`
	ModelGroup    string        `json:"model_group,omitempty"`
	AuthIndex     string        `json:"auth_index"`
	ObservedAt    time.Time     `json:"observed_at"`
	ResetAt       time.Time     `json:"reset_at"`
	Remaining     int           `json:"remaining"`
	Source        Source        `json:"source"`
	LastError     string        `json:"last_error"`
	NextProbeAt   time.Time     `json:"next_probe_at"`
	AuthInvalid   bool          `json:"auth_invalid,omitempty"`
	// xAI free 策略扩展字段（旁路 store，兼容旧缓存缺省）。
	PlanClass       string      `json:"plan_class,omitempty"`        // free | paid
	QuotaFailCount  int         `json:"quota_fail_count,omitempty"`  // 连续额度类失败次数
	FirstSuccessAt  time.Time   `json:"first_success_at,omitempty"`  // 首次成功调用锚点 A
	NextEligibleAt  time.Time   `json:"next_eligible_at,omitempty"`  // free 冷却到期时刻
	XAIDepletedKind string      `json:"xai_depleted_kind,omitempty"` // free | weekly | monthly_and_weekly
	QuotaFailTimes  []time.Time `json:"quota_fail_times,omitempty"`  // xAI 429 失败时间戳队列
	// LongWindowResetAt 是 xAI OAuth 周账单容量重置时刻（可选）；usage 写路径必须保留。
	LongWindowResetAt time.Time `json:"long_window_reset_at,omitempty"`
	// DisabledOwned 标记禁用是否由本插件（所有权）施加，用于恢复时只回滚自己的禁用。
	DisabledOwned bool `json:"disabled_owned,omitempty"`
}

// ProbePolicy 定义状态缓存何时必须重新 fresh probe。
type ProbePolicy struct {
	TTL             time.Duration
	ResetStaleAfter time.Duration
}

// ProbeCheck 是 NeedsProbe 的输入条件。
type ProbeCheck struct {
	AuthIndex  string
	Provider   core.Provider
	ModelGroup string
	Now        time.Time
	Policy     ProbePolicy
}

// ProbeSuccess 是 fresh probe 成功后写入缓存的状态。
type ProbeSuccess struct {
	AuthIndex       string
	Provider        core.Provider
	ModelGroup      string
	ObservedAt      time.Time
	ResetAt         time.Time
	Remaining       int
	Source          Source
	NextProbeAt     time.Time
	AuthInvalid     bool
	PlanClass       string
	QuotaFailCount  int
	FirstSuccessAt  time.Time
	NextEligibleAt  time.Time
	XAIDepletedKind string
	QuotaFailTimes  []time.Time
	// LongWindowResetAt 写入 xAI OAuth 周长窗；零值时若 PreserveLongWindow 则保留旧值。
	LongWindowResetAt time.Time
	// PreserveLongWindow：true 时在入参零值下保留已有 LongWindowResetAt（usage 路径）。
	PreserveLongWindow bool
	// PreserveXAIPolicy：true 时合并已有 xAI 策略字段（仅当入参零值）。
	PreserveXAIPolicy bool
}

// ProbeFailure 是 probe 失败后用于节流与诊断的状态。
type ProbeFailure struct {
	AuthIndex   string
	Provider    core.Provider
	ModelGroup  string
	ObservedAt  time.Time
	Err         error
	NextProbeAt time.Time
}

// ProbeSchedule 是尚未到期的分批探测计划。
type ProbeSchedule struct {
	AuthIndex   string
	Provider    core.Provider
	ModelGroup  string
	NextProbeAt time.Time
}

// Store 持有 refresh-cache.json 的内存状态，不暴露排序快照。
type Store struct {
	mu      sync.RWMutex
	path    string
	entries map[string]Entry
}

type document struct {
	Entries map[string]Entry `json:"entries"`
}

// Load 从 path 读取缓存；文件不存在时返回空 Store。
func Load(ctx context.Context, path string) (*Store, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("load state context: %w", err)
	}
	store := &Store{path: path, entries: map[string]Entry{}}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return store, nil
		}
		return nil, fmt.Errorf("read state cache %s: %w", path, err)
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return store, nil
	}
	var doc document
	if err := json.Unmarshal(raw, &doc); err != nil {
		return store, fmt.Errorf("decode state cache %s: %w", path, errors.Join(ErrCorruptCache, err))
	}
	if doc.Entries != nil {
		store.entries = doc.Entries
	}
	return store, nil
}

// SaveAtomic 通过同目录临时文件加 rename 原子写入缓存文档。
func (s *Store) SaveAtomic(ctx context.Context) (err error) {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("save state context: %w", err)
	}
	s.mu.RLock()
	path := s.path
	data, err := json.MarshalIndent(document{Entries: s.entries}, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return fmt.Errorf("encode state cache: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create state cache dir %s: %w", dir, err)
	}
	tmpPath := filepath.Join(dir, filepath.Base(path)+".tmp")
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmpPath))
		}
	}()
	if err = os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("write state cache temp: %w", err)
	}
	if err = os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename state cache temp: %w", err)
	}
	return nil
}

// MarkProbeSuccess 写入 fresh probe 成功后的节流与诊断状态。
func (s *Store) MarkProbeSuccess(ctx context.Context, success ProbeSuccess) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("mark probe success context: %w", err)
	}
	key := entryKey(success.AuthIndex, success.ModelGroup)
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.entries[key]
	entry := Entry{
		SchemaVersion:     SchemaVersion,
		Provider:          success.Provider,
		ModelGroup:        entryModelGroup(success.ModelGroup),
		AuthIndex:         authIndexKey(success.AuthIndex),
		ObservedAt:        success.ObservedAt.UTC(),
		ResetAt:           success.ResetAt.UTC(),
		Remaining:         success.Remaining,
		Source:            success.Source,
		LastError:         "",
		NextProbeAt:       success.NextProbeAt.UTC(),
		AuthInvalid:       success.AuthInvalid,
		PlanClass:         success.PlanClass,
		QuotaFailCount:    success.QuotaFailCount,
		FirstSuccessAt:    utcOrZero(success.FirstSuccessAt),
		NextEligibleAt:    utcOrZero(success.NextEligibleAt),
		XAIDepletedKind:   success.XAIDepletedKind,
		QuotaFailTimes:    utcTimes(success.QuotaFailTimes),
		LongWindowResetAt: utcOrZero(success.LongWindowResetAt),
		DisabledOwned:     prev.DisabledOwned,
	}
	if success.PreserveLongWindow && entry.LongWindowResetAt.IsZero() {
		entry.LongWindowResetAt = prev.LongWindowResetAt
	}
	if success.PreserveXAIPolicy {
		if entry.PlanClass == "" {
			entry.PlanClass = prev.PlanClass
		}
		if entry.FirstSuccessAt.IsZero() {
			entry.FirstSuccessAt = prev.FirstSuccessAt
		}
		if entry.NextEligibleAt.IsZero() {
			entry.NextEligibleAt = prev.NextEligibleAt
		}
		if entry.XAIDepletedKind == "" {
			entry.XAIDepletedKind = prev.XAIDepletedKind
		}
		if len(entry.QuotaFailTimes) == 0 {
			entry.QuotaFailTimes = prev.QuotaFailTimes
		}
		// QuotaFailCount 以 success 为准（调用方显式传入，含清零）。
	}
	s.entries[key] = entry
	return nil
}

// UpsertXAIPolicy 合并写入 xAI free 策略字段，不破坏其它探测节流字段。
func (s *Store) UpsertXAIPolicy(ctx context.Context, authIndex string, mutate func(entry *Entry)) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("upsert xai policy context: %w", err)
	}
	key := entryKey(authIndex, "")
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[key]
	entry.SchemaVersion = SchemaVersion
	entry.Provider = core.ProviderXAI
	entry.AuthIndex = authIndexKey(authIndex)
	mutate(&entry)
	s.entries[key] = entry
	return nil
}

// MarkDisabledOwnership 按 auth_index 写入禁用归属标记，保留其它字段。
func (s *Store) MarkDisabledOwnership(ctx context.Context, authIndex string, owned bool) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("mark disabled ownership context: %w", err)
	}
	key := entryKey(authIndex, "")
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[key]
	entry.SchemaVersion = SchemaVersion
	entry.AuthIndex = authIndexKey(authIndex)
	entry.DisabledOwned = owned
	s.entries[key] = entry
	return nil
}

// GetEntry 返回指定 auth_index 缓存副本。
func (s *Store) GetEntry(authIndex string, modelGroup string) (Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[entryKey(authIndex, modelGroup)]
	return entry, ok
}

func utcOrZero(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return t.UTC()
}

func utcTimes(ts []time.Time) []time.Time {
	if len(ts) == 0 {
		return nil
	}
	res := make([]time.Time, len(ts))
	for i, t := range ts {
		res[i] = t.UTC()
	}
	return res
}

// MarkProbeFailure 写入 probe 失败后的脱敏错误与下次探测时间。
func (s *Store) MarkProbeFailure(ctx context.Context, failure ProbeFailure) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("mark probe failure context: %w", err)
	}
	key := entryKey(failure.AuthIndex, failure.ModelGroup)
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[key]
	entry.SchemaVersion = SchemaVersion
	entry.Provider = failure.Provider
	entry.ModelGroup = entryModelGroup(failure.ModelGroup)
	entry.AuthIndex = authIndexKey(failure.AuthIndex)
	entry.ObservedAt = failure.ObservedAt.UTC()
	entry.LastError = sanitizeProbeError(failure.Err)
	entry.NextProbeAt = failure.NextProbeAt.UTC()
	s.entries[key] = entry
	return nil
}

// MarkProbeScheduled 写入尚未到期的分批探测时间，不改变已有成功或失败证据。
func (s *Store) MarkProbeScheduled(ctx context.Context, schedule ProbeSchedule) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("mark probe scheduled context: %w", err)
	}
	key := entryKey(schedule.AuthIndex, schedule.ModelGroup)
	s.mu.Lock()
	defer s.mu.Unlock()
	entry := s.entries[key]
	entry.SchemaVersion = SchemaVersion
	entry.Provider = schedule.Provider
	entry.ModelGroup = entryModelGroup(schedule.ModelGroup)
	entry.AuthIndex = authIndexKey(schedule.AuthIndex)
	entry.NextProbeAt = schedule.NextProbeAt.UTC()
	s.entries[key] = entry
	return nil
}

// NeedsProbe 判断 auth_index 是否必须重新执行 fresh probe。
// xAI：NextProbeAt 未到时即使 CacheTTL 过期也不强制 re-probe（除 ResetAt 已到）；
// 其它 provider：保持 TTL 优先于 NextProbeAt 的历史语义。
func (s *Store) NeedsProbe(ctx context.Context, check ProbeCheck) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("needs probe context: %w", err)
	}
	key := entryKey(check.AuthIndex, check.ModelGroup)
	s.mu.RLock()
	entry, ok := s.entries[key]
	s.mu.RUnlock()
	if !ok {
		return true, nil
	}
	if entry.SchemaVersion != SchemaVersion {
		return true, nil
	}
	if entry.Provider != check.Provider {
		return true, nil
	}
	if entry.ModelGroup != entryModelGroup(check.ModelGroup) {
		return true, nil
	}
	// ResetAt 到达：额度窗口刷新，必须 re-probe（含 soft-disabled xAI）。
	if isResetReached(entry, check.Now) {
		return true, nil
	}
	if isResetTooOld(entry, check) {
		return true, nil
	}
	// xAI AuthInvalid：自动路径也必须继续探测（可被 forceProbe/manual 覆盖）。
	if check.Provider == core.ProviderXAI && entry.AuthInvalid {
		return true, nil
	}
	// xAI 节流：NextProbeAt 保护优先于短 CacheTTL，避免 15m auto 狂探。
	if check.Provider == core.ProviderXAI {
		if !entry.NextProbeAt.IsZero() && check.Now.Before(entry.NextProbeAt) {
			return false, nil
		}
		if isTTLExpired(entry, check) {
			return true, nil
		}
		if !entry.NextProbeAt.IsZero() && !check.Now.Before(entry.NextProbeAt) {
			return true, nil
		}
		return false, nil
	}
	if isTTLExpired(entry, check) {
		return true, nil
	}
	if !entry.NextProbeAt.IsZero() && check.Now.Before(entry.NextProbeAt) {
		return false, nil
	}
	if !entry.NextProbeAt.IsZero() && !check.Now.Before(entry.NextProbeAt) {
		return true, nil
	}
	return false, nil
}

// HasEntry 判断指定 auth_index 与模型组是否已有缓存或分批计划。
func (s *Store) HasEntry(authIndex string, modelGroup string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.entries[entryKey(authIndex, modelGroup)]
	return ok
}

// DiagnosticEntry 返回单条缓存诊断信息的副本。
func (s *Store) DiagnosticEntry(authIndex string) (Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[entryKey(authIndex, "")]
	return entry, ok
}

func entryKey(authIndex string, modelGroup string) string {
	authKey := authIndexKey(authIndex)
	group := entryModelGroup(modelGroup)
	if group == "" {
		return authKey
	}
	return authKey + "|model_group=" + group
}

func authIndexKey(authIndex string) string {
	return strings.TrimSpace(authIndex)
}

func entryModelGroup(modelGroup string) string {
	return strings.TrimSpace(modelGroup)
}

func isTTLExpired(entry Entry, check ProbeCheck) bool {
	return !entry.ObservedAt.IsZero() && check.Policy.TTL > 0 && !check.Now.Before(entry.ObservedAt.Add(check.Policy.TTL))
}

func isResetReached(entry Entry, now time.Time) bool {
	return !entry.ResetAt.IsZero() && !now.Before(entry.ResetAt)
}

func isResetTooOld(entry Entry, check ProbeCheck) bool {
	return !entry.ResetAt.IsZero() && check.Policy.ResetStaleAfter > 0 && check.Now.Sub(entry.ResetAt) > check.Policy.ResetStaleAfter
}

func sanitizeProbeError(err error) string {
	if err == nil {
		return ""
	}
	text := strings.TrimSpace(err.Error())
	lower := strings.ToLower(text)
	for _, word := range []string{"authorization", "bearer", "token", "api_key", "apikey", "secret", "credential", "raw-auth", "raw auth", "auth json"} {
		if strings.Contains(lower, word) {
			return "probe failed: sensitive upstream error redacted"
		}
	}
	if len(text) > 240 {
		return text[:240]
	}
	return text
}
