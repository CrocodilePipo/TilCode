# Agent Team Plan

## 架构概览

本章引入 `internal/team` 顶层包,把 ch13 SubAgent 的「子 Agent」扩展为「Team 队员」。整体分四层:

1. **数据模型层**(`team/types.go` + `team/manager.go` + `team/persistence.go`)——Team、TeammateInfo 数据结构与持久化
2. **后端层**(`team/backend/`)——`Backend` 接口与三种实现 tmux / iterm2 / inprocess,屏蔽 spawn 差异
3. **协作层**(`team/mailbox/`、`team/registry/`、`team/tasks/`)——邮箱(含文件锁)、AgentNameRegistry、共享任务列表
4. **工具与集成层**(`team/tools/` + `agent` 包扩展 + `coordinator` 包)——5 个协作工具 + `Agent` 工具的 `team_name` 分支 + Coordinator Mode

Lead 仍是 `tui.Model.MainAgent()`——本期 Lead 没有独立类型,通过 `coordinator.IsEnabled()` 在启动时收窄其工具集即可。

依赖方向(单向):
```
tui  ──→  agent  ──→  team  ──→  team/{backend,mailbox,registry,tasks,tools}
                       └──→  worktree(ch14)、task(ch13)、session(ch12)、subagent(ch13)
```
`team` 不反向依赖 `agent` 包(避免环);`agent` 通过新增的 `TeamHook` 接口注入 team 行为。

## 核心数据结构

### `team.Team`

```go
type Team struct {
    mu sync.Mutex

    Name          string         // 用户给的原始名
    SanitizedName string         // 经 sanitize 后用于路径,Team 主键
    LeadAgentID   string         // 固定 "lead"(本期 Lead = 主 Agent)
    Backend       BackendType    // 全 team 默认后端;可被 member 覆盖
    Description   string
    CreatedAt     time.Time
    Members       []*TeammateInfo

    // 派生路径(不持久化)
    ConfigDir  string
    ConfigPath string  // <ConfigDir>/config.json
    TasksPath  string  // <ConfigDir>/tasks.json
    MailboxDir string  // <ConfigDir>/mailbox/
}
```

### `team.TeammateInfo`

```go
type TeammateInfo struct {
    Name             string     `json:"name"`
    AgentID          string     `json:"agent_id"`
    AgentType        string     `json:"agent_type"`        // "" 表 Fork
    Model            string     `json:"model"`             // "" 表 inherit
    WorktreePath     string     `json:"worktree_path"`     // 绝对路径
    Branch           string     `json:"branch"`
    BackendType      BackendType `json:"backend_type"`
    PaneID           string     `json:"pane_id"`           // tmux pane id / iterm2 split id / "" for in-process
    IsActive         *bool      `json:"is_active"`         // nil/true 活跃,false 空闲;不存在视为终止
    PlanModeRequired bool       `json:"plan_mode_required"`
    SessionDir       string     `json:"session_dir"`       // 绝对路径
}
```

### `team.Manager`

```go
type Manager struct {
    mu       sync.Mutex
    teams    map[string]*Team   // 按 SanitizedName 索引
    homeDir  string
    wtMgr    *worktree.Manager
    taskMgr  *task.Manager
    registry *registry.AgentNameRegistry
}
```

### `team.BackendType`

```go
type BackendType string

const (
    BackendTmux      BackendType = "tmux"
    BackendIterm2    BackendType = "iterm2"
    BackendInProcess BackendType = "in-process"
)
```

### `team/backend.Backend`

```go
type Backend interface {
    Type() team.BackendType
    Spawn(ctx context.Context, req SpawnRequest) (paneID string, err error)
    Wake(ctx context.Context, paneID string) error
    Kill(ctx context.Context, paneID string) error
}

type SpawnRequest struct {
    TeamName         string
    MemberName       string
    AgentID          string
    WorktreePath     string
    SessionDir       string
    AgentType        string
    Model            string
    InitialPrompt    string
    PlanModeRequired bool

    // in-process 专用——同进程后端直接复用这两个对象
    SubAgent *agent.Agent
    Conv     *conversation.Conversation
    TaskMgr  *task.Manager
}
```

