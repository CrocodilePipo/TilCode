# Worktree 隔离 Tasks

## 文件清单

| 操作 | 文件 | 职责 |
|------|------|------|
| 新建 | `internal/worktree/slug.go` | ValidateSlug + flatSlug |
| 新建 | `internal/worktree/slug_test.go` | Slug 校验单测 |
| 新建 | `internal/worktree/session.go` | WorktreeSession + JSON 原子持久化 |
| 新建 | `internal/worktree/git.go` | gitCmd + hasWorktreeChanges + resolveHeadShaFromFS |
| 新建 | `internal/worktree/git_test.go` | git helper 单测 |
| 新建 | `internal/worktree/manager.go` | Manager 类型 + 构造 + List/Get/CurrentSession |
| 新建 | `internal/worktree/create.go` | Create + 快速恢复 + post-creation setup A/B/C/D |
| 新建 | `internal/worktree/create_test.go` | Create + setup 单测 |
| 新建 | `internal/worktree/lifecycle.go` | Enter / Exit / Remove / AutoCleanup |
| 新建 | `internal/worktree/lifecycle_test.go` | 生命周期单测 |
| 新建 | `internal/worktree/sweep.go` | SweepStale + 三层过滤 |
| 新建 | `internal/worktree/sweep_test.go` | SweepStale 单测 |
| 新建 | `internal/worktree/manager_test.go` | NewManager + session 持久化测试 |
| 新建 | `internal/tool/ctx.go` | WithCwd / CwdFromCtx / ResolvePath |
| 新建 | `internal/tool/ctx_test.go` | ResolvePath 单测 |
| 修改 | `internal/tool/read_file.go` | 用 ResolvePath 解析 path |
| 修改 | `internal/tool/write_file.go` | 用 ResolvePath 解析 path |
| 修改 | `internal/tool/edit_file.go` | 用 ResolvePath 解析 path |
| 修改 | `internal/tool/glob.go` | 用 ResolvePath 解析 root |
| 修改 | `internal/tool/grep.go` | 用 ResolvePath 解析 path |
| 修改 | `internal/tool/bash.go` | cmd.Dir = ResolvePath(ctx,"") |
| 修改 | `internal/subagent/definition.go` | Definition 加 Isolation 字段 |
| 修改 | `internal/subagent/parser.go` | 解析 isolation: frontmatter |
| 修改 | `internal/subagent/parser_test.go` | 增加 isolation 单测 |
| 新建 | `internal/agent/agent_worktree.go` | WorktreeManager 接口 + executeWithWorktree + buildWorktreeNotice |
| 修改 | `internal/agent/agent_tool.go` | 增加 wtMgr 字段 + isolation 分支 |
| 新建 | `internal/agent/agent_worktree_test.go` | executeWithWorktree 单测(用 stub Manager) |
| 修改 | `internal/command/ui.go` | 加 WorktreeAccessor 接口 + WorktreeSummary |
| 新建 | `internal/command/builtin_worktree.go` | /worktree handler + 子命令解析 |
| 修改 | `internal/command/builtins.go` | 注册 /worktree |
| 修改 | `internal/command/builtins_test.go` | 加 worktree 注册测试 |
| 新建 | `internal/tui/worktree_adapter.go` | 实现 WorktreeAccessor 适配 worktree.Manager |
| 修改 | `internal/tui/tui.go` | worktreeMgr / activeCwd 字段 + 注入 ctx |
| 修改 | `cmd/tilcode/main.go` | 构造 Manager + 注入 AgentTool / TUI + SweepStale |
| 修改 | `.gitignore` | 追加 .tilcode/worktrees/ + worktree_session.json |

## T1: Slug 校验

**文件:** `internal/worktree/slug.go` + `internal/worktree/slug_test.go`
**依赖:** 无
**步骤:**
1. 创建包 `worktree`,加包注释
2. 实现 `ValidateSlug(name string) error`,规则:非空、长度 ≤ 64、按 `/` 切段后每段匹配 `^[a-zA-Z0-9._-]+$` 且不能是 `.` 或 `..`、无连续 `//`、无首末 `/`
3. 实现 `FlatSlug(name string) string`:`strings.ReplaceAll(name, "/", "+")`
4. 写测试覆盖合法/非法 case:`alice`、`team/alice`、`v1.0`、`a_b`(合法);空、超长、`..`、`./x`、`a//b`、`/x`、`a/`、`a b`、`a;b`(非法)

