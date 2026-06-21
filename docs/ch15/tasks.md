# Agent Team Tasks

## 文件清单

| 操作 | 文件 | 职责 |
|------|------|------|
| 新建 | `internal/team/doc.go` | 包文档 |
| 新建 | `internal/team/types.go` | Team / TeammateInfo / BackendType 等类型 |
| 新建 | `internal/team/persistence.go` | sanitize、原子写 |
| 新建 | `internal/team/manager.go` | Manager.Create/Get/Delete/AddMember/SetMemberActive/RemoveMember |
| 新建 | `internal/team/manager_test.go` | Manager 单测 |
| 新建 | `internal/team/spawn.go` | SpawnTeammate 主流程 |
| 新建 | `internal/team/spawn_test.go` | spawn 单测(in-process 路径) |
| 新建 | `internal/team/feature.go` | FORK_TEAMMATE flag 读取 |
| 新建 | `internal/team/mailbox/mailbox.go` | Box.Read/Write/MarkRead + Message 类型 |
| 新建 | `internal/team/mailbox/lock.go` | 文件锁机制 |
| 新建 | `internal/team/mailbox/mailbox_test.go` | 并发与 stale 锁测试 |
| 新建 | `internal/team/registry/registry.go` | AgentNameRegistry |
| 新建 | `internal/team/registry/registry_test.go` | 注册/解析/反查测试 |
| 新建 | `internal/team/tasks/tasks.go` | Task / Store / Filter / Patch |
| 新建 | `internal/team/tasks/tasks_test.go` | CRUD + 依赖关系测试 |
| 新建 | `internal/team/backend/backend.go` | Backend 接口 + SpawnRequest 类型 |
| 新建 | `internal/team/backend/detect.go` | DetectBackend |
| 新建 | `internal/team/backend/detect_test.go` | 检测逻辑测试 |
| 新建 | `internal/team/backend/tmux/tmux.go` | Tmux Backend |
| 新建 | `internal/team/backend/tmux/tmux_test.go` | tmux 命令构造测试 |
| 新建 | `internal/team/backend/iterm2/iterm2.go` | iTerm2 Backend |
| 新建 | `internal/team/backend/iterm2/iterm2_test.go` | iterm2 命令构造测试 |
| 新建 | `internal/team/backend/inprocess/inprocess.go` | InProcess Backend |
| 新建 | `internal/team/backend/inprocess/inprocess_test.go` | in-process spawn 集成测试 |
| 新建 | `internal/team/tools/team_create.go` | TeamCreate 工具 |
| 新建 | `internal/team/tools/team_delete.go` | TeamDelete 工具 |
| 新建 | `internal/team/tools/task_create.go` | TaskCreate 工具 |
| 新建 | `internal/team/tools/task_get.go` | TaskGet 工具 |
| 新建 | `internal/team/tools/task_list.go` | TaskList 工具 |
| 新建 | `internal/team/tools/task_update.go` | TaskUpdate 工具 |
| 新建 | `internal/team/tools/send_message.go` | SendMessage 工具 |
| 新建 | `internal/team/tools/teammate_filter.go` | 队员专属工具白名单 |
| 新建 | `internal/team/tools/tools_test.go` | 工具单测 |
| 新建 | `internal/coordinator/coordinator.go` | IsEnabled/AllowedTools/SystemPromptSuffix |
| 新建 | `internal/coordinator/coordinator_test.go` | 双锁测试 |
| 新建 | `internal/agent/team_hook.go` | TeamHook 接口 + TeammateContext key |
| 修改 | `internal/agent/agent_tool.go` | 增加 team_name 参数 + TeamHook 委托 + WithTeamHook 构造选项 |
| 修改 | `internal/agent/run_to_completion.go` 或 `agent.go` | Loop 头部注入 incoming-messages reminder |
| 修改 | `internal/task/manager.go` | 加 OnTaskDone 回调;改用 registry.AgentNameRegistry |
| 修改 | `internal/tool/filter.go` | 新增 TEAMMATE_ALLOWED_TOOLS,扩展 FilterParams 加 Teammate bool |
| 新建 | `internal/command/builtin_team.go` | /team list/info/delete/kill 4 个命令 |
| 修改 | `internal/tui/tui.go` 与相关文件 | 接收 teamMgr、coordinator 标签 |
| 修改 | `internal/config/config.go` | Features 字段新增 CoordinatorMode 与 ForkTeammate |
| 修改 | `cmd/tilcode/main.go` | wire team.Manager / coordinator,注册 7 个工具 |
| 修改 | `.tilcode/config.yaml` 示例 | 加示例 features 段(可选,不强制) |

## T1: 基础类型 — `internal/team/types.go`

**文件:** `internal/team/types.go`
**依赖:** 无
**步骤:**
1. 定义 `package team`
2. 定义 `BackendType` 字符串类型与常量 `BackendTmux` / `BackendIterm2` / `BackendInProcess`
3. 定义 `Team` 结构体(F1):字段含 `mu sync.Mutex`、Name、SanitizedName、LeadAgentID、Backend、Description、CreatedAt、Members、派生路径字段(ConfigDir/ConfigPath/TasksPath/MailboxDir,有 json:"-")
4. 定义 `TeammateInfo` 结构体(F2),字段带 json tag
5. 定义包级错误变量 `ErrTeamNotFound` / `ErrTeamHasActiveMembers` / `ErrMemberExists` / `ErrMemberNotFound` / `ErrInProcessTeammateNoSpawn`

**验证:** `go build ./internal/team/...` 编译通过

## T2: sanitize 与原子写 — `internal/team/persistence.go`

**文件:** `internal/team/persistence.go`
**依赖:** T1
**步骤:**
1. 实现 `Sanitize(name string) string`——只保留 `[a-zA-Z0-9._-]`,其他字符替换为 `-`,首尾去 `-`,空字符串返回 `""`
2. 实现 `atomicWriteJSON(path string, v any) error`——`marshalIndent` → 写 `<path>.tmp` → `os.Rename`
3. 实现 `readJSON(path string, v any) error`——`os.ReadFile` + `json.Unmarshal`,文件不存在返回 `os.IsNotExist` 兼容的 error