### `team/mailbox.Message` / `Box`

```go
type MessageType string

const (
    TypeText                MessageType = "text"
    TypeShutdownRequest     MessageType = "shutdown_request"
    TypeShutdownResponse    MessageType = "shutdown_response"
    TypePlanApprovalResponse MessageType = "plan_approval_response"
)

type Message struct {
    From      string                 `json:"from"`
    To        string                 `json:"to"`
    Type      MessageType            `json:"type"`
    Summary   string                 `json:"summary"`
    Content   string                 `json:"content"`
    Payload   map[string]interface{} `json:"payload,omitempty"`
    Timestamp int64                  `json:"timestamp"`
    Read      bool                   `json:"read"`
}

type Box struct {
    dir string // <TeamConfigDir>/mailbox/
}

func (b *Box) Write(agentID string, msg Message) error
func (b *Box) Read(agentID string) ([]Message, error)
func (b *Box) MarkRead(agentID string, indices []int) error
```

文件锁机制内置在 `Box` 内,所有公开方法都走锁。

### `team/registry.AgentNameRegistry`

```go
type AgentNameRegistry struct {
    mu     sync.Mutex
    byName map[string]string  // name → agentID
    byID   map[string]string  // agentID → name
}

func (r *AgentNameRegistry) Register(name, agentID string)
func (r *AgentNameRegistry) Unregister(name string)
func (r *AgentNameRegistry) Resolve(nameOrID string) (string, bool)
func (r *AgentNameRegistry) NameOf(agentID string) (string, bool)
```

注意:本章把 `task.Manager.byName` 替换/委托给这套 registry——`task.Manager` 改为持一个 `*AgentNameRegistry` 引用。

### `team/tasks.Store`

```go
type Status string

const (
    StatusPending    Status = "pending"
    StatusInProgress Status = "in_progress"
    StatusCompleted  Status = "completed"
    StatusBlocked    Status = "blocked"
)

type Task struct {
    ID          string   `json:"id"`
    Title       string   `json:"title"`
    Description string   `json:"description"`
    Status      Status   `json:"status"`
    Assignee    string   `json:"assignee"`
    BlockedBy   []string `json:"blocked_by"`
    Blocks      []string `json:"blocks"`
    CreatedAt   int64    `json:"created_at"`
    UpdatedAt   int64    `json:"updated_at"`
}

type Store struct {
    path string
    mu   sync.Mutex
}

func (s *Store) Create(t Task) (string, error)
func (s *Store) Get(id string) (Task, error)
func (s *Store) List(filter Filter) ([]Task, error)
func (s *Store) Update(id string, patch Patch) error
```

### `coordinator` 包

```go
package coordinator

func IsEnabled() bool
func AllowedTools() []string
func SystemPromptSuffix() string
```

仅 3 个纯函数,无状态。

## 模块设计

### `internal/team`(顶层)

**职责:** Team / TeammateInfo / Manager 数据结构与持久化,跨子包的协调入口。
**对外接口:** `NewManager(...) (*Manager, error)`、`Manager.Create/Get/Delete`、`Team.AddMember/SetMemberActive/RemoveMember`
**依赖:** `worktree`、`task`、`session`、`team/backend`、`team/mailbox`、`team/registry`、`team/tasks`

### `internal/team/backend`

**职责:** 屏蔽 tmux / iterm2 / in-process spawn 差异。
**对外接口:** `Backend` 接口、`DetectBackend() team.BackendType`、`NewBackend(t team.BackendType, deps) Backend`
**依赖:** `team`(取常量)、`agent` 与 `task`(in-process 实现用)

