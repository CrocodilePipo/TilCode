# Skill 技能包系统 Tasks

## 文件清单

| 操作 | 文件 | 职责 |
|------|------|------|
| 新建 | `internal/skills/types.go` | SkillMeta / Skill / SkillSource / ToolSpec / ActiveEntry |
| 新建 | `internal/skills/parser.go` | parseSkillDir, parseFrontmatter, parseToolJSON |
| 新建 | `internal/skills/parser_test.go` | 解析路径单测 |
| 新建 | `internal/skills/catalog.go` | Catalog: LoadCatalog / Reload / Get / List / Names / ValidateTools |
| 新建 | `internal/skills/catalog_test.go` | 三层覆盖单测 |
| 新建 | `internal/skills/active.go` | ActiveSkills 列表 |
| 新建 | `internal/skills/render.go` | RenderBody（$ARGUMENTS + allowed_tools 提示） |
| 新建 | `internal/skills/adapter.go` | ToPromptItems / ToPromptEntries |
| 新建 | `internal/skills/install.go` | InstallFromURL + zip-slip 防护 |
| 新建 | `internal/skills/install_test.go` | zip-slip / 正常 zip 解压单测 |
| 新建 | `internal/skills/executor.go` | Executor.Execute（inline / fork 分支） |
| 新建 | `internal/skills/builtin/commit/SKILL.md` | 内置 commit Skill |
| 新建 | `internal/skills/builtin/review/SKILL.md` | 内置 review Skill |
| 新建 | `internal/skills/builtin/test/SKILL.md` | 内置 test Skill |
| 修改 | `internal/tool/registry.go` | IsSystem 标记 + DefinitionsFiltered + RegisterSkillTool |
| 新建 | `internal/tool/skill_tool.go` | ToolSpec 适配为 tool.Tool（exec command） |
| 新建 | `internal/tool/load_skill.go` | LoadSkill 工具实现 |
| 新建 | `internal/tool/install_skill.go` | InstallSkill 工具实现 |
| 修改 | `internal/prompt/modules.go` | active-skills → skills-catalog 槽位 |
| 修改 | `internal/prompt/prompt.go` | BuildSystemPrompt 增 catalog 参数 |
| 新建 | `internal/prompt/skills_block.go` | RenderSkillsCatalog / RenderActiveSkillsBlock + 桥接类型 |
| 修改 | `internal/prompt/prompt_test.go` | 同步 BuildSystemPrompt 签名变更 |
| 修改 | `internal/command/ui.go` | UI 接口新增 4 方法 + NopUI 实现 |
| 修改 | `internal/command/builtins.go` | 删 /review、改 handleClear、加 /skill 注册 |
| 新建 | `internal/command/builtin_skill.go` | handleSkill（KindLocal 列表输出） |
| 新建 | `internal/command/skills.go` | RegisterSkillsAsCommands / RemoveSkillCommands |
| 修改 | `internal/command/registry.go` | 按命令标记筛选移除入口 |
| 修改 | `internal/agent/runtime.go` | SessionRuntime.ActiveSkills 字段 |
| 修改 | `internal/agent/agent.go` | WithCatalog + Run 拼装 sys/env + ActivateSkill/ClearActiveSkills |
| 修改 | `internal/tui/tui.go` | Model 持有 catalog/executor + 4 个 UI 方法实现 |
| 修改 | `cmd/tilcode/main.go` | 启动期接线 |

## T1: skills 包数据结构

**文件**：`internal/skills/types.go`
**依赖**：无
**步骤**：
1. 定义 `SkillSource int` 枚举：`SourceBuiltin / SourceUser / SourceProject`，附 `String()` 方法返回 "builtin"/"user"/"project"
2. 定义 `SkillMeta` 结构体，含 yaml tag 的 7 个字段（Name/Description/AllowedTools/Mode/ForkContext/Model）
3. 添加 `IsFork() bool` 方法（Mode == "fork"）
4. 定义 `ToolSpec` 结构体（Name/Description/InputSchema/Command/BaseDir）
5. 定义 `Skill` 结构体（Meta/PromptBody/SourceDir/Source/ToolSpecs）
6. 定义 `ActiveEntry` 结构体（Name/Body）

**验证**：`go build ./internal/skills/...` 编译通过。

## T2: SKILL.md 与 tool.json 解析

