package management

// StatusHTML 是 resource /status 的静态 HTML 壳。
// allow: SIZE_OK — 不可分割的静态 HTML 壳（浏览器管理面整页模板）
// 浏览器侧仅：Management Key 验证、只读拉取配置/概览、调用 management 路径手动 dry-run/apply。
// 禁止配置表单与保存；自动规则仅通过宿主 config.yaml / plugins.configs 修改。
const StatusHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <title>凭证优先级管理</title>
    <style>
        :root { color-scheme: light; --text:#111827; --muted:#6b7280; --line:#e5e7eb; --panel:#fff; --soft:#f8fafc; --blue:#2563eb; --danger:#b91c1c; --green:#16a34a; }
        * { box-sizing:border-box; }
        body { margin:0; padding:24px; background:#f6f7fb; color:var(--text); font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,sans-serif; }
        .container { width:100%; max-width:1180px; margin:0 auto; background:var(--panel); border:1px solid rgba(17,24,39,.06); border-radius:18px; padding:32px; box-shadow:0 18px 48px rgba(15,23,42,.07); }
        .topbar { display:flex; align-items:flex-start; justify-content:space-between; gap:16px; margin-bottom:24px; }
        .topbar-actions { display:flex; align-items:flex-start; justify-content:flex-end; gap:12px; flex:1; }
        h1 { margin:0; font-size:28px; letter-spacing:-.03em; display:flex; align-items:center; gap:10px; flex-wrap:wrap; }
        .version-badge { display:inline-flex; align-items:center; min-height:24px; border-radius:999px; padding:3px 9px; background:#eff6ff; color:#1d4ed8; font-size:12px; font-weight:750; }
        h2 { margin:0 0 16px; font-size:18px; }
        p { margin:0; color:var(--muted); line-height:1.65; }
        label { display:block; margin:0 0 8px; font-size:13px; font-weight:650; color:#374151; }
        input, select { width:100%; min-height:44px; border:1px solid #d1d5db; border-radius:12px; padding:10px 12px; font:inherit; background:#fff; color:var(--text); }
        button { min-height:42px; border-radius:12px; border:1px solid transparent; padding:10px 16px; font:inherit; font-weight:650; cursor:pointer; }
        .btn-primary { background:var(--blue); color:#fff; }
        .btn-secondary { background:#fff; border-color:#d1d5db; color:#374151; }
        .btn-danger { background:#fef2f2; color:var(--danger); border-color:#fecaca; }
        .section { margin-top:28px; }
        .card { background:var(--soft); border:1px solid rgba(17,24,39,.05); border-radius:16px; padding:24px; }
        .grid { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:16px; }
        .metric { font-size:30px; font-weight:750; letter-spacing:-.04em; }
        .hint { margin-top:8px; font-size:12px; color:var(--muted); }
        .remember-key-row { display:flex; align-items:center; justify-content:space-between; gap:8px; margin:12px 0 0; padding:12px 14px; background:#f8fafc; border:1px solid rgba(17,24,39,.05); border-radius:12px; font-weight:500; }
        #rememberKeyToggle { width:18px; min-width:18px; min-height:18px; padding:0; flex-shrink:0; }
        .warn { color:#92400e; background:#fffbeb; border:1px solid #fde68a; border-radius:12px; padding:12px; }
        .error { color:var(--danger); background:#fef2f2; border:1px solid #fecaca; border-radius:12px; padding:12px; }
        .message-box { margin-top:16px; white-space:pre-wrap; word-break:break-word; font-family:SFMono-Regular,Consolas,"Liberation Mono",Menlo,monospace; font-size:13px; }
        .tabs { display:flex; gap:8px; padding:4px; background:#f3f4f6; border-radius:14px; margin:20px 0 24px; }
        .tab { flex:1; background:transparent; color:#4b5563; }
        .tab.active { background:#fff; color:var(--text); box-shadow:0 1px 3px rgba(15,23,42,.08); }
        .provider-counts { display:flex; flex-wrap:wrap; gap:8px; margin-top:10px; }
        .badge { display:inline-flex; align-items:center; border-radius:999px; padding:6px 10px; background:#eef2ff; color:#3730a3; font-size:12px; font-weight:650; }
        .toast-root { position:relative; z-index:80; display:grid; gap:10px; width:320px; max-width:calc(100vw - 120px); }
        .toast-alert { border-left:4px solid; border-radius:12px; padding:10px 12px; display:flex; align-items:center; gap:10px; box-shadow:0 18px 48px rgba(15,23,42,.12); }
        .bg-green-100 { background:#dcfce7; border-color:#22c55e; color:#14532d; }
        .bg-blue-100 { background:#dbeafe; border-color:#3b82f6; color:#1e3a8a; }
        .bg-yellow-100 { background:#fef9c3; border-color:#eab308; color:#713f12; }
        .bg-red-100 { background:#fee2e2; border-color:#ef4444; color:#7f1d1d; }
        .modal-backdrop { position:fixed; inset:0; display:grid; place-items:center; background:rgba(15,23,42,.42); padding:20px; z-index:120; }
        .modal { width:min(560px,100%); background:#fff; border-radius:18px; padding:24px; box-shadow:0 24px 80px rgba(15,23,42,.24); }
        .modal-header { display:flex; align-items:flex-start; justify-content:space-between; gap:12px; margin-bottom:12px; }
        .modal-header h2 { margin:0; }
        .modal-close { min-width:36px; min-height:36px; width:36px; height:36px; padding:0; border-radius:999px; background:#f3f4f6; color:#6b7280; border-color:transparent; font-size:20px; line-height:1; display:inline-flex; align-items:center; justify-content:center; }
        .key-input-wrap { position:relative; }
        .key-input-wrap input { padding-right:48px; }
        .key-visibility-btn { position:absolute; right:4px; top:50%; transform:translateY(-50%); min-width:36px; min-height:36px; width:36px; height:36px; padding:0; background:transparent; border:0; color:#6b7280; display:inline-flex; align-items:center; justify-content:center; }
        #keyModalError { margin-top:12px; }
        .language-shell { position:relative; }
        .language-menu-button { min-width:44px; padding:10px; display:inline-flex; align-items:center; justify-content:center; background:#fff; border-color:#d1d5db; color:#374151; }
        .config-detail-grid { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:16px; margin-top:16px; }
        .priority-rules-summary-card { grid-column:1/-1; }
        .priority-rule-summary-list { display:grid; gap:10px; margin-top:10px; font-size:13px; }
        .priority-rule-summary-provider { display:grid; gap:4px; padding:10px 12px; border:1px solid rgba(17,24,39,.05); border-radius:12px; background:#fff; }
        .priority-rule-summary-provider strong { font-size:14px; }
        .priority-rule-summary-provider span { color:var(--muted); line-height:1.55; }
        .readonly-config-card { display:grid; gap:12px; }
        .readonly-config-pre { margin:0; padding:14px 16px; border-radius:12px; background:#fff; border:1px solid rgba(17,24,39,.06); font-family:SFMono-Regular,Consolas,Menlo,monospace; font-size:12px; line-height:1.55; white-space:pre-wrap; word-break:break-word; color:#374151; max-height:420px; overflow:auto; }
        .yaml-hint { margin:0 0 12px; font-size:13px; color:var(--muted); }
        .help-content { line-height:1.65; color:#374151; }
        .help-content h3 { margin:20px 0 8px; color:#111827; font-size:16px; }
        .help-content ul { padding-left:20px; margin:0 0 16px; }
        .help-content li { margin-bottom:8px; }
        .help-content code { background:#f3f4f6; padding:1px 6px; border-radius:6px; font-size:13px; }
        .run-history-list { display:grid; gap:12px; }
        .run-history-card { background:#fff; border:1px solid rgba(17,24,39,.06); border-radius:14px; padding:14px 16px; display:grid; gap:10px; }
        .run-history-head { display:flex; flex-wrap:wrap; align-items:center; justify-content:space-between; gap:10px; }
        .run-history-meta { display:flex; flex-wrap:wrap; gap:8px; align-items:center; }
        .run-history-time { font-size:12px; color:var(--muted); font-weight:600; }
        .run-history-stats { display:flex; flex-wrap:wrap; gap:8px; }
        .run-history-stat { display:inline-flex; align-items:center; gap:4px; border-radius:999px; padding:4px 10px; background:#f8fafc; border:1px solid var(--line); font-size:12px; font-weight:650; color:#374151; }
        .run-history-providers { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:8px; }
        .run-history-provider { display:grid; gap:4px; padding:10px 12px; border-radius:12px; background:var(--soft); border:1px solid rgba(17,24,39,.04); min-width:0; }
        .run-history-provider strong { font-size:13px; }
        .run-history-empty { text-align:center; color:var(--muted); padding:24px 12px; }
        .history-card-header { display:flex; align-items:flex-start; justify-content:space-between; gap:12px; flex-wrap:wrap; margin-bottom:4px; }
        .history-card-header h2 { margin:0; }
        .history-refresh-btn { min-height:40px; padding:8px 14px; }
        .provider-selection-grid { display:grid; grid-template-columns:minmax(0,.5fr) minmax(0,1.5fr); gap:20px; align-items:start; }
        .provider-selector-column,.selected-provider-column { min-width:0; }
        .provider-multi-select { position:relative; width:100%; }
        .provider-dropdown-trigger { width:100%; min-height:44px; display:flex; align-items:center; justify-content:space-between; border:1px solid #d1d5db; border-radius:12px; padding:10px 12px; background:#fff; color:var(--text); cursor:pointer; }
        .provider-dropdown-arrow { transition:transform .2s ease; color:var(--muted); display:inline-flex; align-items:center; }
        .provider-multi-select.open .provider-dropdown-arrow { transform:rotate(180deg); }
        .provider-dropdown-menu { position:absolute; top:calc(100% + 6px); left:0; width:100%; z-index:100; display:grid; gap:4px; padding:6px; background:#fff; border:1px solid var(--line); border-radius:12px; box-shadow:0 14px 28px rgba(15,23,42,.12); }
        .provider-dropdown-item { width:100%; min-height:38px; display:flex; align-items:center; gap:10px; padding:8px 10px; border:0; border-radius:9px; background:#fff; color:#374151; font-size:14px; font-weight:600; text-align:left; cursor:pointer; }
        .provider-dropdown-item:hover { background:#f3f4f6; }
        .provider-dropdown-item.active { background:#e0f2fe; color:#0369a1; }
        .selected-provider-tags { min-height:44px; padding:6px 10px; display:flex; align-items:center; flex-wrap:wrap; gap:8px; border:1px dashed #bae6fd; border-radius:12px; background:#f8fafc; }
        .provider-tag { display:inline-flex; align-items:center; gap:6px; border:1px solid #99f6e4; border-radius:999px; padding:5px 9px; background:#ccfbf1; color:#0f766e; font-size:12px; font-weight:700; }
        .provider-tag-remove { border:0; min-height:auto; padding:0; background:transparent; color:#64748b; font-size:14px; line-height:1; cursor:pointer; }
        .checkbox-list { display:grid; gap:10px; margin-top:12px; }
        .checkbox-wrapper-46 input[type="checkbox"] { display:none; visibility:hidden; }
        .checkbox-wrapper-46 .cbx { margin:auto; user-select:none; cursor:pointer; display:inline-flex; align-items:center; justify-content:space-between; width:100%; gap:10px; }
        .checkbox-wrapper-46 .cbx .cbx-box { position:relative; width:18px; height:18px; border-radius:3px; border:1px solid #9098a9; flex-shrink:0; }
        .checkbox-wrapper-46 .cbx .cbx-box svg { position:absolute; top:3px; left:2px; fill:none; stroke:#fff; stroke-width:2; stroke-linecap:round; stroke-linejoin:round; stroke-dasharray:16px; stroke-dashoffset:16px; }
        .checkbox-wrapper-46 .inp-cbx:checked + .cbx .cbx-box { background:#506eec; border-color:#506eec; }
        .checkbox-wrapper-46 .inp-cbx:checked + .cbx .cbx-box svg { stroke-dashoffset:0; }
        .custom-select-container { position: relative; width: 100%; }
        .custom-select-trigger { display:flex; align-items:center; justify-content:space-between; min-height:44px; border:1px solid #d1d5db; border-radius:12px; padding:10px 12px; background:#fff; cursor:pointer; user-select:none; font-size:14px; width:100%; }
        .custom-select-arrow { transition: transform 0.2s; color: var(--muted); display: flex; align-items: center; }
        .custom-select-container.open .custom-select-arrow { transform: rotate(180deg); }
        .custom-select-options { position:absolute; top:calc(100% + 4px); left:0; width:100%; background:#fff; border:1px solid #e5e7eb; border-radius:12px; box-shadow:0 10px 25px -5px rgba(0,0,0,.1); z-index:99; overflow:hidden; padding:4px; }
        .custom-select-option { padding:10px 12px; cursor:pointer; font-size:14px; border-radius:8px; color:#374151; }
        .custom-select-option:hover { background:#f3f4f6; }
        .custom-select-option.active { background:#e0f2fe; color:#0369a1; font-weight:600; }
        button:disabled { opacity:0.6; cursor:not-allowed; background:#94a3b8 !important; color:#f1f5f9 !important; border-color:#cbd5e1 !important; }
        [hidden] { display:none !important; }
        @media (max-width:720px) { body{padding:12px}.container{padding:20px}.grid,.config-detail-grid,.provider-selection-grid,.run-history-providers{grid-template-columns:1fr}.tabs{display:grid;grid-template-columns:1fr 1fr} }
    </style>
</head>
<body>
    <div class="container">
        <div class="topbar">
            <h1><span data-i18n="pageTitle">凭证优先级管理</span><span class="version-badge">v1.1.16</span></h1>
            <div class="topbar-actions">
                <div id="toastRoot" class="toast-root" aria-live="polite"></div>
                <button id="openKeyModalButton" type="button" class="language-menu-button btn-secondary" onclick="openKeyModal()" aria-label="管理密钥" title="管理密钥">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round' aria-hidden='true'><circle cx='7.5' cy='15.5' r='5.5'></circle><path d='m21 2-9.6 9.6'></path><path d='m15.5 7.5 3 3L22 7l-3-3'></path></svg>
                </button>
                <div class="language-shell">
                    <button id="languageMenuButton" type="button" class="language-menu-button btn-secondary" onclick="switchLanguage()" aria-label="Switch language">
                        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"></circle><path d="M2 12h20"></path><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"></path></svg>
                    </button>
                </div>
            </div>
        </div>

        <main id="appShell" hidden>
            <nav class="tabs" aria-label="Plugin tabs">
                <button type="button" class="tab active" data-tab="overview" onclick="showTab('overview')" data-i18n="overviewTab">概览</button>
                <button type="button" class="tab" data-tab="history" onclick="showTab('history')" data-i18n="historyTab">执行记录</button>
                <button type="button" class="tab" data-tab="help" onclick="showTab('help')" data-i18n="helpTab">帮助</button>
            </nav>

            <section id="overviewPanel">
                <div class="grid">
                    <div class="card"><p data-i18n="totalCredentials">总凭证数</p><div id="totalCredentialValue" class="metric">-</div></div>
                    <div class="card"><p data-i18n="providerCredentialCount">提供商凭证数量</p><div id="providerCounts" class="provider-counts"></div></div>
                </div>
                <div class="section card">
                    <h2 data-i18n="configDetails">配置详情</h2>
                    <p class="yaml-hint" data-i18n="configVisualHint">自动优先级与排序规则请在 CPA「插件管理」可视化配置中修改；本页仅展示当前生效配置并支持手动排序。</p>
                    <div class="config-detail-grid">
                        <div class="card"><p data-i18n="autoPriorityEnabled">自动优先级排序</p><div id="autoApplySummary" class="metric">-</div></div>
                        <div class="card"><p data-i18n="sortingProviderSelection">排序提供商选择</p><div id="providerScopeSummary" class="metric">-</div></div>
                        <div class="card priority-rules-summary-card"><p data-i18n="priorityRulesSummaryTitle">优先级排序规则</p><div id="priorityRulesSummary" class="priority-rule-summary-list">-</div></div>
                    </div>
                    <div style="display:flex; justify-content:flex-end; gap:10px; flex-wrap:wrap; margin-top:16px">
                        <button id="openProviderModalButton" type="button" class="btn-primary" onclick="openProviderModal('apply')" data-i18n="runPrioritySort">执行优先级排序</button>
                    </div>
                </div>
            </section>

            <section id="historyPanel" hidden>
                <div class="card">
                    <div class="history-card-header">
                        <div>
                            <h2 data-i18n="historyTab">执行记录</h2>
                            <p class="yaml-hint" data-i18n="historyHint" style="margin-bottom:0;">展示最近 5 次自动或手动执行摘要（进程内保留，重启后清空）。</p>
                        </div>
                        <button id="refreshHistoryButton" type="button" class="btn-secondary history-refresh-btn" onclick="refreshRunHistory()" data-i18n="refreshHistory">刷新</button>
                    </div>
                    <div id="runHistoryList" class="run-history-list" style="margin-top:12px;"></div>
                </div>
            </section>

            <section id="helpPanel" hidden>
                <div class="card help-content">
                    <h2 data-i18n="helpTab">帮助</h2>
                    <h3 data-i18n="helpConfigTitle">可视化配置字段说明</h3>
                    <p data-i18n="helpConfigDesc">在 CPA 插件管理页打开 credential-priority，于「配置字段」中编辑并保存。字段说明如下：</p>
                    <ul>
                        <li><code>auto_apply</code>: <span data-i18n="helpAutoApply">是否开启定时自动优先级排序并写回。</span></li>
                        <li><code>provider_scope</code>: <span data-i18n="helpProviderScope">排序提供商：all 表示全部；或 antigravity|codex|xai（| 分隔）。</span></li>
                        <li><code>antigravity_model_group</code>: <span data-i18n="helpAntigravityGroup">Antigravity 配额模型组：gemini、claude_gpt 或 gemini_4_argon。</span></li>
                        <li><code>interval</code>: <span data-i18n="helpInterval">自动排序间隔（分钟），填写纯数字，默认 15。</span></li>
                        <li><code>immediate_probe_limit</code>: <span data-i18n="helpImmediateProbe">单轮立即探测凭证上限，默认 30。</span></li>
                        <li><code>active_group_size</code>: <span data-i18n="helpActiveGroup">分批探测时每批凭证数，默认 10。</span></li>
                        <li><code>max_concurrency</code>: <span data-i18n="helpMaxConcurrency">探测并发上限，默认 6。</span></li>
                        <li><code>preserve_external_disabled</code>: <span data-i18n="helpPreserveExternalDisabled">默认关闭：仍可按规则改 Disabled，但恢复时仅解禁本插件拥有的禁用。开启后只写 priority、不改 Disabled。</span></li>
                    </ul>
                    <h3 data-i18n="helpRulesTitle">优先级规则字段</h3>
                    <p data-i18n="helpRulesDesc">以下字段控制自定义排序规则；关闭 priority_rules.enabled 时使用内置策略，默认也不因耗尽硬禁用。显式配置不会被默认迁移覆盖。</p>
                    <ul>
                        <li><code>priority_rules.enabled</code>: <span data-i18n="helpRulesEnabled">是否启用自定义优先级规则；关闭时使用内置策略，默认也不因耗尽硬禁用。</span></li>
                        <li><code>priority_rules.antigravity.start_priority</code>: <span data-i18n="helpAgStart">Antigravity 可用凭证起始优先级。</span></li>
                        <li><code>priority_rules.antigravity.depleted_disabled</code>: <span data-i18n="helpAgDepletedDisabled">额度为 0 时是否禁用，默认关闭（不禁用，仅降 priority=-1）；显式开启才硬禁用。不因本轮耗尽新增硬禁用，也不清除已有 Disabled。</span></li>
                        <li><code>priority_rules.codex.free_depleted_disabled</code>: <span data-i18n="helpCodexFreeDepletedDisabled">Free 额度为 0 时是否禁用，默认关闭（不禁用，仅降 priority=-1）；显式开启才硬禁用，且不清除已有 Disabled。</span></li>
                        <li><code>priority_rules.codex.paid_depleted_disabled</code>: <span data-i18n="helpCodexPaidDepletedDisabled">Plus/Pro/Team 耗尽时是否禁用，默认关闭（不禁用，保持启用）；显式开启才硬禁用，且不清除已有 Disabled。</span></li>
                        <li><code>priority_rules.xai.free_depleted_disabled</code>: <span data-i18n="helpXaiFreeDepletedDisabled">免费额度耗尽时是否硬禁用，默认关闭（不禁用，仅降 priority=-1 软禁用）；显式开启才硬禁用。默认关闭时冷却恢复流程可解除此前禁用状态，401 凭证失效仍硬禁用。</span></li>
                        <li><code>priority_rules.xai.monthly_and_weekly_depleted_disabled</code>: <span data-i18n="helpXaiMonthlyWeeklyDepletedDisabled">周与月均耗尽时是否禁用（兼容 monthly_depleted_disabled），默认关闭（不禁用，仅降 priority=-1）；显式开启才硬禁用，且不清除已有 Disabled。</span></li>
                        <li><code>priority_rules.codex.start_priority</code> / <code>free_depleted_priority</code> & <code>priority_rules.xai.*</code>: <span data-i18n="helpOtherRules">Codex 与 xAI 起始优先级与阶梯降权优先级配置。</span></li>
                    </ul>
                    <h3 data-i18n="helpPageTitle">插件页能力</h3>
                    <ul>
                        <li data-i18n="helpPageOverview">概览：只读展示当前配置与凭证统计，并支持手动执行优先级排序。</li>
                        <li data-i18n="helpPageHistory">执行记录：查看最近 5 次自动/手动执行的结构化摘要。</li>
                        <li data-i18n="helpPageNoEdit">本页不编辑配置；配置请在 CPA 插件管理可视化字段中修改。</li>
                    </ul>
                </div>
            </section>
            <div id="banCountdown" class="error message-box" hidden></div>
        </main>
    </div>

    <div id="keyModal" class="modal-backdrop" hidden onclick="closeKeyModalOnBackdrop(event)">
        <div class="modal" role="dialog" aria-modal="true" aria-labelledby="keyModalTitle">
            <div class="modal-header">
                <h2 id="keyModalTitle" data-i18n="keyModalTitle">CPA 管理密钥认证</h2>
                <button type="button" class="modal-close" onclick="closeKeyModal()" aria-label="Close">×</button>
            </div>
            <p data-i18n="keyModalHint" style="font-size:13px; color:var(--muted); margin-bottom:16px;">未检测到可用登录态或密钥已失效，请输入 CLIProxyAPI Management Key（优先自动从父页面及本地缓存读取）</p>
            <div class="key-input-wrap">
                <input id="managementKey" type="password" autocomplete="off" placeholder="Management key">
                <button type="button" class="key-visibility-btn" onclick="toggleKeyVisibility()" aria-label="Toggle key visibility">
                    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle cx="12" cy="12" r="3"></circle></svg>
                </button>
            </div>
            <label class="remember-key-row" for="rememberKeyToggle">
                <span data-i18n="rememberKey">在本浏览器记住密钥</span>
                <input id="rememberKeyToggle" type="checkbox" checked>
            </label>
            <div id="keyModalError" class="message-box" hidden aria-live="polite"></div>
            <div style="display:flex; justify-content:flex-end; gap:10px; flex-wrap:wrap; margin-top:18px">
                <button type="button" class="btn-secondary" onclick="closeKeyModal()" data-i18n="keyModalCancel">取消</button>
                <button type="button" class="btn-primary" onclick="submitManualKey()" data-i18n="verifyKey">保存并验证</button>
            </div>
        </div>
    </div>

    <div id="providerModal" class="modal-backdrop" hidden>
        <div class="modal" role="dialog" aria-modal="true" aria-labelledby="providerModalTitle">
            <h2 id="providerModalTitle" data-i18n="selectProviderTitle">选择要排序的提供商</h2>
            <p data-i18n="manualRunHint" style="font-size:13px; color:var(--muted); margin-bottom:16px;">该按钮为手动执行。自动排序请在 CPA 插件管理可视化配置中设置 auto_apply 等字段。</p>
            <p class="hint future-providers-hint" data-i18n="futureProvidersHint" style="margin-bottom:16px; font-size:12px; color:var(--muted);">目前支持 Antigravity、Codex 与 xAI 凭证。</p>
            <label for="manualProviderModeSelect" data-i18n="sortingProviderSelection">排序提供商选择</label>
            <div class="modal-selection-row provider-selection-grid" style="margin-bottom:16px;">
                <div class="provider-selector-column">
                    <select id="manualProviderModeSelect" onchange="syncManualProviderModeVisibility()" style="display:none;"><option value="all" data-i18n="providerAll">全部</option><option value="antigravity">Antigravity</option><option value="codex">Codex</option></select>
                    <div id="manualProviderControls" class="checkbox-list" hidden style="margin-top:0;"></div>
                    <div id="manualProviderMultiSelect" class="provider-multi-select" data-provider-multi-select="manual"></div>
                </div>
                <div class="selected-provider-column">
                    <div id="manualSelectedProviderTags" class="selected-provider-tags"></div>
                </div>
            </div>
            <div id="manualAntigravityModelGroupRow" class="modal-selection-row" style="display:flex; gap:20px; align-items:flex-start; margin-bottom:16px;">
                <div style="flex:1;">
                    <label for="manualAntigravityModelGroupSelect" data-i18n="antigravityModelGroup">Antigravity 模型组</label>
                    <select id="manualAntigravityModelGroupSelect"><option value="gemini" data-i18n="geminiModelGroup">Gemini 模型</option><option value="claude_gpt" data-i18n="claudeGPTModelGroup">Claude 和 GPT 模型</option><option value="gemini_4_argon" data-i18n="gemini4ArgonModelGroup">Gemini 4 Argon 模型</option></select>
                </div>
            </div>
            <div id="modalNotice" class="message-box" role="status"></div>
            <div style="display:flex; justify-content:flex-end; gap:10px; flex-wrap:wrap; margin-top:18px">
                <button id="executePriorityButton" type="button" class="btn-primary" onclick="executeFromModal()" data-i18n="applyRun">执行</button>
                <button type="button" class="btn-danger" onclick="closeProviderModal()" data-i18n="cancel">关闭</button>
            </div>
        </div>
    </div>

    <div id="resultModal" class="modal-backdrop" hidden>
        <div class="modal" role="dialog" aria-modal="true" aria-labelledby="resultModalTitle" style="width: min(680px, 95%); max-width: 680px;">
            <h2 id="resultModalTitle" data-i18n="runCompleted" style="margin-bottom: 16px;">手动任务已完成</h2>
            <div id="resultDetailsContainer" style="max-height: 320px; overflow-y: auto; background: #f8fafc; border: 1px solid #e5e7eb; border-radius: 12px; padding: 16px; display: flex; flex-direction: column; gap: 10px;"></div>
            <div style="display:flex; justify-content:flex-end; margin-top:20px">
                <button type="button" class="btn-secondary" onclick="closeResultModal()" data-i18n="cancel" style="min-width: 100px;">关闭</button>
            </div>
        </div>
    </div>

    <script>
        const SETTINGS_PATH="/v0/management/plugins/credential-priority/settings";
        const SUMMARY_PATH="/v0/management/plugins/credential-priority/summary";
        const CONFIG_PATH="/v0/management/plugins/credential-priority/config";
        const AUTH_FILES_PATH="/v0/management/auth-files";
        const DIAGNOSTICS_PATH="/v0/management/plugins/credential-priority/diagnostics";
        const RUN_PATH="/v0/management/plugins/credential-priority/run";
        const SESSION_KEY_STORAGE='credential-priority:management-key';
        const LOCAL_KEY_STORAGE='credential-priority:management-key:local';
        const translations={
            "zh-CN":{pageTitle:"凭证优先级管理",keyModalTitle:"CPA 管理密钥认证",keyModalHint:"未检测到可用登录态或密钥已失效，请输入 CLIProxyAPI Management Key（优先自动从父页面及本地缓存读取）",keyModalCancel:"取消",manageKey:"管理密钥",verifyKey:"保存并验证",rememberKey:"在本浏览器记住密钥",overviewTab:"概览",historyTab:"执行记录",helpTab:"帮助",totalCredentials:"总凭证数",providerCredentialCount:"提供商凭证数量",configDetails:"配置详情",configVisualHint:"自动优先级与排序规则请在 CPA「插件管理」可视化配置中修改；本页仅展示当前生效配置并支持手动排序。",historyHint:"展示最近 5 次自动或手动执行摘要（进程内保留，重启后清空）。",historyEmpty:"暂无执行记录。",refreshHistory:"刷新",historyRefreshed:"执行记录已刷新。",manualRunHint:"该按钮为手动执行。自动排序请在 CPA 插件管理可视化配置中设置 auto_apply 等字段。",futureProvidersHint:"目前支持 Antigravity、Codex 与 xAI 凭证。",priorityRulesSummaryTitle:"优先级排序规则",priorityRuleStartPriority:"可用凭证起始优先级",priorityRuleDepletedDisabled:"额度为 0 时禁用",priorityRuleFreeDepletedPriority:"免费额度为 0 时优先级",priorityRuleFreeDepletedDisabled:"免费额度为 0 时禁用",priorityRulePaidDepletedDisabled:"Plus、Pro、Team 耗尽时禁用",priorityRuleWeeklyDepletedPriority:"仅周限额耗尽时优先级",priorityRuleMonthlyWeeklyDepletedPriority:"周与月均耗尽时优先级",priorityRuleMonthlyWeeklyDepletedDisabled:"周与月均耗尽时禁用",failedQuotaFetch:"获取配额失败",manualRetry:"重试",runPrioritySort:"执行优先级排序",overviewLoadingText:"加载凭证统计中...",autoPriorityEnabled:"自动优先级排序",sortingProviderSelection:"排序提供商选择",antigravityModelGroup:"Antigravity 模型组",geminiModelGroup:"Gemini 模型",claudeGPTModelGroup:"Claude 和 GPT 模型",gemini4ArgonModelGroup:"Gemini 4 Argon 模型",providerAll:"全部",providerCustom:"自定义",selectProviderTitle:"选择要排序的提供商",autoStatusOn:"已开启",autoStatusOff:"已关闭",ruleDisabledOn:"已开启（会禁用）",ruleDisabledOff:"已关闭（不禁用）",applyRun:"执行",cancel:"关闭",running:"执行中...",priorityUnset:"未设置",managementKeyRequired:"请先填写管理密钥。",configLoaded:"配置已读取。",summaryDegraded:"凭证摘要降级：未能完整读取凭证列表。",runCompleted:"手动任务已完成",banHint:"管理密钥多次错误已触发风控，可等待倒计时结束，或可重启 CPA / CLIProxyAPI 后再试。",noChanges:"本次没有优先级变化",historyDetail:"详情",historyParallelPrefix:"自动排序：",historyAttempted:"尝试",historySucceeded:"成功",historyFailed:"失败",historySkipped:"跳过",historyUnreadables:"另有 {n} 个凭证因无法读取认证文件已跳过。",historyUnreadablesAll:"可支持凭证均无法读取认证文件，本轮已跳过。",historyNoProviders:"没有可支持的提供商凭证。",historyErrorPrefix:"自动排序失败：",historyHostListError:"无法读取宿主凭证列表。",historyHostAuthGetError:"找不到认证文件（凭证索引 {id}）。",historyManualPrefix:"手动执行：",historyDryRun:"已生成试运行计划。",historyApplyCredentials:"凭证数 {n}",kindAuto:"自动排序",kindManual:"手动执行",kindDryRun:"试运行",kindApply:"写回",triggerLabel:"触发方式",statCredentials:"凭证数",statSucceeded:"成功",statFailed:"失败",statSkipped:"跳过",providerBreakdown:"按提供商",helpConfigTitle:"可视化配置字段说明",helpConfigDesc:"在 CPA 插件管理页打开 credential-priority，于「配置字段」中编辑并保存。字段说明如下：",helpAutoApply:"是否开启定时自动优先级排序并写回。",helpProviderScope:"排序提供商：all 表示全部；或 antigravity|codex|xai（多个用 | 分隔）。",helpAntigravityGroup:"Antigravity 配额模型组：gemini、claude_gpt 或 gemini_4_argon。",helpInterval:"自动排序间隔（分钟），填写纯数字，默认 15。",helpImmediateProbe:"单轮立即探测凭证上限，默认 30。",helpActiveGroup:"分批探测时每批凭证数，默认 10。",helpMaxConcurrency:"探测并发上限，默认 6。",helpPreserveExternalDisabled:"默认关闭：仍可按规则改 Disabled，但恢复时仅解禁本插件拥有的禁用。开启后只写 priority、不改 Disabled。",helpRulesTitle:"优先级规则字段",helpRulesDesc:"以下字段控制自定义排序规则；关闭 priority_rules.enabled 时使用内置策略，默认也不因耗尽硬禁用。显式配置不会被默认迁移覆盖。",helpRulesEnabled:"是否启用自定义优先级规则；关闭时使用内置策略，默认也不因耗尽硬禁用。",helpAgStart:"Antigravity 可用凭证起始优先级，默认 100。",helpAgDepletedDisabled:"额度为 0 时是否禁用，默认关闭（不禁用，仅降 priority=-1）；显式开启才硬禁用。不因本轮耗尽新增硬禁用，也不清除已有 Disabled。",helpCodexFreeDepletedDisabled:"Free 额度为 0 时是否禁用，默认关闭（不禁用，仅降 priority=-1）；显式开启才硬禁用，且不清除已有 Disabled。",helpCodexPaidDepletedDisabled:"Plus/Pro/Team 耗尽时是否禁用，默认关闭（不禁用，保持启用）；显式开启才硬禁用，且不清除已有 Disabled。",helpXaiFreeDepletedDisabled:"免费额度耗尽时是否硬禁用，默认关闭（不禁用，仅降 priority=-1 软禁用）；显式开启才硬禁用。默认关闭时冷却恢复流程可解除此前禁用状态，401 凭证失效仍硬禁用。",helpXaiMonthlyWeeklyDepletedDisabled:"周与月均耗尽时是否禁用（兼容 monthly_depleted_disabled），默认关闭（不禁用，仅降 priority=-1）；显式开启才硬禁用，且不清除已有 Disabled。",helpOtherRules:"Codex 与 xAI 起始优先级与阶梯降权优先级配置。",helpCodexRules:"Codex 起始优先级与 Free/付费耗尽策略：free_depleted_disabled 与 paid_depleted_disabled 默认均为关闭（不禁用）；额度耗尽时仅降权，显式开启才硬禁用，且不清除已有 Disabled。",helpXaiRules:"xAI 起始优先级与免费/周/月耗尽策略：free_depleted_disabled 与 monthly_and_weekly_depleted_disabled（含 monthly 兼容键）默认均为关闭（不禁用）；耗尽时仅降权，显式开启才硬禁用；默认关闭时免费额度冷却恢复流程可解除此前禁用状态，周月耗尽不清除已有 Disabled，401 凭证失效仍硬禁用。",helpPageTitle:"插件页能力",helpPageOverview:"概览：只读展示当前配置与凭证统计，并支持手动执行优先级排序。",helpPageHistory:"执行记录：查看最近 5 次自动/手动执行的结构化摘要。",helpPageNoEdit:"本页不编辑配置；配置请在 CPA 插件管理可视化字段中修改。"},
            "en-US":{pageTitle:"Credential Priority",keyModalTitle:"CPA Management Key Authentication",keyModalHint:"No usable login session detected or the key has expired. Enter the CLIProxyAPI Management Key (prefer parent page and local cache).",keyModalCancel:"Cancel",manageKey:"Management Key",verifyKey:"Save & Verify",rememberKey:"Remember key in this browser",overviewTab:"Overview",historyTab:"Run History",helpTab:"Help",totalCredentials:"Total Credentials",providerCredentialCount:"Provider Credential Count",configDetails:"Config Details",configVisualHint:"Change auto priority and rules in CPA Plugin Manager visual config fields. This page shows the effective config and supports manual sorting only.",historyHint:"Shows the last 5 automatic or manual runs (in-memory; cleared after restart).",historyEmpty:"No run history yet.",refreshHistory:"Refresh",historyRefreshed:"Run history refreshed.",manualRunHint:"Manual run only. Configure auto_apply and related fields in CPA Plugin Manager visual config.",futureProvidersHint:"Antigravity, Codex, and xAI credentials are currently supported.",priorityRulesSummaryTitle:"Priority sorting rules",priorityRuleStartPriority:"Available credential start priority",priorityRuleDepletedDisabled:"Disable when quota is 0",priorityRuleFreeDepletedPriority:"Free depleted priority",priorityRuleFreeDepletedDisabled:"Disable Free when quota is 0",priorityRulePaidDepletedDisabled:"Disable Plus, Pro, and Team when depleted",priorityRuleWeeklyDepletedPriority:"Weekly-only depleted priority",priorityRuleMonthlyWeeklyDepletedPriority:"Monthly and weekly depleted priority",priorityRuleMonthlyWeeklyDepletedDisabled:"Disable when monthly and weekly are depleted",failedQuotaFetch:"Failed to fetch quota",manualRetry:"Retry",runPrioritySort:"Run Priority Sort",overviewLoadingText:"Loading credential summary...",autoPriorityEnabled:"Automatic Priority Sorting",sortingProviderSelection:"Sorting provider selection",antigravityModelGroup:"Antigravity model group",geminiModelGroup:"Gemini models",claudeGPTModelGroup:"Claude and GPT models",gemini4ArgonModelGroup:"Gemini 4 Argon models",providerAll:"All",providerCustom:"Custom",selectProviderTitle:"Select Providers",autoStatusOn:"ON",autoStatusOff:"OFF",ruleDisabledOn:"ON (disable)",ruleDisabledOff:"OFF (keep enabled)",applyRun:"Execute",cancel:"Close",running:"Running...",priorityUnset:"Unset",managementKeyRequired:"Please enter the management key first.",configLoaded:"Config loaded.",summaryDegraded:"Credential summary is degraded: the credential list could not be fully loaded.",runCompleted:"Manual task completed",banHint:"Too many wrong keys triggered risk control. Wait for the countdown, or restart CPA / CLIProxyAPI and retry.",noChanges:"No priority changes this time",historyDetail:"Details",historyParallelPrefix:"Auto sort: ",historyAttempted:"attempted",historySucceeded:"succeeded",historyFailed:"failed",historySkipped:"skipped",historyUnreadables:"{n} credential(s) skipped because their auth file could not be read.",historyUnreadablesAll:"All supported credentials could not be read; this round was skipped.",historyNoProviders:"No supported provider credentials.",historyErrorPrefix:"Auto sort failed: ",historyHostListError:"Unable to read the host credential list.",historyHostAuthGetError:"Auth file not found (auth_index {id}).",historyManualPrefix:"Manual run: ",historyDryRun:"Dry-run plan generated.",historyApplyCredentials:"Credentials {n}",kindAuto:"Auto sort",kindManual:"Manual run",kindDryRun:"Dry run",kindApply:"Apply",triggerLabel:"Trigger",statCredentials:"Credentials",statSucceeded:"Succeeded",statFailed:"Failed",statSkipped:"Skipped",providerBreakdown:"By provider",helpConfigTitle:"Visual config fields",helpConfigDesc:"Open credential-priority in CPA Plugin Manager and edit the Config fields. Field notes:",helpAutoApply:"Enable scheduled automatic priority sorting and write-back.",helpProviderScope:"Providers to sort: all, or antigravity|codex|xai separated by |.",helpAntigravityGroup:"Antigravity quota model group: gemini, claude_gpt, or gemini_4_argon.",helpInterval:"Auto-sort interval in minutes; enter a plain number (default 15).",helpImmediateProbe:"Max credentials probed immediately per round (default 30).",helpActiveGroup:"Credentials per batch when probing in batches (default 10).",helpMaxConcurrency:"Probe concurrency limit (default 6).",helpPreserveExternalDisabled:"Default off: Disabled may still be changed by rules, but recovery only re-enables disabled states owned by this plugin. When enabled, only priority is written and Disabled is never modified.",helpRulesTitle:"Priority rule fields",helpRulesDesc:"Custom sorting rules. When priority_rules.enabled is false, built-in strategy is used and does not hard-disable on depletion by default. Explicit configs are not overridden by default migrations.",helpRulesEnabled:"Enable custom priority rules. When false, built-in strategy is used and accounts are not hard-disabled on depletion by default.",helpAgStart:"Antigravity start priority for available credentials (default: 100).",helpAgDepletedDisabled:"Disable when quota is 0. Default: OFF (keep enabled; lowers priority to -1 only); hard-disables only when explicitly enabled. Does not add hard-disable on this round of depletion, and does not clear existing user Disabled.",helpCodexFreeDepletedDisabled:"Disable Free credentials when quota is 0. Default: OFF (keep enabled; lowers priority to -1 only); hard-disables only when explicitly enabled, and does not clear existing user Disabled.",helpCodexPaidDepletedDisabled:"Disable Plus/Pro/Team when depleted. Default: OFF (keep enabled); hard-disables only when explicitly enabled, and does not clear existing user Disabled.",helpXaiFreeDepletedDisabled:"Hard-disable when free usage is depleted. Default: OFF (keep enabled; soft-disable lowers priority to -1 only); hard-disables only when explicitly enabled. When OFF, cooldown recovery flow can clear a previous disabled state; 401 invalid credentials remain hard-disabled.",helpXaiMonthlyWeeklyDepletedDisabled:"Disable when both monthly and weekly quotas are depleted (compatible with monthly_depleted_disabled). Default: OFF (keep enabled; lowers priority to -1 only); hard-disables only when explicitly enabled, and does not clear existing user Disabled.",helpOtherRules:"Codex and xAI start priorities and tiered demotion priority settings.",helpCodexRules:"Codex start priority and Free/paid depletion policies: free_depleted_disabled and paid_depleted_disabled default to OFF (keep enabled); only demote priority on depletion, hard-disable only when explicitly enabled, and do not clear existing user Disabled.",helpXaiRules:"xAI start priority and free/weekly/monthly depletion policies: free_depleted_disabled and monthly_and_weekly_depleted_disabled (including monthly legacy key) default to OFF (keep enabled); only demote priority on depletion, hard-disable only when explicitly enabled. When OFF, free cooldown recovery flow can clear a previous disabled state, weekly/monthly depletion does not clear existing user Disabled, and 401 invalid credentials remain hard-disabled.",helpPageTitle:"Plugin page capabilities",helpPageOverview:"Overview: read-only effective config and credential stats, plus manual priority sort.",helpPageHistory:"Run history: structured summaries of the last 5 automatic/manual runs.",helpPageNoEdit:"This page does not edit config; use CPA Plugin Manager visual fields."}
        };
        let activeLanguage="zh-CN";
        let providerOptions=[];
        let currentConfig={provider_scope:"all",selected_providers:[]};
        let currentResult=null;
        let credentialSummaryLoading=false;
        let pendingRunMode="apply";
        let runHistoryCache=[];
        const defaultPriorityRuleConfig={enabled:false,antigravity:{start_priority:100,depleted_disabled:false},codex:{start_priority:100,free_depleted_priority:-1,free_depleted_disabled:false,paid_depleted_disabled:false},xai:{start_priority:100,free_depleted_priority:-1,free_depleted_disabled:false,weekly_depleted_priority:-1,monthly_and_weekly_depleted_priority:-1,monthly_and_weekly_depleted_disabled:false}};
        function getProviderDisplayName(provider) {
            const lower = String(provider || "").trim().toLowerCase();
            const names = {"antigravity":"Antigravity","codex":"Codex","xai":"xAI","x-ai":"xAI"};
            return names[lower] || provider;
        }
        function textFor(key){return (translations[activeLanguage]&&translations[activeLanguage][key])||translations["zh-CN"][key]||key;}
        function setMessage(value){if(value){showToast(value,"info");}}
        function setKeyModalError(value){const box=document.getElementById("keyModalError");if(!box){return;}const text=String(value||"");box.textContent=text;box.hidden=!text;if(text){box.className="message-box error";}else{box.className="message-box";}}
        function closeKeyModalOnBackdrop(event){if(event&&event.target&&event.target.id==="keyModal"){closeKeyModal();}}
        function openKeyModal(errMsg){const modal=document.getElementById("keyModal");const input=document.getElementById("managementKey");const cached=readCachedManagementKey();if(input&&cached&&!String(input.value||"").trim()){input.value=cached;}setKeyModalError(errMsg||"");if(modal){modal.hidden=false;}if(input){input.focus();}}
        function closeKeyModal(){const modal=document.getElementById("keyModal");if(modal){modal.hidden=true;}setKeyModalError("");}
        function toggleKeyVisibility(){const input=document.getElementById("managementKey");if(!input){return;}input.type=input.type==="password"?"text":"password";}
        function submitManualKey(){return verifyManagementKey();}
        function detectCPAMP(){try{return !!(window.parent&&window.parent!==window&&window.parent.__CPAMP_PLUGIN_HOST__);}catch(e){return false;}}
        function storageGet(store,name){if(!store||!name){return "";}try{const value=store.getItem(name);return value&&String(value).trim()?String(value).trim():"";}catch(e){return "";}}
        function storageSet(store,name,value){if(!store||!name){return;}try{store.setItem(name,String(value));}catch(e){}}
        function storageRemove(store,name){if(!store||!name){return;}try{store.removeItem(name);}catch(e){}}
        function saveManualKey(key,persist){const value=String(key||"").trim();if(!value){return;}storageSet(window.sessionStorage,SESSION_KEY_STORAGE,value);if(persist){storageSet(window.localStorage,LOCAL_KEY_STORAGE,value);}else{storageRemove(window.localStorage,LOCAL_KEY_STORAGE);}}
        function clearSavedManualKey(){storageRemove(window.sessionStorage,SESSION_KEY_STORAGE);storageRemove(window.localStorage,LOCAL_KEY_STORAGE);}
        function readPluginStoredKey(win){if(!win){return "";}const sessionVal=storageGet(win.sessionStorage,SESSION_KEY_STORAGE);if(sessionVal){return sessionVal;}return storageGet(win.localStorage,LOCAL_KEY_STORAGE);}
        function isAuthFailure(err){const status=Number(err&&err.status||0);if(status===401||status===403){return true;}const message=String(err&&err.message?err.message:err);return /401|unauthorized|invalid (management )?key|forbidden/i.test(message);}
        function decodePlainJSONKey(raw){if(!raw||typeof raw!=="string"){return "";}try{const parsed=JSON.parse(raw);const mk=(parsed&&parsed.state&&parsed.state.managementKey)||(parsed&&parsed.managementKey)||"";return typeof mk==="string"?mk.trim():"";}catch(e){return "";}}
        function xorDecodeBytes(bytes,seed){const keyBytes=new TextEncoder().encode(seed);const out=new Uint8Array(bytes.length);for(let i=0;i<bytes.length;i++){out[i]=bytes[i]^keyBytes[i%keyBytes.length];}return new TextDecoder().decode(out);}
        function decodeCPASecureAuth(raw,host,ua){if(!raw||typeof raw!=="string"){return "";}if(raw.indexOf("enc::")===0&&raw.indexOf("enc::v1::")!==0&&raw.indexOf("enc::v2::")!==0){return "";}let decoded=raw;if(raw.indexOf("enc::v2::")===0||raw.indexOf("enc::v1::")===0){try{const isV1=raw.indexOf("enc::v1::")===0;const bin=atob(raw.slice(9));const bytes=new Uint8Array(bin.length);for(let i=0;i<bin.length;i++){bytes[i]=bin.charCodeAt(i);}const seed=isV1?"cli-proxy-api-webui::secure-storage|"+host+"|"+ua:(host?"cli-proxy-api-webui::secure-storage|"+host:"cli-proxy-api-webui::secure-storage");decoded=xorDecodeBytes(bytes,seed);}catch(e){return "";}}return decodePlainJSONKey(decoded);}
        function readKeyFromWindow(win){if(!win){return "";}try{const params=new URLSearchParams(win.location.search);const qKey=params.get("key")||params.get("management_key")||params.get("managementKey")||params.get("management-key");if(qKey&&qKey.trim()){return qKey.trim();}}catch(e){}try{const input=win.document&&win.document.getElementById("managementKey");const filled=input&&input.value&&String(input.value).trim();if(filled){return String(input.value).trim();}}catch(e){}const names=["managementKey","management_key","cpa_management_key","admin_key","cli-proxy-auth"];for(let i=0;i<names.length;i++){const name=names[i];try{const sessionVal=storageGet(win.sessionStorage,name);if(sessionVal){if(name==="cli-proxy-auth"){const decoded=decodeCPASecureAuth(sessionVal,(win.location&&win.location.host)||window.location.host||"",(win.navigator&&win.navigator.userAgent)||navigator.userAgent||"");if(decoded){return decoded;}}else{return sessionVal;}}const localVal=storageGet(win.localStorage,name);if(localVal){if(name==="cli-proxy-auth"){const decoded=decodeCPASecureAuth(localVal,(win.location&&win.location.host)||window.location.host||"",(win.navigator&&win.navigator.userAgent)||navigator.userAgent||"");if(decoded){return decoded;}}else{return localVal;}}}catch(e){}}return "";}
        function readCachedManagementKey(){const ownStored=readPluginStoredKey(window);if(ownStored){return ownStored;}try{if(window.parent&&window.parent!==window){const parentStored=readPluginStoredKey(window.parent);if(parentStored){return parentStored;}}}catch(e){}const own=readKeyFromWindow(window);if(own){return own;}try{if(window.parent&&window.parent!==window){const parentKey=readKeyFromWindow(window.parent);if(parentKey){return parentKey;}}}catch(e){}return "";}
        function requireManagementKey(){const input=document.getElementById("managementKey");let key=input?String(input.value||"").trim():"";if(!key){key=readCachedManagementKey();if(key&&input){input.value=key;}}if(!key){openKeyModal(textFor("managementKeyRequired"));showToast(textFor("managementKeyRequired"),"warning");return "";}return key;}
        function authHeaders(key){return {"Authorization":"Bearer "+key,"Content-Type":"application/json"};}
        function parseJSONBody(text){return text?JSON.parse(text):{};}
        function cpampHost(){try{return window.parent&&window.parent.__CPAMP_PLUGIN_HOST__;}catch(e){return null;}}
        async function fetchJSON(path,options,headers){const response=await fetch(path,Object.assign({},options||{},{headers:headers||{}}));const text=await response.text();if(!response.ok){const err=new Error(text||response.statusText);err.status=response.status;throw err;}return parseJSONBody(text);}
        async function managementFetch(path, options){
            const method=((options&&options.method)||"GET").toUpperCase();
            const body=options&&options.body!==undefined?options.body:undefined;
            if(detectCPAMP()){
                const host=cpampHost();
                if(host&&typeof host.request==="function"){
                    try{
                        const req={target:"route",method:method,url:path,path:path,headers:{"Content-Type":"application/json"},timeoutMs:30000};
                        if(body!==undefined){req.body=typeof body==="string"?body:JSON.stringify(body);}
                        const result=await host.request(window,req);
                        if(result&&result.ok!==false&&!(typeof result.status==="number"&&result.status>=400)){
                            const payload=result.body!==undefined?result.body:result;
                            if(payload==null||payload===""){return {};}
                            return typeof payload==="string"?parseJSONBody(payload):payload;
                        }
                    }catch(e){}
                }
                return fetchJSON(path,options,{"Content-Type":"application/json"});
            }
            const key=requireManagementKey();
            if(!key){return null;}
            return fetchJSON(path,options,Object.assign({},authHeaders(key),(options&&options.headers)||{}));
        }
        async function loadConfig(options){let config=null;try{config=await managementFetch(SETTINGS_PATH,{method:"GET"});}catch(err){config=await managementFetch(CONFIG_PATH,{method:"GET"});}if(!config){return null;}currentConfig=config;updateConfigSummary(config);if(config.antigravity_model_group){document.getElementById("manualAntigravityModelGroupSelect").value=config.antigravity_model_group;}if(!options||!options.silent){showToast(textFor("configLoaded"),"success");}return config;}
        async function loadDiagnostics(options){try{const diag=await managementFetch(DIAGNOSTICS_PATH,{method:"GET"});runHistoryCache=Array.isArray(diag&&diag.run_history)?diag.run_history:[];renderRunHistory();if(options&&options.toast){showToast(textFor("historyRefreshed"),"success");}}catch(err){runHistoryCache=[];renderRunHistory();if(options&&options.toast){handleManagementError(err,false);}}}
        async function refreshRunHistory(){const button=document.getElementById("refreshHistoryButton");let oldText="";if(button){button.disabled=true;oldText=button.textContent;button.textContent=textFor("running");}try{await loadDiagnostics({toast:true});}finally{if(button){button.disabled=false;button.textContent=oldText||textFor("refreshHistory");}}}
        async function verifyManagementKey(){try{const key=requireManagementKey();if(!key){return;}const config=await loadConfig({silent:true});if(!config){return;}const remember=document.getElementById("rememberKeyToggle");saveManualKey(key,!!(remember&&remember.checked));closeKeyModal();document.getElementById("appShell").hidden=false;showToast(textFor("configLoaded"),"success");await loadCredentialSummary();await loadDiagnostics();}catch(err){if(isAuthFailure(err)){clearSavedManualKey();}handleManagementError(err,true);}}
        function readSelectedProviders(selector){return Array.from(document.querySelectorAll(selector)).filter(function(item){return item.checked;}).map(function(item){return item.dataset.provider||item.dataset.manualProvider;});}
        function readProviderSelection(selectId, selector){const mode=document.getElementById(selectId).value;if(mode==="all"){return [];}return readSelectedProviders(selector);}
        function normalizeHostConfig(raw){const config=Object.assign({},raw||{});const flat={};for(const key of Object.keys(config)){if(key.indexOf("priority_rules.")===0){flat[key.slice("priority_rules.".length)]=config[key];}}if(!config.priority_rules||typeof config.priority_rules!=="object"){config.priority_rules={};}const rules=config.priority_rules;if(typeof flat.enabled==="boolean"){rules.enabled=flat.enabled;}rules.antigravity=Object.assign({},rules.antigravity||{});rules.codex=Object.assign({},rules.codex||{});rules.xai=Object.assign({},rules.xai||{});for(const key of Object.keys(flat)){if(key==="enabled"){continue;}const parts=key.split(".");if(parts.length!==2){continue;}const provider=parts[0];const field=parts[1];if(!rules[provider]||typeof rules[provider]!=="object"){rules[provider]={};}rules[provider][field]=flat[key];}if(rules.codex&&rules.codex.paid_depleted_disabled===undefined&&typeof rules.codex.paid_depleted_keeps_enabled==="boolean"){rules.codex.paid_depleted_disabled=!rules.codex.paid_depleted_keeps_enabled;}config.priority_rules=rules;return config;}
        function formatProviderScopeSummary(config){const scope=String((config&&config.provider_scope)||"all").trim().toLowerCase();if(!scope||scope==="all"){return textFor("providerAll");}if(scope==="selected"){const selected=(config.selected_providers||[]).map(getProviderDisplayName).filter(Boolean);return selected.length?selected.join(" · "):textFor("providerAll");}const parts=scope.split(/[|,;\s]+/).map(function(item){return item.trim();}).filter(Boolean);if(parts.length===0){return textFor("providerAll");}return parts.map(getProviderDisplayName).join(" · ");}
        function updateConfigSummary(config){const normalized=normalizeHostConfig(config||{});currentConfig=normalized;document.getElementById("autoApplySummary").textContent=normalized.auto_apply===true?textFor("autoStatusOn"):textFor("autoStatusOff");document.getElementById("providerScopeSummary").textContent=formatProviderScopeSummary(normalized);updatePriorityRulesSummary(normalized);}
        function kindLabel(kind,trigger){const k=String(kind||"").toLowerCase();if(k==="auto_apply"){return textFor("kindAuto");}if(k==="dry_run"){return textFor("kindDryRun");}if(k==="apply"){const t=String(trigger||"").toLowerCase();if(t.indexOf("auto")>=0){return textFor("kindAuto");}return textFor("kindManual");}return kind||textFor("kindApply");}
        function formatHistoryTime(value){if(!value){return "-";}try{const d=new Date(value);if(Number.isNaN(d.getTime())){return String(value);}return d.toLocaleString(activeLanguage==="zh-CN"?"zh-CN":"en-US");}catch(e){return String(value);}}
        function statBadge(label,value){const span=document.createElement("span");span.className="run-history-stat";span.textContent=label+summarySeparator()+String(value==null?0:value);return span;}
        function credentialCount(entry){const attempted=Number(entry&&entry.attempted||0);const skipped=Number(entry&&entry.skipped||0);const succeeded=Number(entry&&entry.succeeded||0);const failed=Number(entry&&entry.failed||0);const total=attempted+skipped;if(total>0){return total;}return succeeded+failed+skipped;}
        function providerCredentialCount(p){const attempted=Number(p&&p.attempted||0);const skipped=Number(p&&p.skipped||0);const total=attempted+skipped;if(total>0){return total;}return Number(p&&p.succeeded||0)+Number(p&&p.failed||0)+skipped;}
        function providerStatLine(p){return textFor("statCredentials")+summarySeparator()+providerCredentialCount(p)+" · "+textFor("statSucceeded")+summarySeparator()+(p.succeeded||0)+" · "+textFor("statFailed")+summarySeparator()+(p.failed||0)+" · "+textFor("statSkipped")+summarySeparator()+(p.skipped||0);}
        function renderRunHistory(){const root=document.getElementById("runHistoryList");if(!root){return;}root.textContent="";const items=Array.isArray(runHistoryCache)?runHistoryCache.slice(0,5):[];if(items.length===0){const empty=document.createElement("div");empty.className="run-history-empty";empty.textContent=textFor("historyEmpty");root.appendChild(empty);return;}for(const entry of items){const card=document.createElement("div");card.className="run-history-card";const head=document.createElement("div");head.className="run-history-head";const meta=document.createElement("div");meta.className="run-history-meta";const kind=document.createElement("span");kind.className="badge";kind.textContent=kindLabel(entry.kind,entry.trigger);const time=document.createElement("span");time.className="run-history-time";time.textContent=formatHistoryTime(entry.at);meta.append(kind,time);head.appendChild(meta);card.appendChild(head);const stats=document.createElement("div");stats.className="run-history-stats";stats.append(statBadge(textFor("statCredentials"),credentialCount(entry)),statBadge(textFor("statSucceeded"),entry.succeeded),statBadge(textFor("statFailed"),entry.failed),statBadge(textFor("statSkipped"),entry.skipped));card.appendChild(stats);if(entry.message){const msg=document.createElement("div");msg.style.fontSize="12px";msg.style.color="var(--muted)";msg.style.whiteSpace="pre-wrap";msg.style.wordBreak="break-word";msg.textContent=formatHistoryMessage(entry);card.appendChild(msg);}if(entry.detail){const detail=document.createElement("div");detail.style.fontSize="12px";detail.style.color="var(--muted)";detail.style.whiteSpace="pre-wrap";detail.style.wordBreak="break-word";detail.textContent=textFor("historyDetail")+summarySeparator()+entry.detail;card.appendChild(detail);}if(Array.isArray(entry.providers)&&entry.providers.length>0){const title=document.createElement("div");title.style.fontSize="12px";title.style.color="var(--muted)";title.style.fontWeight="650";title.textContent=textFor("providerBreakdown");card.appendChild(title);const list=document.createElement("div");list.className="run-history-providers";for(const p of entry.providers){const row=document.createElement("div");row.className="run-history-provider";const name=document.createElement("strong");name.textContent=getProviderDisplayName(p.name||p.Name||"");row.appendChild(name);const line=document.createElement("span");line.style.fontSize="12px";line.style.color="var(--muted)";line.textContent=providerStatLine(p);row.appendChild(line);if(p.error){const err=document.createElement("span");err.style.fontSize="12px";err.style.color="var(--danger)";err.textContent=p.error;row.appendChild(err);}list.appendChild(row);}card.appendChild(list);}root.appendChild(card);}}
        function summarySeparator(){return activeLanguage==="zh-CN"?"：":": ";}
        function historyParallelProviderText(segment){const m=String(segment||"").trim().match(/^([a-zA-Z0-9_-]+)\s+attempted=(\d+)\s+succeeded=(\d+)\s+failed=(\d+)\s+skipped=(\d+)$/);if(!m){return null;}const name=getProviderDisplayName(m[1]);const sep=summarySeparator();const itemSep=activeLanguage==="zh-CN"?"，":", ";return name+" "+textFor("historyAttempted")+sep+m[2]+itemSep+textFor("historySucceeded")+sep+m[3]+itemSep+textFor("historyFailed")+sep+m[4]+itemSep+textFor("historySkipped")+sep+m[5];}
        function formatHistoryMessage(entry){const raw=String(entry&&entry.message||"");if(!raw){return "";}const zh=activeLanguage==="zh-CN";const listSep=zh?"；":"; ";if(raw.indexOf("auto_apply parallel:")===0){const body=raw.slice("auto_apply parallel:".length).trim();let unreadables=0;const segments=[];body.split(";").forEach(function(part){const p=part.trim();if(!p){return;}const um=p.match(/^unreadables=(\d+)$/);if(um){unreadables=Number(um[1]);return;}const text=historyParallelProviderText(p);segments.push(text||p);});let out=textFor("historyParallelPrefix")+segments.join(listSep);if(unreadables>0){out+=listSep+textFor("historyUnreadables").replace("{n}",String(unreadables));}return out;}
        if(raw==="auto_apply no supported providers"){return textFor("historyParallelPrefix")+textFor("historyNoProviders");}
        if(raw==="auto_apply unreadables skipped all"){return textFor("historyParallelPrefix")+textFor("historyUnreadablesAll");}
        if(raw.indexOf("auto_apply error:")===0){let reason=raw.slice("auto_apply error:".length).trim();const idx=reason.match(/auth_index\s+([0-9a-zA-Z_-]+)/);if(/auth file path not found/i.test(reason)){reason=textFor("historyHostAuthGetError").replace("{id}",idx?idx[1]:"?");}else if(/host\.auth\.list/i.test(reason)){reason=textFor("historyHostListError");}return textFor("historyErrorPrefix")+reason;}
        if(raw==="dry-run plan generated"){return textFor("historyDryRun");}
        if(raw.indexOf("apply credentials=")===0){const m=raw.match(/^apply credentials=(\d+)\s+succeeded=(\d+)\s+failed=(\d+)\s+skipped=(\d+)/);if(m){const sep=summarySeparator();const itemSep=zh?"，":", ";let out=textFor("historyManualPrefix")+textFor("historyApplyCredentials").replace("{n}",m[1])+itemSep+textFor("historySucceeded")+sep+m[2]+itemSep+textFor("historyFailed")+sep+m[3]+itemSep+textFor("historySkipped")+sep+m[4];const um=raw.match(/unreadables=(\d+)/);if(um){out+=listSep+textFor("historyUnreadables").replace("{n}",um[1]);}return out;}return textFor("historyManualPrefix")+raw;}
        return raw;}        function priorityRuleLine(label,value){return label+summarySeparator()+value;}
        function priorityRuleSummaryProvider(title,lines){const section=document.createElement("div");section.className="priority-rule-summary-provider";const heading=document.createElement("strong");heading.textContent=title;section.appendChild(heading);for(const line of lines){const item=document.createElement("span");item.textContent=line;section.appendChild(item);}return section;}
        function pickRuleValue(flat, nested, key, fallback){if(flat&&flat[key]!==undefined&&flat[key]!==null){return flat[key];}if(nested&&nested[key]!==undefined&&nested[key]!==null){return nested[key];}return fallback;}
        function updatePriorityRulesSummary(config){const root=document.getElementById("priorityRulesSummary");if(!root){return;}const rules=(config&&config.priority_rules)||{};const ag=rules.antigravity||{};const codex=rules.codex||{};const xai=rules.xai||{};const d=defaultPriorityRuleConfig;function ruleDisabledStatus(disabled){return disabled?textFor("ruleDisabledOn"):textFor("ruleDisabledOff");}root.textContent="";root.append(priorityRuleSummaryProvider("Antigravity",[priorityRuleLine(textFor("priorityRuleStartPriority"),pickRuleValue(null,ag,"start_priority",d.antigravity.start_priority)),priorityRuleLine(textFor("priorityRuleDepletedDisabled"),ruleDisabledStatus(pickRuleValue(null,ag,"depleted_disabled",d.antigravity.depleted_disabled)))]),priorityRuleSummaryProvider("Codex",[priorityRuleLine(textFor("priorityRuleStartPriority"),pickRuleValue(null,codex,"start_priority",d.codex.start_priority)),priorityRuleLine(textFor("priorityRuleFreeDepletedPriority"),pickRuleValue(null,codex,"free_depleted_priority",d.codex.free_depleted_priority)),priorityRuleLine(textFor("priorityRuleFreeDepletedDisabled"),ruleDisabledStatus(pickRuleValue(null,codex,"free_depleted_disabled",d.codex.free_depleted_disabled))),priorityRuleLine(textFor("priorityRulePaidDepletedDisabled"),ruleDisabledStatus(pickRuleValue(null,codex,"paid_depleted_disabled",d.codex.paid_depleted_disabled)))]),priorityRuleSummaryProvider("xAI",[priorityRuleLine(textFor("priorityRuleStartPriority"),pickRuleValue(null,xai,"start_priority",d.xai.start_priority)),priorityRuleLine(textFor("priorityRuleFreeDepletedPriority"),pickRuleValue(null,xai,"free_depleted_priority",d.xai.free_depleted_priority)),priorityRuleLine(textFor("priorityRuleFreeDepletedDisabled"),ruleDisabledStatus(pickRuleValue(null,xai,"free_depleted_disabled",d.xai.free_depleted_disabled))),priorityRuleLine(textFor("priorityRuleWeeklyDepletedPriority"),pickRuleValue(null,xai,"weekly_depleted_priority",d.xai.weekly_depleted_priority)),priorityRuleLine(textFor("priorityRuleMonthlyWeeklyDepletedPriority"),pickRuleValue(null,xai,"monthly_and_weekly_depleted_priority",d.xai.monthly_and_weekly_depleted_priority)),priorityRuleLine(textFor("priorityRuleMonthlyWeeklyDepletedDisabled"),ruleDisabledStatus(pickRuleValue(null,xai,"monthly_and_weekly_depleted_disabled",pickRuleValue(null,xai,"monthly_depleted_disabled",d.xai.monthly_and_weekly_depleted_disabled))))]));}
        function supportedProviderOptions(options){const labels=new Map(options.map(function(item){return [item.value,item.label];}));return ["antigravity","codex","xai"].map(function(value){return {value:value,label:labels.get(value)||getProviderDisplayName(value)};});}
        function renderProviderCounts(options){const root=document.getElementById("providerCounts");root.textContent="";for(const provider of options){const badge=document.createElement("span");badge.className="badge";badge.textContent=provider.label+": "+provider.count;root.appendChild(badge);}if(options.length===0){const empty=document.createElement("span");empty.className="badge";empty.textContent="0";root.appendChild(empty);}}
        function renderProviderOptions(options, config){providerOptions=supportedProviderOptions(options);renderProviderCounts(options);renderCheckboxes("manualProviderControls",providerOptions,"manual",[]);renderProviderMultiSelect("manual");syncManualProviderModeVisibility();syncAntigravityModelGroupVisibility();renderSelectedProviderTags("manual");}
        function renderCheckboxes(rootId, options, kind, selected){const root=document.getElementById(rootId);if(!root){return;}root.textContent="";for(const provider of options){const val=provider.value.toLowerCase();if(val==="antigravity"||val==="codex"||val==="xai"){root.appendChild(createProviderCheckbox(provider,kind,selected||[]));}}}
        function createProviderCheckbox(provider, kind, selected){const wrapper=document.createElement("div");wrapper.className="checkbox-wrapper-46";const input=document.createElement("input");input.type="checkbox";input.className="inp-cbx";input.id=kind+"-provider-"+provider.value.replace(/[^a-z0-9_-]/g,"-");if(kind==="manual"){input.dataset.manualProvider=provider.value;}else{input.dataset.provider=provider.value;}input.checked=selected.includes(provider.value);input.addEventListener("change", function(){syncAntigravityModelGroupVisibility();renderSelectedProviderTags(kind);});const label=document.createElement("label");label.className="cbx";label.htmlFor=input.id;const box=document.createElement("span");box.className="cbx-box";box.innerHTML='<svg viewBox="0 0 12 10" height="10px" width="12px"><polyline points="1.5 6 4.5 9 10.5 1"></polyline></svg>';const text=document.createElement("span");text.className="cbx-text";text.textContent=provider.label;label.append(text,box);wrapper.append(input,label);return wrapper;}
        function renderProviderMultiSelect(kind){const root=document.getElementById("manualProviderMultiSelect");if(!root){return;}const selectId="manualProviderModeSelect";root.textContent="";const trigger=document.createElement("button");trigger.type="button";trigger.className="provider-dropdown-trigger";trigger.onclick=function(event){toggleProviderDropdown(kind,event);};const label=document.createElement("span");label.className="provider-dropdown-label";label.textContent=providerSelectionLabel(kind);const arrow=document.createElement("span");arrow.className="provider-dropdown-arrow";arrow.innerHTML='<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 9l6 6 6-6"></path></svg>';trigger.append(label,arrow);const menu=document.createElement("div");menu.className="provider-dropdown-menu";menu.hidden=true;root.append(trigger,menu);addProviderDropdownItem(menu,kind,"all",textFor("providerAll"));for(const provider of providerOptions){addProviderDropdownItem(menu,kind,provider.value,provider.label);}document.getElementById(selectId).value=providerSelectionValue(kind);}
        function addProviderDropdownItem(menu,kind,value,label){const item=document.createElement("button");item.type="button";item.className="provider-dropdown-item";item.setAttribute("data-provider-option",value);if(providerOptionSelected(kind,value)){item.classList.add("active");}const text=document.createElement("span");text.textContent=label;item.append(text);item.onclick=function(event){event.stopPropagation();selectProviderOption(kind,value);};menu.appendChild(item);}
        function providerOptionSelected(kind,value){const selector="[data-manual-provider]";const selected=readSelectedProviders(selector);if(value==="all"){return selected.length===0;}return selected.includes(value);}
        function toggleProviderDropdown(kind,event){if(event){event.stopPropagation();}const root=document.getElementById("manualProviderMultiSelect");const menu=root&&root.querySelector(".provider-dropdown-menu");if(!menu){return;}const next=menu.hidden;closeProviderDropdowns();menu.hidden=!next;root.classList.toggle("open",next);}
        function closeProviderDropdowns(){document.querySelectorAll(".provider-dropdown-menu").forEach(function(item){item.hidden=true;item.parentElement.classList.remove("open");});}
        function selectProviderOption(kind,value){const selector="[data-manual-provider]";const select=document.getElementById("manualProviderModeSelect");if(value==="all"){select.value="all";for(const input of document.querySelectorAll(selector)){input.checked=false;}}else{select.value=value;for(const input of document.querySelectorAll(selector)){const inputValue=input.dataset.manualProvider;if(inputValue===value){input.checked=!input.checked;}}if(readSelectedProviders(selector).length===0){select.value="all";}}syncManualProviderModeVisibility();syncAntigravityModelGroupVisibility();renderSelectedProviderTags(kind);refreshProviderDropdownState(kind);}
        function providerSelectionValue(kind){const selected=readSelectedProviders("[data-manual-provider]");return selected.length===0?"all":selected[0];}
        function providerSelectionLabel(kind){const selected=readSelectedProviders("[data-manual-provider]");return selected.length===0?textFor("providerAll"):textFor("providerCustom");}
        function refreshProviderDropdownState(kind){const root=document.getElementById("manualProviderMultiSelect");if(!root){return;}const label=root.querySelector(".provider-dropdown-label");if(label){label.textContent=providerSelectionLabel(kind);}for(const item of root.querySelectorAll("[data-provider-option]")){item.classList.toggle("active",providerOptionSelected(kind,item.getAttribute("data-provider-option")));}document.getElementById("manualProviderModeSelect").value=providerSelectionValue(kind);}
        function renderSelectedProviderTags(kind){const root=document.getElementById("manualSelectedProviderTags");if(!root){return;}const selected=readSelectedProviders("[data-manual-provider]");root.textContent="";root.hidden=selected.length===0;for(const value of selected){const tag=document.createElement("span");tag.className="provider-tag";tag.textContent=getProviderDisplayName(value);const remove=document.createElement("button");remove.type="button";remove.className="provider-tag-remove";remove.textContent="×";remove.onclick=function(){selectProviderOption(kind,value);};tag.appendChild(remove);root.appendChild(tag);}}
        function setOverviewLoading(loading){credentialSummaryLoading=loading;const button=document.getElementById("openProviderModalButton");if(button){button.disabled=loading;}if(loading){document.getElementById("totalCredentialValue").textContent=textFor("overviewLoadingText");const root=document.getElementById("providerCounts");root.textContent="";const badge=document.createElement("span");badge.className="badge";badge.textContent=textFor("overviewLoadingText");root.appendChild(badge);}}
        function renderSummaryFromProviders(total,providers,degraded,errorText){document.getElementById("totalCredentialValue").textContent=String(total==null?0:total);const options=(Array.isArray(providers)?providers:[]).map(function(item){const value=String((item&&(item.value||item.provider))||"").trim().toLowerCase();return {value:value,label:getProviderDisplayName((item&&(item.label||item.value||item.provider))||value),count:Number((item&&item.count)||0)};}).filter(function(item){return item.value;}).sort(function(a,b){return a.label.localeCompare(b.label);});renderProviderOptions(options,currentConfig);if(degraded){showToast(errorText?textFor("summaryDegraded")+" "+errorText:textFor("summaryDegraded"),"warning");}}
        function renderSummaryFromAuthFiles(result){const files=Array.isArray(result&&result.files)?result.files:[];document.getElementById("totalCredentialValue").textContent=String(files.length);const counts=new Map();for(const item of files){const value=String(item.provider||"").trim().toLowerCase();if(!value){continue;}const current=counts.get(value)||{value:value,label:getProviderDisplayName(item.provider||value),count:0};current.count++;counts.set(value,current);}renderProviderOptions(Array.from(counts.values()).sort(function(a,b){return a.label.localeCompare(b.label);}),currentConfig);}
        async function loadCredentialSummary(){setOverviewLoading(true);try{try{const summary=await managementFetch(SUMMARY_PATH,{method:"GET"});if(summary&&Array.isArray(summary.providers)){renderSummaryFromProviders(summary.total,summary.providers,summary.degraded,summary.error);return;}}catch(summaryErr){}const result=await managementFetch(AUTH_FILES_PATH,{method:"GET"});renderSummaryFromAuthFiles(result);}catch(err){handleManagementError(err,false);}finally{setOverviewLoading(false);}}
        function selectedManualProviders(){return readProviderSelection("manualProviderModeSelect","[data-manual-provider]");}
        function providerQuery(providers, authIndex){const group="antigravity_model_group="+encodeURIComponent(document.getElementById("manualAntigravityModelGroupSelect").value);const auth=authIndex?"&auth_index="+encodeURIComponent(authIndex):"";if(!providers||providers.length===0){return "provider_scope=all&"+group+auth;}return providers.map(function(provider){return "provider="+encodeURIComponent(provider);}).join("&")+"&"+group+auth;}
        function credentialDisplayName(c){return c.account || c.email || c.name || c.auth_index || "";}
        function priorityChangeText(c){const from = c.priority_missing ? textFor("priorityUnset") : c.priority_from;return from + " -> " + c.priority_to;}
        async function runCredentialPriority(mode, providers, button, authIndex, mergeExisting){const control=button||document.getElementById("executePriorityButton");let oldText="";setManualRunControlsDisabled(true);if(control){control.disabled=true;oldText=control.textContent;control.textContent=textFor("running");}try{const query=providerQuery(providers||[],authIndex);const path=RUN_PATH+"?mode="+encodeURIComponent(mode)+"&"+query;const result=await managementFetch(path,{method:"POST"});if(result){if(mergeExisting){closeProviderModal();showResult(mergeResults(currentResult,result));}else{closeProviderModal();showResult(result);}showToast(textFor("runCompleted"),"success");await loadCredentialSummary();await loadDiagnostics();}}catch(err){handleManagementError(err,false);}finally{setManualRunControlsDisabled(false);if(control){control.disabled=false;control.textContent=oldText;}}}
        function setManualRunControlsDisabled(disabled){if(disabled){closeProviderDropdowns();}for(const root of [document.getElementById("manualProviderMultiSelect"),document.getElementById("manualSelectedProviderTags"),document.getElementById("manualAntigravityModelGroupRow")]){if(!root){continue;}root.querySelectorAll("button,input,select").forEach(function(control){control.disabled=disabled;});}const modelGroup=document.getElementById("manualAntigravityModelGroupSelect");if(modelGroup){modelGroup.disabled=disabled;}}
        function closeResultModal(){document.getElementById("resultModal").hidden=true;}
        function resultKey(c){return c.retry_auth_index||c.auth_index||credentialDisplayName(c);}
        function removeMatchingChanges(changes,key){return changes.filter(function(item){return resultKey(item)!==key;});}
        function mergeResults(previous,next){if(!previous||!Array.isArray(previous.changes)){return next;}if(!next||!Array.isArray(next.changes)){return previous;}const merged={...previous,changes:previous.changes.slice()};for(const change of next.changes){const key=resultKey(change);merged.changes=removeMatchingChanges(merged.changes,key);merged.changes.push(change);}merged.attempted=next.attempted;merged.succeeded=next.succeeded;merged.failed=merged.changes.filter(function(item){return item.status==="failed";}).length;merged.skipped=merged.changes.filter(function(item){return item.status==="skipped";}).length;return merged;}
        function showResult(result){
            currentResult=result;
            const container=document.getElementById("resultDetailsContainer");
            container.innerHTML="";
            if(!result||!Array.isArray(result.changes)){
                container.innerHTML="<div style=\"text-align: center; padding: 12px; color: var(--muted);\">" + textFor("noChanges") + "</div>";
                document.getElementById("resultModal").hidden=false;
                return;
            }
            const changes=result.changes.filter(shouldShowChange);
            if(changes.length===0){
                container.innerHTML="<div style=\"text-align: center; padding: 12px; color: var(--muted);\">" + textFor("noChanges") + "</div>";
                document.getElementById("resultModal").hidden=false;
                return;
            }
            changes.forEach(function(c){
                const row=document.createElement("div");
                row.style.display="flex";
                row.style.alignItems="center";
                row.style.justifyContent="space-between";
                row.style.background="#fff";
                row.style.border="1px solid #f1f5f9";
                row.style.borderRadius="8px";
                row.style.padding="10px 14px";
                row.style.gap="12px";
                const pName=getProviderDisplayName(c.provider||"unknown");
                const badge=document.createElement("span");
                badge.className="badge";
                badge.style.margin="0";
                badge.style.flexShrink="0";
                badge.textContent=pName;
                const nameSpan=document.createElement("span");
                nameSpan.style.fontFamily="SFMono-Regular,Consolas,Menlo,monospace";
                nameSpan.style.fontSize="13px";
                nameSpan.style.flex="1";
                nameSpan.style.minWidth="0";
                nameSpan.style.overflow="hidden";
                nameSpan.style.textOverflow="ellipsis";
                nameSpan.style.whiteSpace="nowrap";
                nameSpan.textContent=credentialDisplayName(c);
                const changeSpan=document.createElement("span");
                changeSpan.style.fontSize="13px";
                changeSpan.style.fontWeight="600";
                changeSpan.style.color="var(--blue)";
                changeSpan.style.flexShrink="0";
                changeSpan.textContent=isFailedQuotaFetch(c) ? textFor("failedQuotaFetch") : priorityChangeText(c);
                row.append(badge,nameSpan,changeSpan);
                if(shouldShowRetry(c)){
                    const retry=document.createElement("button");
                    retry.type="button";
                    retry.className="btn-secondary";
                    retry.textContent=textFor("manualRetry");
                    retry.onclick=function(){retryCredentialQuota(c,retry);};
                    row.appendChild(retry);
                }
                container.appendChild(row);
            });
            document.getElementById("resultModal").hidden=false;
        }
        function isFailedQuotaFetch(c){return c.reason==="failedQuotaFetch";}
        function shouldShowChange(c){return (c.status==="success"&&c.priority_attempted)||(c.status==="success"&&c.disabled_attempted)||c.status === "failed";}
        function shouldShowRetry(c){return c.status === "failed"||isFailedQuotaFetch(c);}
        function retryCredentialQuota(c, button){const provider=String(c.provider||"").toLowerCase();runCredentialPriority("apply",provider?[provider]:[],button,c.retry_auth_index||"",true);}
        function openProviderModal(mode){if(credentialSummaryLoading){return;}pendingRunMode="apply";document.getElementById("providerModal").hidden=false;document.getElementById("modalNotice").textContent="";document.getElementById("modalNotice").className="message-box";const exec=document.getElementById("executePriorityButton");if(exec){exec.textContent=textFor("applyRun");}}
        function executeFromModal(){runCredentialPriority("apply", selectedManualProviders(), document.getElementById("executePriorityButton"));}
        function closeProviderModal(){document.getElementById("providerModal").hidden=true;document.getElementById("modalNotice").textContent="";document.getElementById("modalNotice").className="message-box";}
        function syncManualProviderModeVisibility(){document.getElementById("manualProviderControls").hidden=true;syncAntigravityModelGroupVisibility();}
        function providerSelectionIncludesAntigravity(modeSelectId, selector){const mode=document.getElementById(modeSelectId).value;if(mode==="all"){return providerOptions.some(function(provider){return provider.value==="antigravity";});}return Array.from(document.querySelectorAll(selector)).some(function(input){return input.checked&&(input.dataset.provider==="antigravity"||input.dataset.manualProvider==="antigravity");});}
        function syncAntigravityModelGroupVisibility(){document.getElementById("manualAntigravityModelGroupRow").hidden=!providerSelectionIncludesAntigravity("manualProviderModeSelect","[data-manual-provider]");}
        function showTab(name){if(credentialSummaryLoading&&name!=="overview"){return;}document.getElementById("overviewPanel").hidden=name!=="overview";document.getElementById("historyPanel").hidden=name!=="history";document.getElementById("helpPanel").hidden=name!=="help";for(const tab of document.querySelectorAll(".tab")){tab.classList.toggle("active",tab.dataset.tab===name);}if(name==="history"){renderRunHistory();}}
        function parseRetryDelaySeconds(message){const match=String(message).match(/Try again in (?:(\d+)m)?(?:(\d+)s)?/i);if(!match){return 0;}return Number(match[1]||0)*60+Number(match[2]||0);}
        function handleManagementError(err, login){const message=String(err&&err.message?err.message:err);const seconds=parseRetryDelaySeconds(message);if(seconds>0||message.includes("IP banned due to too many failed attempts")){startBanCountdown(seconds||1800,message);}if(isAuthFailure(err)){clearSavedManualKey();}const appShell=document.getElementById("appShell");const inApp=!!(appShell&&!appShell.hidden);if(!detectCPAMP()&&(login||(inApp&&isAuthFailure(err)))){openKeyModal(message);}else{setMessage(message);if(!document.getElementById("providerModal").hidden){showModalNotice(message,"error");}}showToast(message,"error");}
        function startBanCountdown(seconds, raw){const box=document.getElementById("banCountdown");box.hidden=false;let remaining=seconds;const render=function(){const minutes=Math.floor(remaining/60);const rest=remaining%60;box.textContent=raw+"\n"+textFor("banHint")+"\n"+minutes+"m"+rest+"s";remaining=Math.max(0,remaining-1);};render();window.clearInterval(window.credentialPriorityBanTimer);window.credentialPriorityBanTimer=window.setInterval(render,1000);}
        function showToast(message, type){const toast=document.createElement("div");toast.setAttribute("role","alert");const cls=type==="success"?"bg-green-100":type==="error"?"bg-red-100":type==="warning"?"bg-yellow-100":"bg-blue-100";toast.className="toast-alert "+cls;toast.textContent=message;document.getElementById("toastRoot").appendChild(toast);window.setTimeout(function(){toast.remove();},2500);}
        function showModalNotice(message, type){const box=document.getElementById("modalNotice");box.className="message-box "+(type==="error"?"error":"warn");box.textContent=message;}
        function switchLanguage(){setLanguage(activeLanguage==="zh-CN"?"en-US":"zh-CN");}
        function setLanguage(language){activeLanguage=language;applyLanguage();updateConfigSummary(currentConfig);updateCustomSelects();refreshProviderLocalizedControls();renderRunHistory();}
        function refreshProviderLocalizedControls(){renderProviderMultiSelect("manual");renderSelectedProviderTags("manual");}
        function applyLanguage(){const messages=translations[activeLanguage];for(const element of document.querySelectorAll("[data-i18n]")){const key=element.getAttribute("data-i18n");if(messages[key]){element.textContent=messages[key];}}const keyButton=document.getElementById("openKeyModalButton");if(keyButton&&messages.manageKey){keyButton.setAttribute("aria-label",messages.manageKey);keyButton.setAttribute("title",messages.manageKey);}document.documentElement.lang=activeLanguage;}
        function initCustomSelect(selectId) {
            const select = document.getElementById(selectId);
            if (!select) return;
            let wrapper = document.getElementById(selectId + "-custom-wrapper");
            if (wrapper) { wrapper.remove(); }
            wrapper = document.createElement("div");
            wrapper.id = selectId + "-custom-wrapper";
            wrapper.className = "custom-select-container";
            const trigger = document.createElement("div");
            trigger.className = "custom-select-trigger";
            const valueSpan = document.createElement("span");
            valueSpan.className = "custom-select-value";
            const selectedOpt = select.options[select.selectedIndex];
            valueSpan.textContent = selectedOpt ? selectedOpt.textContent : "";
            const arrow = document.createElement("span");
            arrow.className = "custom-select-arrow";
            arrow.innerHTML = '<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 9l6 6 6-6"></path></svg>';
            trigger.appendChild(valueSpan);
            trigger.appendChild(arrow);
            wrapper.appendChild(trigger);
            const optionsContainer = document.createElement("div");
            optionsContainer.className = "custom-select-options";
            optionsContainer.hidden = true;
            Array.from(select.options).forEach(function(opt) {
                const optionEl = document.createElement("div");
                optionEl.className = "custom-select-option";
                if (opt.value === select.value) { optionEl.classList.add("active"); }
                optionEl.textContent = opt.textContent;
                optionEl.dataset.value = opt.value;
                optionEl.addEventListener("click", function(e) {
                    e.stopPropagation();
                    select.value = opt.value;
                    valueSpan.textContent = opt.textContent;
                    Array.from(optionsContainer.children).forEach(function(child) {
                        child.classList.toggle("active", child.dataset.value === opt.value);
                    });
                    optionsContainer.hidden = true;
                    wrapper.classList.remove("open");
                    select.dispatchEvent(new Event("change"));
                });
                optionsContainer.appendChild(optionEl);
            });
            wrapper.appendChild(optionsContainer);
            select.parentNode.insertBefore(wrapper, select.nextSibling);
            select.style.display = "none";
            trigger.addEventListener("click", function(e) {
                e.stopPropagation();
                const wasHidden = optionsContainer.hidden;
                document.querySelectorAll(".custom-select-options").forEach(function(cont) {
                    cont.hidden = true;
                    cont.parentElement.classList.remove("open");
                });
                optionsContainer.hidden = !wasHidden;
                if (wasHidden) { wrapper.classList.add("open"); } else { wrapper.classList.remove("open"); }
            });
        }
        function updateCustomSelects() { initCustomSelect("manualAntigravityModelGroupSelect"); }
        document.addEventListener("click", function() {
            closeProviderDropdowns();
            document.querySelectorAll(".custom-select-options").forEach(function(cont) {
                cont.hidden = true;
                cont.parentElement.classList.remove("open");
            });
        });
        applyLanguage();
        updateCustomSelects();
        (function boot(){
            if(detectCPAMP()){
                document.getElementById("appShell").hidden=false;
                loadConfig({silent:true}).then(function(){return loadCredentialSummary();}).then(function(){return loadDiagnostics();}).catch(function(err){handleManagementError(err,false);});
                return;
            }
            const cached=readCachedManagementKey();
            const input=document.getElementById("managementKey");
            if(cached){if(input&&!String(input.value||"").trim()){input.value=cached;}verifyManagementKey();}else{openKeyModal();}
        })();
    </script>
</body>
</html>
`