注意:`backend` 包反向依赖 `agent` 会成环。解决:`in-process` 实现走「接口适配」——`backend.Spawn` 接收 `SpawnRequest` 中的 `SubAgent any`(interface{}),由调用方(`team` 包)预先构造好;`backend` 包只做调度,不知道 `agent.Agent` 类型。或者把 `in-process` 实现单独提到 `team/backend/inprocess`,允许它依赖 `agent`,而 `team/backend/tmux` / `iterm2` 不依赖。

**采用方案:** 三种后端各一个子包(`tmux/` / `iterm2/` / `inprocess/`),每个独立实现 `Backend` 接口,工厂函数 `New(...)` 接收所需依赖。`inprocess` 子包依赖 `agent` 包没问题(`agent` 在更低层)。

### `internal/team/mailbox`

**职责:** 邮箱文件 + 文件锁的读写。
**对外接口:** `Box.Write/Read/MarkRead`、`Message` 类型
**依赖:** 仅 stdlib(`os`、`encoding/json`、`sync`)

### `internal/team/registry`

**职责:** Agent name ? agentID 双向映射。
**对外接口:** `Register/Unregister/Resolve/NameOf`
**依赖:** 仅 stdlib

### `internal/team/tasks`

**职责:** 共享任务列表的 CRUD + 依赖图维护。
**对外接口:** `Store.Create/Get/List/Update`、`Task`、`Filter`、`Patch` 类型
**依赖:** 仅 stdlib

### `internal/team/tools`

**职责:** 5 个协作工具实现(TaskCreate、TaskGet、TaskList、TaskUpdate、SendMessage)+ 2 个 Team 管理工具(TeamCreate、TeamDelete)。
**对外接口:** 每个工具一个构造函数 `NewXxxTool(mgr *team.Manager) tool.Tool`
**依赖:** `tool`、`team`、`team/{mailbox,registry,tasks}`

### `internal/coordinator`

**职责:** Coordinator Mode 的开关检测、工具白名单、系统提示词。
**对外接口:** `IsEnabled() bool`、`AllowedTools() []string`、`SystemPromptSuffix() string`
**依赖:** `config`(读 feature flag)

### `agent` 包扩展

- 新增 `agent.TeamHook` 接口:
  ```go
  type TeamHook interface {
      // SpawnTeammate 让 Agent 工具委托给 Team Manager 处理 team_name 分支。
      // 返回 finalText(立即返回 task_id JSON 描述)。
      SpawnTeammate(ctx context.Context, req TeamSpawnRequest) (string, error)
      // IsTeammateContext 判断 ctx 是否在某队员的执行上下文中(用于拦截嵌套 spawn)。
      IsTeammateContext(ctx context.Context) (memberName, teamName string, ok bool)
  }
  ```
- `AgentTool` 持一个 `teamHook TeamHook` 字段(可选,nil 时降级为 ch13 行为)
- `Agent.Execute` 在 `team_name != ""` 时调 `teamHook.SpawnTeammate`

### `task` 包扩展

- `task.Manager` 持一个 `*registry.AgentNameRegistry` 引用(原 `byName` 字段废弃,改委托)
- `task.Manager.SendMessage` 复用——Team 模块续派直接调它

### `tui` 包扩展

- `tui.Model` 新增字段 `teamMgr *team.Manager`
- 注入 `/team` 系列 slash 命令(`internal/command/builtin_team.go`)
- 状态栏新增 `[COORDINATOR]` 标签(若 `coordinator.IsEnabled()`)

## 模块交互

### TeamCreate 调用路径

```
LLM 调 TeamCreate(team_name="demo")
  ↓
tools.TeamCreate.Execute
  ↓
team.Manager.Create(ctx, "demo", "")
  ↓
1. sanitize("demo") → "demo"
2. detectBackend() → "tmux"
3. mkdir ~/.tilcode/teams/demo/
4. mkdir ~/.tilcode/teams/demo/mailbox/
5. 写 config.json(原子)
6. team.Members = [{Name:"lead",AgentID:"lead",IsActive:nil}]
7. teams["demo"] = team
  ↓
返回 {"team_name":"demo","backend":"tmux","config_path":"..."}
```

