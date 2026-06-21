# Worktree 隔离 Plan

## 架构概览

新建 `internal/worktree` 包,集中放 Manager、Worktree、WorktreeSession、Slug 校验、创建后设置、自动清理、过期清理。其余包按以下方式接入:

- **`internal/tool`**:新增 `ctx.go`(WithCwd / CwdFromCtx / ResolvePath);改造 6 个核心工具用 ResolvePath
- **`internal/subagent`**:`Definition` 加 `Isolation` 字段,`parser.go` 解析 `isolation:` frontmatter
- **`internal/agent`**:`AgentTool.Execute` 加 `executeWithWorktree` 分支,启动时通过 ctx 注入 cwd
- **`internal/command`**:新增 `builtin_worktree.go`,提供 `/worktree` 一级命令与子命令(create/list/enter/exit/remove)
- **`internal/tui`**:在 model 字段加 `worktreeMgr *worktree.Manager`、`activeCwd string`;主 Agent 每次 `Run` 前用 `tool.WithCwd(ctx, activeCwd)` 注入 ctx
- **`cmd/tilcode/main.go`**:`NewManager(root)` 落在 `subagentCatalog := subagent.LoadCatalog(root)` 之后;失败降级为 nil(可选);把 Manager 传给 `tui.New` 和 `agent.NewAgentTool`
- **`.gitignore`**:追加 `.tilcode/worktrees/` 与 `.tilcode/worktree_session.json`

## 核心数据结构

### worktree.Worktree

```go
type Worktree struct {
    Name       string    // 原始 slug(可能含 /)
    Path       string    // 绝对路径
    Branch     string    // worktree-<flatSlug>
    BasedOn    string    // 创建时的 base 引用(HEAD / SHA)
    HeadCommit string    // 创建时的 commit SHA
    Created    time.Time
    Manual     bool      // true=用户手动创建(/worktree create 路径)
}
```

### worktree.WorktreeSession

```go
type WorktreeSession struct {
    OriginalCwd        string `json:"original_cwd"`
    WorktreePath       string `json:"worktree_path"`
    WorktreeName       string `json:"worktree_name"`
    OriginalBranch     string `json:"original_branch"`
    OriginalHeadCommit string `json:"original_head_commit"`
    SessionID          string `json:"session_id"`
    HookBased          bool   `json:"hook_based"`
}
```

### worktree.Manager

```go
type Manager struct {
    repoRoot       string
    worktreeDir    string
    sessionFile    string
    symlinkDirs    []string  // 默认 [node_modules, .venv, vendor]
    mu             sync.Mutex
    active         map[string]*Worktree
    currentSession *WorktreeSession
}

func NewManager(repoRoot string) (*Manager, error)
func (m *Manager) Create(ctx context.Context, name, baseRef string, manual bool) (*Worktree, error)
func (m *Manager) Enter(ctx context.Context, name string) (*WorktreeSession, error)
func (m *Manager) Exit(ctx context.Context, name string, action ExitAction, opts ExitOptions) (*ExitReport, error)
func (m *Manager) Remove(ctx context.Context, name string, opts ExitOptions) error
func (m *Manager) AutoCleanup(ctx context.Context, name string) (*AutoCleanupReport, error)
func (m *Manager) SweepStale(ctx context.Context, cutoff time.Time) []string
func (m *Manager) List() []*Worktree
func (m *Manager) Get(name string) (*Worktree, bool)
func (m *Manager) CurrentSession() *WorktreeSession
```

### worktree 辅助类型

```go
type ExitAction string
const (
    ExitKeep   ExitAction = "keep"
    ExitRemove ExitAction = "remove"
)

type ExitOptions struct{ DiscardChanges bool }
type ExitReport struct{ Removed bool; Path, Branch string }
type AutoCleanupReport struct{ Kept bool; Path, Branch string }

var ErrWorktreeHasChanges = errors.New("worktree has uncommitted changes or new commits")
```

### tool ctx 帮助函数

```go
// internal/tool/ctx.go
type ctxKey int
const ctxKeyCwd ctxKey = 1

func WithCwd(ctx context.Context, dir string) context.Context
func CwdFromCtx(ctx context.Context) (string, bool)
func ResolvePath(ctx context.Context, p string) string  // 绝对返回自身,相对拼 cwd
```

### subagent.Definition 扩展

