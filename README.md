<div align="center">

# Credential-Priority

[中文](./README.md) | [English](./README.en.md)

</div>

CLIProxyAPI (CPA) 凭证优先级自动调整插件。插件 ID、动态库基础名与 CPA 配置键均为 `credential-priority`。

<div align="center">
  <img src="./picture/密钥验证页.png" alt="密钥验证页" width="32%" />
  <img src="./picture/概览页.png" alt="概览页" width="32%" />
  <img src="./picture/配置页.png" alt="配置页" width="32%" />
</div>

## 导航

- [功能概览](#功能概览)
- [工作流程](#工作流程)
- [构建与安装](#构建与安装)
- [插件商店来源](#插件商店来源)
- [配置说明](#配置说明)
- [管理页面与接口](#管理页面与接口)
- [许可证](#许可证)

## 功能概览

- 通过宿主回调 `host.auth.list`、`host.auth.get`、`host.auth.get_runtime`、`host.auth.save` 复用 CPA 的凭证、代理和写入链路。
- 只对本轮最新且可用的探测证据生成排序变更，避免用过期缓存调整凭证状态。
- 仅 Antigravity、Codex 与 xAI 凭证参与自动排序；不支持的凭证（如 openai-compatible、WorkBuddy 等）不再读取认证文件，提供商名称大小写与常见别名（如 `x-ai`、`XAI`）均可正确识别；后续可扩展其他提供商配置。
- 不同提供商的排序规则彼此独立，Antigravity、Codex 与 xAI 不共享起始优先级或额度耗尽策略。
- 状态页、诊断、快照与日志只输出脱敏后的凭证信息。
- **自动优先级与规则**通过 CPA **插件管理可视化配置字段**（`ConfigFields`）编辑；也可直接改 `config.yaml` / `plugins.configs.credential-priority`。
- **插件页**支持 Management Key 验证、概览（只读生效配置）、执行记录（近 5 次，含每次运行摘要）、帮助，以及手动 apply（management 路径）；**不在插件页内保存配置**。
- 自动排序遇到单个凭证的认证文件缺失或暂时不可读时，只跳过该凭证并继续处理其余凭证，不中断整轮；跳过数量与原因显示在执行记录中。
- 执行记录卡片按当前界面语言显示可读摘要（如「自动排序：Codex 尝试 0，成功 0，失败 0，跳过 1」），不再直接显示英文机器格式，原始错误保留在「详情」中；本轮无到期探测或无需写回变更时仍保留卡片并说明跳过原因，不影响手动排序。

## 工作流程

```text
加载插件
  -> 读取 plugins.configs.credential-priority 配置
  -> 通过 host.auth.list 获取 CPA 凭证列表
  -> 仅筛选受支持的提供商（大小写不敏感，识别 x-ai、XAI 等别名）；不支持的凭证不读取认证文件
  -> 按 provider_scope（all 或 antigravity|codex|xai）筛选当前支持的提供商
       - Antigravity：按所选模型组探测剩余额度
       - Codex：按账号计划与额度状态探测可用性（缺失计划类型时结合凭证配置准确解析额度窗口）
        - xAI：FetchPlan（settings / billing / JWT）识别 free/paid；auto 不再 chat 多模型探额度
             业务额度由 usage.handle 累计；30 分钟内 2 次 429 → free 软禁用；401 AuthInvalid → 硬禁用
             Free 默认不参与优先级排序（free_participates_priority 默认 false）
  -> 单个凭证认证文件缺失或暂时不可读时跳过该凭证并继续，不中断整轮
  -> 只使用本轮最新且可用的探测证据生成排序计划
  -> 无到期探测或无需写回变更时保留执行记录卡片并说明跳过原因，不影响手动排序
  -> 根据运行模式决定是否写回
       - apply：通过 host.auth.save 写回优先级与启用状态
       - preview：仅更新状态、诊断、快照与日志
  -> 在管理页面展示脱敏后的统计、审计摘要与排序结果
```

## 构建与安装

插件以 CGO 动态库形式运行，宿主会从动态库文件名去掉扩展名得到插件 ID，因此文件名必须保持为 `credential-priority.<ext>`。

```bash
go build -buildmode=c-shared -o credential-priority.so .
```

把产物放入 CPA 插件发现目录之一：

- `plugins/<GOOS>/<GOARCH>/credential-priority.<ext>`
- `plugins/<GOOS>/<GOARCH>-<variant>/credential-priority.<ext>`
- `plugins/credential-priority.<ext>`

扩展名：Linux/FreeBSD 为 `.so`，macOS 为 `.dylib`，Windows 为 `.dll`。

## 插件商店来源

如需通过 CPA 插件商店安装本插件，第三方来源必须指向 `registry.json` 的原始 JSON 文本：

```yaml
plugins:
  enabled: true
  store-sources:
    - "https://raw.githubusercontent.com/Cody292/credential-priority/main/registry.json"
```

不要使用 `https://github.com/Cody292/credential-priority/blob/main/registry.json`。该地址返回 GitHub HTML 页面，CPA 无法按插件商店 registry 解析。修改 `store-sources` 后，重启 CPA 或通过管理端重新加载配置，再刷新插件商店列表。

## 配置说明

在 CPA `config.yaml` 中启用插件系统，并在 `plugins.configs.credential-priority` 下保留插件自有配置：

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    credential-priority:
      enabled: true
      priority: 10
      auto_apply: false
      preserve_external_disabled: false
      provider_scope: "all"   # 或 "antigravity|codex|xai"
      antigravity_model_group: "gemini"
      priority_rules:
        enabled: false
        antigravity:
          start_priority: 100
          depleted_disabled: false
        codex:
          start_priority: 100
          free_depleted_priority: -1
          free_depleted_disabled: false
          paid_depleted_disabled: false
        xai:
          start_priority: 100
          free_depleted_priority: -1
          free_depleted_disabled: false
          weekly_depleted_priority: -1
          monthly_and_weekly_depleted_priority: -1
          monthly_and_weekly_depleted_disabled: false
```

字段说明：

| 字段 | 说明 |
| :--- | :--- |
| `enabled` | 单插件开关；还需要全局 `plugins.enabled: true` 且动态库注册成功。与 `priority_rules.enabled` 语义独立。 |
| `priority` | CPA 宿主加载与执行插件的顺序，数值越大优先级越高。 |
| `auto_apply` | 是否由定时器自动执行并写回排序结果，默认 `false`。 |
| `preserve_external_disabled` | 默认 `false`：仍可按规则改 `Disabled`，但恢复时仅解禁本插件拥有的禁用（`DisabledOwned`），外部写入的禁用保持不动。设为 `true` 时只写 `priority`，完全不改 `Disabled`。 |
| `provider_scope` | `all` 处理全部当前支持的提供商；也可填单个或多个提供商，多个用 `\|` 分隔，例如 `antigravity\|codex\|xai`。兼容旧配置 `selected` + `selected_providers`。 |
| `antigravity_model_group` | Antigravity 配额模型组，支持 `gemini`、`claude_gpt` 与 `gemini_4_argon`。 |
| `priority_rules.enabled` | 是否启用自定义排序规则；关闭时使用内置排序策略（默认也不因耗尽硬禁用）。与顶层 `enabled` 独立。用户的显式配置不会被默认迁移覆盖。 |
| `interval` | 自动排序/探测分批时间步长（默认 15m）。disabled 凭证分批递进也使用该间隔（不再使用固定 1h 冷冻）。 |
| `immediate_probe_limit` / `active_group_size` | 控制本轮立即探测数量与 active 分批大小；disabled 分批组大小与 active 共用 `active_group_size`。 |

> **配置要点**（用户向）：支持扁平 `priority_rules.*` 配置；打开 `priority_rules.enabled` 后各提供商 `start_priority` 与自定义规则才会按配置生效；关闭时使用内置策略，五个耗尽开关默认均为关闭/不禁用（仅降权或保持启用，显式开启才硬禁用；其他开关不清除已有用户 Disabled，xAI Free 恢复流程可解除此前禁用状态，401 凭证失效仍硬禁用）；用户的显式配置不会被默认迁移覆盖。禁用/耗尽凭证不再固定等 1 小时，节奏跟 `interval` 与分批参数走。临近额度刷新约 24 小时内且仍有额度时优先用完（Antigravity/Codex 免费以及 OAuth 付费 xAI 官方周长窗适用，xAI 免费不参与）。

### 提供商独立排序规则

Antigravity 规则

- `priority_rules.antigravity.start_priority`：可用凭证的起始优先级，默认 `100`。
- `priority_rules.antigravity.depleted_disabled`：额度为 0 时是否硬禁用，默认 `false`（关闭/不禁用）；关闭时仅降 `priority=-1`，不因本轮耗尽新增硬禁用，也不清除用户原有 `Disabled`；显式设为 `true`（开启）时才硬禁用。
- 只排序本轮成功获取到所选模型组配额的 Antigravity 凭证。
- 配额获取失败或剩余额度不可用时保留当前优先级与启用状态。

Codex 规则

- `priority_rules.codex.start_priority`：可用凭证的起始优先级，默认 `100`。
- `priority_rules.codex.free_depleted_priority`：Free 凭证额度为 0 时写入的优先级，默认 `-1`。
- `priority_rules.codex.free_depleted_disabled`：Free 凭证额度为 0 时是否禁用，默认 `false`（关闭/不禁用）；关闭时仅降优先级至 `free_depleted_priority`（`-1`），不因本轮耗尽新增硬禁用，也不清除已有用户 `Disabled`；显式设为 `true`（开启）时才禁用。
- `priority_rules.codex.paid_depleted_disabled`：Plus、Pro、Team 额度耗尽时是否禁用，默认 `false`（关闭/不禁用，保持启用）；关闭时不因耗尽禁用，也不清除已有用户 `Disabled`；显式设为 `true`（开启）时才禁用。兼容旧键 `paid_depleted_keeps_enabled`（语义取反）。

xAI 规则

**套餐识别（FetchPlan）**

- 通过 settings / billing / JWT tier 轻量分类套餐为 `free` 或 `paid`，**auto 不再**对 chat 多模型探额度。
- 无法识别（网络失败、404、无套餐字段等）时**默认 `free`**；仅在明确付费 product/tier 时标 `paid`。
- **Free 排序默认关闭**：`free_participates_priority` 默认 `false`，Free 不参与正优先级提升 / free-first / uniqueness 重排。
- 仅当显式设置 `priority_rules.xai.free_participates_priority: true` 时，可参与排序的 free 才优先于 paid（优先消耗 free）。

**free 额度与 24h 锚点（与排序开关独立）**

- 业务额度由宿主 `usage.handle` 累计，不依赖 chat 探测。
- **30 分钟内累计 2 次** 429 → `priority=-1` **软禁用**（仅降优先级）；与 free 是否参与排序无关，默认仍生效。
- `free_depleted_disabled` 默认 `false`（关闭/不禁用，软禁用仅降 priority=-1；恢复流程可解除此前禁用状态）；显式设为 `true`（开启）时才硬禁用；401 凭证失效仍会硬禁用；24h 冷却期满后按实际流程恢复调度。
- 冷却锚点：`first_success_at + 24h`（若无成功记录则用触发耗尽的失败时刻 + 24h）；到期后可恢复。

**401 AuthInvalid（硬禁用）**

- OAuth force 刷新后仍 401 / 凭证失效文案 → `priority=-1` 且 `disabled=true` 硬禁用。
- 硬禁用后需用户**重新登录**恢复；不计入 free 额度失败次数。

**配置字段**

- `priority_rules.xai.start_priority`：可用凭证的起始优先级，默认 `100`。
- `priority_rules.xai.free_depleted_priority`：免费额度耗尽（软禁用）时写入的优先级，默认 `-1`。
- `priority_rules.xai.free_depleted_disabled`：免费额度耗尽时是否硬禁用，默认 `false`（关闭/不禁用，软禁用仅降 priority=-1；恢复流程可解除此前禁用状态，401 AuthInvalid 仍会硬禁用）；显式设为 `true`（开启）时才硬禁用。
- `priority_rules.xai.free_participates_priority`：Free 是否参与正优先级排序 / free-first，默认 `false`；显式 `true` 才 opt-in。关闭时不影响 429 耗尽、冷却与 401。
- `priority_rules.xai.weekly_depleted_priority`：仅周限额耗尽时写入的优先级，默认 `-1`（不禁用）。
- `priority_rules.xai.monthly_and_weekly_depleted_priority`：周与月均耗尽时写入的优先级，默认 `-1`。
- `priority_rules.xai.monthly_and_weekly_depleted_disabled`：周与月均耗尽时是否禁用，默认 `false`（关闭/不禁用）；关闭时仅降 priority=-1，不因本轮耗尽新增硬禁用，也不清除已有用户 `Disabled`；显式设为 `true`（开启）时才禁用。兼容旧键 `monthly_depleted_disabled`。

## 管理页面与接口

插件通过 `management.register` 分别注册 **resources**（静态壳）与 **routes**（动态业务）。

### 产品边界

| 能力 | 入口 | 说明 |
| :--- | :--- | :--- |
| 自动优先级与规则配置 | CPA 插件管理可视化字段（推荐）或 `config.yaml` | `auto_apply`、`provider_scope`（all 或 a\|b\|c）、`interval`、`priority_rules.*` 等 |
| 插件资源页 | `/v0/resource/plugins/credential-priority/status` | 静态 HTML：Key 验证 + 概览/执行记录/帮助 + 手动排序 |
| 手动 apply | `/v0/management/plugins/credential-priority/run` | 需要 Management Key |
| 只读配置 | 宿主 `GET /v0/management/plugins/credential-priority/config` | 插件页只读展示，不在插件页 PATCH |

### 资源页面（静态）

- `GET /v0/resource/plugins/credential-priority/status`
  返回静态 HTML 壳。浏览器侧用 Management Key 拉取只读数据与执行记录，并调用 management 路径手动排序。**无插件页内配置保存控件。**

**CPAMP 嵌入与密钥**：页面检测到 `window.parent.__CPAMP_PLUGIN_HOST__` 时，说明运行在 CPAMP 插件宿主内，此时跳过 Management Key 输入，也不在请求里发送 `Authorization` 头（由宿主转发）。在原生 CPA 下仍需填写 Management Key，请求照常携带 `Authorization`。原生 CPA 下可用「记住密钥」把 Management Key 缓存在浏览器；认证失败会清除缓存密钥并重新弹出输入框。

### 管理 API（动态，需密钥）

插件自有路由由 `management.register` 注册，经 `/v0/management/plugins/credential-priority/...` 访问：

- `GET /v0/management/plugins/credential-priority/settings`
  返回插件当前生效的配置快照（snake_case 字段，含 `priority_rules`）。
- `GET /v0/management/plugins/credential-priority/summary`
  返回聚合后的凭据概览；宿主 `host.auth.list` 失败时仍返回 HTTP 200，并以 degraded 状态降级展示。
- `POST /v0/management/plugins/credential-priority/run?mode=apply&provider_scope=all&antigravity_model_group=gemini`
  手动触发探测、规划并写回凭证优先级。
- `POST /v0/management/plugins/credential-priority/run?mode=apply&provider=antigravity&antigravity_model_group=claude_gpt`
  只处理 Antigravity 凭证并使用 Claude/GPT 模型组。
- `POST /v0/management/plugins/credential-priority/run?mode=apply&provider=antigravity&antigravity_model_group=gemini_4_argon`
  只处理 Antigravity 凭证并使用 Gemini 4 Argon 模型组。
- `POST /v0/management/plugins/credential-priority/run?mode=apply&provider=codex`
  只处理 Codex 凭证。
- `GET /v0/management/plugins/credential-priority/diagnostics`
  导出脱敏诊断信息。
- `GET /v0/management/plugins/credential-priority/snapshot/latest`
  获取最近一次运行的脱敏决策快照。

插件页在原生 CPA 下会回退调用宿主路径读取只读数据：`GET /v0/management/plugins/credential-priority/config` 回退到宿主 `config`，凭据概览回退到宿主原生 `GET /v0/management/auth-files`。`/v0/management/auth-files` 是宿主原生接口，不是插件注册的路由，仅作回退调用。

## 许可证

本项目使用 MIT License，详见 [LICENSE](./LICENSE)。
