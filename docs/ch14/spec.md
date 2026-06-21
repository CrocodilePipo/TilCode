# Worktree 隔离 Spec

## 背景

ch13 SubAgent 隔离了消息、权限决策状态、文件读缓存和 token 计数,但 **文件系统**仍然共享。主 Agent 和后台子 Agent(以及下一章要做的 Agent Team 队员)会在同一时刻并发读写同一份工作目录的文件,出现读到对方写了一半的文件、互相覆盖修改等并行冲突——本质就是经典的并行开发文件冲突,和两个程序员同时改同一份文件一样。

Git 分支只能做**时间维度**的隔离(切换分支时工作目录被覆盖,同一时刻只有一个工作目录),不能解决并行问题;切分支还会刷被切文件的 mtime,触发依赖追踪型构建工具的链式重编。

需要的是**空间维度**的隔离:同一仓库同时挂多个工作目录、共享版本库、各自一个分支。这就是 Git Worktree (Git 2.5+) 的能力。本章在 tilcode 中封装一层 Worktree 管理逻辑,把这块拼图补给 SubAgent,让后台 / 并行场景安全可用。

tilcode 现有相关基础设施:
- ch13 SubAgent 已支持 frontmatter (`internal/subagent/parser.go`),解析 `name/description/tools/disallowedTools/model/maxTurns/permissionMode/background` 等字段
- ch13 `agent.AgentTool.Execute` 已是子 Agent 启动入口,本章在此处插桩 isolation 分支
- ch08 文件读缓存以绝对路径作为 key
- ch10 `internal/command` 已有 slash 命令注册系统
- `.gitignore` 已忽略 `.tilcode/sessions/` 等子目录,本章扩展把 `.tilcode/worktrees/` 也忽略
- Tool 接口 `Execute(ctx, args) Result` 现支持 ctx 携带值(已有 `ctxKeyConv` / `ctxKeySubAgentDepth` 范式),可作为 explicit cwd 的传递通道

本章不引入 Worktree 间合并策略、跨目录代码同步、多 Agent 并行编排,这些属于上层 / 下一章范畴。

## 目标

- **G1**: 提供 `WorktreeManager` 封装 Worktree 完整生命周期——创建、快速恢复、进入、退出、删除;并发场景下用单一互斥锁保护内部 `active` 映射
- **G2**: 名字 (slug) 严格安全校验——限字符集 `[a-zA-Z0-9._-]`、总长度上限 64、显式拒绝 `.` 和 `..` 段名、允许 `/` 做嵌套分隔;防 LLM 输入触发路径遍历
- **G3**: Worktree 目录统一落在仓库内不被追踪的位置 `.tilcode/worktrees/<flatSlug>/`,分支名前缀 `worktree-<flatSlug>`,嵌套 slug 的 `/` 替换为 `+` 避免 Git D/F 冲突
- **G4**: 创建后做四类环境初始化——A 复制本地配置 (`.tilcode/config.yaml` / `.tilcode/settings.local.yaml`)、B 配置子目录的 git hooks (`core.hooksPath` 不自动继承)、C 软链 `node_modules` / `.venv` / `vendor` 等大目录、D 按项目根 `.worktreeinclude` 复制被忽略但运行需要的文件;均为 best-effort,失败只警告不中断创建
- **G5**: 快速恢复——目录已存在时,仅读 `.git` 指针 + `HEAD` + `refs/` 文件系统读还原 commit SHA,不调任何 git 子进程,毫秒级返回
- **G6**: 进入 Worktree 不调 `os.Chdir`——把 `WorktreePath` 记到会话状态 (`WorktreeSession`) 并通过 ctx 传给工具调用;Bash / Read / Write / Edit / Glob / Grep 工具从 ctx 取 cwd,本次调用显式声明在 Worktree 里跑;进程级 cwd 不变,避免并发组件之间的同步点
- **G7**: 文件读缓存等以绝对路径为 key 的缓存,天然按目录隔离;进入 / 退出 Worktree **不需要清缓存**
- **G8**: 退出时变更保护——`action="remove"` 且未显式 `discardChanges=true` 时,检测到未提交修改或本地多于 base 的 commit 一律拒绝删除;同时切回原 cwd 兜底防 session 期间残留
- **G9**: 自动清理 (`autoCleanup`)——SubAgent 退出时,无变更则直接 remove,有变更则保留 Worktree 路径与分支名追加到 SubAgent 结果文本给主 Agent review
- **G10**: 后台过期 Worktree 清理——按命名模式 (`agent-a[0-9a-f]{7}`) 只识别临时 Worktree,叠加时间过滤(超过 cutoff 才考虑),最后做 fail-closed 变更检查(有未提交修改 / 未推送 commit 都保留)
- **G11**: `WorktreeSession` 持久化到 `.tilcode/worktree_session.json`,tilcode 启动时读取并校验目录仍存在;退出时清空文件而不是删文件,确保下次启动不误恢复
- **G12**: 在 `subagent.Definition` 增加 `Isolation` 字段 (`""` / `"worktree"`);SubAgent 启动器检测到 `isolation:worktree` 后,自动 `create → inject worktree notice → set ctx cwd → runToCompletion → autoCleanup`,无需在 prompt / 工具调用里显式指定
- **G13**: 提供 TUI slash 命令 `/worktree create <slug>`、`/worktree list`、`/worktree exit [--remove]`、`/worktree remove <slug> [--discard]`——让用户手动管理;手动创建的 Worktree **不走自动清理**
- **G14**: 与 ch04~ch13 协同——主 Agent 看到的工具列表不变(ctx 注入不改 schema)、prompt cache 不抖动、既有测试不破坏