**验证:** 写一个简单 sanitize 测试断言 `Sanitize("foo bar/baz")=="foo-bar-baz"`

## T3: Manager 与持久化 — `internal/team/manager.go`

**文件:** `internal/team/manager.go`
**依赖:** T1, T2
**步骤:**
1. 定义 `Manager` 结构体(F3)
2. 实现 `NewManager(homeDir, projectRoot string, wtMgr *worktree.Manager, taskMgr *task.Manager, reg *registry.AgentNameRegistry) (*Manager, error)`(F4)
   - 创建 `<homeDir>/.tilcode/teams/` 目录
   - 扫描子目录,逐个读 `config.json`(失败 stderr 警告并跳过)
   - 反序列化后填充派生路径字段
3. 实现 `Manager.Get(name string) (*Team, bool)`
4. 实现 `Manager.List() []*Team`(按创建时间排序)
5. 实现 `Manager.Create(ctx, name, description string) (*Team, error)`(F5)
   - sanitize + 同名冲突 `-2`/`-3` 后缀
   - 取 `DetectBackend()`(暂时硬编码 `BackendInProcess`,后面 T11 接 detect)
   - 创建 ConfigDir、MailboxDir
   - 注册 Lead 成员
   - atomicWriteJSON
6. 实现 `Manager.Delete(ctx, name string, force bool) error`(F7 + F66):
   - 持锁、找到 Team、(force=false 时)校验全员 IsActive=false
   - 对每个非 lead 成员:用 `SpawnDeps.BackendNew(mem.BackendType)` 解析后端,调 `Backend.Kill(ctx, mem.PaneID, mem.AgentID)` 杀 pane(tmux/iterm2)或 cancel goroutine(in-process)
   - 调 `cleanupMemberResources` 删 session 目录与 worktree(best-effort)
   - `os.RemoveAll(team.ConfigDir)` 删整个 Team 目录
   - 从 in-memory map 移除
   - 没注入 SpawnDeps 的测试场景跳过 Kill,fallback 只清磁盘资源

**验证:** 写单测覆盖 Create/Get/Delete 基本流程;`go test ./internal/team/...` 通过;tmux 实跑后 `/team delete --force` 看 pane 真的被杀(`tmux list-panes` 只剩 Lead)

## T3b: Team.Manager 跨进程并发兜底 — 继续 `internal/team/manager.go` + `internal/team/persistence.go`

**文件:** `internal/team/manager.go`(为 AddMember / SetMemberActive 加 reload-before-modify)、`internal/team/persistence.go`(增加 `reloadFromDiskLocked`)
**依赖:** T3
**步骤:**
1. `persistence.go` 增 `(t *Team) reloadFromDiskLocked()`——调用方持锁;从 `t.ConfigPath` readJSON,把 `Members` 字段覆盖到 in-memory(失败静默回退到内存现状)
2. `Team.AddMember` 与 `Team.SetMemberActive`(以及任何会修改 Members 后 save 的方法)在加锁后**先**调 `reloadFromDiskLocked()` 再操作内存 + save
3. 不是为了多线程并发——in-process 早就有 mu 保护;**是为了跨进程**:Pane 后端的 Lead 与子进程是两个独立进程,各持一份内存中的 Team。如果不 reload,会出现"子进程读 config 时 Lead 的 AddMember 还没写入,子进程修改自己内存 Team 没看见自己,SetMemberActive 静默 no-op"的丢更新

**验证:** 单测构造时序:t1 = readJSON 得到无 alice 的 Team A;t2 在 disk 上写带 alice 的 Team B;t3 调 t.SetMemberActive("alice", false) 应该成功(走 reload 路径)而非静默 no-op

## T4: Team 成员操作 — 继续 `internal/team/manager.go`

**文件:** `internal/team/manager.go`(同 T3)
**依赖:** T3
**步骤:**
1. 实现 `Team.AddMember(info *TeammateInfo) error`(F8)——加锁后**先 reloadFromDiskLocked**(见 T3b),检查重名;加入 Members;持久化
2. 实现 `Team.SetMemberActive(name string, active bool) error`(F9)——加锁后**先 reloadFromDiskLocked**;遍历 Members 找到 name 改 IsActive 字段;持久化
3. 实现 `Team.RemoveMember(name string) error`(F10)
4. 实现 `Team.MemberByName(name string) (*TeammateInfo, bool)` / `Team.MemberByAgentID(id string) (*TeammateInfo, bool)` 工具方法

**验证:** 单测覆盖 Add → SetActive → Remove 三步流程,读回 config.json 校验字段

## T5: mailbox 文件锁 — `internal/team/mailbox/lock.go`

**文件:** `internal/team/mailbox/lock.go`
**依赖:** 无
**步骤:**
1. 定义 `package mailbox`
2. 实现 `acquireLock(lockPath string) (release func(), err error)`——
   - 循环 10 次:`os.OpenFile(lockPath, O_CREATE|O_EXCL|O_WRONLY, 0644)` 抢锁
   - 失败时 `os.Stat(lockPath)`,若 `Now() - ModTime > 10*time.Second` 则 `os.Remove` 后立即重试一次
   - 失败时 sleep 5-100ms 随机抖动后继续
   - release 函数:`os.Remove(lockPath)`
3. 内部常量 `lockMaxRetries = 10` / `lockStaleAfter = 10*time.Second` / `lockBackoffMin = 5*time.Millisecond` / `lockBackoffMax = 100*time.Millisecond`

**验证:** 单测 `TestAcquireLockSerial`(两次抢锁,中间 release)、`TestAcquireLockStale`(故意创建 11 秒前的锁,断言能拿到)

## T6: mailbox Message 与 Box — `internal/team/mailbox/mailbox.go`

