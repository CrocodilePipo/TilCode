# Worktree 隔离 Checklist

> 每一项通过运行代码或观察行为来验证,聚焦系统行为。

## 实现完整性

### worktree 包

- [ ] internal/worktree 包存在且编译通过(验证:`go build ./internal/worktree/...`)
- [ ] `ValidateSlug` 对合法/非法 case 行为符合 spec F1(验证:`go test ./internal/worktree/ -run TestValidateSlug -v`)
- [ ] `FlatSlug("team/alice") == "team+alice"`(验证:同上)
- [ ] `WorktreeSession` JSON 序列化/反序列化字段名为下划线小写(验证:`go test ./internal/worktree/ -run TestSession -v`)
- [ ] `saveSession` 原子写——失败前不破坏既有文件;`saveSession(nil)` 写入 `null`(验证:同上)
- [ ] `gitCmd` 设置 `GIT_TERMINAL_PROMPT=0` + `GIT_ASKPASS=""`、Stdin=nil(验证:`go test ./internal/worktree/ -run TestGitCmd -v`)
- [ ] `hasWorktreeChanges` 在临时 git 仓库内:无修改返回 false;改一个文件返回 true;git 命令出错 fail-closed 返回 true(验证:同上)
- [ ] `resolveHeadShaFromFS` 在真实 worktree 路径下返回 commit SHA(验证:`go test ./internal/worktree/ -run TestResolveHead`)
- [ ] `NewManager` 校验 repoRoot 是 git 仓库;非 git 目录返回 error(验证:`go test ./internal/worktree/ -run TestNewManager -v`)
- [ ] `NewManager` 加载已存在的 session 文件;指向不存在目录的 session 自动清空(验证:同上)
- [ ] `Manager.Create("alice", "HEAD", true)` 在 `.tilcode/worktrees/alice/` 下落地 + 分支 `worktree-alice`(验证:`go test ./internal/worktree/ -run TestCreate`)
- [ ] `Manager.Create("team/alice", ...)` 落地 `.tilcode/worktrees/team+alice/` + 分支 `worktree-team+alice`(验证:同上)
- [ ] `Manager.Create` 目录已存在时走快速恢复(不调 git;active 立即就绪)(验证:同上)
- [ ] `Manager.Create` 已 active 名字时再 Create 返回错误(验证:同上)
- [ ] 创建后设置 A——`.tilcode/settings.local.yaml` 被复制到 Worktree(验证:同上,需在测试 fixture 准备文件)
- [ ] 创建后设置 B——主仓 `.husky/` 存在时 Worktree git config 含 core.hooksPath(验证:`go test ./internal/worktree/ -run TestSetupHooks`)
- [ ] 创建后设置 C——主仓 node_modules 存在时 Worktree 内为软链(`Lstat().Mode()&os.ModeSymlink != 0`)(验证:`go test ./internal/worktree/ -run TestSymlink`)
- [ ] 创建后设置 D——主仓 `.worktreeinclude` 模式命中的 ignored 文件被复制到 Worktree(验证:`go test ./internal/worktree/ -run TestIncludeIgnored`)
- [ ] `Manager.Enter(name)` 不改变进程 `os.Getwd()`,返回 session 含 OriginalCwd/WorktreePath/SessionID 等字段(验证:`go test ./internal/worktree/ -run TestEnter`)
- [ ] `Manager.Enter` 持久化 session 到 `.tilcode/worktree_session.json`(验证:同上)
- [ ] `Manager.Exit(name, "remove", {})` 有变更时返回 `ErrWorktreeHasChanges`,Worktree 目录仍在(验证:`go test ./internal/worktree/ -run TestExit`)
- [ ] `Manager.Exit(name, "remove", {DiscardChanges:true})` 成功删除 Worktree + 分支;session 文件被清空(验证:同上)
- [ ] `Manager.Exit` 调用了 `os.Chdir(originalCwd)` 兜底(验证:测试时改进程 cwd 后调 Exit,断言 cwd 回到 original)
- [ ] `Manager.Remove(name, {})` 与 Exit 的 remove 分支一致,但允许非当前 session(验证:同上)
- [ ] `Manager.AutoCleanup` 对 Manual=true 直接 Kept=true(验证:`go test ./internal/worktree/ -run TestAutoCleanup`)
- [ ] `Manager.AutoCleanup` 无变更时 Remove 并返回 Kept=false;有变更返回 Kept=true(验证:同上)
- [ ] `Manager.SweepStale` 第一层只识别 `agent-a[0-9a-f]{7}` 模式;手动命名跳过(验证:`go test ./internal/worktree/ -run TestSweepStale`)
- [ ] `Manager.SweepStale` 跳过当前 session 的目录(验证:同上)
- [ ] `Manager.SweepStale` 有未提交修改 / 未推送 commit 的目录跳过(fail-closed)(验证:同上)
- [ ] `worktree.RandomAgentName` 返回形如 `agent-a[0-9a-f]{7}` 的字符串(验证:`go test ./internal/worktree/ -run TestRandomAgentName`)