## 功能需求

### Slug 验证

- **F1**: `worktree.ValidateSlug(name)` 校验规则——
  - name 非空,总长度 ≤ 64
  - 按 `/` 切段,每段必须匹配正则 `^[a-zA-Z0-9._-]+$` 且不能是 `.` 或 `..`
  - 不允许出现连续 `//`、首末 `/`
  - 失败时返回带具体原因的 error

### WorktreeManager 与核心数据结构

- **F2**: `worktree.Worktree` 记录单个 Worktree 的元信息——`Name`(原始 slug)、`Path`(绝对路径)、`Branch`(`worktree-<flatSlug>`)、`BasedOn`(创建时的 base 引用,如 `HEAD` 或具体 commit)、`HeadCommit`(创建时的 commit SHA)、`Created`(time.Time)、`Manual`(bool,是否用户手动创建,影响 autoCleanup 跳过判断)
- **F3**: `worktree.WorktreeSession` 记录当前活跃的 Worktree 会话——`OriginalCwd`、`WorktreePath`、`WorktreeName`(原 slug)、`OriginalBranch`、`OriginalHeadCommit`、`SessionID`(UUID 字符串)、`HookBased`(bool,预留)
- **F4**: `worktree.Manager` 内部字段——`repoRoot`(绝对路径)、`worktreeDir`(`<repoRoot>/.tilcode/worktrees`)、`sessionFile`(`<repoRoot>/.tilcode/worktree_session.json`)、`mu sync.Mutex`、`active map[string]*Worktree`、`currentSession *WorktreeSession`
- **F5**: `worktree.NewManager(repoRoot string) (*Manager, error)` 构造时——
  - 校验 `repoRoot` 是 git 仓库根目录(`git rev-parse --show-toplevel` 输出与之等);失败返回错误,tilcode 启动允许降级到「Worktree 功能未启用」
  - 创建 `worktreeDir` 目录(如不存在)
  - 从 `sessionFile` 反序列化 `currentSession`(允许文件不存在);若 session 指向的 Worktree 目录已不存在,清空 session 文件并把 `currentSession=nil`
  - 扫描 `worktreeDir` 子目录还原 `active` 映射(name → Worktree),仅按文件系统读填字段(快速恢复路径)