**验证:** `go test ./internal/worktree/ -run TestValidateSlug -v`

## T2: WorktreeSession 持久化

**文件:** `internal/worktree/session.go`
**依赖:** T1
**步骤:**
1. 定义 `WorktreeSession` 结构,字段按 spec F3,JSON tag 小写下划线
2. 实现 `loadSession(path string) (*WorktreeSession, error)`:文件不存在返回 (nil, nil);内容为 `null` 或空返回 (nil, nil);JSON 解析失败返回 error
3. 实现 `saveSession(path string, s *WorktreeSession) error`:s=nil 时写 `null`;原子写——先写 `path+".tmp"` 再 `os.Rename`
4. 实现 `clearSession(path string)`(等同 `saveSession(path, nil)`)

**验证:** 在 manager_test.go T9 中覆盖

## T3: Git helper

**文件:** `internal/worktree/git.go` + `internal/worktree/git_test.go`
**依赖:** 无
**步骤:**
1. 实现 `gitCmd(workDir string, args ...string) *exec.Cmd`:`exec.Command("git", args...)`,设置 `cmd.Dir = workDir`,`cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=")`,`cmd.Stdin = nil`
2. 实现 `runGit(ctx context.Context, workDir string, args ...string) (string, error)`:`exec.CommandContext`,返回 stdout 字符串(去 trailing 换行)
3. 实现 `hasWorktreeChanges(wtPath, baseCommit string) bool`:① `git -C status --porcelain` 非空 ② `git -C rev-list --count <baseCommit>..HEAD` >0;任一 git 命令本身出错 fail-closed 返回 true
4. 实现 `resolveHeadShaFromFS(wtPath string) (string, bool)`:读 `wtPath/.git` 取 `gitdir: <path>`,读 `<gitdir>/HEAD`,若是 `ref: refs/heads/<name>`,读 `<gitdir>/<refpath>` 拿 SHA;失败返回 ("", false)
5. 测试:用一个临时 git 仓库做真实 Worktree,断言上述函数行为

**验证:** `go test ./internal/worktree/ -run TestGitHelper -v`

## T4: Manager 构造

**文件:** `internal/worktree/manager.go` + `internal/worktree/manager_test.go`
**依赖:** T2, T3
**步骤:**
1. 定义 `Manager` 结构(spec F4 字段) + 类型常量 `defaultSymlinkDirs = []string{"node_modules", ".venv", "vendor"}`
2. 实现 `NewManager(repoRoot string) (*Manager, error)`:
   - `repoRoot, _ = filepath.Abs(repoRoot)`
   - 跑 `git -C <repoRoot> rev-parse --show-toplevel`,输出与 repoRoot 不匹配则返回 error
   - 初始化 worktreeDir、sessionFile、active=map
   - `os.MkdirAll(worktreeDir, 0o755)`
   - `loadSession(sessionFile)`;若 session 非 nil 但其 WorktreePath 不存在,清空 session 并 stderr 警告
   - 扫描 worktreeDir 子目录,对每个非空目录用 `resolveHeadShaFromFS` 填 `active`(快速恢复路径,不调 git)
3. 实现 `List() []*Worktree`(按 name 排序)、`Get(name) (*Worktree, bool)`、`CurrentSession() *WorktreeSession`
4. 测试:在临时 git 仓库构造 Manager,断言 worktreeDir 创建、空 session 时 CurrentSession=nil、预放 session 文件能被加载、Worktree 目录不存在时 session 被清空

**验证:** `go test ./internal/worktree/ -run TestManagerConstruct -v`

## T5: Create + 快速恢复 + 创建后设置