### Agent(team_name=...) spawn 路径

```
LLM 调 Agent(team_name="demo", subagent_type="general-purpose", name="alice", prompt="...")
  ↓
agent.AgentTool.Execute
  ↓
判断 team_name != "" → 委托给 teamHook.SpawnTeammate
  ↓
team.SpawnTeammate(req)
  ↓
1. Manager.Get("demo") 取 Team
2. 校验调用者权限(in-process 队员不许 spawn,Pane 队员可以但 team_name 屏蔽)
3. catalog.Resolve(agentType) 取 subagent.Definition
4. memberName = req.Name(或自动 alice/agent-a1b2c3)
5. wtMgr.Create(ctx, "team-demo/"+memberName, "HEAD", false) → worktree
6. 申请 sessionDir(util 函数,沿用 ch12 格式)
7. 构造 SpawnRequest
8. 若 backend=in-process:
   - 构造 subAgent(NewSessionRuntime + WithCwd + WithAllowedTools 含协作工具)
   - 构造 subConv(NewFromMessages 走 Fork 路径,或空 Conv 走定义式)
   - 注入 <team-context> reminder
   - 注入 SystemPrompt 附录(F39)
   - SpawnRequest.SubAgent / Conv / TaskMgr 填好
9. backend.Spawn(ctx, req) → paneID
10. registry.Register(memberName, agentID)
11. team.AddMember(TeammateInfo{...})
  ↓
返回 {"member_name":"alice","agent_id":"...","worktree":"...","backend":"tmux"}
```

### SendMessage 调用路径

```
LLM 调 SendMessage(to="alice", summary="hi", message="hello")
  ↓
tools.SendMessage.Execute
  ↓
1. 取调用者所属 Team(从 ctx 中 TeammateContext 取,或主 Agent 走 active team)
2. resolve to:
   - "*" → 广播
   - 否则 registry.Resolve(to) → agentID
3. 校验消息类型权限(plan_approval_response 仅 Lead,shutdown_response 仅发给 Lead)
4. 对每个目标 agentID:
   - mailbox.Write(agentID, msg)
   - 取 TeammateInfo.PaneID 与 BackendType
   - 若 Pane 后端:backend.Wake(paneID)
   - 若目标已 stop(in-process,task.Manager.Get(agentID).Status != Running):
     - 从 SessionDir 恢复 Conv
     - taskMgr.SendMessage(parentCtx, name, message) 续派
5. 返回 {"delivered_to":["agent-xxx"],"timestamp":...}
```

### 队员 Loop 内邮箱注入

```
队员的 agent.Agent.Run 每轮迭代开头(在调 LLM 前):
  ↓
读 ctx 中的 TeammateContext(包含 *Mailbox、AgentID)
  ↓
unread := mailbox.Read(agentID)
  ↓
若 len(unread) > 0:
  reminder := buildIncomingMessagesReminder(unread)
  把 reminder 加入本轮 systemReminders
  mailbox.MarkRead(agentID, indices)
```

`agent.Agent` 已有 systemReminders 注入机制(ch05 / ch07 plan reminder 走同一通道);新增一种 reminder 来源即可。

### 队员 RunToCompletion 结束的通知

```
task.Manager.runTask goroutine 结束(完成 / 失败 / 取消)
  ↓
若该 task 关联到 Team 队员(通过 registry.NameOf(agentID) 反查 name → 查 team)
  ↓
team.SetMemberActive(memberName, false)
mailbox.Write(leadAgentID, Message{type:"text", summary:"<name> idle", ...})
backend.Wake(leadPaneID)  // 若 Lead 是 Pane 后端
```

需要在 `task.Manager.runTask` 的 defer 中加 hook,或者在 `team` 包注册一个回调到 task 包(走依赖反转)。**采用方案:** 在 `task.Manager` 新增 `OnTaskDone(func(taskID string))` 回调注册接口,`team` 包初始化时注册。