```go
type Definition struct {
    // ... 既有字段 ...
    Isolation string  // "" 或 "worktree"
}
```

## 模块设计

### `internal/worktree`(新包)

**职责:** Worktree 完整生命周期管理 + Slug 校验 + 后台清理。
**对外接口:** Manager (含上面所列方法) + ValidateSlug + ErrWorktreeHasChanges 等导出常量/类型。
**依赖:** 标准库 + `os/exec` 调 git。
**关键内部函数:**
- `validateSlug(name) error`
- `flatSlug(name) string` (`/` → `+`)
- `performPostCreationSetup(repoRoot, wtPath, symlinkDirs []string)`
- `hasWorktreeChanges(wtPath, baseCommit string) bool` (fail-closed)
- `resolveHeadShaFromFS(wtPath string) (string, error)` (快速恢复)
- `readWorktreeInclude(repoRoot string) []string`
- `listIgnoredFiles(repoRoot string) ([]string, error)`
- `gitCmd(workDir string, args ...string) *exec.Cmd` (统一 env: `GIT_TERMINAL_PROMPT=0`, `GIT_ASKPASS=""`,stdin 关闭)
- `randomAgentName() string` (用于 SubAgent 临时 worktree 名)

**文件:**
- `manager.go` — Manager 类型 + 主要方法骨架
- `create.go` — Create + 快速恢复 + 创建后设置
- `lifecycle.go` — Enter / Exit / Remove / AutoCleanup
- `sweep.go` — SweepStale
- `slug.go` — ValidateSlug + flatSlug
- `session.go` — WorktreeSession + 持久化(JSON 原子写)
- `git.go` — gitCmd helper、resolveHeadShaFromFS、hasWorktreeChanges
- `*_test.go` — 单元测试

### `internal/tool` 改造

**职责:** 增加 ctx cwd 传递机制,改造 6 个工具用 ResolvePath / cmd.Dir。
**对外接口:** WithCwd / CwdFromCtx / ResolvePath(新增);6 个工具 Execute 行为变更但 schema 不变。
**依赖:** 无新增。

**文件改动:**
- `ctx.go` — 新增
- `read_file.go` / `write_file.go` / `edit_file.go` — `os.Stat`/`os.ReadFile`/`os.WriteFile` 前用 `ResolvePath(ctx, a.Path)`
- `glob.go` — root 解析改 `ResolvePath`
- `grep.go` — 同 glob
- `bash.go` — `cmd.Dir = ResolvePath(ctx, "")` (即 cwd 本身,空字符串绝对路径化)

### `internal/subagent` 改造

**职责:** Definition 加 Isolation 字段;parser 解析。
**改动:**
- `parser.go` — `agentFM` 加 `Isolation string \`yaml:"isolation,omitempty"\`` 字段,合法值 `""` / `"worktree"`,其他值 stderr 警告回落空
- `definition.go` — `Definition` 加 `Isolation string`

### `internal/agent` 改造

**职责:** AgentTool 增加 worktree 分支,接受 Manager。
**改动:**
- `agent_tool.go`:
  - `AgentTool` 加字段 `wtMgr WorktreeManager`(新接口)
  - `NewAgentTool(..., wtMgr WorktreeManager, ...)`(签名末尾追加)
  - `Execute` 内 def.Isolation=="worktree" 时走 `t.executeWithWorktree(...)`
- 新增 `agent_worktree.go`:
  - 接口 `WorktreeManager`(避免 agent → worktree 反向耦合时的导入循环——实际 worktree 包不依赖 agent,可直接导入,这里用接口仅是为了测试 stub)
  - `executeWithWorktree(ctx, def, subAgent, subConv, prompt) (string, error)`
  - `buildWorktreeNotice(parentCwd, wtPath) string`
  - `randomAgentName() string`(走 worktree.RandomAgentName)

### `internal/command` 新增

**职责:** `/worktree` 一级命令 + 子命令解析。
**改动:**
- `builtins.go` 增加 `reg.Register(&Command{ Name:"worktree", ... })`
- 新增 `builtin_worktree.go`(handler 内自己 split 子命令 + 参数)
- `ui.go` 加 UI 接口方法 `WorktreeManager() WorktreeAccessor`(返回一个轻量接口,屏蔽 worktree 包反向依赖)

**UI 接口扩展:**