**文件:** `internal/worktree/create.go` + `internal/worktree/create_test.go`
**依赖:** T4
**步骤:**
1. 实现 `Manager.Create(ctx, name, baseRef string, manual bool) (*Worktree, error)`:
   - `ValidateSlug(name)` 不通过即 error
   - 加锁;`active[name]` 存在即 error
   - 算 `flatSlug`、`wtPath`、`branchName`
   - 若 `wtPath` 存在(`os.Stat` 成功),用 `resolveHeadShaFromFS` 取 sha,构造 Worktree 放 active,**直接返回**(快速恢复,跳过 setup)
   - 否则跑 `git worktree add -B <branch> <wtPath> <baseRef>`,用 `gitCmd`
   - 失败时:删除已创建的目录,返回 error
   - 调 `performPostCreationSetup(repoRoot, wtPath, m.symlinkDirs)`,失败仅 stderr 警告
   - 跑 `git -C <wtPath> rev-parse HEAD` 拿 headSha
   - 构造 Worktree 放 active,返回
2. 实现 `performPostCreationSetup(repoRoot, wtPath string, symlinkDirs []string) error`:四个子函数:
   - `copyLocalConfigs(repoRoot, wtPath)`:对 `.tilcode/config.yaml` / `.tilcode/settings.local.yaml`,若主仓存在且 Worktree 不存在,`copyFile`
   - `setupGitHooks(repoRoot, wtPath)`:优先 `.husky/`,回退 `git -C <repoRoot> config --get core.hooksPath` 拿主仓配置,若有值跑 `git -C <wtPath> config core.hooksPath <绝对路径>`
   - `symlinkLargeDirs(repoRoot, wtPath, symlinkDirs)`:对每个目录若主仓存在且 Worktree 不存在,`os.Symlink(abs(repoRoot/dir), wtPath/dir)`
   - `copyIncludedIgnored(repoRoot, wtPath)`:读 `.worktreeinclude` 模式;跑 `git -C <repoRoot> ls-files --others --ignored --exclude-standard --directory` 列出忽略文件;每个文件用 `filepath.Match` 对模式;命中则 `copyFile` 到 Worktree
   - 每个子函数失败只往 stderr 写一行 `worktree: setup <step>: <err>` 警告,继续下个步骤
3. 测试:在临时 git 仓库覆盖:Create 成功后目录存在、分支存在、设置 A 复制 settings.local.yaml、设置 C 软链 node_modules、设置 D 按 .worktreeinclude 复制 .env;快速恢复路径不调 git(用 mock 或者断言 wt 已在 active 中再 Create 走 quick path——既有 active 直接 error,这里测试已存在目录但 active 为空时的 quick path)

**验证:** `go test ./internal/worktree/ -run TestCreate -v`

## T6: Enter / Exit / Remove / AutoCleanup

**文件:** `internal/worktree/lifecycle.go` + `internal/worktree/lifecycle_test.go`
**依赖:** T5
**步骤:**
1. 实现 `ExitAction`/`ExitOptions`/`ExitReport`/`AutoCleanupReport` 类型与 `ErrWorktreeHasChanges`
2. 实现 `Manager.Enter(ctx, name string) (*WorktreeSession, error)`:
   - 加锁取 active[name]
   - `os.Getwd()` 取原 cwd
   - `git -C <repoRoot> rev-parse --abbrev-ref HEAD` 与 `git -C <repoRoot> rev-parse HEAD` 取原状态(失败用空字符串兜底)
   - 生成 sessionID(`fmt.Sprintf("%x", time.Now().UnixNano())` 或者用 `crypto/rand` 8 字节 hex)——选 `crypto/rand` 保证唯一
   - 写 currentSession 字段,持久化 saveSession
3. 实现 `Manager.Exit(ctx, name, action, opts) (*ExitReport, error)`:
   - 加锁;校验 currentSession 非空且 WorktreeName==name;否则 error
   - 取 active[name];若 nil error
   - action=remove 且 !opts.DiscardChanges:调 hasWorktreeChanges,true 则返回 ErrWorktreeHasChanges
   - `os.Chdir(currentSession.OriginalCwd)` 兜底(忽略错误)
   - currentSession = nil,saveSession(nil)
   - action=remove:`git worktree remove --force <path>`,`time.Sleep(100ms)`,`git branch -D <branch>`,delete active[name]
   - 返回 ExitReport