**文件:** `internal/team/mailbox/mailbox.go`
**依赖:** T5
**步骤:**
1. 定义 `MessageType` 与 4 个常量(F32)
2. 定义 `Message` 结构体(F32),字段带 json tag
3. 定义 `Box` 结构体,字段 `dir string`
4. 实现 `New(dir string) (*Box, error)`——`MkdirAll`
5. 实现 `Box.Write(agentID string, msg Message) error`(F33)
   - lockPath = `<dir>/<agentID>.lock`
   - acquireLock
   - 读 `<dir>/<agentID>.json`(不存在视为 `{"messages":[]}`)
   - 追加 msg(若 Timestamp=0 设为 now)
   - atomic write
6. 实现 `Box.Read(agentID string) ([]Message, error)`
7. 实现 `Box.ReadUnread(agentID string) ([]int, []Message, error)`——返回 unread 消息的 indices 与消息本身
8. 实现 `Box.MarkRead(agentID string, indices []int) error`——按 indices 把对应消息 Read=true

**验证:** 单测覆盖 Write/Read/MarkRead;并发测试 10 个 goroutine 写同一 agentID,断言读回 10 条无丢失

## T7: AgentNameRegistry — `internal/team/registry/registry.go`

**文件:** `internal/team/registry/registry.go`
**依赖:** 无
**步骤:**
1. 定义 `package registry`
2. 定义 `AgentNameRegistry` 结构体
3. 实现 `New() *AgentNameRegistry`
4. 实现 `Register(name, agentID string)`——若 name 已存在覆盖(取出旧 agentID,从 byID 删旧映射);若 agentID 已有其他 name,先反向 unregister
5. 实现 `Unregister(name string)`
6. 实现 `UnregisterByAgentID(agentID string)`
7. 实现 `Resolve(nameOrID string) (agentID string, ok bool)`——先按 name 查,再按 agentID 反向查
8. 实现 `NameOf(agentID string) (string, bool)`
9. 实现 `List() map[string]string`

**验证:** 单测覆盖 Register/Unregister/Resolve/NameOf;包括「同名覆盖」和「不同名指向同一 agentID」边界

## T8: tasks Store — `internal/team/tasks/tasks.go`

**文件:** `internal/team/tasks/tasks.go`
**依赖:** T5(用 mailbox 的 lock)
**步骤:**
1. 定义 `package tasks`
2. 定义 `Status` / `Task` / `Filter` / `Patch` 类型(F30)
3. 定义 `Store` 结构体,字段 `path string`, `mu sync.Mutex`
4. 实现 `New(path string) *Store`
5. 实现 `Store.Create(t Task) (string, error)`——生成 `task_<6位 hex>` ID;read-modify-write `tasks.json`(用 lock 文件,路径 `<path>.lock`,复用 mailbox.acquireLock——把 acquireLock 提到 `team/internal/filelock` 共用包,或直接在 tasks 包内复制小段实现)
6. 实现 `Store.Get(id string) (Task, error)`
7. 实现 `Store.List(f Filter) ([]Task, error)`——按 `status` 过滤,返回时附加 `is_ready` 字段(检查 BlockedBy 中所有任务是否 completed);为简化可在 List 输出时计算 ready 标记,不存盘
8. 实现 `Store.Update(id string, p Patch) error`——支持 title/description/status/assignee/addBlocks/addBlockedBy/removeBlocks/removeBlockedBy 字段
9. `addBlockedBy=[X]` 同时给 X 任务 `Blocks` 加上当前任务 id(双向维护)

**注意:** 为减小循环依赖,把 `acquireLock` 提到独立 `internal/team/filelock` 包,mailbox 与 tasks 共用。

**验证:** 单测覆盖 Create/Get/Update;特别测 addBlockedBy 的双向更新

## T9: 共用 filelock 包(从 mailbox 抽出)

**文件:** `internal/team/filelock/filelock.go`(把 T5 实现迁过来)
**依赖:** 无
**步骤:**
1. 把 T5 的 `acquireLock` 实现迁到 `package filelock`,改名 `Acquire(lockPath string) (release func(), err error)`
2. 在 mailbox/lock.go 改为 import filelock 包,删除本地实现
3. 在 tasks 包里也 import filelock

**验证:** `go test ./internal/team/...` 全过

## T10: backend 接口 — `internal/team/backend/backend.go`

**文件:** `internal/team/backend/backend.go`
**依赖:** T1
**步骤:**
1. 定义 `package backend`
2. 定义 `SpawnRequest` 结构体(F13)——其中 `SubAgent` / `Conv` / `TaskMgr` 字段类型为 `any`,避免 backend 反向依赖 agent 包
3. 定义 `Backend` 接口(F12)
4. 定义 `New(t team.BackendType, deps Dependencies) (Backend, error)` 工厂——按类型分发(暂时只占位,具体实现在 T12-T14)

**验证:** `go build` 通过

## T11: DetectBackend — `internal/team/backend/detect.go`

**文件:** `internal/team/backend/detect.go`
**依赖:** T10
**步骤:**
1. 实现 `Detect() team.BackendType`(F14):
   - `os.Getenv("TMUX") != ""` → tmux
   - `os.Getenv("TERM_PROGRAM") == "iTerm.app"` 且 `exec.LookPath("it2") == nil` → iterm2
   - `exec.LookPath("tmux") == nil` → tmux
   - 否则 in-process

**验证:** 写 test 用 `t.Setenv` 控制环境变量,断言不同组合的返回值;PATH 检测难单测,跳过或用接口注入 lookPath

## T12: tmux backend — `internal/team/backend/tmux/tmux.go`