```go
// command/ui.go
type WorktreeAccessor interface {
    Create(ctx context.Context, name string) (path, branch string, err error)
    List() []WorktreeSummary
    Enter(ctx context.Context, name string) error
    Exit(ctx context.Context, action string, discard bool) (removed bool, err error)
    Remove(ctx context.Context, name string, discard bool) error
}

type WorktreeSummary struct{ Name, Path, Branch string; Active, Manual bool }

type UI interface {
    // ... 既有方法 ...
    WorktreeAccessor() WorktreeAccessor
}
```

### `internal/tui` 改造

**职责:** 持有 Manager 引用,把 activeCwd 注入主 Agent ctx。
**改动:**
- `tui.go` `Model` 字段加 `worktreeMgr *worktree.Manager`、`activeCwd string`(空表示进程 cwd)
- `tui.New` 接收 `WorktreeMgr *worktree.Manager`(TUIParams 加字段)
- 在 model 的 Run 方法(主 Agent Run 入口)前注入 `ctx = tool.WithCwd(ctx, m.effectiveCwd())`,其中 `effectiveCwd()` 返回 `activeCwd` 或 `os.Getwd()`
- 实现 `WorktreeAccessor()` 接口方法,返回一个适配 worktree.Manager 的实例
- 启动时(`tui.New` 内)若 Manager 的 `CurrentSession()` 非 nil,把 `m.activeCwd = session.WorktreePath`

### `cmd/tilcode/main.go` 改造

```go
// 紧跟 subagentCatalog := subagent.LoadCatalog(root) 之后
worktreeMgr, werr := worktree.NewManager(root)
if werr != nil {
    fmt.Fprintln(os.Stderr, "Worktree 管理器降级:", werr)
    // worktreeMgr=nil,后续 AgentTool / TUI 容忍 nil
} else {
    go worktreeMgr.SweepStale(context.Background(), time.Now().Add(-24*time.Hour))
}
agentTool := agent.NewAgentTool(subagentCatalog, taskMgr, nil, cfg.EffectiveEnableSubAgentBackground(), worktreeMgr)

m, err := tui.New(..., tui.TUIParams{
    // ... 既有字段 ...
    WorktreeMgr: worktreeMgr,
})
```

## 模块交互

**SubAgent + Worktree 启动链路:**

```
主 Agent 调 Agent 工具
  ↓
AgentTool.Execute
  ↓
def.Isolation == "worktree"?
  ↓ yes
executeWithWorktree:
  1. name = "agent-a" + randomHex(7)
  2. wt, _ = worktreeMgr.Create(ctx, name, "HEAD", manual=false)
  3. notice = buildWorktreeNotice(parentCwd, wt.Path)
  4. taskText = notice + "\n\n" + prompt
  5. ctx = tool.WithCwd(ctx, wt.Path)
  6. finalText, _ = subAgent.RunToCompletion(ctx, subConv, taskText, events)
  7. report = worktreeMgr.AutoCleanup(ctx, name)
  8. if report.Kept: finalText += "\n[Worktree 保留: " + report.Path + "]"
  9. return finalText
```

**工具调用的 cwd 解析链路:**

```
模型调 read_file(path="server.py")
  ↓
agent.execute → registry.Execute(ctx, "read_file", args)
  ↓
readFileTool.Execute(ctx, args)
  ↓
abs = tool.ResolvePath(ctx, "server.py")
  ↓
ctx 有 cwd → abs = cwd + "/server.py"
ctx 无 cwd → abs = 进程 cwd + "/server.py"
  ↓
os.ReadFile(abs)
```

**TUI 主 Agent Run 入口:**

```
TUI.runOnce(ctx):
  if m.activeCwd != "":
      ctx = tool.WithCwd(ctx, m.activeCwd)
  events = m.agent.Run(ctx, conv, mode)
```

## 文件组织