**文件**：`internal/skills/parser.go`
**依赖**：T1，需要 `gopkg.in/yaml.v3`（已在 go.mod）
**步骤**：
1. `parseSkillDir(dir string, source SkillSource) (*Skill, error)`：
   - 读 `<dir>/SKILL.md`，找不到返回错误 `no SKILL.md in <dir>`
   - 调 `parseFrontmatterAndBody(data)` → (meta, body, err)
   - 校验 meta.Name 满足正则 `^[a-z][a-z0-9-]*$` 且长度 1-32
   - 校验 meta.Description 非空
   - 校验 meta.Mode 为空/"inline"/"fork"；其它值改 inline 并打 warning（暂用 fmt.Fprintln(os.Stderr)）
   - 校验 meta.ForkContext 为空/"none"/"recent"/"full"
   - 读 `<dir>/tool.json`（不存在则跳过），调 `parseToolJSON` 解析 → `[]ToolSpec`，BaseDir = absDir
   - 返回 `&Skill{Meta, PromptBody, SourceDir, Source, ToolSpecs}`
2. `parseFrontmatterAndBody(data []byte) (SkillMeta, string, error)`：
   - 校验起始是 `---\n`
   - 找下一个 `---\n`，frontmatter = 两者之间，body = 之后
   - yaml.Unmarshal frontmatter → SkillMeta
3. `parseToolJSON(data []byte) ([]ToolSpec, error)`：
   - JSON unmarshal 一个 `{"tools": [{name, description, input_schema, command}, ...]}` 结构
   - 校验每条 name 满足命名规则、command 非空

**验证**：`go build ./internal/skills/...` 编译通过。

## T3: 解析单测

**文件**：`internal/skills/parser_test.go`
**依赖**：T2
**步骤**：
1. `TestParseSkillDir_Minimal`：写一个临时目录含最简 SKILL.md（name+description），expect 解析成功
2. `TestParseSkillDir_InvalidName`：name 含大写字母 expect error
3. `TestParseSkillDir_WithToolJSON`：含合法 tool.json，expect ToolSpecs 解析到位
4. `TestParseSkillDir_NoSkillMD`：缺 SKILL.md 返回 error

**验证**：`go test ./internal/skills/ -run TestParseSkillDir -v`，所有用例通过。

## T4: Catalog 三层加载与覆盖

**文件**：`internal/skills/catalog.go`
**依赖**：T1, T2
**步骤**：
1. 定义 `Catalog struct { mu sync.RWMutex; byName map[string]*Skill; order []string }`
2. `NewCatalog() *Catalog` 构造空
3. `(c *Catalog) Register(s *Skill)` 加锁覆盖、维护 order 不重复（覆盖时 order 不变；新增时按 name 字典序插入或追加后排序）
4. `(c *Catalog) Get(name) (*Skill, bool)` 读锁
5. `(c *Catalog) List() []*Skill` 读锁，按 order 输出
6. `(c *Catalog) Names() []string` 读锁
7. `LoadCatalog(workDir string) *Catalog`：
   - 新 catalog
   - loadBuiltinInto(catalog) → 通过 embed.FS 加载（T5 完成 builtin 后接入；本任务先留一个 TODO 桩，跳过 builtin）
   - loadDirInto(catalog, ~/.tilcode/skills, SourceUser)
   - loadDirInto(catalog, <workDir>/.tilcode/skills, SourceProject)
8. `loadDirInto(c *Catalog, baseDir string, source SkillSource)`：
   - baseDir 不存在静默跳过
   - 遍历直接子目录，每个调 `parseSkillDir` 后 `c.Register`；解析失败打 warning 跳过
9. `(c *Catalog) Reload(workDir string)`：构造新 catalog，原子替换内部 byName/order
10. `ValidationIssue struct { SkillName string; ToolName string }`
11. `(c *Catalog) ValidateTools(reg *tool.Registry) []ValidationIssue`：遍历所有 skill 的 AllowedTools，逐项查 reg.Get；未找到记录并 issue。**注意**：把 `LoadSkill` 与 `InstallSkill` 视为允许引用（与系统工具豁免逻辑一致）

**验证**：`go build ./internal/skills/...` 编译通过；先不要在 LoadCatalog 中接入 builtin。

## T5: 内置三个 Skill 的资源文件与 embed

**文件**：
- `internal/skills/builtin/commit/SKILL.md`
- `internal/skills/builtin/review/SKILL.md`
- `internal/skills/builtin/test/SKILL.md`
- `internal/skills/embed_builtin.go`