### Coordinator Mode 启用路径

```
main.go 启动时,在构造主 Agent 后:
  ↓
if coordinator.IsEnabled() {
  mainAgent.SetAllowedTools(coordinator.AllowedTools())
  mainAgent.AppendSystemPrompt(coordinator.SystemPromptSuffix())
  tui.Model.coordinatorMode = true
}
```

TUI 渲染 statusbar 时检测 `coordinatorMode` 添加 `[COORDINATOR]` 标签。

## 文件组织

```
internal/team/
├── doc.go                         — 包文档
├── types.go                       — Team / TeammateInfo / BackendType 等类型
├── manager.go                     — Manager(Create/Get/Delete/AddMember/SetMemberActive/RemoveMember)
├── persistence.go                 — 原子写 config.json,sanitize 函数
├── manager_test.go
├── spawn.go                       — SpawnTeammate 主流程(被 agent.TeamHook 调用)
├── spawn_test.go
├── feature.go                     — FORK_TEAMMATE feature flag 读取
├── backend/
│   ├── doc.go
│   ├── backend.go                 — Backend 接口、SpawnRequest 类型
│   ├── detect.go                  — DetectBackend()
│   ├── detect_test.go
│   ├── tmux/
│   │   ├── tmux.go                — Tmux Backend 实现
│   │   └── tmux_test.go
│   ├── iterm2/
│   │   ├── iterm2.go              — iTerm2 Backend 实现
│   │   └── iterm2_test.go
│   └── inprocess/
│       ├── inprocess.go           — InProcess Backend 实现
│       └── inprocess_test.go
├── mailbox/
│   ├── doc.go
│   ├── mailbox.go                 — Box 类型与 Read/Write/MarkRead
│   ├── lock.go                    — 文件锁机制(抢锁、重试、stale 处理)
│   └── mailbox_test.go
├── registry/
│   ├── registry.go                — AgentNameRegistry
│   └── registry_test.go
├── tasks/
│   ├── tasks.go                   — Task / Store
│   ├── filter.go                  — Filter/Patch + is_ready 计算
│   └── tasks_test.go
└── tools/
    ├── doc.go
    ├── team_create.go             — TeamCreate 工具
    ├── team_delete.go             — TeamDelete 工具
    ├── task_create.go
    ├── task_get.go
    ├── task_list.go
    ├── task_update.go
    ├── send_message.go
    ├── teammate_filter.go         — 队员专属工具白名单(注入到 ApplyAgentToolFilter)
    └── tools_test.go

internal/coordinator/
├── coordinator.go                 — IsEnabled/AllowedTools/SystemPromptSuffix
└── coordinator_test.go

internal/agent/
├── agent_tool.go                  — 修改:增加 team_name 参数与 TeamHook 委托
├── team_hook.go                   — 新建:TeamHook 接口定义、TeammateContext key
├── reminder.go                    — 修改(若需):新增 incoming-messages reminder 注入

internal/task/
├── manager.go                     — 修改:OnTaskDone 回调注册;改用 registry.AgentNameRegistry

internal/command/
└── builtin_team.go                — 新建:/team list/info/delete/kill 4 个命令

internal/tui/
├── tui.go                         — 修改:接收 teamMgr 参数;启动时检测 coordinator.IsEnabled
└── statusbar.go(若存在)          — 修改:渲染 [COORDINATOR] 标签

internal/config/
└── config.go                      — 修改:新增 Features.CoordinatorMode 字段、FORK_TEAMMATE 字段

cmd/tilcode/
└── main.go                        — 修改:wire team.Manager,注册 7 个新工具,接入 coordinator
```

## 技术决策