- **F6**: `Manager.Create(ctx, name, baseRef string, manual bool) (*Worktree, error)`——
  - 1. `ValidateSlug(name)` 不通过即 error
  - 2. `mu.Lock()`,若 `active[name]` 已存在,返回 error
  - 3. `flatSlug = strings.ReplaceAll(name, "/", "+")`、`wtPath = filepath.Join(worktreeDir, flatSlug)`、`branchName = "worktree-" + flatSlug`
  - 4. 快速恢复路径:若 `wtPath` 已存在,直接读 `.git` 指针 + `HEAD` + `refs/heads/<branch>` 得 `headSha`,构造 `Worktree{...}` 加入 `active`,返回(不调任何 git 子进程)
  - 5. 否则执行 `git worktree add -B <branch> <wtPath> <baseRef>`,环境变量 `GIT_TERMINAL_PROMPT=0` + `GIT_ASKPASS=""`,stdin 关闭;失败时返回错误并清理可能残留的目录
  - 6. 执行创建后设置 `performPostCreationSetup` (F7-F10),任何子步骤失败仅 stderr 警告,不中断
  - 7. 读出 `headSha`(`git -C <wtPath> rev-parse HEAD`),装填 `Worktree{Name, Path, Branch, BasedOn, HeadCommit, Created, Manual}`
  - 8. 加入 `active`,返回
- **F7**: 创建后设置 A——复制本地配置文件,从 `<repoRoot>/.tilcode/config.yaml` 与 `<repoRoot>/.tilcode/settings.local.yaml` 复制到 Worktree 同位置(目标目录已存在跳过,文件不存在跳过)
- **F8**: 创建后设置 B——配置 git hooks,检测主仓库 `core.hooksPath` 与 `.husky/` 目录,若有则 `git -C <wtPath> config core.hooksPath <绝对路径>`;无则跳过
- **F9**: 创建后设置 C——按配置软链大目录,默认列表 `["node_modules", ".venv", "vendor"]`,对每个目录若主仓库存在且 Worktree 不存在则创建 symlink (`os.Symlink`);其他失败只警告
- **F10**: 创建后设置 D——按项目根 `.worktreeinclude` 复制被忽略但运行需要的文件;读取 `.worktreeinclude` 每行为 glob 模式(支持 `*.env` 这种),用 `git -C <repoRoot> ls-files --others --ignored --exclude-standard --directory` 列出所有忽略文件,匹配模式后逐个复制到 Worktree 对应路径;文件不存在 / 模式无匹配只警告

### 进入与退出

- **F11**: `Manager.Enter(ctx, name string) (*WorktreeSession, error)`——
  - 1. `mu.Lock()`,从 `active` 取 wt(不存在 error)
  - 2. 取当前 `os.Getwd()` 与当前 Git HEAD/branch 作为原状态
  - 3. 构造 `WorktreeSession{OriginalCwd, WorktreePath: wt.Path, WorktreeName: name, OriginalBranch, OriginalHeadCommit, SessionID: <uuid>}`
  - 4. 写 `currentSession = &session`,持久化到 `sessionFile`(原子写——先写 tmp 再 rename)
  - 5. 返回 session
  - **不调 `os.Chdir`**
- **F12**: `Manager.Exit(ctx, name string, action ExitAction, opts ExitOptions) (*ExitReport, error)`——`ExitAction` 取 `keep` / `remove`;`ExitOptions{DiscardChanges bool}`
  - 1. `mu.Lock()`,取 `active[name]` 与 `currentSession`(若 currentSession.WorktreeName != name 报错,只能退当前)
  - 2. 若 `action=remove` 且 `!opts.DiscardChanges`,调 `hasWorktreeChanges(wt.Path, wt.HeadCommit)`,有变更则 error 返回(`ErrWorktreeHasChanges`)
  - 3. `os.Chdir(session.OriginalCwd)` 兜底(防 session 期间 Bash 残留)
  - 4. `currentSession = nil`,持久化为 `null`(覆写 sessionFile 为空 JSON `null` 字符串)
  - 5. 若 `action=remove`:`git worktree remove --force <wtPath>` → `sleep 100ms` → `git branch -D <branchName>`;`delete active[name]`
  - 6. 返回 `ExitReport{Removed bool, Path string, Branch string}`
- **F13**: `Manager.Remove(ctx, name string, opts ExitOptions)`——独立 remove 入口,允许删除非当前 session 的 Worktree;变更保护同 F12
- **F14**: `Manager.AutoCleanup(ctx, name string) (*AutoCleanupReport, error)`——
  - 1. 取 `active[name]`,`Manual=true` 直接 `keep`
  - 2. `hasWorktreeChanges(wt.Path, wt.HeadCommit)` 返回 false 走 `Remove(name, ExitOptions{DiscardChanges:true})`,报告 `{Kept:false}`
  - 3. 有变更:`Kept:true, Path:wt.Path, Branch:wt.Branch`