### tool 包 ctx 改造

- [ ] `tool.WithCwd` / `CwdFromCtx` / `ResolvePath` 三函数存在(验证:`go test ./internal/tool/ -run TestCtx -v`)
- [ ] `ResolvePath` 对绝对路径直接返回;对相对路径用 ctx cwd 或 os.Getwd 拼接(验证:同上)
- [ ] `read_file(path="a.txt")` 在 ctx WithCwd=tmpDir 下读 tmpDir/a.txt(验证:`go test ./internal/tool/ -run TestReadFileCwd`)
- [ ] `write_file(path="a.txt")` + ctx cwd 同上(验证:同上)
- [ ] `edit_file(path="a.txt")` + ctx cwd 同上(验证:同上)
- [ ] `bash(command="pwd")` + ctx cwd 输出 cwd 路径(验证:`go test ./internal/tool/ -run TestBashCwd`)
- [ ] `glob(pattern="*.txt")` + ctx cwd 在 cwd 内搜索(验证:`go test ./internal/tool/ -run TestGlobCwd`)
- [ ] `grep` + ctx cwd 同上(验证:`go test ./internal/tool/ -run TestGrepCwd`)
- [ ] 工具 schema 不变——`Parameters()` 不含新字段(验证:对比 ch13 测试快照,或断言 keys)

### subagent 包扩展

- [ ] `subagent.Definition` 含 `Isolation string` 字段(验证:`go test ./internal/subagent/ -run TestDefinition`)
- [ ] `ParseDefinition` 正确解析 `isolation: worktree`(验证:`go test ./internal/subagent/ -run TestParseIsolation -v`)
- [ ] 非法 `isolation` 值时 stderr 警告并回落 `""`(验证:同上)
- [ ] 既有定义不写 isolation 时 `Isolation==""`(验证:同上)

### agent 包扩展

- [ ] `agent.AgentTool` 含 `wtMgr *worktree.Manager` 字段;`NewAgentTool` 签名末尾接收 wtMgr(验证:`go build ./internal/agent/...`)
- [ ] `agent.executeWithWorktree` 调用 Manager.Create + AutoCleanup,期间通过 ctx 传 wt.Path(验证:`go test ./internal/agent/ -run TestExecuteWithWorktree -v`)
- [ ] `buildWorktreeNotice` 输出含 `<worktree-context>` 标签 + 父目录 + 工作目录(验证:同上)
- [ ] `AgentTool.Execute` 在 `def.Isolation=="worktree"` 时走 worktree 分支(验证:同上)
- [ ] `AgentTool.Execute` 在 `wtMgr==nil` 且 isolation=worktree 时返回 IsError(验证:同上)
- [ ] `AgentTool.Execute` 在 isolation=worktree + background=true 时强制走前台路径(验证:同上)

### command 包扩展

- [ ] `command.WorktreeSummary` 与 `WorktreeAccessor` 接口存在(验证:`go build ./internal/command/...`)
- [ ] `UI` 接口加 `WorktreeAccessor() WorktreeAccessor` 方法;nopUI 返回 nil(验证:同上)
- [ ] `/worktree` 命令被注册,Lookup 命中(验证:`go test ./internal/command/ -run TestBuiltinsRegistered`)
- [ ] `handleWorktree` 分发子命令 create/list/enter/exit/remove(验证:`go test ./internal/command/ -run TestHandleWorktree -v`)
- [ ] `handleWorktree` 在 UI.WorktreeAccessor() 返回 nil 时报错(验证:同上)