4. 实现 `Manager.Remove(ctx, name string, opts) error`:类似 Exit 的 remove 分支,但允许非当前 session;变更保护同
5. 实现 `Manager.AutoCleanup(ctx, name) (*AutoCleanupReport, error)`:
   - 取 active[name];Manual=true 直接 Kept=true 返回(带 Path/Branch)
   - hasWorktreeChanges=false 调 Remove(name, {DiscardChanges:true}),返回 Kept=false
   - 有变更:Kept=true,返回 Path/Branch
6. 测试:Enter 不改进程 cwd、Exit 切回 cwd、Exit remove 变更保护、AutoCleanup Manual/无变更/有变更三种分支

**验证:** `go test ./internal/worktree/ -run TestLifecycle -v`

## T7: SweepStale

**文件:** `internal/worktree/sweep.go` + `internal/worktree/sweep_test.go`
**依赖:** T6
**步骤:**
1. 在 sweep.go 定义 `var ephemeralPattern = regexp.MustCompile(\`^agent-a[0-9a-f]{7}$\`)`
2. 实现 `Manager.SweepStale(ctx, cutoff time.Time) (removed []string)`:
   - 遍历 `os.ReadDir(worktreeDir)`
   - 对每个目录:不匹配 pattern 跳过;mtime > cutoff 跳过;currentSession.WorktreePath==此路径跳过
   - 跑 `hasWorktreeChanges(子路径, "HEAD")`(base 用 HEAD 比较是否有自己提交的 commit——README 说要查未提交修改 + 未推送 commit;这里 base 用 head 等价于只查 status,unpushed 单独跑)
   - 实际实现:① status --porcelain 非空跳过 ② `git rev-list --max-count=1 HEAD --not --remotes` 非空跳过
   - 通过的:调 Remove(name, {DiscardChanges:true}),记 removed
3. 实现 `RandomAgentName() string`(返回 `"agent-a" + 7位随机 hex`),用 `crypto/rand` 4 字节 → hex 截前 7 位
4. 测试:构造三个目录(匹配模式无变更、匹配模式有变更、不匹配模式),SweepStale 只删第一个

**验证:** `go test ./internal/worktree/ -run TestSweep -v`

## T8: tool ctx

**文件:** `internal/tool/ctx.go` + `internal/tool/ctx_test.go`
**依赖:** 无(并行 T1-T7)
**步骤:**
1. 在 internal/tool/ctx.go 定义 `type ctxKey int; const ctxKeyCwd ctxKey = 1`
2. 实现 `WithCwd(ctx, dir string) context.Context`:`dir==""` 时返回 ctx 不变;否则 `context.WithValue(ctx, ctxKeyCwd, dir)`
3. 实现 `CwdFromCtx(ctx) (string, bool)`
4. 实现 `ResolvePath(ctx context.Context, p string) string`:
   - `p` 为空:返回 ctx cwd 或 os.Getwd 兜底
   - `filepath.IsAbs(p)`:返回 p
   - 否则:base = ctx cwd 或 os.Getwd 兜底;`filepath.Join(base, p)`
5. 测试:覆盖三种 path、ctx 无 cwd 时回落到进程 cwd、空字符串返回 cwd 本身

**验证:** `go test ./internal/tool/ -run TestCtx -v`

## T9: 改造 6 个核心工具

**文件:** `internal/tool/{bash,read_file,write_file,edit_file,glob,grep}.go`
**依赖:** T8
**步骤:**
1. `read_file.go`:在 `os.Stat(a.Path)` 前 `abs := ResolvePath(ctx, a.Path)`,后续用 abs;`os.ReadFile(abs)` 同
2. `write_file.go`:同样改造 path 参数;若需要 MkdirAll 时也用 abs
3. `edit_file.go`:同样
4. `glob.go`:`root := a.Path`,若空设 `"."`;然后 `root = ResolvePath(ctx, root)`;`filepath.WalkDir(root, ...)` 用 abs root;返回路径仍按相对 root 输出(保持现有行为)
5. `grep.go`:与 glob 同
6. `bash.go`:在 `shellCommand` 返回 cmd 之后,设 `cmd.Dir = ResolvePath(ctx, "")`(空字符串解析为 cwd 本身)
7. 不改 Schema(Parameters() 不变),不改 Description
8. 单测可放 `tool_test.go` / 新增 ctx_test.go——构造 ctx WithCwd 到临时目录,在临时目录里准备文件,调工具断言读到对应内容