**文件:** `internal/team/backend/tmux/tmux.go`
**依赖:** T10
**步骤:**
1. 定义 `Backend` 结构体
2. 实现 `New() backend.Backend`
3. 实现 `Type()` 返回 `team.BackendTmux`
4. 实现 `Spawn(ctx, req)`(F15):
   - 在 `$TMUX` 内:`tmux split-window -h -P -F "#{pane_id}" -- <cmd>`
   - 在 `$TMUX` 外但 `tmux` 二进制可用:`tmux new-session -d`(detached 新会话)走外部 session(F16)
   - `cmd` 构造:`tilcode --team-member --team <teamName> --member <memberName> --agent-id <agentID> --session-dir <sessionDir> --worktree <wtPath> [--agent-type <type>] [--model <model>] [--plan-mode]`
   - `--agent-id` 必须传——子进程不需要读 Lead 还没写完的 `config.json` 找自己
   - `InitialPrompt` **不**走命令行,由 `team.SpawnTeammate`(T18)在 Backend.Spawn 之前预写入 alice mailbox
   - 用 `exec.CommandContext` 跑 tmux,捕获 stdout 作为 paneID
5. 实现 `Wake(ctx, paneID)`:`tmux send-keys -t <paneID> "" Enter`(子进程 stdin scanner 读到回车,立刻去 mailbox 轮询)
6. 实现 `Kill(ctx, paneID)`:`tmux kill-pane -t <paneID>`,忽略 pane not found 错误

**注意:** Spawn 启动的 tilcode CLI 需要支持 `--team-member` flag;这部分留给 T21(main.go 改造)

**验证:** 单测断言命令字符串构造正确(用 `exec.Command` mock 或直接构造 *exec.Cmd 检查 Args);集成测试在 CI 跳过(需要 tmux)

## T13: iterm2 backend — `internal/team/backend/iterm2/iterm2.go`

**文件:** `internal/team/backend/iterm2/iterm2.go`
**依赖:** T10
**步骤:**
1. 实现 `Backend.Spawn`:`it2 split --new-pane --command "<cmd>"`(实际 it2 CLI 命令以官方为准;先按 README 描述实现,实测可能要调);`<cmd>` 同 T12 格式,含 `--agent-id`,`InitialPrompt` 走 mailbox 预写
2. 实现 `Wake`:`it2 send-text --pane <paneID> ""`
3. 实现 `Kill`:`it2 close-pane --pane <paneID>`

**注意:** iterm2 后端无法在 CI 中实跑,实现以构造正确的命令字符串为准

**验证:** 单测断言命令构造正确

## T14: in-process backend — `internal/team/backend/inprocess/inprocess.go`

**文件:** `internal/team/backend/inprocess/inprocess.go`
**依赖:** T10,需要 `agent`、`task`、`conversation` 包
**步骤:**
1. 定义 `Backend` 结构体,字段 `taskMgr *task.Manager`
2. 实现 `Spawn(ctx, req)`(F18):
   - 从 `req.SubAgent` / `req.Conv` 取已构造好的对象(类型断言)
   - 调 `taskMgr.Launch(ctx, subAgent, conv, req.MemberName, req.InitialPrompt)` 起 goroutine
   - 把 task id 写入 `req.AgentID` 引用(用 `*string`,或者通过返回值传)——本期改为 Backend.Spawn 返回 `(paneID, agentID string, err error)` 也行;**采用** `agentID` 是调用方先生成(`task.nextID` 直接暴露,或调用方生成 uuid),Spawn 不返回 agentID,只用调用方传入的
   - 调用方调 Spawn 前需要先决定 agentID;但 `task.Manager.Launch` 内部生成 ID 并返回——本期改为:in-process Spawn 调 `Launch` 拿到 task id,再让调用方把它写回 TeammateInfo.AgentID;Spawn 返回 (paneID="", err=nil),agentID 通过 SpawnRequest 中的 `AgentIDCallback func(string)` 回调
   - **简化:** Backend 接口改成 `Spawn(...) (paneID, agentID string, err error)`,统一三个后端
3. 实现 `Wake`:no-op,返回 nil
4. 实现 `Kill`:`taskMgr.Stop(paneID)`(其实 paneID 此时存 agentID,但用 agentID 字段更直观)

**重构 Backend 接口签名**(回 T10 调整):
```go
type Backend interface {
    Type() team.BackendType
    Spawn(ctx context.Context, req SpawnRequest) (paneID, agentID string, err error)
    Wake(ctx context.Context, paneID, agentID string) error
    Kill(ctx context.Context, paneID, agentID string) error
}
```
Pane 后端用 paneID,in-process 用 agentID;接口统一传两者,各自取需要的。

**验证:** 单测:构造 fake taskMgr,Spawn 一个 noop 子 Agent,断言 goroutine 启动

## T15: feature flag — `internal/team/feature.go`

**文件:** `internal/team/feature.go`
**依赖:** 无
**步骤:**
1. 实现 `ForkTeammateEnabled(cfg *config.Config) bool`——读 `cfg.Features.ForkTeammate`

**验证:** 单测覆盖 true/false 两种 cfg

## T16: TeammateContext — `internal/agent/team_hook.go`

**文件:** `internal/agent/team_hook.go`
**依赖:** 无
**步骤:**
1. 定义 `TeamHook` 接口(plan.md 已给签名)
2. 定义 `TeamSpawnRequest` 结构体(把 Agent 工具参数传过去)
3. 定义 `TeammateContext` 结构体——`TeamName`、`MemberName`、`AgentID`、`MailboxDir`、`SendMessageWake func(target)` 等
4. 提供 ctx key + `WithTeammateContext(ctx, tc) context.Context` + `TeammateContextFromCtx(ctx) (*TeammateContext, bool)`

**验证:** `go build` 通过

## T17: 队员专属工具白名单 — `internal/tool/filter.go` 扩展

**文件:** `internal/tool/filter.go`(修改)
**依赖:** 无
**步骤:**
1. 新增常量:
   ```go
   var TEAMMATE_EXTRA_TOOLS = []string{
       "TaskCreate", "TaskGet", "TaskList", "TaskUpdate", "SendMessage",
   }
   ```