### tui 包扩展

- [ ] tui.Model 含 `worktreeMgr *worktree.Manager` 与 `activeCwd string` 字段(验证:`go build ./internal/tui/...`)
- [ ] tui.New 接收 WorktreeMgr 参数;启动时若 Manager.CurrentSession() 非 nil,设 activeCwd=session.WorktreePath(验证:`go test ./internal/tui/`)
- [ ] 主 Agent Run 前 ctx 注入 cwd——可通过日志或 mock provider 断言 tool 调用收到的 cwd(验证:同上)
- [ ] worktree_adapter 实现 WorktreeAccessor 接口(验证:`go build ./...`)

### main 接入

- [ ] cmd/tilcode/main.go 构造 Manager,失败 stderr 警告 + 降级(验证:`go build ./...`)
- [ ] NewAgentTool 调用末尾追加 worktreeMgr(验证:同上)
- [ ] tui.New 接收 WorktreeMgr(验证:同上)
- [ ] 启动时异步跑 SweepStale(验证:用 grep 检查代码)
- [ ] .gitignore 追加 `.tilcode/worktrees/` 与 `.tilcode/worktree_session.json`(验证:`git check-ignore .tilcode/worktrees/test`)

## 集成

- [ ] subagent.Definition.Isolation + agent.AgentTool 协同——isolation:worktree 的 SubAgent 启动时自动创建 Worktree(验证:agent_worktree_test 通过)
- [ ] tool ctx WithCwd + AgentTool.executeWithWorktree 协同——SubAgent 在 Worktree 内的工具调用使用 wt.Path 作为 cwd(验证:集成测试,在临时 git repo 跑一个 mock subagent)
- [ ] 主 Agent 工具列表稳定——5 个核心工具 + Agent + TaskList + TaskGet + TaskStop + SendMessage + worktree 不暴露新工具(验证:工具数计数)
- [ ] worktree 包 + subagent 包 + agent 包 + command 包 + tui 包之间无导入循环(验证:`go build ./...`)

## 编译与测试

- [ ] 项目编译无错误:`go build ./...`
- [ ] 所有单元测试通过:`go test ./...`
- [ ] vet 检查通过:`go vet ./...`

## 端到端场景(tmux 实跑)

每个场景在 tmux 内启动一个 tilcode 实例完成,验证可视化行为。

**通用预置:**
- 当前目录 `cd /Users/codemelo/tilcode`
- 已执行 `go build -o ./tilcode ./cmd/tilcode`

### 场景 1:isolation:worktree 子 Agent 修改文件不影响主目录

**预置:** 创建项目级自定义 Agent:

```
.tilcode/agents/worktree-writer.md
---
name: worktree-writer
description: 在 Worktree 内写文件的测试 Agent
permissionMode: dontAsk
maxTurns: 5
isolation: worktree
---

你是一个测试 Agent。当用户让你写文件时,直接用 write_file 工具写,不要询问。
```

并准备一个主目录文件 `echo "MAIN" > scratch_ch14.txt`(测试前 git status 干净,这个文件未跟踪)。

**步骤:**
- [ ] tmux 启动:`tmux new-session -d -s ch14 -x 200 -y 50 "./tilcode"`
- [ ] 输入:「用 Agent 工具调 subagent_type=worktree-writer,prompt 是『把 scratch_ch14.txt 的内容覆盖为 SUBAGENT,只用 write_file 工具』」
- [ ] 子 Agent 跑动,scrollback 出现 `Agent(...)` 行
- [ ] tool_result 中末尾含 `[Worktree 保留: .tilcode/worktrees/agent-a... ,分支 worktree-agent-a...]`(因为有未提交修改,AutoCleanup 保留)
- [ ] **主目录** `cat scratch_ch14.txt` 仍为 `MAIN`(验证主目录未被改)
- [ ] **Worktree 副本** `cat .tilcode/worktrees/agent-a*/scratch_ch14.txt` 为 `SUBAGENT`
- [ ] tmux 截屏断言:`tmux capture-pane -p -t ch14 | grep -i "worktree"`
- [ ] 清理:`rm scratch_ch14.txt`,删除残留 worktree:`./tilcode` 内 `/worktree remove agent-a... --discard`(或 `git worktree remove --force` 手动清)
- [ ] tmux kill-session -t ch14