**依赖**：T4
**步骤**：
1. 写三个 SKILL.md，frontmatter 内容：
   - commit: name=commit, description=分析 git diff 并生成规范的 commit, allowed_tools=[bash, read_file, grep], mode=inline
   - review: name=review, description=客观审查代码变更与潜在问题, allowed_tools=[read_file, grep, glob, bash], mode=fork, fork_context=none
   - test: name=test, description=运行项目测试并分析失败原因, allowed_tools=[bash, read_file, grep, glob], mode=inline
   正文按 README 描述的 SOP 写：步骤、注意事项、$ARGUMENTS 占位符
2. 新建 `embed_builtin.go`，包含：
   ```go
   //go:embed builtin/*/SKILL.md
   var builtinFS embed.FS
   ```
3. 实现 `loadBuiltinInto(c *Catalog)`：
   - 遍历 builtinFS 下 `builtin/<name>/SKILL.md` 文件
   - 对每个把数据写到 `$XDG_CACHE_HOME/tilcode/builtin-skills/<name>/SKILL.md`（或 `os.UserCacheDir() + /tilcode/builtin-skills/<name>/`）
   - 解压完后调 `parseSkillDir(<cache_dir>, SourceBuiltin)` 加载
4. 在 `catalog.LoadCatalog` 中调 `loadBuiltinInto`

**验证**：
- `go build ./internal/skills/...` 编译通过
- 写个临时 main：`c := skills.LoadCatalog(os.TempDir()); fmt.Println(c.Names())` 输出 `[commit review test]` （字典序）

## T6: Catalog 单测

**文件**：`internal/skills/catalog_test.go`
**依赖**：T4, T5
**步骤**：
1. `TestLoadCatalog_BuiltinOnly`：用空临时 workDir 跑 LoadCatalog，期望 Names() == [commit, review, test]
2. `TestLoadCatalog_UserOverride`：在 tmp HOME 下放 commit 目录，期望该目录的 description 覆盖 builtin（用 t.Setenv 设置 HOME）
3. `TestLoadCatalog_ProjectOverride`：在 tmp workDir/.tilcode/skills 放 commit 目录，期望覆盖 user
4. `TestValidateTools_MissingTool`：定义一个 skill 用 NotExist 工具，期望返回 1 个 issue

**验证**：`go test ./internal/skills/ -v`，全部通过。

## T7: ActiveSkills 列表

**文件**：`internal/skills/active.go`
**依赖**：T1
**步骤**：
1. 定义 `ActiveSkills struct { mu sync.Mutex; entries []ActiveEntry; index map[string]int }`
2. `NewActiveSkills() *ActiveSkills`
3. `(a *ActiveSkills) Activate(name, body string)`：加锁；如 name 已存在则更新 body（保持位置不变）；否则追加
4. `(a *ActiveSkills) Clear()`：加锁清空两个字段
5. `(a *ActiveSkills) Snapshot() []ActiveEntry`：加锁拷贝（slice + 元素）
6. `(a *ActiveSkills) Names() []string`

**验证**：写一个简单单测覆盖 Activate/Clear/Snapshot 路径，`go test ./internal/skills/` 通过。

## T8: Render 渲染

**文件**：`internal/skills/render.go`
**依赖**：T1
**步骤**：
1. `RenderBody(s *Skill, args string) string`：
   - body := s.PromptBody
   - 若 len(s.Meta.AllowedTools) > 0：在 body 前插入"建议工具"提示行（格式见 plan.md F27），用 `\n\n---\n\n` 分隔
   - 若 strings.Contains(body, "$ARGUMENTS"): body = strings.ReplaceAll(body, "$ARGUMENTS", args)
   - 否则如 strings.TrimSpace(args) != "": body += "\n\n## User Request\n\n" + args
   - 返回 body
2. 单测：覆盖 4 种组合（有/无 placeholder × 有/无 args）

**验证**：`go test ./internal/skills/ -run TestRenderBody -v` 通过。

## T9: prompt 包适配器

**文件**：`internal/skills/adapter.go`
**依赖**：T4, T7
**步骤**：
1. 在 skills 包定义 `PromptItem struct { Name, Description string }` 与 `PromptEntry struct { Name, Body string }`（避免反向依赖 prompt 包）
2. `(c *Catalog) ToPromptItems() []PromptItem`：按 order 输出
3. `(a *ActiveSkills) ToPromptEntries() []PromptEntry`：按 Snapshot 顺序输出