2. 扩展 `FilterParams` 结构体加 `Teammate bool` 字段
3. 在 `ApplyAgentToolFilter` 中:若 `Teammate=true`,把 `TEAMMATE_EXTRA_TOOLS` 加到允许集合(在 disallowed 删除之前);非 Teammate 时排除这些工具(主 Agent 看不到)
4. 同时增加常量 `TEAM_LEAD_DISALLOWED_TEAMMATE_TOOLS`——避免主 Agent 直接看到 TaskCreate 等(应该走 Teammate=true 才能加上)

**简化策略:** TEAMMATE_EXTRA_TOOLS 不进默认 registry(由 main.go 注册到 registry,但默认从 ALL 过滤集移除);Teammate=true 时把它们加回。

**采用:**
- main.go 把 5 个协作工具注册到 registry
- 修改默认 filter:`ALL_AGENT_DISALLOWED_TOOLS` 加上这 5 个工具(子 Agent 默认看不到)
- 新增 `TEAMMATE_ALLOWED_TOOLS = ALL_AGENT_DISALLOWED_TOOLS 中的协作工具`
- 修改 `ApplyAgentToolFilter`:`Teammate=true` 时,这 5 个工具不被 ALL 过滤

**验证:** 单测覆盖 Teammate=true / false,断言 TaskCreate 等可见性

## T18: SpawnTeammate 主流程 — `internal/team/spawn.go`

**文件:** `internal/team/spawn.go`
**依赖:** T1-T17
**步骤:**
1. 定义 `Manager.SpawnTeammate(ctx, req agent.TeamSpawnRequest) (string, error)`
2. 实现 plan.md 中描述的 步骤流程:
   - 取 Team
   - 校验调用者权限(看 ctx 是否有 TeammateContext,且 BackendType=in-process 时拒绝)
   - 解析 subagent.Definition
   - wtMgr.Create(`.tilcode/worktrees/team-<sanitized>+<member>`)
   - 申请 sessionDir(本期复用 ch12 格式,自己生成新 id)
   - 预生成 agentID(`agent-<14位hex>`),构造 SpawnRequest 含 AgentID 字段
   - 计算 allowed = `tool.ApplyAgentToolFilter(Teammate=true, ...)`、systemPrompt = `def.SystemPrompt + teamSystemPromptSuffix()`
   - 若 BackendType=in-process:构造 subAgent(**强制 `DontAsk=true`** F39a)+ subConv,注入 `<team-context>` reminder + `SetCtxDecorator` 装 `TeammateContext{Mailbox: mc}`
   - 若 BackendType=tmux/iterm2:`mailbox.New(t.MailboxDir).Write(agentID, {From:lead, Type:text, Summary:..., Content:req.Prompt})` 预写初始任务(F13)
   - backend.Spawn 取 paneID
   - registry.Register(memberName → agentID)
   - team.AddMember (调用时 `reloadFromDiskLocked` 保护跨进程并发)
   - 返回 JSON `{member_name, agent_id, worktree, backend, pane_id}`
3. 提供 helper `buildTeamContextReminder(team, member, agentID)` 构造 `<team-context>` reminder
4. 提供 helper `teamSystemPromptSuffix() string` 返回 F39 附录;`truncateForSummary(prompt)` 给初始任务 mailbox 消息生成 summary

**验证:** 单测覆盖 in-process 后端的 spawn 全流程;Pane 后端的 spawn 用 mock backend

## T19: Agent 工具集成 — `internal/agent/agent_tool.go` 修改

**文件:** `internal/agent/agent_tool.go`(修改)
**依赖:** T16, T18
**步骤:**
1. `agentToolArgs` 加 `TeamName string \`json:"team_name,omitempty"\``
2. `AgentTool` 加字段 `teamHook TeamHook`
3. `NewAgentTool` 加参数 `teamHook TeamHook`
4. `Description()` 中说明 `team_name` 参数(可选,非空时走 Team spawn)
5. `Parameters()` 加 `team_name` 字段
6. `Execute` 在 `a.TeamName != ""` 时:
   - 校验 `teamHook != nil`,否则错
   - 校验 ctx 不在 in-process 队员中(`teamHook.IsTeammateContext(ctx)`,若是且 BackendType=in-process,返回 ErrInProcessTeammateNoSpawn)
   - 调 `teamHook.SpawnTeammate(ctx, TeamSpawnRequest{TeamName:..., MemberName:a.Name, ...})`
   - 返回 SpawnTeammate 的结果

**验证:** 单测:不带 team_name 走 ch13 老路径;带 team_name 调 mock teamHook,断言 SpawnTeammate 被调

## T20: 队员 Loop incoming-messages 注入 — `internal/agent/...`

**文件:** `internal/agent/agent.go` 或对应文件
**依赖:** T16, T6
**步骤:**
1. 在 `agent.Agent.Run` / `RunToCompletion` 的迭代头部(调 LLM 前),检查 ctx 中是否有 TeammateContext;实现位于 `internal/agent/team_mailbox.go::ingestTeamMailbox`
2. 若有,调 `tc.Mailbox.ReadUnread()`
3. 若有未读消息,构造 `<incoming-messages>` reminder 字符串(F42),加到 runtime.PendingReminders(下一轮 buildReminder 取出)
4. 调 `tc.Mailbox.MarkRead(indices)`
5. 若收到 `plan_approval_response(approve=true)`,调 `Agent.SetPermissionMode(permission.ModeDefault)` 切回 default(reminder 文本也会反映这一切换)。**注意:** Pane 后端子进程的 plan_approval 由 `runTeamMember` 主循环额外处理一份——它读到 plan_approval_response 时同样切模式 + 合成续派 prompt 让 RunToCompletion 接着跑(F19a)

**注意:** Agent 包不直接 import mailbox(避免循环);通过 `TeammateContext` 中的 `*mailbox.Box` 字段访问;或通过接口抽象(`type MailboxReader interface{ ReadUnread...; MarkRead...}`)

**采用接口:**
```go
// agent/team_hook.go
type Mailbox interface {
    ReadUnread(agentID string) ([]int, []mailbox.Message, error)
    MarkRead(agentID string, indices []int) error
}
```
import 还是会成环——把 Message 类型也抽象成接口或 any。**简化:** TeammateContext 持 `func() ([]Message, error)` 闭包,由 spawn 时由 team 包注入。Message 在 agent 包定义一个轻量结构,只取需要的字段。