**验证:** `go test ./internal/tool/ -v`

## T10: subagent.Definition.Isolation

**文件:** `internal/subagent/{definition,parser,parser_test}.go`
**依赖:** 无
**步骤:**
1. `definition.go`:`Definition` 加 `Isolation string` 字段
2. `parser.go`:`agentFM` 加 `Isolation string \`yaml:"isolation,omitempty"\``;解析时校验合法值 `""` / `"worktree"`,非法值 stderr 警告并回落 `""`,把结果填到 `def.Isolation`
3. `parser_test.go`:增加测试覆盖 `isolation: worktree` 解析成功、`isolation: gibberish` 警告并回落空

**验证:** `go test ./internal/subagent/ -run TestParse -v`

## T11: WorktreeManager 接口 + executeWithWorktree

**文件:** `internal/agent/agent_worktree.go` + `internal/agent/agent_worktree_test.go`
**依赖:** T6, T8, T10
**步骤:**
1. 新建 `agent_worktree.go`,定义接口:
   ```go
   type WorktreeManager interface {
       Create(ctx context.Context, name, baseRef string, manual bool) (worktreeInfo, error)
       AutoCleanup(ctx context.Context, name string) (autoCleanupReport, error)
   }
   ```
   ——注意 worktreeInfo / autoCleanupReport 是为了避免反向依赖,本包内定义简化结构;实际由 tui 包写适配器把 `*worktree.Manager` 包成这个接口
2. 更简化:直接让 agent 包导入 `tilcode/internal/worktree`,接口替换为 `*worktree.Manager`(worktree 包不依赖 agent,无导入循环)——选这个,代码更简单
3. 实现 `buildWorktreeNotice(parentCwd, wtPath string) string`(按 spec F22 模板)
4. 实现 `randomAgentName() string`,委托给 `worktree.RandomAgentName()`
5. 实现 `executeWithWorktree(ctx, parent *Agent, def *subagent.Definition, subAgent *Agent, subConv *conversation.Conversation, prompt string, events chan<- Event) (string, error)`(从 agent_tool 中提取出主体逻辑):
   - 生成 name = randomAgentName()
   - wt, err := m.Create(ctx, name, "HEAD", false);err 处理
   - cwd, _ := os.Getwd()
   - notice = buildWorktreeNotice(cwd, wt.Path)
   - 把 notice 与 prompt 拼:taskText = notice + "\n\n" + prompt
   - ctx = tool.WithCwd(ctx, wt.Path)
   - finalText, err := subAgent.RunToCompletion(ctx, subConv, taskText, events)
   - report, _ := m.AutoCleanup(ctx, name)
   - 若 report.Kept,把保留信息追加到 finalText
   - 返回 finalText, err
6. 单测:用一个真实临时 git 仓库构造 worktree.Manager;subAgent 用 mock provider(返回空文本即结束);断言 wt.Path 被传到 ctx、AutoCleanup 被调用

**验证:** `go test ./internal/agent/ -run TestExecuteWithWorktree -v`

## T12: AgentTool 接入 isolation 分支

**文件:** `internal/agent/agent_tool.go`
**依赖:** T11
**步骤:**
1. AgentTool 加字段 `wtMgr *worktree.Manager`
2. `NewAgentTool(catalog, taskMgr, parent, bgEnabled, wtMgr)`——签名末尾追加 wtMgr(允许 nil 表示不启用)
3. 在 Execute 内 `def.Isolation == "worktree"` 时:
   - 若 `t.wtMgr == nil`,返回 IsError "worktree manager not configured"
   - 若 `background == true`,把 worktree 创建/清理放到 task.Manager 的 Launch goroutine 内——目前 task.Manager.Launch 已经 take subAgent + subConv + task,需要让 Launch 支持「跑前做一件事、跑后做一件事」的钩子。本期最小改动:**当 isolation:worktree && background 时,不通过 task.Manager,而是先在 inline 路径下创建 worktree,然后把封装好的 wrapper subAgent 用 Launch 跑**,wrapper subAgent 的 RunToCompletion 包到一个 closure 里调 AutoCleanup
   - 实际更简洁的做法:不支持 isolation + background 组合,首次实现里 isolation+background 强制走 inline 路径(超时仍切后台,但 worktree 创建/清理在 AgentTool 内做)
   - 决策:**本期 isolation:worktree 时强制前台同步**(忽略 background 字段);AgentTool 在 def.Isolation=="worktree" 时即使 background=true 也走 inline 分支;tool_result 返回最终文本