**验证**：`go build ./internal/skills/...` 通过。

## T10: prompt 模块槽位重命名

**文件**：`internal/prompt/modules.go`
**依赖**：无
**步骤**：
1. 把 `prioActiveSkills = 90` 重命名为 `prioSkillsCatalog = 90`
2. `OptionalModules(instructions, memory string)` 改签名为 `OptionalModules(instructions, memory, skillsCatalog string)`
3. 模块名由 `active-skills` 改为 `skills-catalog`，Content 取 skillsCatalog 参数

**验证**：`go build ./internal/prompt/...` 报错只该出现在 prompt.go 上（它还用着旧签名），下一任务修复。

## T11: prompt 新增 Skill 渲染函数

**文件**：`internal/prompt/skills_block.go`
**依赖**：T10
**步骤**：
1. 定义 `SkillCatalogItem struct { Name, Description string }` 与 `ActiveSkillEntry struct { Name, Body string }`
2. `RenderSkillsCatalog(items []SkillCatalogItem) string`：items 空返回 ""；否则输出：
   ```
   ## Available Skills
   
   - <name>: <description>
   ...
   
   Call the LoadSkill tool with {"name": "<skill_name>"} to activate a skill's full SOP and specialized tools before executing it.
   ```
3. `RenderActiveSkillsBlock(entries []ActiveSkillEntry) string`：entries 空返回 ""；否则输出：
   ```
   ## Active Skills
   
   ### Skill: <name>
   
   <body>
   
   ### Skill: <name>
   
   <body>
   ```

**验证**：`go build ./internal/prompt/...` 通过 skills_block.go；prompt.go 仍待修。

## T12: BuildSystemPrompt 签名更新

**文件**：`internal/prompt/prompt.go`
**依赖**：T10, T11
**步骤**：
1. `BuildSystemPrompt(instructions, memory string)` 改为 `BuildSystemPrompt(instructions, memory, skillsCatalog string)`
2. 内部把第三参数传给 `OptionalModules`

**验证**：`go build ./internal/prompt/...` 全包编译通过。

## T13: prompt 单测同步

**文件**：`internal/prompt/prompt_test.go`
**依赖**：T12
**步骤**：
1. 所有 `BuildSystemPrompt(X, Y)` 调用替换为 `BuildSystemPrompt(X, Y, "")`（或必要场景传入非空 catalog 文本，新增 1 个用例覆盖）
2. 新增 `TestRenderSkillsCatalog_NonEmpty / _Empty` 与 `TestRenderActiveSkillsBlock_NonEmpty / _Empty`

**验证**：`go test ./internal/prompt/ -v`，全部通过。

## T14: tool.Registry 系统工具支持

**文件**：`internal/tool/registry.go` + 内置 6 工具与 MCP 工具
**依赖**：无
**步骤**：
1. Tool 接口新增 `IsSystem() bool`；6 个内置工具与 MCP 适配器各加一行 `func (X) IsSystem() bool { return false }`
2. `Registry.DefinitionsFiltered(allowed []string) []llm.ToolDefinition`：按 order 遍历，name 在 allowed 集合内 OR `tool.IsSystem()` 为 true 时纳入
3. `Registry.RegisterSkillTool(t Tool)` —— 重复名静默覆盖（不维护 order 中重名）

**验证**：`go build ./...`，原 6 个工具与 mcp 适配编译通过。`go test ./internal/tool/`（如已有）通过。

## T15: ToolSpec 适配为 tool.Tool

**文件**：`internal/tool/skill_tool.go`
**依赖**：T1, T14
**步骤**：
1. 定义 `SkillToolFromSpec(spec skills.ToolSpec) tool.Tool`：
   - 返回一个实现了 Tool 接口的结构体
   - Name/Description/Parameters/ReadOnly(false)/IsSystem(false)/Execute
   - Execute：把 args 序列化成 JSON 写入子进程 stdin；exec.CommandContext 起 `command[0] command[1:]...`，cwd = BaseDir；30 秒超时；读 stdout 当结果文本；exit code 非 0 视失败
2. 因 tool 包不应反向依赖 skills 包，这里把 ToolSpec 字段直接打散到工厂函数参数：`func NewSkillTool(name, desc string, schema json.RawMessage, command []string, baseDir string) tool.Tool`

**验证**：写最小单测，模拟一个 `echo "ok"` 的 shell 脚本，验证 Execute 返回 "ok"。

## T16: LoadSkill 工具