- **F15**: `hasWorktreeChanges(wtPath, baseCommit string) bool`——两件事:`git -C <wtPath> status --porcelain` 非空即有未提交;`git -C <wtPath> rev-list --count <baseCommit>..HEAD` >0 即有新增 commit;任一 git 命令本身出错 fail-closed 返回 true(宁可保留)

### explicit cwd 工具改造

- **F16**: 在 `internal/tool` 包定义 ctx key 与帮助函数——
  - `WithCwd(ctx, dir string) context.Context` 把 cwd 注入 ctx
  - `CwdFromCtx(ctx) (string, bool)` 取回
  - `ResolvePath(ctx, p string) string`——若 p 是绝对路径直接返回;否则用 ctx cwd(优先)或进程 cwd 拼相对路径,返回绝对路径
- **F17**: 改造 6 个核心工具支持 ctx cwd——
  - `read_file`、`write_file`、`edit_file`:用 `ResolvePath` 解析 `Path` 参数
  - `glob`:用 `ResolvePath` 解析 `path` 参数
  - `grep`:同 `glob`(参数名可能不同,按现有 schema)
  - `bash`:在 `exec.Cmd` 上设置 `cmd.Dir = ResolvePath(ctx, "")` 即 ctx cwd 或进程 cwd
- **F18**: ctx cwd 注入点——
  - SubAgent isolation:worktree 启动时,在调 `RunToCompletion` 前 `ctx = tool.WithCwd(ctx, wtPath)`
  - TUI `/worktree create` 后用户手动 `Enter` 也注入到主 Agent 的下一次 Run 的 ctx(通过 tui 的 `runOnce` 入口)
- **F19**: 工具 Schema 不变——主 Agent 看到的工具列表与参数与 ch13 完全一致,ctx 注入不暴露 cwd 字段

### SubAgent 集成

- **F20**: 扩展 `subagent.Definition` 增加 `Isolation string` 字段;`parser.go` 解析 frontmatter `isolation:` 字段,合法值 `""` / `"worktree"`,非法值 stderr 警告后回落到 `""`
- **F21**: 改造 `agent.AgentTool.Execute`——当 `def.Isolation == "worktree"` 时走 `executeWithWorktree` 分支:
  - 1. 用 `agent-a<7位随机 hex>` 作为 worktree name(规避同类型并发冲突)
  - 2. 调 `worktreeManager.Create(ctx, name, "HEAD", false)` 创建临时 Worktree
  - 3. 构造 `worktreeNotice` 文本(F22)拼到 task 文本前
  - 4. `ctx = tool.WithCwd(ctx, wt.Path)`
  - 5. 调 `subAgent.RunToCompletion(ctx, subConv, taskWithNotice, events)`
  - 6. 跑完后调 `Manager.AutoCleanup(ctx, name)`,Kept=true 时把 `\n[Worktree 保留在 <path>,分支 <branch>]` 追加到 finalText
  - 7. 返回 finalText 给主 Agent
- **F22**: `buildWorktreeNotice(parentCwd, wtPath string) string` 模板(实际内容大致如下,中文友好)——
  ```
  <worktree-context>
  你当前在一个独立的 Git Worktree 副本中工作,与父 Agent 隔离。
  - 父目录: <parentCwd>
  - 你的工作目录: <wtPath>
  - 父 Agent 提到的绝对路径基于父目录,你需要翻译成本地路径(替换前缀)再读写
  - 编辑文件前,必须先在本地 Worktree 重新 `read_file` 一次,避免使用过时内容
  </worktree-context>
  ```
- **F23**: 后台 SubAgent + isolation 协同——若 `background && isolation:worktree`,Worktree 创建在 `task.Launch` goroutine 内进行,AutoCleanup 也在 goroutine 退出前调用;主 Agent 仍立即拿到 `task_id`

### TUI Slash 命令