```
internal/worktree/                   — 新包
├── manager.go                       — Manager 类型 + 构造
├── create.go                        — Create + 快速恢复 + post-creation setup
├── lifecycle.go                     — Enter / Exit / Remove / AutoCleanup
├── sweep.go                         — SweepStale
├── slug.go                          — ValidateSlug + flatSlug
├── session.go                       — WorktreeSession + JSON 持久化
├── git.go                           — gitCmd / hasWorktreeChanges / resolveHeadShaFromFS
├── slug_test.go
├── manager_test.go
├── create_test.go
├── lifecycle_test.go
├── sweep_test.go
└── git_test.go

internal/tool/
├── ctx.go                           — 新增 WithCwd/CwdFromCtx/ResolvePath
├── bash.go                          — 改造:cmd.Dir = ResolvePath(ctx, "")
├── read_file.go                     — 改造:用 ResolvePath
├── write_file.go                    — 改造:用 ResolvePath
├── edit_file.go                     — 改造:用 ResolvePath
├── glob.go                          — 改造:用 ResolvePath
├── grep.go                          — 改造:用 ResolvePath
└── ctx_test.go                      — 单测

internal/subagent/
├── definition.go                    — 加 Isolation 字段
├── parser.go                        — 解析 isolation:
└── parser_test.go                   — 新增测试

internal/agent/
├── agent_tool.go                    — Execute 加 isolation 分支
├── agent_worktree.go                — 新增:executeWithWorktree + WorktreeManager interface + notice
└── agent_worktree_test.go

internal/command/
├── builtin_worktree.go              — 新增:/worktree handler
├── builtins.go                      — 增加 reg.Register
└── ui.go                            — 加 WorktreeAccessor 接口

internal/tui/
├── tui.go                           — 加 worktreeMgr / activeCwd / cwd 注入
└── worktree_adapter.go              — 实现 WorktreeAccessor(适配 worktree.Manager)

cmd/tilcode/main.go                  — 接入

.gitignore                           — 追加两行
```

## 技术决策

| 决策点 | 选择 | 理由 |
|--------|------|------|
| cwd 传递方式 | ctx WithValue | 已有 ctxKeyConv/ctxKeySubAgentDepth 范式,Tool 接口签名不变,prompt cache 不抖动 |
| Worktree 目录位置 | `.tilcode/worktrees/<flatSlug>/` | README 既定方案;仓库内 + .gitignore 不追踪 |
| 嵌套 slug `/` 处理 | 替换为 `+`(flatSlug)做文件系统/分支名 | Git 分支的 `/` 是命名空间分隔符,会导致 `worktree-team/alice` 与 `worktree-team` 的 D/F 冲突 |
| Manager 构造失败处理 | 返回 error,tilcode 降级 worktreeMgr=nil | 不阻塞 tilcode 启动;后续 isolation:worktree 调用回错误信息 |
| 快速恢复 | 纯 fs read,不调 git | README 说明大仓库 git fetch 6-8s,fs read 3ms;场景:同一 SubAgent 反复进同 worktree |
| 创建后设置失败处理 | 仅 stderr 警告 | 都是 best-effort,失败 ≠ 不可用 |
| `-B` vs `-b` | `-B`(重置) | 上次残留的孤儿分支不会让 Create 失败 |
| sleep 100ms 在 remove | 保留 | README 指出 git lockfile 竞态;100ms 是经验值 |
| os.Chdir 使用场景 | 仅 Manager.Exit 兜底一次 | 其他全部 explicit cwd;避免进程级 cwd 成为同步点 |
| 后台清理触发时机 | tilcode 启动时跑一次,异步 | 不阻塞主流程;ch11 已有 session.CleanExpired 同样做法 |
| `.worktreeinclude` 缺失行为 | 跳过 D 步骤,不报错 | 大多数项目没这文件 |
| `subagent.Isolation` 默认值 | `""`(无隔离) | 不破坏 ch13 既有定义文件 |
| 临时 worktree 命名 | `agent-a<7hex>` | README 既定;SweepStale 正则匹配 |
| Manager 用 mutex 而非 RWMutex | 操作粒度大、争用低,简单 mutex 足够 | 避免读写锁的额外复杂度 |
| `WorktreeAccessor` 接口在 command 包 | 隔离 worktree 包反向依赖 | command 包不应该导入 worktree(已经导入 permission + llm,加 worktree 是技术债) |
| TUI activeCwd 字段 | 字符串,空 = 进程 cwd | 既有 `m.cwd` 已是字符串字段,与之并存避免改 schema |
| `--resume` 与 worktree session | NewManager 内统一处理 | 启动时自动读 session,session 失效自动清空 |
| Linux/macOS 跨平台 | symlink 用 os.Symlink | os.Symlink 跨 POSIX 平台一致;Windows 失败时 best-effort 跳过 |