**文件**：`internal/tool/load_skill.go`
**依赖**：T4, T7, T14, T15
**步骤**：
1. 定义 `type LoadSkillTool struct { catalog *skills.Catalog; active *skills.ActiveSkills; registry *tool.Registry }`
2. Name = "load_skill"，Description 写明用途
3. Parameters 返回 `{"type":"object","properties":{"name":{"type":"string","description":"Skill name to activate"}},"required":["name"]}`
4. ReadOnly() = true（只动 Agent 自己状态，无外部副作用）；IsSystem() = true
5. Execute(ctx, args)：
   - json.Unmarshal args → struct{Name string}
   - skill, ok := catalog.Get(name)；不存在返回结构化错误 `unknown skill: <name>`
   - 从磁盘 `<skill.SourceDir>/SKILL.md` 重读，更新 body；失败回退到 skill.PromptBody 并打 warning
   - active.Activate(skill.Meta.Name, freshBody)
   - 注册 skill.ToolSpecs：`registry.RegisterSkillTool(NewSkillTool(...))`
   - 返回 Result{Text: fmt.Sprintf("Skill %s activated. SOP pinned to env context. %d specialized tools registered.", name, len(skill.ToolSpecs))}

**验证**：`go build ./...` 通过。

## T17: InstallSkill 工具

**文件**：`internal/tool/install_skill.go`
**依赖**：T18（一般 install_skill 工具薄壳，调 install.go）
**步骤**：
1. 定义 `type InstallSkillTool struct { catalog *skills.Catalog; workDir string }`
2. Name = "install_skill"，Description 写明用途与限制
3. Parameters：`{"type":"object","properties":{"source":{"type":"string","description":"URL of a Skill zip"}},"required":["source"]}`
4. ReadOnly() = false；IsSystem() = false（受权限模式约束）
5. Execute：调 `skills.InstallFromURL(ctx, source, catalog, workDir)`，返回成功消息 `Skill <name> installed to ~/.tilcode/skills/<name>.`

**验证**：`go build ./...` 通过。本工具的功能在 T18 跑完后再做集成测试。

## T18: InstallFromURL 与 zip-slip 防护

**文件**：`internal/skills/install.go`
**依赖**：T4
**步骤**：
1. `InstallFromURL(ctx context.Context, source string, catalog *Catalog, workDir string) (string, error)`：
   - http.NewRequestWithContext + Client.Timeout=60s，下载到 io.LimitReader(50MB) 的临时文件
   - archive/zip 打开
   - 计算顶层目录名 = 所有条目共同前缀的第一段；校验满足 `^[a-z][a-z0-9-]*$`
   - 遍历条目：拒绝 `..`、`/` 开头、`filepath.IsAbs`、symlinks（Mode().Type()&fs.ModeSymlink!=0）
   - 解压到 `~/.tilcode/skills/<topDir>/`
   - 调 `catalog.Reload(workDir)`
   - 返回 topDir
2. 单测 `TestInstallFromURL_ZipSlip`：构造恶意 zip 含 `../../bad`，期望 error 含 "unsafe path"
3. 单测 `TestInstallFromURL_Happy`：用 httptest.NewServer 起一个返回正常 zip 的 server，期望 `catalog.Get(topDir)` 在调用后能拿到

**验证**：`go test ./internal/skills/ -run TestInstall -v` 通过。

## T19: Skill Executor (inline + fork)