| 决策点 | 选择 | 理由 |
|--------|------|------|
| Team 包归属 | `internal/team` 顶层 | 与 ch13 `subagent`、ch14 `worktree` 平级,职责清晰 |
| 后端三选一时机 | `DetectBackend` 在 `TeamCreate` 时一次性决定 | 与 README 一致:不做运行时回退,行为可预测 |
| 后端实现拆分 | 各一个子包 `tmux/iterm2/inprocess` | `inprocess` 需要依赖 `agent` 包,拆开避免污染其他 backend |
| Backend 接口 | 三方法 `Spawn/Wake/Kill` | 最小集;not Pause/Resume(本期不做) |
| Lead 表示 | 不引入独立类型,Lead = `tui.Model.MainAgent()` | 收窄改动;Coordinator Mode 在工具集层面区分 |
| 邮箱实现 | `<TeamConfigDir>/mailbox/<agentID>.json` + 同名 `.lock` | 跨进程通信现成方案;in-process 与 Pane 共用一套 |
| 锁文件参数 | `O_CREATE\|O_EXCL`,5-100ms 抖动 10 次,>10s 视 stale | README 明定;避免雪崩 |
| 任务存储 | `<TeamConfigDir>/tasks.json` 单文件 | Team 内任务量小(几十条),无需 DB;原子写 + 文件锁 |
| AgentNameRegistry 归属 | 独立 `team/registry` 包,`task.Manager` 委托 | 解耦;消除 ch13 `task.Manager.byName` 的局部状态 |
| `task.Manager` 改造 | 加 `OnTaskDone` 回调,Team 注册 | 依赖反转,避免 task 包反向依赖 team |
| Team 持久化原子性 | `<file>.tmp` + `os.Rename` | 与 ch14 worktree session、ch12 session 一致 |
| Worktree 命名 | `team-<sanitizedTeam>/<member>`(嵌套 slug,`/` → `+`) | 复用 ch14 嵌套 slug 能力;不污染顶层 worktree 命名空间 |
| Member SessionDir | 沿用 ch12 `<root>/.tilcode/sessions/<id>/` 格式 | 复用 `session.NewWriter`,无需新机制;Team 删除时一并清理 |
| Coordinator 开启检测 | `feature.Has("COORDINATOR_MODE") && envTruthy(env)` | README 明定双锁;一次决定不允许运行时改 |
| Coordinator 工具白名单 | 硬编码常量,启动时直接 `SetAllowedTools` | LLM 无法解锁,安全边界清晰 |
| Plan 审批本期形态 | 文本 Plan + Lead 用 `plan_approval_response` 回复 | 不强制结构化 Plan 类型,降低实现成本 |
| Fork 队员 | 受 `FORK_TEAMMATE` flag 控制,默认关 | README 明定;避免默认带满上下文 |
| 收敛 merge | 不提供专用工具,Lead 用 Bash 自主跑 git | README 明定;LLM 解冲突 = 语义理解,这是 LLM 优势 |
| `Agent` 工具的 `team_name` 在 in-process 队员处可见性 | 参数对模型可见,但调用时拦截返回 error | 与其在 schema 层动态裁剪不如统一 schema + 运行时校验,缓存友好 |
| 队员 Loop 邮箱注入 | 复用 `agent.Agent` 既有 systemReminders 通道,新增一种 reminder 来源 | 不改 Loop 主流程,改动最小 |
| TUI Coordinator 标签 | 状态栏静态渲染 | 视觉提示,运行时不可改 |
| 多 Team 并存 | `Manager.teams` map 支持,但 spawn 时按 `team_name` 显式选 | 灵活;典型场景同一时刻一个活跃 Team |
| Team 删除时 Worktree 处理 | 调 `wtMgr.Remove(name, DiscardChanges:true)`,失败只警告 | 与 ch14 退出语义一致;`force=true` 才放行,无 force 时有活跃成员就拒删,有变更也保留(自动 cleanup 已处理) |
| 错误命名 | 自定义错误变量 `ErrTeamHasActiveMembers` / `ErrInProcessTeammateNoSpawn` 等 | 调用方可 `errors.Is` 判别 |