- **F24**: `/worktree create <slug>`——调 `Manager.Create(slug, "HEAD", true)` (`Manual=true`),输出 Worktree path + branch
- **F25**: `/worktree list`——遍历 `Manager.List()`,每行格式 `<name>  <path>  <branch>  [active?]`
- **F26**: `/worktree exit [--remove] [--discard]`——退出当前 session;`--remove` 时调 `Exit(name, "remove", {DiscardChanges:discard})`,`--discard` 跳过变更保护
- **F27**: `/worktree remove <slug> [--discard]`——直接调 `Manager.Remove(slug, {...})`
- **F28**: `/worktree enter <slug>`——调 `Manager.Enter(slug)`,把 ctx cwd 写到 TUI 的 `model.activeCwd` 字段,主 Agent 下次 Run 用这个 cwd 注入 ctx
- **F29**: slash 命令属于 `KindLocal`(只读)或 `KindUI`(改 TUI 状态),不进对话历史;输出走 `ui.Println`

### 持久化与恢复

- **F30**: `WorktreeSession` 序列化为 JSON,字段名采用小写下划线;原子写——先写 `<sessionFile>.tmp` 再 `os.Rename`
- **F31**: tilcode 启动时(`NewManager` 内),读 `sessionFile` 反序列化;若文件内容为 `null` 或空,`currentSession=nil`;若 `WorktreePath` 不存在,清空文件并 `currentSession=nil`(stderr 警告 "session worktree gone, cleared")
- **F32**: `--resume` (tilcode 现有恢复入口)读到已有 session 时,把 `activeCwd` 设置到 session.WorktreePath,主 Agent 后续工具调用都按 explicit cwd 走

### 后台过期清理

- **F33**: `Manager.SweepStale(ctx, cutoff time.Time) (removed []string)`——
  - 1. 遍历 `worktreeDir` 子目录
  - 2. **第一层** 名字匹配正则 `^agent-a[0-9a-f]{7}$`(本期只识别 SubAgent 临时模式)
  - 3. **第二层** 目录 mtime > cutoff 跳过;`currentSession.WorktreePath == 子目录` 跳过
  - 4. **第三层** `hasWorktreeChanges(子目录, 该 wt 的 HeadCommit)` 为 true 跳过(fail-closed);额外跑 `git -C <子目录> rev-list --max-count=1 HEAD --not --remotes`,非空跳过(有未推送 commit 也保留)
  - 5. 通过三层的子目录调 `Remove(name, {DiscardChanges:true})`,记入 `removed`
- **F34**: tilcode 启动时跑一次 `go SweepStale(time.Now().Add(-24*time.Hour))`(异步、后台执行),不阻塞启动

### .gitignore 更新

- **F35**: 在项目根 `.gitignore` 追加 `.tilcode/worktrees/` 与 `.tilcode/worktree_session.json` 两行;tilcode 启动时若发现 `.gitignore` 不含这两行,**只警告不修改**(尊重用户配置)

## 非功能需求

- **N1**: 主 Agent 看到的工具列表稳定——ctx 注入不改 schema,既有缓存不抖动
- **N2**: Worktree 创建后设置失败 (F7-F10) 不阻塞创建;主路径只在 git worktree add 本身失败时返回 error
- **N3**: Manager 所有状态变更受 `mu sync.Mutex` 保护;Worktree 内部 git 操作不持锁,避免长锁
- **N4**: `os.Chdir` 在 tilcode 进程内只出现在 `Manager.Exit` 兜底调用;其他地方一律用 explicit cwd
- **N5**: Worktree session 文件被破坏(非法 JSON)启动时只警告并清空,不阻断 tilcode 启动
- **N6**: 与 ch04~ch13 既有测试零破坏——`go test ./...` 全绿
- **N7**: 中文友好——错误消息与命令输出全部中文(对齐 tilcode 其他模块风格)

## 不做的事