**文件**：`internal/skills/executor.go`
**依赖**：T7, T8, T14
**步骤**：
1. 定义 `Executor struct { catalog *Catalog; active *ActiveSkills; registry *tool.Registry; provider llm.Provider; eng *permission.Engine; version string; runtime *agent.SessionRuntime }`
2. `NewExecutor(...)` 构造
3. `Execute(ctx context.Context, ui command.UI, name, args string) error`：
   - skill, ok := catalog.Get(name)；ok 为 false → `ui.Error("skill not found: "+name)`，返回 nil
   - 重读 SKILL.md 更新 body（失败回退）
   - rendered := RenderBody(skill, args)
   - if !skill.Meta.IsFork(): `ui.InjectAndSend("/"+name, rendered)`；返回 nil
   - else (fork)：
     - 构造子 Conversation：按 ForkContext("none" / "recent" / "full")
       - none: 仅 user 消息 = rendered
       - recent: 调 ui.RecentMessages(5)（新增 UI 方法）拷贝再追加 user 消息
       - full: 暂用 recent 行为 + warning（fork_context=full 留个 TODO 后续 compact 摘要管道接入）。或本期实现简单版：复制 ui.AllMessages() 用 ch09 现成的 compactor 压缩（如果改动太大，按 recent 行为兜底，并 stderr warning 提示用户）。**本期决议**：full 与 recent 等价处理，并打 warning，留待 ch12+ 真正接入
     - 选 provider：默认 e.provider；skill.Meta.Model 非空时 `llm.NewProvider(model)` 重新构造（main 已有相同代码可复用）
     - 子 registry 通过 e.registry.DefinitionsFiltered(skill.Meta.AllowedTools) → 但 Run 内部用的还是 e.registry；我们把过滤前置：用 `agent.WithRegistryFilter(allowed []string)` 选项（新增）让子 Agent 在选 defs 时调 Filtered
     - **简化方案**：本期 fork Agent 直接 `agent.New(prov, e.registry, e.version, e.eng, WithRuntime(forkRuntime))`，不做工具过滤（与 inline 模式一致，靠 SOP 提示约束）。这与 spec F28 中"按 allowed_tools 过滤工具集"相违；选简单实现并在 plan/spec 中记录此简化项
     - **回到决议**：本期 fork Agent 用 e.registry.DefinitionsFiltered(...) 的封装版（通过 agent.WithFilteredRegistry 选项），保持 fork 模式真过滤的 spec 承诺
     - 起子 Conversation：`forkConv := conversation.New()`；填入构造好的初始消息
     - forkAgent := agent.New(provider, e.registry, e.version, e.eng, agent.WithRuntime(forkRuntime), agent.WithFilteredRegistry(skill.Meta.AllowedTools))
     - 起一条 `forkAgent.Run(ctx, forkConv, permission.ModeDefault)`，遍历 channel；累积 usage、提取最终 assistant text；最大 25 轮兜底
     - usage 累加到主 runtime
     - finalText := 末尾 assistant 文本；若失败：`[skill %s failed: %s]`
     - `ui.AppendAssistantMessage(finalText)`
4. 新增 `agent.WithFilteredRegistry(allowed []string)` 选项；在 Run 的 defs 选取处，若 allowed 非空，调 a.registry.DefinitionsFiltered(allowed) 代替 a.registry.Definitions()

**验证**：`go build ./...` 通过；后续端到端 tmux 跑通 /review。

## T20: command UI 接口扩展

**文件**：`internal/command/ui.go`
**依赖**：无（在 T19 前可独立完成）
**步骤**：
1. UI 接口新增 4 个方法：
   ```go
   ListCatalogSkills() []SkillSummary
   ListActiveSkills() []string
   ClearActiveSkills()
   AppendAssistantMessage(text string)
   RecentMessages(n int) []llm.Message  // fork ForkContext=recent 用
   AllMessages() []llm.Message          // fork ForkContext=full 用
   ```
2. 定义 `SkillSummary struct { Name, Description, Source, Mode string }`（放在 command 包，避免 skills 依赖 command）
3. NopUI 提供零值实现：ListCatalogSkills→nil；ListActiveSkills→nil；ClearActiveSkills→no-op；AppendAssistantMessage→no-op；RecentMessages→nil；AllMessages→nil

**验证**：`go build ./internal/command/...` 通过。

## T21: command/builtins.go 改动

**文件**：`internal/command/builtins.go`
**依赖**：T20
**步骤**：
1. 删除 `Name: "review"` 的整段 reg.Register 块（与对应的 handleReview 函数文件——如有，标记 TODO 或一并清理）
2. 修改 `handleClear`：在 `ui.ClearAndNewSession()` 之后追加一行 `ui.ClearActiveSkills()`
3. 新增 reg.Register 块：
   ```
   Name: "skill", Description: "列出已加载的 Skill", Kind: KindLocal, Handler: handleSkill
   ```

**验证**：`go build ./internal/command/...` 通过；如果有 review 单测，要么更新要么删除。

## T22: handleSkill 实现

**文件**：`internal/command/builtin_skill.go`
**依赖**：T20
**步骤**：
1. `func handleSkill(ctx context.Context, ui UI) error`：
   - skills := ui.ListCatalogSkills()
   - 空时输出 `No skills loaded.`
   - 否则：
     - 先 `ui.Println(fmt.Sprintf("Available skills (%d):", len(skills)))`
     - 再按 name 字典序逐条 `ui.Println(fmt.Sprintf("  /%-20s %s", name, description))`（每条独立 Println 避免 noticeBlock 多行渲染产生空白）
     - 末尾 `ui.Println("Type /<skill-name> to invoke a skill.")`
   - 不展示 source / mode 元信息——本期保持精简，开发者需要时直接读 SKILL.md