4. 在 inline 路径前,若 `def.Isolation == "worktree"`,调 `executeWithWorktree(ctx, t.parent, def, subAgent, subConv, a.Prompt, events)` 替代直接 RunToCompletion
5. 改 `cmd/tilcode/main.go` 的 `NewAgentTool` 调用,传入 wtMgr

**验证:** `go test ./internal/agent/ -v`

## T13: command 包加 WorktreeAccessor + /worktree handler

**文件:** `internal/command/ui.go` + `internal/command/builtin_worktree.go` + `internal/command/builtins.go` + `internal/command/builtins_test.go`
**依赖:** T6
**步骤:**
1. `ui.go`:加 `WorktreeSummary` 结构 + `WorktreeAccessor` 接口(spec F24-F28 所列方法);UI 接口加 `WorktreeAccessor() WorktreeAccessor`;nopUI 实现返回 nil
2. `builtin_worktree.go`:实现 `handleWorktree(ctx, ui, args string) error`——args 是 `/worktree` 后面的全部尾随字符串;split:子命令 + 其余参数
   - `create <slug>` → `ui.WorktreeAccessor().Create(ctx, slug)`,输出 `Worktree 已创建: <path> (分支 <branch>)`
   - `list` → 遍历 List(),按格式输出
   - `enter <slug>` → `Enter(ctx, slug)`,输出 `已进入 <slug>: <path>`
   - `exit [--remove] [--discard]` → 解析 flag,调 Exit
   - `remove <slug> [--discard]` → 调 Remove
   - 未知子命令报错
3. `builtins.go`:注册 `&Command{Name:"worktree", Kind:KindLocal, Handler: <wrapper>}`——wrapper 把 ctx + args 传给 handleWorktree(args 通过 Parse 已经被丢弃,这里换个机制——见步骤 4)
4. **注意:** `command.Parse` 当前对 `/worktree create foo` 返回 `("", true)` 因为有参数。需要给 `Command` 加可选 `WantsArgs bool` 字段,Parse 与 dispatch 联动让带参数的命令调 handler 时把 args 传进去。或者改 handler 签名让 worktree 子命令本质上也走 KindPrompt(注入到对话),那太重。**最小改动:在 command 包加 `ParseWithArgs(input string) (name, args string, isSlash bool)`,dispatch 时若命中 WantsArgs=true 的 command,用 ParseWithArgs 取到 args 传给 handler。**
5. 改造方式:`Command` 加可选字段 `ArgsHandler func(ctx, ui, args string) error`;Registry.Lookup 时若命中支持 args 的命令则走 ArgsHandler;dispatcher 在 Lookup 失败时 fall back to 找带参数命令——本期最小:让 Parse 解析时记录 args,handler 通过新增接口拿到;改 dispatch
6. 实际最简单的方式:在 `command.UI` 接口加一个 `LastSlashArgs() string`,TUI 在 dispatchSlash 入口塞;或者改 Parse + dispatchSlash 让带参的命令调一个特殊 handler。**最终决定:重构 Parse 让 `/cmd args` 返回 `(name="cmd", args="args", isSlash=true)`(去掉「带参数 → 让 lookup miss」语义);Command 加 `Args string` 透传方式——但这是个较大改动。**
7. **退一步**:让 `/worktree` 自己作为一级命令接收所有尾随字符——`ParseSlash` 在 dispatch.go 改:命中带参数命令时,把尾随字符串通过 context.Value 传给 handler;handler 通过新增的 `command.ArgsFromCtx(ctx)` 取
8. **最终方案(最小改动):**
   - 修改 `command/dispatch.go`(或 TUI 调 dispatch 的入口):在 dispatchSlash 解析输入时,若命令为 `worktree`(用现有逻辑分 head/tail),把 tail 作为 ctx value(`ctxKeyArgs`)传给 handler
   - 在 command 包加 `WithArgs(ctx, args) / ArgsFromCtx(ctx)`
   - Parse 函数需要更新——让带 head=worktree 时即使有 tail 也返回 head=worktree;通过单独的 Parser 走特例