### 场景 2:isolation:worktree 子 Agent 无变更时自动清理

**预置:** 同场景 1 的 worktree-writer.md(已存在)。

**步骤:**
- [ ] tmux 启动 tilcode
- [ ] 输入:「用 Agent 工具调 subagent_type=worktree-writer,prompt 是『用 read_file 读 README.md 头 5 行,然后用 30 字总结』」
- [ ] 子 Agent 跑动,tool_result 是总结文本
- [ ] tool_result **不含**「Worktree 保留」字样(因为读文件不产生修改,AutoCleanup 直接清理)
- [ ] `ls .tilcode/worktrees/` 不存在与本次任务对应的 `agent-a*` 目录(已被 AutoCleanup 删除)
- [ ] tmux kill-session

### 场景 3:`/worktree create` + `/worktree list` 手动管理

**预置:** 当前在 main 分支,git 工作区干净。

**步骤:**
- [ ] tmux 启动 tilcode
- [ ] 输入:`/worktree create demo-feature`
- [ ] scrollback 显示 `Worktree 已创建: .tilcode/worktrees/demo-feature (分支 worktree-demo-feature)`
- [ ] 输入:`/worktree list`
- [ ] scrollback 显示一行含 `demo-feature` 的列表项,标记 `[manual]`(`Manual=true`)
- [ ] tmux 外验证:`ls .tilcode/worktrees/demo-feature/` 含正常 tilcode 仓库内容;`git -C .tilcode/worktrees/demo-feature branch` 显示在 `worktree-demo-feature`
- [ ] 清理:输入 `/worktree remove demo-feature --discard`
- [ ] 验证 `.tilcode/worktrees/demo-feature` 已不存在
- [ ] tmux kill-session

### 场景 4:`/worktree exit` 变更保护

**预置:** 同场景 3 创建好 `demo-feature`。

**步骤:**
- [ ] 手动写一个修改:`echo "modified" > .tilcode/worktrees/demo-feature/test.txt`
- [ ] tmux 启动 tilcode
- [ ] 输入:`/worktree enter demo-feature`
- [ ] 输入:`/worktree exit --remove` (不加 --discard)
- [ ] scrollback 显示错误 `worktree has uncommitted changes or new commits`(或对应中文消息)
- [ ] 输入:`/worktree exit --remove --discard`
- [ ] scrollback 显示成功消息,worktree 已被删除
- [ ] tmux kill-session

### 场景 5:explicit cwd——`/worktree enter` 后工具调用用 worktree 路径

**预置:** 创建 worktree 并准备测试文件。

**步骤:**
- [ ] tmux 启动 tilcode
- [ ] 输入:`/worktree create cwd-test`
- [ ] 在 tmux 外:`echo "in-worktree-only" > .tilcode/worktrees/cwd-test/probe.txt`(主目录无 probe.txt)
- [ ] tmux 内输入:`/worktree enter cwd-test`
- [ ] 输入:「用 read_file 读 probe.txt」
- [ ] 主 Agent 调 read_file 工具(path=probe.txt 相对路径)
- [ ] tool_result 应为 `in-worktree-only`(证明 cwd 解析到 worktree 路径)
- [ ] 输入:`/worktree exit`,主目录 cwd 恢复
- [ ] 再输入:「用 read_file 读 probe.txt」
- [ ] tool_result 报「无法访问文件 probe.txt」(主目录没这文件)
- [ ] 清理:`/worktree remove cwd-test --discard`
- [ ] tmux kill-session

### 场景 6:Slug 校验阻止路径遍历

**步骤:**
- [ ] tmux 启动 tilcode
- [ ] 输入:`/worktree create ../etc`
- [ ] scrollback 显示错误,含「invalid」或「拒绝」(不创建 `.tilcode/etc/` 或类似)
- [ ] 输入:`/worktree create ..`
- [ ] 同样错误
- [ ] 输入:`/worktree create normal_one`
- [ ] 成功创建
- [ ] 清理:`/worktree remove normal_one --discard`
- [ ] tmux kill-session