**采用最简方案:** 在 `agent` 包内定义 `IncomingMessage` 结构(独立于 mailbox.Message),TeammateContext 携带 `ReadUnread func() (indices []int, msgs []IncomingMessage, err error)` 和 `MarkRead func(indices []int) error` 闭包;由 team 包在 spawn 时构造闭包注入。

**验证:** 单测覆盖:fake Mailbox 写入 1 条消息,启动子 Agent.Run,断言 reminder 含 `<incoming-messages>`

## T21: task.Manager 改造 — `internal/task/manager.go` 修改

**文件:** `internal/task/manager.go`(修改)
**依赖:** T7
**步骤:**
1. `Manager` 持一个 `nameReg *registry.AgentNameRegistry` 引用(可选 nil 兜底)
2. `Launch` 时:若 nameReg 非 nil 且 name 非空,调 `nameReg.Register(name, id)`;同时保持本地 `byName` 兜底(避免破坏 ch13 既有调用)
3. `GetByName` 优先用 nameReg.Resolve 查
4. `SendMessage(parentCtx, name, message)` 优先 nameReg.Resolve
5. 新增 `OnTaskDone(fn func(taskID string))` 注册接口,可注册多个回调
6. `runTask` 的 defer 末尾(在 notifyDone 后)逐个调 OnTaskDone 回调
7. 加 `SetNameRegistry(reg *registry.AgentNameRegistry)` setter

**验证:** 单测:注册 OnTaskDone,Launch 一个 noop task,等完成,断言回调被触发

## T22: 协作工具实现 — `internal/team/tools/`

**文件:** `team_create.go` / `team_delete.go` / `task_create.go` / `task_get.go` / `task_list.go` / `task_update.go` / `send_message.go`
**依赖:** T3, T6, T7, T8
**步骤:**
1. 每个工具实现 `tool.Tool` 接口(Name/Description/Parameters/ReadOnly/Execute)
2. `TeamCreate`(F21):参数 team_name + description;Execute 调 `Manager.Create`,返回 JSON
3. `TeamDelete`(F23):参数 team_name + force;Execute 调 `Manager.Delete`
4. `TaskCreate`(F26):参数 title/description/assignee/blocked_by;从 ctx 取 TeammateContext 找当前 Team;Execute 调 `Store.Create`
5. `TaskGet`(F27):参数 task_id
6. `TaskList`(F28):参数 status 过滤;返回带 is_ready 字段的 JSON 数组
7. `TaskUpdate`(F29):参数 task_id + 各 Patch 字段
8. `SendMessage`(F34):参数 to/summary/message/type/payload;Execute 调 Mailbox.Write + Backend.Wake + 续派检测
9. 每个工具 ReadOnly() 返回:TeamCreate/Delete/TaskCreate/Update/SendMessage 返回 false;TaskGet/TaskList 返回 true

**验证:** 每个工具一个单测覆盖正常路径与错误路径

## T23: 协作工具白名单生效 — 验证

**文件:** `internal/tool/filter_test.go`(修改)
**依赖:** T17, T22
**步骤:**
1. 在 ApplyAgentToolFilter 测试中加用例:
   - 主 Agent(`Teammate=false`)调用:看不到 TaskCreate / SendMessage 等
   - 队员(`Teammate=true`)调用:看到这 5 个

**验证:** 测试通过

## T24: coordinator 包 — `internal/coordinator/coordinator.go`

**文件:** `internal/coordinator/coordinator.go`
**依赖:** 无
**步骤:**
1. 实现 `IsEnabled(cfg *config.Config) bool`——`cfg.Features.CoordinatorMode && envTruthy(os.Getenv("TILCODE_COORDINATOR_MODE"))`
2. 实现 `AllowedTools() []string`(F53)
3. 实现 `SystemPromptSuffix() string`(F55)——除四阶段框架外,**必须**包含"派完队员就停手等汇报"的纪律段:派出 Agent/SendMessage 后禁止立刻 read_file/glob/grep/bash 自己探索;禁止 sleep/TaskList 凑时间;只在 Research 首次定位 / Synthesis 读队员产出 / Verification 收敛 时才允许自己用读类工具
4. 实现 `envTruthy(v string) bool`——`"1"`/`"true"`/`"yes"`(大小写不敏感)

**验证:** 单测覆盖双锁的 4 种组合(00/01/10/11),只有 11 返回 true;tmux 实跑观察 Lead 派完队员后不立刻 glob/read_file 而是"等待汇报"

## T25: config 加 Features — `internal/config/config.go` 修改

**文件:** `internal/config/config.go`(修改)
**依赖:** 无
**步骤:**
1. 加结构体 `FeaturesConfig`,字段 `CoordinatorMode bool` + `ForkTeammate bool`,带 yaml tag
2. `Config` 加字段 `Features FeaturesConfig`
3. 默认值都为 false

**验证:** 单测加载 yaml 含 features 段,断言字段被读出

## T26: TUI 集成 — `internal/tui/tui.go` 修改

**文件:** `internal/tui/tui.go` 与可能的 statusbar 文件(修改)
**依赖:** T3, T24
**步骤:**
1. `TUIParams` 加 `TeamMgr *team.Manager`、`CoordinatorMode bool`
2. Model 加字段 `coordinatorMode bool` 与 `leadMailCh chan struct{}`(buffer=1);New 时 `leadMailCh = make(chan struct{}, 1)`
3. coordinator 应用迁到 `cmd/tilcode/main.go` 中的 mainAgent 上(SetAllowedTools + AppendSystemPrompt)——tui 自身只负责状态栏渲染
4. 状态栏渲染时若 `m.coordinatorMode==true` 在 mode label 后追加 ` [COORDINATOR]`(参见 `internal/tui/view.go statusBar()`)
5. config 字段名是 **snake_case**:`features.coordinator_mode`(不是 camelCase)