9. 测试:测试 handleWorktree 分发逻辑(用 stub UI / stub Accessor)

**验证:** `go test ./internal/command/ -run TestWorktree -v`

## T14: TUI 适配 + 注入 ctx

**文件:** `internal/tui/worktree_adapter.go` + `internal/tui/tui.go`
**依赖:** T11, T13
**步骤:**
1. `worktree_adapter.go`:实现 `WorktreeAccessor` 接口,内部持 `*worktree.Manager`,把方法转发并组装 `WorktreeSummary` 列表
2. `tui.go`:Model 加字段 `worktreeMgr *worktree.Manager`、`activeCwd string`(空表示进程 cwd)
3. `tui.New` 接收 `WorktreeMgr *worktree.Manager`(TUIParams 加字段);构造时若 manager 的 CurrentSession() 非 nil,设 m.activeCwd = session.WorktreePath
4. 实现 `WorktreeAccessor()` 方法返回 worktree_adapter 实例
5. 在主 Agent Run 调用入口(找 tui.go 里 `agent.Run(ctx, conv, mode)` 调用点),前置 `ctx = tool.WithCwd(ctx, m.effectiveCwd())`
6. `effectiveCwd()`:若 activeCwd 非空返回 activeCwd,否则返回 os.Getwd() 结果
7. WorktreeAccessor.Enter 内部既调 Manager.Enter,又把 activeCwd 更新——这需要 TUI Model 提供 setter;在 adapter 里把 setter 传入

**验证:** `go build ./...` 通过;`/worktree create x` + `/worktree enter x` + Read file(相对路径) 在 worktree 内成功

## T15: 主 main 接入

**文件:** `cmd/tilcode/main.go` + `.gitignore`
**依赖:** T4-T14 全部
**步骤:**
1. main.go:在 `subagentCatalog := subagent.LoadCatalog(root)` 后加:
   ```go
   worktreeMgr, werr := worktree.NewManager(root)
   if werr != nil {
       fmt.Fprintln(os.Stderr, "Worktree 管理器降级:", werr)
   } else {
       go worktreeMgr.SweepStale(context.Background(), time.Now().Add(-24*time.Hour))
   }
   ```
2. `NewAgentTool` 调用末尾追加 `worktreeMgr` 参数
3. `tui.New` TUIParams 新增 `WorktreeMgr: worktreeMgr`
4. `.gitignore` 追加:
   ```
   # ch14: Worktree 隔离副本(仅供 SubAgent 与手动管理使用)
   .tilcode/worktrees/
   .tilcode/worktree_session.json
   ```

**验证:** `go build ./...`、`go vet ./...`、`go test ./...` 全过

## T16: 端到端 tmux 验证

**文件:** 无代码修改,运行测试
**依赖:** T15
**步骤:**
1. `go build -o ./tilcode ./cmd/tilcode`
2. 准备项目级自定义 Agent `.tilcode/agents/worktree-writer.md`(详见 checklist 场景 1)
3. tmux 启动 tilcode,跑 checklist 端到端场景
4. 通过即标记 T16 完成

**验证:** 见 checklist.md 场景 1-6

## 执行顺序

```
T1 (slug)
  ↓
T2 (session) — T3 (git helper) — T8 (tool/ctx)
                                    ↓
T4 (manager construct)          T9 (改造 6 tools)
  ↓
T5 (create + setup)
  ↓
T6 (lifecycle)
  ↓
T7 (sweep)
  ↓
T10 (subagent.Isolation)
  ↓
T11 (agent_worktree + executeWithWorktree)
  ↓
T12 (AgentTool 接入)
  ↓
T13 (/worktree command) — T14 (TUI 接入)
                              ↓
T15 (main.go + .gitignore)
  ↓
T16 (tmux 端到端)
```

T1/T2/T3/T8 之间可并行;其余按依赖顺序。