- Worktree 间的合并策略(交给上层 `git merge` / `git cherry-pick`)
- 跨 Worktree 代码同步、文件 watcher
- 多 Agent 并行编排 / Agent Team(下一章)
- 主 Agent 用专用 merge 工具(README 章末已说明)
- Plugin 来源的 Worktree 配置
- Windows 平台特殊支持(symlink 行为在 Windows 上不保证;本期 tilcode 以 macOS / Linux 为主)
- 跨 tilcode 进程实例的 Worktree 共享(同一仓库同一时刻只支持一个 tilcode 实例操作 worktree session)
- Worktree 内部 git 操作的 retry / exponential backoff(用一次性 sleep 100ms 解决 lockfile 竞态即可)

## 验收标准

- **AC1**: `worktree.ValidateSlug` 对 `"feature/a"` 通过,对 `"../etc"` / `".."` / `"a//b"` / `"a/b "` 拒绝
- **AC2**: `Manager.Create("alice", "HEAD", true)` 在 `.tilcode/worktrees/alice/` 下落地 Worktree,分支为 `worktree-alice`
- **AC3**: `Manager.Create("team/alice", "HEAD", true)` 在 `.tilcode/worktrees/team+alice/` 下落地,分支 `worktree-team+alice`
- **AC4**: 已存在 worktree 目录时再调 Create 走快速恢复——不调 `git worktree add`,毫秒级返回(单测可断言 git 子进程未启动)
- **AC5**: 创建后设置 A——主仓库存在 `.tilcode/settings.local.yaml` 时,Worktree 内同位置出现该文件
- **AC6**: 创建后设置 B——主仓库 `.husky/` 存在时,Worktree 的 `.git/config` 含 `core.hooksPath`
- **AC7**: 创建后设置 C——主仓库有 `node_modules/` 时,Worktree 内是软链(`Lstat().Mode()&os.ModeSymlink != 0`)
- **AC8**: 创建后设置 D——主仓库有 `.worktreeinclude` 含 `*.env`,且主仓库存在被忽略的 `.env`,Worktree 内出现 `.env`
- **AC9**: `Manager.Enter(name)` **不**改变进程 `os.Getwd()`;返回 session 含正确字段
- **AC10**: `Manager.Exit(name, "remove", {})` 当 Worktree 有未提交修改时,返回 `ErrWorktreeHasChanges`,Worktree 目录仍在
- **AC11**: `Manager.Exit(name, "remove", {DiscardChanges:true})` 显式 discard 时,目录被删,分支被删
- **AC12**: `Manager.AutoCleanup(name)` 对 `Manual=true` 直接 keep;对 `Manual=false` 且无变更直接 remove
- **AC13**: 工具 `read_file` / `write_file` / `edit_file` / `bash` / `glob` / `grep` 在 ctx 注入 cwd 后,以 cwd 为基准解析相对路径(单测断言)
- **AC14**: `bash` 工具在 ctx cwd 注入下,`exec.Cmd.Dir = cwd`(单测 / 集成测试可断言)
- **AC15**: `subagent.Definition.Isolation == "worktree"` 时,`AgentTool.Execute` 创建临时 Worktree、注入 worktree notice、传 ctx cwd、跑完后调 AutoCleanup
- **AC16**: SubAgent + worktree 路径上,子 Agent 写文件不影响主 Agent 工作目录(集成测试或 tmux 实跑可观察)
- **AC17**: `/worktree create alice` slash 命令成功落地 Worktree,`/worktree list` 输出含 alice
- **AC18**: `/worktree exit --remove` 在 Worktree 有未提交修改时报错;加 `--discard` 后成功删除
- **AC19**: `Manager.SweepStale(cutoff)` 只删命名匹配 `agent-a[0-9a-f]{7}` 的目录、跳过当前 session、跳过有变更或有未推送 commit 的目录
- **AC20**: `WorktreeSession` 持久化到 `.tilcode/worktree_session.json`,启动时读取;指向的 Worktree 目录被外部删除后,启动时清空 session 并 stderr 警告
- **AC21**: 项目编译无错误 (`go build ./...`)、所有单元测试通过 (`go test ./...`)、vet 检查通过 (`go vet ./...`)
- **AC22**: tmux 实跑——`tilcode` 启动 + 触发 `isolation:worktree` 子 Agent 改文件 + 验证主目录 `server.py`(若改的是 `server.py`)未变,Worktree 副本里 `server.py` 已变;Worktree 留盘 / 自动清理符合预期