**验证**：`go test ./internal/command/...` （如果新增了相应单测）。

## T23: RegisterSkillsAsCommands

**文件**：`internal/command/skills.go`
**依赖**：T20, T22
**步骤**：
1. 定义命令的 Meta 标记机制：在 `Command` 结构体新增字段 `IsSkill bool`（也可单独维护一个 set，但加字段最简）。修改 ch10 `command.go` 中 Command 结构体增加这个字段
2. `RegisterSkillsAsCommands(reg *Registry, items []SkillSummary, executor SkillRunner)`：
   - SkillRunner 接口：`Execute(ctx context.Context, ui UI, name, args string) error`
   - 遍历 items，每个 register 一个 `&Command{Name: item.Name, Description: item.Description + " [skill]", Kind: KindPrompt, IsSkill: true, Handler: func(ctx, ui) error { name := item.Name; return executor.Execute(ctx, ui, name, "") }}`
3. `RemoveSkillCommands(reg *Registry)`：遍历 reg 内部 map，删除 IsSkill=true 的条目

注：Registry 内部存储要支持 Range/Delete 操作；可能需要扩展 ch10 的 registry.go（T24）。

**验证**：`go build ./internal/command/...` 通过。

## T24: command.Registry 删除 API

**文件**：`internal/command/registry.go`
**依赖**：T23
**步骤**：
1. 检查 ch10 现有 Registry 是否暴露足够 API；如未提供按条件删除，新增：
   - `func (r *Registry) RemoveIf(pred func(*Command) bool)`：按谓词删除（同时清 byName + byAlias + List 序）
2. 在 `RemoveSkillCommands` 中调 `reg.RemoveIf(func(c *Command) bool { return c.IsSkill })`

**验证**：`go test ./internal/command/...` 通过。

## T25: SessionRuntime ActiveSkills 字段

**文件**：`internal/agent/runtime.go`
**依赖**：T7
**步骤**：
1. SessionRuntime 增加字段 `ActiveSkills *skills.ActiveSkills`
2. NewSessionRuntime 初始化 `ActiveSkills: skills.NewActiveSkills()`
3. ResetForNewSession 增加一行 `if r.ActiveSkills != nil { r.ActiveSkills.Clear() }`
4. 由于 agent 包反向引入 skills 包会有依赖循环（skills.Executor 依赖 agent.SessionRuntime）；解决方法：把 ActiveSkills 类型放到 agent 包下；或定义在 skills 包，agent 包 import 它（agent 已可以 import skills 包，没有循环——只要 skills 包不 import agent 包）。为简单起见，Executor 需要的 runtime 字段单独通过函数参数传递，不直接 import agent.SessionRuntime；让 skills.Executor 持有 `*skills.ActiveSkills` 而非 *SessionRuntime

**重新设计**：
- skills 包不 import agent
- agent.SessionRuntime 持有 `*skills.ActiveSkills` 字段
- skills.Executor 通过 `*skills.ActiveSkills` 操作激活态（不直接持有 SessionRuntime）

**验证**：`go build ./internal/agent/...` 编译通过。

## T26: Agent 拼装 sys / env 改动

**文件**：`internal/agent/agent.go`
**依赖**：T9, T12, T25
**步骤**：
1. 新增 `WithCatalog(c *skills.Catalog) Option`：设置 a.catalog
2. 新增 `WithFilteredRegistry(allowed []string) Option`：设置 a.allowedTools
3. Agent 增加字段：`catalog *skills.Catalog`、`allowedTools []string`
4. 新增方法 `ActivateSkill(name, body string)`，调 `a.runtime.ActiveSkills.Activate(...)`
5. 新增方法 `ClearActiveSkills()`
6. Run 内每轮重建：
   ```go
   var catalogText string
   if a.catalog != nil {
       items := toPromptItems(a.catalog.ToPromptItems())
       catalogText = prompt.RenderSkillsCatalog(items)
   }
   sys := prompt.BuildSystemPrompt(a.instructionText, a.memoryText, catalogText)
   
   envBase := prompt.GatherEnvironment(...).Render()
   var envSkills string
   if a.runtime != nil && a.runtime.ActiveSkills != nil {
       envSkills = prompt.RenderActiveSkillsBlock(toPromptEntries(a.runtime.ActiveSkills.ToPromptEntries()))
   }
   envText := envBase
   if envSkills != "" { envText += "\n\n" + envSkills }
   ```