**验证:** 在 config.yaml 加 `features:\n  coordinator_mode: true`,启动时设环境变量 `TILCODE_COORDINATOR_MODE=1`,观察状态栏出现 `[COORDINATOR]`

## T27: /team slash 命令 — `internal/command/builtin_team.go`

**文件:** `internal/command/builtin_team.go`
**依赖:** T3
**步骤:**
1. 注册 4 个本地命令(KindLocal):
   - `/team list`(F59)
   - `/team info <name>`(F60)
   - `/team delete <name> [--force]`(F61)
   - `/team kill <member>`(F62)
2. 在 `RegisterBuiltins` 或对应注册入口加入

**验证:** `/team list` 在 TUI 输出含已创建 Team

## T28: main.go wire — `cmd/tilcode/main.go` 修改

**文件:** `cmd/tilcode/main.go`(修改)
**依赖:** T1-T27
**步骤:**
1. 构造 `nameReg := registry.New()`
2. `taskMgr.SetNameRegistry(nameReg)`
3. 构造 `teamMgr, err := team.NewManager(home, root, worktreeMgr, taskMgr, nameReg)`
4. 注册 7 个新工具到 registry(TeamCreate/TeamDelete/TaskCreate/TaskGet/TaskList/TaskUpdate/SendMessage)
5. `agentTool := agent.NewAgentTool(..., teamMgr)`(把 teamMgr 作为 TeamHook 注入)
6. TUIParams 加 `TeamMgr: teamMgr`、`Coordinator: coordinator.IsEnabled(cfg)`
7. 若 `--team-member` flag 出现:**所有依赖 wire 完成后**直接调 `runTeamMember(ctx, teamMemberArgs{...})` 并 `return`,**不**构造 TUI(F19a);否则继续走 TUI 路径
8. Lead 启动时(TUI 路径)若 `coordinator.IsEnabled(cfg)`:`mainAgent.SetAllowedTools(coordinator.AllowedTools())` + `mainAgent.AppendSystemPrompt(coordinator.SystemPromptSuffix())`

**验证:** `go build ./cmd/tilcode/...` 通过;启动 tilcode 主流程正常

## T29: --team-member 自治循环 — `cmd/tilcode/team_member.go`(新文件)

**文件:** `cmd/tilcode/team_member.go`(新建)
**依赖:** T28
**步骤:**
1. 解析新增 CLI flags:`--team-member` / `--team` / `--member` / `--agent-id` / `--session-dir` / `--worktree` / `--agent-type` / `--model` / `--plan-mode`
2. main.go 中在 `--team-member` 分支先 `os.Chdir(--worktree)`,再 wire 完所有依赖
3. 实现 `runTeamMember(ctx, teamMemberArgs)`:
   - 从 `args.teamMgr.Get(teamName)` 拿 Team(已含 Lead 写入的 alice 条目,reload-from-disk 兜底)
   - 解析角色定义(`subagent.Catalog.Resolve(agentType)`),拿 SystemPrompt / MaxTurns / Plan 等
   - 用 `tool.ApplyAgentToolFilter(Teammate=true, ...)` 算 allowed tools
   - 构造 provider(`llm.New`)+ `*agent.Agent`,**强制 `WithDontAsk(true)`**(F39a)
   - 注入 `<team-context>` reminder(F40) + `SetCtxDecorator` 把 `TeammateContext{Mailbox: mc}` 装进 ctx
   - 起一个 stdin scanner goroutine:每读一行就推 `wakeCh`,触发 mailbox 即时轮询
   - 进主循环(F19a):read unread → 分流消息(text 拼 task / plan_approval / shutdown_request)→ `RunToCompletion` → 通知 Lead idle → `SetMemberActive(false)` → 等下一条
   - 检测 mailbox 目录消失 → 优雅退出
4. 把 agent.Event 流转 stdout 打印(`printAgentEvent`),pane 内呈现只读日志

**验证:** 见 AC28 步骤 4 端到端实跑——alice pane 内显示 task 执行流,`/tmp/test_alice.txt` 落地,SendMessage 后 alice 能续派

## T30: 队员空闲通知 hook 注入

**文件:** `cmd/tilcode/main.go`(修改)+ `internal/team/manager.go`(加 helper)
**依赖:** T21, T3
**步骤:**
1. 在 main.go wire 后,注册 OnTaskDone 回调到 taskMgr:
   ```go
   taskMgr.OnTaskDone(func(taskID string) {
       teamMgr.HandleTaskDone(taskID)
   })
   ```
2. 实现 `Manager.HandleTaskDone(agentID string)`:
   - 查 registry.NameOf(agentID) → name
   - 遍历 teams 找到该成员所属 Team
   - SetMemberActive(name, false)
   - mailbox.Write(leadAgentID, Message{type:"text", summary:"<name> idle"})

**验证:** 集成测试:in-process 后端 spawn 队员→ 自然结束 → 断言 Team.config 中 IsActive=false、Lead mailbox 有 idle 消息

## T30b: Lead mailbox 轮询 + 自动唤醒 — `internal/team/manager.go` + `internal/tui/tasks.go` + `internal/tui/tui.go` + `internal/tui/stream.go`

**文件:**
- `internal/team/manager.go`(增加 `PollLeadMailboxes` + `LeadMessage`)
- `internal/tui/tasks.go`(增加 `consumeLeadMail` / `waitForLeadMail` / `buildTeamUpdateReminder` / `leadMailMsg`)
- `internal/tui/tui.go`(Init 启动 watcher + 监听 Cmd;Update 处理 `leadMailMsg`)
- `internal/tui/stream.go`(增加 `beginAutonomousTurn`)
**依赖:** T28(main.go 已 wire teamMgr 进 TUIParams)
**步骤:**
1. `team.Manager.PollLeadMailboxes()`:遍历 `m.List()`,对每个 Team 用 `mailbox.New(t.MailboxDir).ReadUnread(t.LeadAgentID)` 读未读,标 read,返回 `[]LeadMessage{TeamName, From, Type, Summary, Content, Time}`
2. TUI Model 加字段 `leadMailCh chan struct{}`(buffer=1,New 时初始化)
3. `consumeLeadMail`(TUI Init 启动 goroutine):1 秒 ticker → PollLeadMailboxes → 非空时调 `buildTeamUpdateReminder`(列消息条目 + content 截断 8000 字)→ `runtime.AppendReminders` → 非阻塞推 leadMailCh
4. `waitForLeadMail(ch)`:tea.Cmd,阻塞读 ch,转 `leadMailMsg` 给 Update;Init 把这条 Cmd 也 Batch 进去
5. Update 处理 `leadMailMsg`:
   - re-arm `waitForLeadMail(ch)` 让后续信号也能接住
   - 若 `m.state == stateIdle`,调 `beginAutonomousTurn` 自动开新轮
   - 否则 reminder 已在 PendingReminders 里,等当前 Run 下一轮迭代自然取出
6. `beginAutonomousTurn`:合成 user 消息 `"[team-update] 队员发来新消息,请按 Coordinator 流程处理..."`,`conv.AddUser` + 调 `beginTurn(userBlock(...))`——保证 LLM 调用满足"对话末尾必须 user"约束,用户在 scrollback 也能看见是自动触发

**验证:** tmux 实跑——Lead 派 alice + bob;30 秒内队员 RunToCompletion idle 后 mailbox.unread 1 秒内归零(watcher 消费);若 Lead 当时空闲,屏幕上自动出现 `● [team-update] 队员发来新消息...` 用户文本块 + Lead 紧接着的 Synthesis 回复——内容包含队员报告里的真实文件名(如 `agent.go`、`team_mailbox.go`),证明完整 content 通过 reminder 传到 Lead 视野

## T31: 续写检测 — `internal/team/tools/send_message.go`

**文件:** `internal/team/tools/send_message.go`(同 T22)
**依赖:** T22, T21
**步骤:**
1. SendMessage.Execute 写完邮箱后:
   - 取目标 TeammateInfo.BackendType
   - 若 BackendType=in-process:
     - 查 taskMgr.Get(agentID),若 Status != Running:
       - Team.SetMemberActive(name, true)
       - taskMgr.SendMessage(ctx, name, content) 走 ch13 续派接口
   - 若 Pane 后端:已通过 Wake 唤醒,无需续派

**验证:** 单测:先 spawn → 等结束 → SendMessage → 断言 task 重新 Running

## T32: Plan 审批权限切换 — `internal/agent/...`

**文件:** `internal/agent/team_hook.go`(修改)或 `internal/agent/agent.go`
**依赖:** T20
**步骤:**
1. 在 incoming-messages 注入逻辑中:若有 `plan_approval_response(approve=true)` 消息:
   - 调 `Agent.SetPermissionMode(permission.ModeDefault)`(或 Lead 当前模式,本期固定 default)
   - reminder 加文案:「Lead 已批准计划,权限模式已切到 default,可执行计划」
2. 若 approve=false:reminder 加文案:「Lead 驳回了计划,反馈:<feedback>。请调整后重新提交」

**验证:** 集成测试:队员以 plan 模式起步 → 收到 plan_approval_response(true) → Agent.permissionMode 切换

## T33: 单元测试集 — 各包 *_test.go

**依赖:** T1-T32
**步骤:**
1. 跑 `go test ./...`,补失败用例
2. 跑 `go vet ./...`,修警告
3. 跑 `gofmt -l .` 看无未格式化文件

**验证:** 全绿

## T34: tmux 实跑端到端验证

**依赖:** T1-T33
**步骤:**
1. 启动 tmux:`tmux new-session -s ch15-test`
2. 在内层跑 `cd /Users/codemelo/tilcode && go run ./cmd/tilcode/`
3. 在 TUI 输入:「创建一个名为 demo 的团队」
4. 观察:
   - Agent 调 TeamCreate
   - `~/.tilcode/teams/demo/config.json` 落地
   - 状态栏 / 输出确认成功
5. 在 TUI 输入:「派 alice 用 general-purpose,在 worktree 里 echo hello > /tmp/test_alice.txt」
6. 观察:
   - tmux split 出新 pane
   - alice pane 内 tilcode 子实例启动
   - `.tilcode/worktrees/team-demo+alice/` 创建
   - `/tmp/test_alice.txt` 文件内容为 `hello`
7. 在 TUI 输入:`/team info demo`,确认 alice 出现
8. 在 TUI 输入:「给 alice 发消息,让她再写一行 world」(Agent 调 SendMessage)
9. 观察:alice pane 被唤醒,`/tmp/test_alice.txt` 多一行 `world`
10. `/team delete demo --force`,清理

**验证:** 步骤全部成功

## T35: in-process 实跑端到端验证

**依赖:** T1-T33
**步骤:**
1. `unset TMUX TERM_PROGRAM`
2. `cd /Users/codemelo/tilcode && go run ./cmd/tilcode/`
3. Agent 调 TeamCreate("inproc") → backend 为 in-process
4. Agent 派 bob(后端 in-process)
5. bob 在同进程跑完
6. 观察 `team.config.json` 中 bob 的 `is_active=false`
7. Lead 调 SendMessage(to="bob", message="再做一件事"),bob 从 session 恢复继续

**验证:** 全部成功

## 执行顺序

```
T1 → T2 → T3 → T4
              ↘
T5 → T6        T8 ── T9(把 lock 抽出,T6/T8 改 import)
T7            
T10 → T11
   → T12,T13,T14(并行)
T15
T16 → T17 → T18 → T19
                → T20 → T32
T21
T22 → T23 → T31
T24 → T25 → T26
T27
T28 → T29 → T30
T33(收尾测试)
T34, T35(实跑验收)
```

并行机会:T5/T7/T8 互不依赖;T12/T13/T14 互不依赖;T22 中 7 个工具可分批。