7. defs 选择：
   ```go
   defs := a.registry.Definitions()
   if mode == permission.ModePlan { defs = a.registry.ReadOnlyDefinitions() }
   if len(a.allowedTools) > 0 { defs = a.registry.DefinitionsFiltered(a.allowedTools) }
   ```

**验证**：`go build ./internal/agent/...` 通过；既有单测通过（`go test ./internal/agent/`）。

## T27: TUI Model 与 UI 实现

**文件**：`internal/tui/tui.go` + 相关
**依赖**：T20, T25
**步骤**：
1. Model 持有 `catalog *skills.Catalog`、`executor *skills.Executor`
2. tui.New 接受 catalog/executor 参数
3. 实现 UI 接口的 5 个新方法：
   - `ListCatalogSkills()`：从 catalog 转换
   - `ListActiveSkills()`：从 runtime.ActiveSkills.Names()
   - `ClearActiveSkills()`：runtime.ActiveSkills.Clear()
   - `AppendAssistantMessage(text)`：追加到当前 conversation 与会话存档
   - `RecentMessages(n) / AllMessages()`：从当前 conversation 取
4. 注意：UI.InjectAndSend 已有，不重写

**验证**：`go build ./internal/tui/...` 通过；既有 tui 单测通过。

## T28: cmd/tilcode/main.go 接线

**文件**：`cmd/tilcode/main.go`
**依赖**：T1-T27
**步骤**：
1. import skills 包
2. 构造 `catalog := skills.LoadCatalog(workDir)`
3. 构造 ActiveSkills 后 attach 到 SessionRuntime
4. 注册 LoadSkillTool / InstallSkillTool 到 tool.Registry
5. 调 `issues := catalog.ValidateTools(toolReg)`；遍历 issues 打 stderr 并把不合格 skill 从 catalog 移除
6. 构造 `executor := skills.NewExecutor(catalog, activeSkills, toolReg, provider, eng, version, ...)`
7. 调 `command.RegisterBuiltins(cmdReg)`（已有，删 /review 后内置 11 条）
8. 调 `command.RegisterSkillsAsCommands(cmdReg, catalog 转换的 summary, executor)`
9. tui.New 传 catalog/executor
10. Agent 构造时附 `agent.WithCatalog(catalog)`

**验证**：`go build ./...` 全包编译通过；`go vet ./...` 无新增警告。

## T29: 启动冒烟

**文件**：无
**依赖**：T28
**步骤**：
1. 在 tmux 内：`./tilcode`，期望启动 banner 正常、状态栏正常
2. 键入 `/help`，期望输出含 `/skill` 行、不含独立 `/review` 行、含 `/commit [skill]` `/review [skill]` `/test [skill]` 三行
3. 键入 `/skill`，期望输出三行（commit/review/test，source=builtin）
4. ctrl+c 退出

**验证**：观察输出符合上述期望；任何 panic 或缺失都修正后重测。

## T30: 端到端验证场景

按 checklist.md 中端到端场景章节，在 tmux 里实跑全套流程。

## 执行顺序

```
T1 → T2 → T3
  → T4 (依赖 T1,T2) → T5 (依赖 T4) → T6 (依赖 T4,T5)
  → T7 (依赖 T1) → T8 (依赖 T1) → T9 (依赖 T4,T7)

T10 → T11 (依赖 T10) → T12 (依赖 T10,T11) → T13 (依赖 T12)

T14 → T15 (依赖 T1,T14) → T16 (依赖 T4,T7,T14,T15) → T17 (依赖 T18)
T18 (依赖 T4)

T20 → T21 (依赖 T20) → T22 (依赖 T20) → T23 (依赖 T20,T22) → T24 (依赖 T23)

T25 (依赖 T7) → T26 (依赖 T9,T12,T25) → T27 (依赖 T20,T25)

T19 (依赖 T7,T8,T14) → T28 (依赖 T1-T27)

T29 (依赖 T28) → T30
```

可并行：T1-T9 内部链；T10-T13 链；T14-T18 链；T20-T24 链 —— 这四条链彼此独立直到 T25 起开始合流。但本期由单一会话顺序执行，避免合并冲突。
