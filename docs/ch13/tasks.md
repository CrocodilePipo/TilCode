# SubAgent 鏈哄埗 Tasks

## 鏂囦欢娓呭崟

| 鎿嶄綔 | 鏂囦欢 | 鑱岃矗 |
|------|------|------|
| 鏂板缓 | `internal/subagent/doc.go` | 鍖呮敞閲?|
| 鏂板缓 | `internal/subagent/definition.go` | Definition / Source 绫诲瀷 |
| 鏂板缓 | `internal/subagent/parser.go` | parseFrontmatterAndBody + validateMeta |
| 鏂板缓 | `internal/subagent/parser_test.go` | 瑙ｆ瀽涓庡瓧娈垫牎楠屽崟娴?|
| 鏂板缓 | `internal/subagent/catalog.go` | Catalog + LoadCatalog / Resolve / List / ForkDefinition |
| 鏂板缓 | `internal/subagent/catalog_test.go` | 澶氭潵婧愬姞杞戒笌瑕嗙洊娴嬭瘯 |
| 鏂板缓 | `internal/subagent/embed.go` | go:embed builtin/*.md + builtinDefinitions() |
| 鏂板缓 | `internal/subagent/builtin/general-purpose.md` | 鍐呯疆 general-purpose 瀹氫箟 |
| 鏂板缓 | `internal/subagent/builtin/explore.md` | 鍐呯疆 Explore 瀹氫箟 |
| 鏂板缓 | `internal/subagent/builtin/plan.md` | 鍐呯疆 Plan 瀹氫箟 |
| 鏂板缓 | `internal/subagent/launch.go` | LaunchFork / 鍏敤 wiring 杈呭姪鍑芥暟 |
| 鏂板缓 | `internal/subagent/launch_test.go` | LaunchFork 娴佺▼娴嬭瘯 |
| 鏂板缓 | `internal/task/doc.go` | 鍖呮敞閲?|
| 鏂板缓 | `internal/task/manager.go` | Manager + BackgroundTask + Launch / Adopt / Stop / SendMessage / SubscribeDone |
| 鏂板缓 | `internal/task/manager_test.go` | 鍚庡彴浠诲姟鍏ㄧ敓鍛藉懆鏈熸祴璇?|
| 鏂板缓 | `internal/task/tools.go` | 4 涓唴缃伐鍏?NewTaskListTool / NewTaskGetTool / NewTaskStopTool / NewSendMessageTool |
| 鏂板缓 | `internal/task/tools_test.go` | 4 涓伐鍏风殑鍗曟祴 |
| 鏂板缓 | `internal/agent/run_to_completion.go` | RunToCompletion 鏂规硶瀹炵幇 |
| 鏂板缓 | `internal/agent/run_to_completion_test.go` | RunToCompletion / dontAsk / maxTurns 娴嬭瘯 |
| 鏂板缓 | `internal/agent/fork.go` | BuildForkedMessages + IsForkContext + ForkBoilerplate |
| 鏂板缓 | `internal/agent/fork_test.go` | Fork 娑堟伅鏋勯€犱笌涓婁笅鏂囪瘑鍒祴璇?|
| 鏂板缓 | `internal/agent/agent_tool.go` | NewAgentTool + AgentTool.Execute |
| 鏂板缓 | `internal/agent/agent_tool_test.go` | Agent 宸ュ叿璋冪敤銆佸祵濂楅樆鏂€佽秴鏃跺垏鍚庡彴娴嬭瘯 |
| 鏂板缓 | `internal/agent/permission_upgrade.go` | ApprovalUpgrader 绫诲瀷 + DefaultUpgrader |
| 鏂板缓 | `internal/tool/filter.go` | ALL_AGENT_DISALLOWED / ASYNC_AGENT_ALLOWED / ApplyAgentToolFilter |
| 鏂板缓 | `internal/tool/filter_test.go` | 杩囨护澶氬眰闃茬嚎娴嬭瘯 |
| 鏂板缓 | `internal/tui/tasks.go` | consumeTaskDone + buildTaskNotification + ESC 鍒囧悗鍙拌緟鍔?|
| 淇敼 | `internal/agent/agent.go` | 鍔?systemPrompt/maxTurns/permissionMode/dontAsk/approvalUpgrader 瀛楁;Run 鎶?runIter;runGuarded 鍔?dontAsk 鐭矾 + approvalUpgrader 鍗囩骇 |
| 淇敼 | `internal/agent/runtime.go` | 鍔?WithSystemPrompt / WithMaxTurns / WithPermissionMode / WithDontAsk / WithApprovalUpgrader / WithProvider 閫夐」 |
| 淇敼 | `internal/agent/agent_test.go` | 涓嶇牬鍧忔棦鏈夋祴璇?|
| 淇敼 | `internal/tool/registry.go` | 涓嶅姩(杩囨护閫昏緫鍦?filter.go) |
| 淇敼 | `internal/tui/tui.go` | TUIParams 鍔?TaskMgr/SubAgentCatalog;Model 鎸佹湁;Init 鍚?consumeTaskDone;AgentTool 娉ㄥ唽鍚?SetParent |
| 淇敼 | `internal/tui/stream.go` | updateStreaming 鍔?ESC 鈫?AdoptRunning 鍒嗘敮 |
| 淇敼 | `internal/tui/skill_fork.go` | 鏀归€犱负璋?subagent.LaunchFork |
| 淇敼 | `internal/tui/tui_test.go` | 琛?ESC 鍒囧悗鍙般€乼ask-notification 娉ㄥ叆娴嬭瘯 |
| 淇敼 | `internal/config/config.go` | 鍔?EnableSubAgentBackground bool(榛樿 true) |
| 淇敼 | `cmd/tilcode/main.go` | LoadCatalog / NewManager / 4 涓?task 宸ュ叿娉ㄥ唽 / Agent 宸ュ叿娉ㄥ唽 + SetParent;TaskMgr / SubAgentCatalog 浼犵粰 tui.New |

## T1: subagent 鍖呯殑 Definition 涓?Source 绫诲瀷

**鏂囦欢:** `internal/subagent/definition.go`
**渚濊禆:** 鏃?
**姝ラ:**
1. 鏂板缓鍖?`subagent`,鍔?`definition.go`,澹版槑 `Source int` 绫诲瀷涓庡洓涓父閲?
   - `SourceBuiltin Source = iota`
   - `SourceUser`
   - `SourceProject`
   - `SourcePlugin`(鍗犱綅)
2. `Source.String()` 杩斿洖 `"builtin" / "user" / "project" / "plugin"`,瓒婄晫杩斿洖 `"unknown"`
3. 澹版槑 `Definition` 缁撴瀯浣?瀛楁濡?plan.md 鎵€杩?`Name / Description / Tools / DisallowedTools / Model / MaxTurns / PermissionMode / DontAsk / Background / SystemPrompt / FilePath / Source`
4. 娉ㄩ噴姣忎釜瀛楁璇箟,寮曠敤 spec F4
5. `Definition.IsFork()` 杩斿洖 `d.Name == "__fork__"`(渚夸簬 ForkDefinition 鍒ゅ埆)

**楠岃瘉:** `go build ./internal/subagent/...` 缂栬瘧閫氳繃

## T2: subagent 瑙ｆ瀽鍣?

**鏂囦欢:** `internal/subagent/parser.go`
**渚濊禆:** T1
**姝ラ:**
1. 鏂板缓 `parser.go`,浠?`skills/parser.go` 澶嶅埗 `parseFrontmatterAndBody` 涓?`utf8BOM` 甯搁噺(鍑犱箮 鉁?涓嶅彉,鏀逛负 `subagent` 鍖呭悕)
2. 澹版槑 `agentNameRegex = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-_]{0,31}$`)`(澶у皬鍐欓兘鍏佽,涓?ch13 README 鐨?`Explore`/`Plan` 涓€鑷?
3. 瀹炵幇 `ParseDefinition(data []byte, filePath string, source Source) (*Definition, error)`:
   - 璋?parseFrontmatterAndBody 鎷?frontmatter map + body
   - YAML unmarshal 鍒颁竴涓复鏃?struct `agentFM`:
     ```go
     type agentFM struct {
         Name           string   `yaml:"name"`
         Description    string   `yaml:"description"`
         Tools          []string `yaml:"tools,omitempty"`
         DisallowedTools []string `yaml:"disallowedTools,omitempty"`
         Model          string   `yaml:"model,omitempty"`
         MaxTurns       int      `yaml:"maxTurns,omitempty"`
         PermissionMode string   `yaml:"permissionMode,omitempty"`
         Background     bool     `yaml:"background,omitempty"`
     }
     ```
   - 鏍￠獙 Name 闈炵┖涓斿尮閰?agentNameRegex
   - 鏍￠獙 Description 闈炵┖
   - 鏍￠獙 Model:绌?/ "inherit" / "haiku" / "sonnet" / "opus" 涔嬩竴,鍏跺畠 stderr 璀﹀憡骞舵敼涓?"inherit"
   - 瑙ｆ瀽 PermissionMode:"dontAsk" 鍗曠嫭璇嗗埆 鈫?Definition.DontAsk=true, Definition.PermissionMode=ModeDefault;鍚﹀垯璋?`permission.ParseMode`,澶辫触 stderr 璀﹀憡骞舵敼涓?ModeDefault
   - 鎶?fm 瀛楁鏄犲皠鍒?Definition 瀛楁(SystemPrompt = body,FilePath = filePath,Source = source)
4. 瀹炵幇 `ParseFile(path string, source Source) (*Definition, error)`:`os.ReadFile` + `ParseDefinition`

**楠岃瘉:** `go test ./internal/subagent/ -run TestParse -v` 閫氳繃(瀵瑰簲 T3 鐨勬祴璇?

## T3: subagent 瑙ｆ瀽鍣ㄦ祴璇?

**鏂囦欢:** `internal/subagent/parser_test.go`
**渚濊禆:** T2
**姝ラ:**
1. 琛ㄩ┍鍔ㄦ祴璇?姝ｅ父瀹屾暣 frontmatter / 浠呭繀濉?/ model 闈炴硶 鈫?璀﹀憡 fallback / permissionMode=dontAsk 鈫?DontAsk=true / 缂?name 鎶ラ敊 / 缂?description 鎶ラ敊 / frontmatter 鏈叧闂?鈫?閿欒
2. body 鍖烘鎻愬彇:楠岃瘉 `---` 鍚庣殑鍐呭(鍘?BOM 鍘诲墠瀵兼崲琛?琚畬鏁村彇鍒?SystemPrompt
3. 娴嬭瘯 ParseFile 璇诲彇涓€涓?testdata/*.md 鏂囦欢
4. 琛ㄩ┍鍔ㄥ啓娉?姣忎釜鐢ㄤ緥闄?`t.Errorf("case %s: ...", name)` 鎻忚堪

**楠岃瘉:** `go test ./internal/subagent/ -run TestParse -v` 鍏ㄩ儴閫氳繃

## T4: 鍐呯疆 Agent 瀹氫箟鏂囦欢

**鏂囦欢:** `internal/subagent/builtin/{general-purpose,explore,plan}.md`
**渚濊禆:** 鏃?
**姝ラ:**
1. 鍒涘缓鐩綍 `internal/subagent/builtin/`
2. `general-purpose.md`:
   ```yaml
   ---
   name: general-purpose
   description: 閫氱敤瀛?Agent,鎷ユ湁鍏ㄩ儴宸ュ叿,鐢ㄤ簬闇€瑕佸畬鏁磋兘鍔涗絾鐙珛涓婁笅鏂囩殑鍦烘櫙
   maxTurns: 30
   ---

   浣犳槸 TilCode 鐨勯€氱敤 Agent銆傛牴鎹敤鎴风殑娑堟伅,浣跨敤鍙敤宸ュ叿瀹屾垚浠诲姟銆?
   鎶婁换鍔″仛瀹?涓嶈杩囧害璁捐,浣嗕篃涓嶈鍋氫竴鍗婂氨鍋溿€?
   瀹屾垚鍚庣敤绠€娲佺殑鎶ュ憡鍥炲:鍋氫簡浠€涔堛€佸叧閿彂鐜般€?
   璋冪敤鏂逛細鎶婄粨鏋滆浆杩扮粰鐢ㄦ埛,鎵€浠ュ彧闇€瑕佸寘鍚鐐广€?
   ```
3. `explore.md`:
   ```yaml
   ---
   name: Explore
   description: 鍙浠ｇ爜鎺㈢储 Agent,閫傚悎鎼滅储銆侀槄璇汇€佺悊娓呰皟鐢ㄩ摼;涓嶈兘淇敼鏂囦欢
   disallowedTools:
     - write_file
     - edit_file
   model: haiku
   maxTurns: 30
   ---

   浣犳槸涓€涓枃浠舵悳绱笓瀹躲€傝繖鏄竴涓彧璇绘帰绱换鍔°€?
   涓ョ:鍒涘缓鏂囦欢銆佷慨鏀规枃浠躲€佸垹闄ゆ枃浠躲€佹墽琛屼换浣曟敼鍙樼郴缁熺姸鎬佺殑鍛戒护銆?
   宸ュ叿绛栫暐:Glob 鍋氭枃浠舵ā寮忓尮閰嶃€丟rep 鎼滅储鏂囦欢鍐呭銆丷ead 璇诲彇宸茬煡璺緞銆丅ash 浠呯敤浜庡彧璇绘搷浣?ls銆乬it log銆乫ind銆乧at)銆?
   灏藉彲鑳藉苟琛屽彂璧峰涓伐鍏疯皟鐢ㄣ€傞珮鏁堝畬鎴愭悳绱㈣姹?娓呮櫚鎶ュ憡鍙戠幇銆?
   ```
4. `plan.md`:
   ```yaml
   ---
   name: Plan
   description: 璁″垝 Agent,鍒嗘瀽闇€姹傘€佸埗瀹氭墽琛岃鍒?浣嗕笉鐩存帴鎵ц;涓?Agent 鎷垮埌璁″垝鍚庨€愭鎵ц
   disallowedTools:
     - write_file
     - edit_file
     - Agent
   maxTurns: 15
   permissionMode: plan
   ---

   浣犳槸涓€涓蒋浠舵灦鏋勫笀鍜岃鍒掍笓瀹躲€傝繖鏄竴涓彧璇昏鍒掍换鍔°€?
   涓ョ:鍒涘缓鏂囦欢銆佷慨鏀规枃浠躲€佸垹闄ゆ枃浠躲€佹墽琛屼换浣曟敼鍙樼郴缁熺姸鎬佺殑鍛戒护銆?
   宸ヤ綔娴佺▼:鈶?鐞嗚В闇€姹?鈶?鐢ㄦ悳绱㈠伐鍏峰厖鍒嗘帰绱唬鐮佸簱 鈶?璁捐鏂规 鈶?杈撳嚭鍒嗘瀹炵幇璁″垝銆?
   鍥炲鏈熬蹇呴』鍒楀嚭 3-5 涓瀹炵幇鏈€鍏抽敭鐨勬枃浠惰矾寰勩€?
   ```

**楠岃瘉:** 涓変釜 .md 鏂囦欢瀛樺湪,frontmatter 鍚堟硶;ParseFile 娴嬭瘯涓嶆姤閿?

## T5: subagent embed 涓庡唴缃姞杞?

**鏂囦欢:** `internal/subagent/embed.go`
**渚濊禆:** T2, T4
**姝ラ:**
1. 鏂板缓 `embed.go`,澹版槑:
   ```go
   //go:embed builtin/*.md
   var builtinFS embed.FS
   ```
2. 瀹炵幇 `builtinDefinitions() []*Definition`:
   - `fs.ReadDir(builtinFS, "builtin")` 鍒楁枃浠?
   - 瀵规瘡涓?.md 鏂囦欢:`fs.ReadFile(builtinFS, "builtin/"+name)` + `ParseDefinition(data, "builtin:"+name, SourceBuiltin)`
   - 瑙ｆ瀽澶辫触 panic(浠ｇ爜 bug,鍚姩鏈熷け璐ュ嵆鐏鹃毦)
3. 杩斿洖 slice,鎸?name 鍗囧簭

**楠岃瘉:** `go test ./internal/subagent/ -run TestBuiltin -v` 閫氳繃(T7)

## T6: Catalog 涓庝笁灞傚姞杞?

**鏂囦欢:** `internal/subagent/catalog.go`
**渚濊禆:** T1, T2, T5
**姝ラ:**
1. 鏂板缓 `catalog.go`,澹版槑:
   ```go
   type Catalog struct {
       mu       sync.Mutex
       defs     map[string]*Definition
       bySource map[Source][]*Definition
   }
   ```
2. 瀹炵幇 `LoadCatalog(root string) *Catalog`:
   - `c := &Catalog{defs: map[string]*Definition{}, bySource: map[Source][]*Definition{}}`
   - 鍔犺浇 builtin 鈫?`c.addAll(builtinDefinitions(), SourceBuiltin)`
   - 鍔犺浇 user 鈫?`c.addAll(loadFromDir(filepath.Join(homeDir, ".tilcode/agents"), SourceUser), SourceUser)`
   - 鍔犺浇 project 鈫?`c.addAll(loadFromDir(filepath.Join(root, ".tilcode/agents"), SourceProject), SourceProject)`
   - plugin 灞傛湰鏈熻烦杩?
3. 瀹炵幇 `loadFromDir(dir string, source Source) []*Definition`:
   - 鐩綍涓嶅瓨鍦?鈫?杩斿洖 nil
   - 閬嶅巻 *.md 鏂囦欢,閫愪釜 ParseFile;澶辫触 stderr 璀﹀憡骞惰烦杩?
   - 杩斿洖 slice
4. 瀹炵幇 `addAll(defs []*Definition, source Source)`:
   - 鍚屽悕鏃堕珮浼樺厛绾ц鐩?鍥犱负鎸?builtin 鈫?user 鈫?project 椤哄簭鍔犺浇,鍚庡姞鐨勪紭鍏堢骇鏇撮珮)
   - 鍚屾椂寰€ `bySource[source]` 杩藉姞
5. 瀹炵幇 `Resolve(name string) (*Definition, bool)`
6. 瀹炵幇 `List() []*Definition`(鎸?name 鍗囧簭)
7. 瀹炵幇 `ListBySource(s Source) []*Definition`
8. 瀹炵幇 `ForkDefinition() *Definition`:
   ```go
   return &Definition{
       Name: "__fork__",
       Description: "Fork-based subagent",
       Model: "inherit",
       MaxTurns: 25,
       PermissionMode: permission.ModeDefault,
       // Tools/DisallowedTools 鐣欑┖ -> 宸ュ叿闆嗙户鎵跨埗
   }
   ```

**楠岃瘉:** `go test ./internal/subagent/ -run TestCatalog -v` 閫氳繃

## T7: Catalog 娴嬭瘯

**鏂囦欢:** `internal/subagent/catalog_test.go`
**渚濊禆:** T6
**姝ラ:**
1. 娴嬭瘯 builtinDefinitions 杩斿洖 3 涓?def(general-purpose / Explore / Plan)
2. 娴嬭瘯涓夊眰瑕嗙洊:鐢?t.TempDir() 閫犱竴涓」鐩?root 涓庝竴涓?HOME 璺緞(set/unset HOME 鐜鍙橀噺),鍒嗗埆鏀?explore.md
3. 楠岃瘉 Resolve("Explore") 鍦ㄤ笁绉嶆儏褰笅杩斿洖鐨?Source 姝ｇ‘(閮芥湁 鈫?project;鍙湁 user+builtin 鈫?user;鍙湁 builtin 鈫?builtin)
4. 娴嬭瘯 ForkDefinition 杩斿洖 IsFork()=true
5. 娴嬭瘯鍔犺浇閿欒澶勭悊:鏀句竴涓潪娉?frontmatter 鏂囦欢,鍔犺浇鍚庤鏂囦欢 *琚烦杩?,鍏朵粬鏂囦欢浠嶆甯?

**楠岃瘉:** `go test ./internal/subagent/ -v` 鍏ㄩ儴閫氳繃

## T8: 宸ュ叿杩囨护澶氬眰闃茬嚎

**鏂囦欢:** `internal/tool/filter.go`
**渚濊禆:** 鏃?
**姝ラ:**
1. 鏂板缓 `filter.go`,澹版槑涓変釜鍏ㄥ眬鍙橀噺:
   ```go
   var ALL_AGENT_DISALLOWED_TOOLS = []string{"Agent"}
   var CUSTOM_AGENT_DISALLOWED_TOOLS = []string{}
   var ASYNC_AGENT_ALLOWED_TOOLS = []string{
       "read_file", "write_file", "edit_file",
       "glob", "grep",
       "bash",
       "load_skill", "install_skill",
   }
   ```
2. 澹版槑 `FilterParams` 缁撴瀯浣?
   ```go
   type FilterParams struct {
       All        []string  // registry 鐨勫叏閮ㄥ伐鍏峰悕
       Source     int       // 1=builtin, 2=user, 3=project, 4=plugin(鏁板€奸渶涓?subagent.Source 瀵归綈,杩欓噷鐢?int 閬垮厤鍙嶅悜渚濊禆)
       Background bool
       Allowed    []string  // Agent 瀹氫箟鐨?tools 鐧藉悕鍗?
       Disallowed []string  // Agent 瀹氫箟鐨?disallowedTools 榛戝悕鍗?
   }
   ```
3. 瀹炵幇 `ApplyAgentToolFilter(p FilterParams) []string`:
   鎸?spec F30 椤哄簭:
   - 璧风偣 = `p.All` 鍓湰
   - 杩囨护 1:鍘婚櫎 `ALL_AGENT_DISALLOWED_TOOLS`
   - 杩囨护 2:鑻?`p.Source >= 2`(闈?builtin),鍐嶅幓闄?`CUSTOM_AGENT_DISALLOWED_TOOLS`(鏈湡涓虹┖,璺宠繃)
   - 杩囨护 3:鑻?`p.Background`,涓?`ASYNC_AGENT_ALLOWED_TOOLS + isMCPOrSkill(name)` 鍙栦氦闆?
   - 杩囨护 4:鍘婚櫎 `p.Disallowed`
   - 杩囨护 5:鑻?`len(p.Allowed) > 0`,涓庝箣鍙栦氦闆?
4. 杈呭姪鍑芥暟 `isMCPOrSkill(name string) bool`:`strings.HasPrefix(name, "mcp__")` || ...瀵?skill 宸ュ叿鐨勮瘑鍒湰鏈熸殏涓嶆帴鍏?涓?Registry 涓嶅尯鍒?鍏堟寜鍚嶅瓧鍓嶇紑 + 鍐呯疆鍩虹宸ュ叿鐧藉悕鍗曞厹搴?

**楠岃瘉:** `go build ./internal/tool/...` 缂栬瘧閫氳繃

## T9: 宸ュ叿杩囨护娴嬭瘯

**鏂囦欢:** `internal/tool/filter_test.go`
**渚濊禆:** T8
**姝ラ:**
1. 琛ㄩ┍鍔ㄦ祴璇?ApplyAgentToolFilter 瑕嗙洊鍚勭粍鍚?
   - 榛樿:鏃犲悗鍙般€佹棤鐧藉悕鍗曘€佹棤榛戝悕鍗?鈫?鍘?Agent 鍗冲彲
   - 鍚庡彴:鍙?ASYNC_AGENT_ALLOWED_TOOLS 浜ら泦
   - 榛戝悕鍗?`disallowed=[bash]` 鈫?涓嶅惈 bash
   - 鐧藉悕鍗?`allowed=[read_file, grep]` 鈫?浠呰繖涓や釜
   - 榛?鐧?鐧藉悕鍗曞厛鏀剁獎,榛戝悕鍗曞啀鍓旈櫎
   - 鍚庡彴 + MCP 宸ュ叿:MCP 宸ュ叿(mcp__xxx)琚繚鐣?鐧藉悕鍗?OK)
2. 鍗曠嫭娴嬭瘯 isMCPOrSkill 杈圭晫

**楠岃瘉:** `go test ./internal/tool/ -run TestApplyAgentToolFilter -v` 閫氳繃

## T10: Agent 鍖呮墿灞?- 鏂板 Option

**鏂囦欢:** `internal/agent/runtime.go`
**渚濊禆:** 鏃?
**姝ラ:**
1. 鍦?`Agent` 缁撴瀯浣撳姞瀛楁(agent.go):
   ```go
   systemPrompt     string
   maxTurns         int  // 0=鐢ㄥ叏灞€ maxIterations
   permissionMode   permission.Mode
   permissionModeSet bool   // 鍖哄垎闆跺€间笌鏈缃?
   dontAsk          bool
   approvalUpgrader ApprovalUpgrader
   ```
2. 鍦?`runtime.go` 鍔?6 涓柊 Option:
   ```go
   func WithSystemPrompt(s string) Option { return func(a *Agent) { a.systemPrompt = s } }
   func WithMaxTurns(n int) Option { return func(a *Agent) { if n > 0 { a.maxTurns = n } } }
   func WithPermissionMode(m permission.Mode) Option { return func(a *Agent) { a.permissionMode = m; a.permissionModeSet = true } }
   func WithDontAsk(b bool) Option { return func(a *Agent) { a.dontAsk = b } }
   func WithApprovalUpgrader(fn ApprovalUpgrader) Option { return func(a *Agent) { a.approvalUpgrader = fn } }
   func WithProvider(p llm.Provider) Option { return func(a *Agent) { a.provider = p } }
   ```
3. 鍔犳敞閲婅В閲婃瘡涓€夐」璇箟

**楠岃瘉:** `go build ./internal/agent/...` 缂栬瘧閫氳繃

## T11: ApprovalUpgrader 绫诲瀷

**鏂囦欢:** `internal/agent/permission_upgrade.go`
**渚濊禆:** T10
**姝ラ:**
1. 鏂板缓鏂囦欢,澹版槑:
   ```go
   type ApprovalUpgrader func(ctx context.Context, req *ApprovalRequest) (permission.Outcome, bool)
   ```
2. 娉ㄩ噴瑙ｉ噴:瀛?Agent 鎶婂鎵硅姹傚崌绾у埌鐖?TUI 鐨勫洖璋?杩斿洖 (outcome, ok)鈥斺€攐k=false 鏃惰皟鐢ㄦ柟搴旇蛋榛樿 emit Approval 璺緞

**楠岃瘉:** `go build ./internal/agent/...` 缂栬瘧閫氳繃

## T12: Fork 璺緞杈呭姪鍑芥暟

**鏂囦欢:** `internal/agent/fork.go`
**渚濊禆:** 鏃?绾嚱鏁?
**姝ラ:**
1. 鏂板缓 `fork.go`,澹版槑甯搁噺:
   ```go
   const ForkBoilerplateTag = "<fork_boilerplate>"

   const ForkBoilerplate = `<fork_boilerplate>
   浣犳槸涓€涓?Fork 鍑烘潵鐨勫伐浣滆繘绋嬨€備綘涓嶆槸涓?Agent銆?
   瑙勫垯(涓嶅彲鍗忓晢):
   1. 涓嶈兘鍐?Fork(璋冪敤 Agent 宸ュ叿浼氳鎷︽埅)銆?
   2. 涓嶈瀵硅瘽銆佷笉瑕佹彁闂€佷笉瑕佽姹傜‘璁ゃ€?
   3. 鐩存帴浣跨敤宸ュ叿:璇绘枃浠躲€佹悳绱唬鐮併€佸仛淇敼銆?
   4. 涓ユ牸闄愬埗鍦ㄤ綘琚垎閰嶇殑浠诲姟鑼冨洿鍐呫€?
   5. 鏈€缁堟姤鍛婁互 "Scope:" 寮€澶?500 瀛椾互鍐呫€?
   </fork_boilerplate>

   `
   ```
2. 瀹炵幇 `BuildForkedMessages(parentMsgs []llm.Message, task string) []llm.Message`:
   - 娣辨嫹璐?parentMsgs(鍙傝€?conversation.NewFromMessages 鐨勬嫹璐濋€昏緫)
   - 鎵弿鏈熬 assistant 娑堟伅鐨?ToolCalls:瀵逛簬姣忎釜鏈厤瀵圭殑 ToolCallID,鍦?cloned 鏈熬杩藉姞 RoleTool 娑堟伅(姣忎釜 ID 涓€鏉?placeholder ToolResult{Content:"[forked, skipped]", IsError:true})
     - 閰嶅妫€鏌?鐪嬬湅 cloned 鍚庣画鏄惁鏈?RoleTool 娑堟伅娑堣垂杩欎簺 ID
   - 杩藉姞鏈€鍚庝竴鏉?user 娑堟伅:`Content = ForkBoilerplate + task`
3. 瀹炵幇 `IsForkContext(msgs []llm.Message) bool`:
   - 閬嶅巻 msgs,鑻?user/tool/assistant 娑堟伅鍐呭鍚?`ForkBoilerplateTag` 鈫?杩斿洖 true
   - 榛樿 false

**楠岃瘉:** `go test ./internal/agent/ -run TestFork -v` 閫氳繃(T13)

## T13: Fork 杈呭姪鍑芥暟娴嬭瘯

**鏂囦欢:** `internal/agent/fork_test.go`
**渚濊禆:** T12
**姝ラ:**
1. 娴嬭瘯 BuildForkedMessages 绌?parent 鈫?杩斿洖鍗曟潯 user 娑堟伅鍚?Boilerplate + task
2. 娴嬭瘯 parent 鏈熬鏈夊畬鏁?assistant + tool_result 閰嶅:cloned 鏈熬 == parent 鏈熬 + 涓€鏉?user
3. 娴嬭瘯 parent 鏈熬 assistant 鏈?2 涓?tool_use 娌￠厤瀵?cloned 涓拷鍔?1 鏉?RoleTool(2 涓?placeholder ToolResult)鍐嶈拷鍔?1 鏉?user
4. 娴嬭瘯 IsForkContext:娑堟伅涓惈 Boilerplate 鈫?true;涓嶅惈 鈫?false

**楠岃瘉:** `go test ./internal/agent/ -run TestFork -v` 閫氳繃

## T14: runGuarded 鍔?dontAsk 鐭矾涓?approvalUpgrader

**鏂囦欢:** `internal/agent/agent.go`
**渚濊禆:** T10, T11
**姝ラ:**
1. 淇敼 `runGuarded`,鍦?`default: // Ask` 鍒嗘敮閲?
   ```go
   case Ask:
       // 瀛?Agent dontAsk 妯″紡:鐩存帴 Allow
       if a.dontAsk {
           return a.runTool(ctx, c), true
       }
       // 瀛?Agent 鍗囩骇鍒扮埗 TUI 瀹℃壒
       if a.approvalUpgrader != nil {
           if o, ok := a.approvalUpgrader(ctx, &ApprovalRequest{
               Name: c.Name, Args: argsPreview(c.Input), Reason: reason,
               Respond: nil, // upgrader 鍐呴儴澶勭悊 Respond
           }); ok {
               switch o {
               case permission.OutcomeAllowOnce: return a.runTool(ctx, c), true
               case permission.OutcomeAllowForever: _ = a.eng.PersistLocalAllow(c); return a.runTool(ctx, c), true
               default: return denyResult(c.ID, "鐢ㄦ埛鎷掔粷浜嗘湰娆¤皟鐢?), true
               }
           }
       }
       // 榛樿璺緞:emit Approval event(涓?Agent inline / Skill fork 閮借蛋姝?
       o, ok := a.requestApproval(ctx, c, reason, ch)
       ...
   ```
2. 淇敼 `Check` 璋冪敤鍓?濡傛灉瀛?Agent 璁句簡 permissionMode(`a.permissionModeSet=true`),鐢?`a.permissionMode` 瑕嗙洊鍏ュ弬 mode
3. 淇敼 streamLoop 鎷?defs 澶勭殑 allowedTools 閫昏緫(宸叉湁,鏃犻』鏀?

**楠岃瘉:** `go test ./internal/agent/ -v` 鐜版湁娴嬭瘯涓嶇牬

## T15: RunToCompletion 瀹炵幇

**鏂囦欢:** `internal/agent/run_to_completion.go`
**渚濊禆:** T10, T14
**姝ラ:**
1. 鏂板缓鏂囦欢,瀹炵幇:
   ```go
   func (a *Agent) RunToCompletion(ctx context.Context, conv *conversation.Conversation, task string, events chan<- Event) (string, error)
   ```
2. 閫昏緫:
   - 鎶?task 浣滀负 user 娑堟伅:`conv.AddUser(task)`(娉ㄦ剰 conv 鍙兘宸茬粡琚?Fork 璺緞棰勮濉?
   - 璁＄畻 maxTurns:`turns := a.maxTurns; if turns == 0 { turns = maxIterations }`
   - 澶嶇敤 Run 鐨勫惊鐜€昏緫:浣嗕笉鐢?channel,鐩存帴鍐呴儴娑堣垂;鏀逛负杩斿洖 finalText + err
   - 鎷嗗嚭 helper `runIter(ctx, conv, mode, iter, defs, sys, envText, reminder, eventsChan) (text string, calls []llm.ToolCall, done bool, err error)` 璁?Run 鍜?RunToCompletion 閮借皟
   - `Run` 鏀归€犱负 璋?runIter 閫愯疆;RunToCompletion 涔熸槸
   - 瀛?Agent 鐢ㄦā寮?`mode := permission.ModeDefault; if a.permissionModeSet { mode = a.permissionMode }`
3. 閫€鍑烘潯浠?`done==true`(妯″瀷涓嶅啀璋冨伐鍏?鈫?杩斿洖 finalText;瑙﹁揪 turns 鈫?杩斿洖 finalText + ErrMaxTurnsReached;ctx 鍙栨秷 鈫?杩斿洖 finalText + ctx.Err();鍑洪敊 鈫?杩斿洖 finalText + err
4. 鍦ㄦ瘡杞唴缁х画鍋?hook 璋冨害(PreToolUse/PostToolUse/Stop 绛?,浣?SubAgent 涓嶈Е鍙?memory update
5. events 閫氶亾杞彂:鎶?Tool / Text / Approval 浜嬩欢杞彂鍑哄幓(渚?TaskManager / TUI 鎺ユ敹)

**楠岃瘉:** `go test ./internal/agent/ -run TestRunToCompletion -v` 閫氳繃(T16)

## T16: RunToCompletion 娴嬭瘯

**鏂囦欢:** `internal/agent/run_to_completion_test.go`
**渚濊禆:** T15
**姝ラ:**
1. 鐢?mock provider(宸叉湁 testhelpers)妯℃嫙涓€涓洖鍚堣繑鍥炵函鏂囨湰鐨勫瓙 Agent 鈫?RunToCompletion 杩斿洖 "ok",err==nil
2. 妯℃嫙涓€涓洖鍚堣繑鍥?tool_use(宸茬煡宸ュ叿),涓嬩竴杞繑鍥炵函鏂囨湰 鈫?宸ュ叿琚墽琛屻€乫inalText="..."
3. 妯℃嫙妯″瀷涓€鐩磋皟宸ュ叿涓嶅嚭鏂囨湰,瑙﹁揪 maxTurns=3 鈫?杩斿洖 ErrMaxTurnsReached
4. 娴嬭瘯 dontAsk:瀛?Agent 璁?WithDontAsk(true) + 妯″瀷璋冧竴涓?Ask 绾у伐鍏?濡?bash) 鈫?宸ュ叿琚嚜鍔ㄦ斁琛屾墽琛?
5. 娴嬭瘯 approvalUpgrader 鍥炶皟琚懡涓?瀛?Agent 璁句簡 upgrader,Ask 鏃?upgrader 琚皟鐢?鐢?mock upgrader 楠岃瘉)
6. 娴嬭瘯 events channel 杞彂:杩愯瀛?Agent 鏃舵妸 events 鏀堕泦鍒?slice,鏂█鍚?Tool/Text 浜嬩欢

**楠岃瘉:** `go test ./internal/agent/ -run TestRunToCompletion -v` 鍏ㄩ儴閫氳繃

## T17: Agent 宸ュ叿瀹炵幇

**鏂囦欢:** `internal/agent/agent_tool.go`
**渚濊禆:** T8, T12, T15
**姝ラ:**
1. 鏂板缓鏂囦欢,澹版槑:
   ```go
   type AgentTool struct {
       catalog   AgentCatalog  // 鎺ュ彛,閬垮厤鍙嶅悜渚濊禆 subagent 鍖?
       taskMgr   TaskManager
       parent    *Agent
       bgEnabled bool
   }

   type AgentCatalog interface {
       Resolve(name string) (*subagent.Definition, bool) // 鏆傛椂 fine,subagent 涓嶄緷璧?agent
       ForkDefinition() *subagent.Definition
       List() []*subagent.Definition
   }

   type TaskManager interface {
       Launch(ctx context.Context, ag *Agent, conv *conversation.Conversation, name, task string) string
       AdoptRunning(ctx context.Context, ag *Agent, conv *conversation.Conversation, name string, ev <-chan Event, cancel context.CancelFunc, partial *PartialState) string
       UpgradeApproval(ctx context.Context, req *ApprovalRequest) (permission.Outcome, bool)
   }
   ```
2. **瑙ｅ喅寰幆渚濊禆**:agent 鍖呰寮曠敤 subagent 鍖?浣?subagent 涓嶅簲鍙嶈繃鏉ャ€傛鏌?subagent.Definition 鏄惁寮曠敤 agent 鍖呪€斺€旂洰鍓?Definition 鍙紩鐢?permission 鍖?娌￠棶棰樸€傜洿鎺?import "tilcode/internal/subagent"銆?
3. **AgentTool 鎺ュ彛瀹炵幇**:
   - Name() = "Agent"
   - Description() 鍔ㄦ€?鍩虹鎻忚堪 + `subagent_type 鍙€夊€?" + strings.Join(catalog.List() 鐨?name, ", ")`
   - Parameters():鎸?spec F1 鍐?JSON Schema
   - ReadOnly() = false
   - Execute(ctx, args):
4. **Execute 涓绘祦绋?*:
   ```go
   var aArgs AgentArgs
   if err := json.Unmarshal(args, &aArgs); err != nil { 杩斿洖 err }
   if aArgs.Prompt == "" { 杩斿洖閿欒 "prompt is required" }
   if aArgs.Description == "" { 杩斿洖閿欒 "description is required" }

   // 闃插祵濂?
   if isSubAgentContext(ctx) { 杩斿洖閿欒 "subagent cannot spawn Agent" }
   if conv := getParentConv(ctx); conv != nil && IsForkContext(conv.Messages()) { 杩斿洖閿欒 "Fork subagent cannot spawn Agent (boilerplate detected)" }

   // Resolve 瀹氫箟
   var def *subagent.Definition
   if aArgs.SubagentType != "" {
       if d, ok := t.catalog.Resolve(aArgs.SubagentType); !ok { 杩斿洖閿欒 "unknown subagent_type: " + aArgs.SubagentType } else { def = d }
   } else {
       def = t.catalog.ForkDefinition()
   }

   // 鍐冲畾鍚庡彴
   background := def.Background || aArgs.RunInBackground || def.IsFork()
   if background && !t.bgEnabled { 杩斿洖閿欒 "background mode is disabled by config" }

   // 宸ュ叿杩囨护
   allowed := tool.ApplyAgentToolFilter(tool.FilterParams{
       All:        registryAllNames(t.parent.registry),
       Source:     int(def.Source),
       Background: background,
       Allowed:    def.Tools,
       Disallowed: def.DisallowedTools,
   })

   // provider
   provider := t.parent.provider
   // (model 瀛楁鍒囨崲 provider 鐨勯€昏緫鏆備粠绠€:鏈湡涓嶅疄鐜版寜妯″瀷鍒囨崲,鍚庣画瀹屽杽)

   // 鏋勯€犲瓙 Agent
   subRuntime := NewSessionRuntime(200000)
   subAgent := New(provider, t.parent.registry, t.parent.version, t.parent.eng,
       WithRuntime(subRuntime),
       WithAllowedTools(allowed),
       WithSystemPrompt(def.SystemPrompt),
       WithMaxTurns(def.MaxTurns),
       WithPermissionMode(def.PermissionMode),
       WithDontAsk(def.DontAsk),
       WithApprovalUpgrader(t.taskMgr.UpgradeApproval),
       WithHookEngine(t.parent.hookEngine),
   )
   // 鏍囪瀛?Agent 涓婁笅鏂?璁╅€掑綊 Agent 宸ュ叿璋冪敤琚嫤鎴?
   childCtx := withSubAgentContext(ctx)

   // 瀛?Conv
   subConv := conversation.New()
   if def.IsFork() {
       parentMsgs := getParentConvMessages(ctx, t.parent)  // 浠庢煇绉嶆満鍒跺彇鐖?conv;鑻?ctx 娌″甫,fallback 鎶ラ敊
       forked := BuildForkedMessages(parentMsgs, aArgs.Prompt)
       subConv = conversation.NewFromMessages(forked, nil, nil)
   }

   // 鍚庡彴璺緞
   if background {
       taskID := t.taskMgr.Launch(ctx, subAgent, subConv, aArgs.Name, aArgs.Prompt)
       return tool.Result{Content: fmt.Sprintf(`{"task_id":"%s","status":"async_launched"}`, taskID)}
   }

   // 鍓嶅彴璺緞
   timeoutCtx, cancel := context.WithTimeout(childCtx, autoBackgroundDuration)
   events := make(chan Event, 32)
   var partial PartialState
   go aggregatePartial(events, &partial)

   finalText, err := subAgent.RunToCompletion(timeoutCtx, subConv, aArgs.Prompt, events)
   close(events)

   if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
       taskID := t.taskMgr.AdoptRunning(ctx, subAgent, subConv, aArgs.Name, nil /* already done? */, cancel, &partial)
       return tool.Result{Content: fmt.Sprintf(`{"task_id":"%s","status":"timed_out_to_background"}`, taskID)}
   }
   cancel()
   if err != nil { return tool.Result{Content: "subagent error: " + err.Error(), IsError: true} }
   return tool.Result{Content: finalText}
   ```
5. 瀹炵幇杈呭姪鍑芥暟:`isSubAgentContext / withSubAgentContext / getParentConvMessages / aggregatePartial`
6. 鎻愪緵 `SetParent(a *Agent)` 璁?main 鍦?tui.New 涔嬪悗鍥炲～ parent 寮曠敤

**楠岃瘉:** `go test ./internal/agent/ -run TestAgentTool -v` 閫氳繃(T18)

## T18: Agent 宸ュ叿娴嬭瘯

**鏂囦欢:** `internal/agent/agent_tool_test.go`
**渚濊禆:** T17
**姝ラ:**
1. 娴嬭瘯 missing prompt 鈫?杩斿洖閿欒
2. 娴嬭瘯 unknown subagent_type 鈫?杩斿洖閿欒
3. 娴嬭瘯 known subagent_type(鐢ㄤ竴涓?mock catalog 娉ㄥ叆)鈫?瀛?Agent 璺戝姩骞惰繑鍥炵粨鏋?
4. 娴嬭瘯 run_in_background=true 鈫?杩斿洖 `async_launched` JSON
5. 娴嬭瘯宓屽:鐢?withSubAgentContext 鍖?ctx 鍚庤皟 Execute 鈫?杩斿洖閿欒
6. 娴嬭瘯 IsForkContext 鍏滃簳:鐢?forked subConv 璋?Agent 宸ュ叿鎷︽埅
7. 娴嬭瘯 EnableSubAgentBackground=false 鏃?background 璺緞鎶ラ敊

**楠岃瘉:** `go test ./internal/agent/ -run TestAgentTool -v` 鍏ㄩ儴閫氳繃

## T19: task 鍖呭熀纭€缁撴瀯

**鏂囦欢:** `internal/task/manager.go`
**渚濊禆:** T10, T15
**姝ラ:**
1. 鏂板缓鍖?`task`,鍔?doc.go 涓?manager.go
2. 澹版槑 `Status int` 涓庡洓涓父閲?`StatusRunning / StatusCompleted / StatusFailed / StatusCancelled`
3. 澹版槑 `Usage` 缁撴瀯浣?瀵归綈 agent.Usage)
4. 澹版槑 `BackgroundTask` 缁撴瀯浣?瀛楁濡?plan.md)
5. 澹版槑 `PartialState` 缁撴瀯浣?
6. 澹版槑 `Manager` 缁撴瀯浣?`mu sync.Mutex; tasks map[string]*BackgroundTask; byName map[string]string; done chan string; counter int64`
7. 瀹炵幇 `NewManager() *Manager`:`done = make(chan string, 32)`,counter=0
8. 瀹炵幇 `nextID() string`:`atomic.AddInt64(&counter, 1)` 鍚庢牸寮忓寲涓?`task_<8 瀛楄妭鍗佸叚杩涘埗>`(鐢?`time.Now().UnixNano() ^ counter` 鍙栦綆 4 瀛楄妭瓒冲)
9. 瀹炵幇 `Get(id)` / `List()` / `SubscribeDone()` 绛夋煡璇㈡柟娉?

**楠岃瘉:** `go build ./internal/task/...` 缂栬瘧閫氳繃

## T20: Manager.Launch 瀹炵幇

**鏂囦欢:** `internal/task/manager.go`
**渚濊禆:** T19
**姝ラ:**
1. 瀹炵幇:
   ```go
   func (m *Manager) Launch(parentCtx context.Context, ag *agent.Agent, conv *conversation.Conversation, name, taskText string) string {
       id := m.nextID()
       ctx, cancel := context.WithCancel(parentCtx)
       bt := &BackgroundTask{
           ID: id, Name: name, SubAgent: ag, Conv: conv, Task: taskText,
           Status: StatusRunning, StartTime: time.Now(), Cancel: cancel,
       }
       m.mu.Lock()
       m.tasks[id] = bt
       if name != "" { m.byName[name] = id }  // 鍚庡惎鍔ㄨ鐩栧墠
       m.mu.Unlock()

       go func() {
           defer func() {
               if r := recover(); r != nil {
                   bt.Status = StatusFailed
                   bt.Err = fmt.Errorf("subagent panic: %v", r)
                   bt.EndTime = time.Now()
               }
               select {
               case m.done <- id:
               default:
                   fmt.Fprintf(os.Stderr, "task manager: done channel full, dropping notification for %s\n", id)
               }
           }()

           events := make(chan agent.Event, 32)
           go aggregateTaskEvents(events, bt)

           text, err := ag.RunToCompletion(ctx, conv, taskText, events)
           close(events)

           bt.EndTime = time.Now()
           if err != nil {
               if errors.Is(err, context.Canceled) {
                   bt.Status = StatusCancelled
               } else {
                   bt.Status = StatusFailed
                   bt.Err = err
                   bt.Result = text
               }
           } else {
               bt.Status = StatusCompleted
               bt.Result = text
           }
       }()
       return id
   }
   ```
2. 瀹炵幇 `aggregateTaskEvents(ch <-chan agent.Event, bt *BackgroundTask)`:姣忎釜 Tool PhaseStart 绱姞 ToolCount + 鏇存柊 LastActivity;姣忎釜 Usage 绱姞鍒?bt.Usage

**楠岃瘉:** `go test ./internal/task/ -run TestLaunch -v` 閫氳繃(T22)

## T21: Manager.Stop / AdoptRunning / SendMessage / UpgradeApproval

**鏂囦欢:** `internal/task/manager.go`
**渚濊禆:** T20
**姝ラ:**
1. 瀹炵幇 `Stop(id) bool`:鏌?tasks 鈫?璋?task.Cancel();杩斿洖鏄惁鎵惧埌
2. 瀹炵幇 `AdoptRunning(...)`:涓?Launch 绫讳技浣嗘帴鏀跺凡 derive 鐨?ag/conv/cancel/events;鍒涘缓 BackgroundTask,鎶?PartialState 瀛楁澶嶅埗杩涘幓,璧?goroutine 缁х画娑堣垂 ev 骞惰窇鍔?娉ㄦ剰姝ゆ椂 ag.RunToCompletion 宸茬粡鍦ㄧ埗 ctx 涓窇;鐖?ctx 瓒呮椂鍚庡瓙 ctx 涔?done;Adopt 瀹為檯涓婃槸寮€涓€涓?goroutine 缁х画娑堣垂 events channel 鐩村埌鍏抽棴)
   - 绠€鍖栨柟妗?Adopt 涓嶈皟 RunToCompletion(鍥犱负 RunToCompletion 宸插湪鍓嶅彴鍚姩);鍙槸娉ㄥ唽 BackgroundTask 鐘舵€併€佽仛鍚堜簨浠躲€佺瓑 events channel 鍏抽棴鍚庡啓缁堟€併€乸ush done
   - cancel 鏄柊鐨?derive context 鐨?cancel,Stop 鏃剁敤
3. 瀹炵幇 `SendMessage(parentCtx, name, message)`:
   - 鏌?byName 鈫?id
   - 鏌?Get(id) 鈫?bt;bt.Status != Completed 鈫?ErrTaskBusy
   - bt.Conv.AddUser(message);bt.Status = StatusRunning;bt.StartTime/EndTime 涓嶉噸缃?
   - 閲嶆柊璧?goroutine 璺?RunToCompletion(鍚屾牱鐨?ag/conv);璺戝畬閫昏緫鍚?Launch
   - 杩斿洖 (id, nil)
4. 瀹炵幇 `UpgradeApproval(ctx, req) (Outcome, bool)`:鎶?req 杞彂鍒颁竴涓叏灞€ channel(`approvalCh chan *agent.ApprovalRequest`);TUI 娑堣垂;杩斿洖 ok=false 鏃惰皟鐢ㄦ柟璧伴粯璁よ矾寰?
   - 绠€鍖?鏈湡 UpgradeApproval 鐩存帴杩斿洖 (0, false)鈥斺€旇 Approval 璧板埌瀛?Agent 鑷繁鐨?Run channel,TUI 閫氳繃 events 杞彂鎰熺煡

**楠岃瘉:** `go test ./internal/task/ -run TestStop -v` 閫氳繃

## T22: task 鍖呮祴璇?

**鏂囦欢:** `internal/task/manager_test.go`
**渚濊禆:** T20, T21
**姝ラ:**
1. 鐢?mock provider + mock agent 妯℃嫙涓€涓?subAgent 鈫?Launch 鈫?绛?done channel 鈫?楠岃瘉 status=Completed, result 姝ｇ‘
2. 鐢ㄤ竴涓晠鎰?panic 鐨?mock agent 鈫?Launch 鈫?done 鏀跺埌 鈫?status=Failed,Err 闈炵┖
3. Stop:Launch 鍚庣珛鍒?Stop 鈫?done 鏀跺埌 鈫?status=Cancelled
4. SendMessage:Launch + 绛?Completed 鈫?SendMessage 閲嶆柊璺?鈫?鎷垮埌鏂扮粨鏋?
5. byName 瑕嗙洊:Launch 涓ゆ鍚?name 鈫?鍚庡惎鍔ㄨ鐩?

**楠岃瘉:** `go test ./internal/task/ -v` 鍏ㄩ儴閫氳繃

## T23: 4 涓悗鍙颁换鍔″伐鍏?

**鏂囦欢:** `internal/task/tools.go`
**渚濊禆:** T19, T20, T21
**姝ラ:**
1. 瀹炵幇 `NewTaskListTool(m *Manager) tool.Tool`:
   - Name()="TaskList",ReadOnly()=true,Parameters() 绌哄璞?
   - Execute:杩斿洖 JSON 褰㈠ `[{"id":"...","name":"...","status":"running","tool_count":3,"last_activity":"bash"},...]`
2. 瀹炵幇 `NewTaskGetTool(m *Manager) tool.Tool`:
   - Name()="TaskGet",Parameters() 鍚?`task_id` required
   - Execute:Get(id) 鈫?鍏ㄥ瓧娈?JSON;鎵句笉鍒?鈫?IsError=true
3. 瀹炵幇 `NewTaskStopTool(m *Manager) tool.Tool`:
   - Name()="TaskStop",Parameters() 鍚?`task_id` required
   - Execute:m.Stop(id) 鈫?`{"status":"cancellation_requested"}` 鎴?閿欒
4. 瀹炵幇 `NewSendMessageTool(m *Manager) tool.Tool`:
   - Name()="SendMessage",Parameters() 鍚?`name` / `message` required
   - Execute:m.SendMessage(ctx, name, msg) 鈫?`{"task_id":"...","status":"resumed"}` 鎴?閿欒
5. 鎵€鏈夊伐鍏峰疄鐜?tool.SystemTool(IsSystem 杩斿洖 true),璁╁畠浠湪瀛?Agent 宸ュ叿鍒楄〃涓粯璁よ眮鍏?

**楠岃瘉:** `go test ./internal/task/ -run TestTools -v` 閫氳繃(T24)

## T24: 4 涓伐鍏风殑鍗曟祴

**鏂囦欢:** `internal/task/tools_test.go`
**渚濊禆:** T23
**姝ラ:**
1. TaskList:Launch 鍑犱釜浠诲姟鍚庤皟 鈫?杩斿洖 JSON 鍚墍鏈?
2. TaskGet:宸茬煡 id 鈫?杩斿洖瀹屾暣瀛楁
3. TaskGet:鏈煡 id 鈫?IsError=true
4. TaskStop:Stop 涓€涓?running task 鈫?杩斿洖鎴愬姛 + task 鐘舵€佸彉 Cancelled
5. SendMessage:Launch 涓€涓换鍔¤窇瀹?鈫?SendMessage 鈫?杩斿洖鏂?status

**楠岃瘉:** `go test ./internal/task/ -v` 鍏ㄩ儴閫氳繃

## T25: TUI 鍔?TaskMgr / SubAgentCatalog wiring

**鏂囦欢:** `internal/tui/tui.go`
**渚濊禆:** T6, T19, T23
**姝ラ:**
1. 鍦?`TUIParams` 鍔犲瓧娈?
   ```go
   TaskMgr         *task.Manager
   SubAgentCatalog *subagent.Catalog
   ```
2. 鍦?`Model` 鍔犲瓧娈?
   ```go
   taskMgr         *task.Manager
   subAgentCatalog *subagent.Catalog
   ```
3. 鍦?`New` 鍐?
   - 鎶?params 鐨勫瓧娈垫寕鍒?Model
   - Init() 鏈熬鍚姩 `go m.consumeTaskDone()`
4. 鍦?`Agent` 鏋勯€犱箣鍚?鍗?provider 璺緞):
   - 涓?Agent 涔熷簲璇ユ惡甯?ApprovalUpgrader(鍏跺疄涓?Agent 涓嶉渶瑕?浣?Agent 宸ュ叿鏋勯€犳椂闇€瑕?ApprovalUpgrader 缁欏瓙 Agent 鐢?
   - Agent 宸ュ叿鐨?parent 閫氳繃 `SetParent(m.agent)` 鍥炲～

**楠岃瘉:** `go build ./internal/tui/...` 缂栬瘧閫氳繃

## T26: task notification 娉ㄥ叆

**鏂囦欢:** `internal/tui/tasks.go`
**渚濊禆:** T19, T25
**姝ラ:**
1. 鏂板缓鏂囦欢,瀹炵幇:
   ```go
   func (m *Model) consumeTaskDone() {
       for id := range m.taskMgr.SubscribeDone() {
           bt, ok := m.taskMgr.Get(id)
           if !ok { continue }
           notif := buildTaskNotification(bt)
           if m.runtime != nil {
               m.runtime.AppendReminders([]string{notif})
           }
       }
   }
   ```
2. 瀹炵幇 `buildTaskNotification(bt *task.BackgroundTask) string`:
   ```
   <task-notification>
   Task <id> (name="<name>"): <status>
   Result: <result 鎴?閿欒>
   </task-notification>
   ```
3. 娉ㄩ噴瑙ｉ噴琛屼负(F19)

**楠岃瘉:** `go build ./internal/tui/...` 缂栬瘧閫氳繃

## T27: ESC 鍒囧悗鍙?

**鏂囦欢:** `internal/tui/stream.go`
**渚濊禆:** T19, T25
**姝ラ:**
1. 鍦?`updateStreaming` 鍐?`case streamMsg:` 涔嬪墠鍔?`case tea.KeyPressMsg:`:
   ```go
   case tea.KeyPressMsg:
       if msg.String() == "esc" && m.foregroundSubAgent != nil {
           // 绉讳氦鍚庡彴
           id := m.taskMgr.AdoptRunning(m.ctx, m.foregroundSubAgent.agent, m.foregroundSubAgent.conv, m.foregroundSubAgent.name, m.foregroundSubAgent.events, m.foregroundSubAgent.cancel, m.foregroundSubAgent.partial)
           m.foregroundSubAgent = nil
           // 鏄剧ず涓€鏉￠€氱煡
           return tea.Println(noticeBlock(fmt.Sprintf("[esc] 瀛?Agent 鍒囧埌鍚庡彴 (task=%s)", id)))
       }
       return nil
   ```
2. 澧炲姞 `foregroundSubAgent` 瀛楁鍒?`Model` 璺熻釜褰撳墠鍓嶅彴瀛?Agent;Agent 宸ュ叿寮€濮嬪墠鍙拌窇鍔ㄦ椂璁剧疆,璺戝畬娓呴櫎
3. 娉ㄦ剰:鍓嶅彴瀛?Agent 鐨勮窇鍔ㄥ叾瀹炴槸鍦?Agent 宸ュ叿鐨?Execute 鍐呭悓姝ラ樆濉炵殑,涓?TUI 姝ゆ椂鏄?"绛?tool_result" 鐘舵€併€傝繖鎰忓懗鐫€ ESC 鎷︽埅闇€瑕佸湪 Agent 宸ュ叿鐨?Execute 鍐呭仛(閫氳繃 m.foregroundSubAgent 鍏变韩鐘舵€?

**绠€鍖栨柟妗?** 鐢变簬鍓嶅彴瀛?Agent 鍦?Agent 宸ュ叿鍚屾闃诲鍐?ESC 鍒囧悗鍙伴渶瑕佸伐鍏峰唴鐩戝惉 ctx 涓€绫绘満鍒躲€傛湰鏈熷疄鐜颁繚瀹堢増:Agent 宸ュ叿鐨勫墠鍙拌矾寰勫彧鏀寔銆岃秴鏃惰嚜鍔ㄥ垏鍚庡彴銆?涓嶆敮鎸?ESC 鍒囧悗鍙?ESC 鍒囧悗鍙扮暀寰呭悗缁?ch14+ 瀹屽杽銆傚湪 plan.md 涓?spec.md 閲岃鏍囨敞杩欎竴鍙樻洿銆?

**閲嶈鍙樻洿:** F17/AC11 璋冩暣涓?鏈湡 ESC 鍒囧悗鍙?*涓嶅疄鐜?*,鍙疄鐜般€岃秴鏃惰嚜鍔ㄥ垏鍚庡彴銆嶄笌銆屾樉寮?run_in_background銆嶃€俿pec.md 宸插啓鍑?checklist 璺宠繃 ESC 鍦烘櫙銆?

淇敼鏂瑰悜:璺宠繃 T27 鐨?ESC 閮ㄥ垎,鍙繚鐣?foregroundSubAgent 瀛楁渚涙湭鏉ユ墿灞曘€?

**楠岃瘉:** `go build ./internal/tui/...` 缂栬瘧閫氳繃

## T28: Skill fork 鏀归€?

**鏂囦欢:** `internal/tui/skill_fork.go`
**渚濊禆:** T15
**姝ラ:**
1. 鐜版湁 `runSubAgent` 鍐呴儴宸茬粡鍦ㄧ敤 `subAgent.Run`;鏀归€犱负鐢?`RunToCompletion`:
   ```go
   func (m *Model) runSubAgent(ctx context.Context, conv *conversation.Conversation, opts skills.ForkOptions) (string, error) {
       if m.provider == nil { return "", errSubAgentNoProvider }

       prov := m.provider
       // (model 鍒囨崲閫昏緫淇濈暀)

       subRuntime := agent.NewSessionRuntime(200000)
       subAgent := agent.New(prov, m.registry, m.version, m.engine,
           agent.WithRuntime(subRuntime),
           agent.WithAllowedTools(opts.AllowedTools),
           agent.WithHookEngine(m.hookEngine),
       )

       // 鐩存帴璋?RunToCompletion(events=nil,鍓嶅彴鍚屾)
       finalText, err := subAgent.RunToCompletion(ctx, conv, "" /* 姝ゅ conv 鏈熬宸插惈 user task */, nil)
       if err != nil { return "", err }
       return finalText, nil
   }
   ```
2. **娉ㄦ剰**:鐜版湁 skills.Executor 璋冪敤鍓嶅凡缁忔妸浠诲姟浣滀负 user 娑堟伅瑁呭～鍒?conv(`buildForkConversation` 鏈熬 `conv.AddUser(rendered)`)銆傛柊鐗?RunToCompletion 鍐呴儴鍙堜細 conv.AddUser(task);鑻?task="" 浼氳拷鍔犵┖娑堟伅銆?*鏀?RunToCompletion 涓哄厑璁?task="" 鏃朵笉杩藉姞**(if task != "" { conv.AddUser(task) }),鎴栬€呮敼 skills.Executor 涓嶅啀瑁呭～ user 娑堟伅璁?RunToCompletion 瑁呭～銆?
3. 閫夌涓€绉嶆柟妗堚€斺€擱unToCompletion 鍔?if 鍒ゆ柇

**楠岃瘉:** `go test ./internal/skills/... ./internal/tui/...` 鐜版湁娴嬭瘯涓嶇牬

## T29: Agent 宸ュ叿娉ㄥ唽鍒?registry

**鏂囦欢:** `cmd/tilcode/main.go`
**渚濊禆:** T17, T20, T23, T25
**姝ラ:**
1. 鍦?main.go 閫傚綋浣嶇疆(skills.LoadCatalog 涔嬪悗):
   ```go
   subagentCatalog := subagent.LoadCatalog(root)
   taskMgr := task.NewManager()

   // 4 涓?task 宸ュ叿
   registry.Register(task.NewTaskListTool(taskMgr))
   registry.Register(task.NewTaskGetTool(taskMgr))
   registry.Register(task.NewTaskStopTool(taskMgr))
   registry.Register(task.NewSendMessageTool(taskMgr))

   // Agent 宸ュ叿(parent 鏆備负 nil,绋嶅悗 SetParent)
   agentTool := agent.NewAgentTool(subagentCatalog, taskMgr, nil, cfg.EnableSubAgentBackground)
   registry.Register(agentTool)
   ```
2. tui.New 璋冪敤鎵╁睍 TUIParams:
   ```go
   m, err := tui.New(... , tui.TUIParams{
       Writer:          writer,
       MemMgr:          memMgr,
       InstructionText: instructionText,
       MemoryText:      memoryText,
       SessionsDir:     sessionsDir,
       Catalog:         catalog,
       HookEngine:      hookEngine,
       TaskMgr:         taskMgr,
       SubAgentCatalog: subagentCatalog,
   })
   ```
3. tui.New 杩斿洖鍚庡洖濉?parent:
   ```go
   if a := m.MainAgent(); a != nil {
       agentTool.SetParent(a)
   }
   ```
4. tui.Model 鍔?`MainAgent() *agent.Agent` 鏂规硶杩斿洖 m.agent

**楠岃瘉:** `go build ./...` 缂栬瘧閫氳繃;杩愯 TilCode 涓嶆姤閿?

## T30: config 鍔?EnableSubAgentBackground

**鏂囦欢:** `internal/config/config.go`
**渚濊禆:** 鏃?
**姝ラ:**
1. 鍦?Config 缁撴瀯浣撳姞瀛楁:
   ```go
   EnableSubAgentBackground *bool `yaml:"enableSubAgentBackground,omitempty"`
   ```
2. 鍔?Effective() 鏂规硶:
   ```go
   func (c Config) EffectiveEnableSubAgentBackground() bool {
       if c.EnableSubAgentBackground == nil { return true }
       return *c.EnableSubAgentBackground
   }
   ```
3. 娉ㄩ噴璇存槑:榛樿 true;false 鏃舵墍鏈?SubAgent 寮哄埗鍓嶅彴,Fork 璺緞浼氭姤閿?

**楠岃瘉:** `go build ./internal/config/...` 閫氳繃

## T31: subagent.LaunchFork 鍏敤 wiring

**鏂囦欢:** `internal/subagent/launch.go`
**渚濊禆:** T6, T15, T17
**姝ラ:**
1. 鏂板缓 `launch.go`,瀹炵幇:
   ```go
   type ForkLaunchOpts struct {
       AllowedTools []string
       Model        string
       Conv         *conversation.Conversation  // 宸茶濉殑瀛愬璇?
       SystemPrompt string
       Background   bool
       EventsSink   chan<- agent.Event
       Provider     llm.Provider
       Registry     *tool.Registry
       Engine       *permission.Engine
       Version      string
       HookEngine   *hook.Engine
   }

   func LaunchFork(ctx context.Context, opts ForkLaunchOpts) (string, error)
   ```
2. 瀹炵幇缁嗚妭:
   - 鏋勯€?SessionRuntime / Agent(绫讳技 agent_tool 鐨勫墠鍙拌矾寰?
   - 璋?RunToCompletion(ctx, opts.Conv, "" /* conv 宸插惈 task */, opts.EventsSink)
   - 杩斿洖 finalText / err
3. **閬垮厤寰幆渚濊禆**:subagent.LaunchFork 寮曠敤 agent 鍖?涓烘瀯閫?Agent);agent 涓嶅紩鐢?subagent(Agent 宸ュ叿鏄?agent 鍖呭唴閮?宸ュ巶绛惧悕鎺ュ彈 AgentCatalog 鎺ュ彛閬垮紑 import)
   - 浣?agent_tool 鍐呰繕鏄 import "tilcode/internal/subagent"鈥斺€斿洜涓?Definition 绫诲瀷銆傝繖灏卞舰鎴?subagent 鈫?agent 涔嬮棿鐨勬贩涔便€?
   - **鎷嗚В鏂规**:
     - Definition 绫诲瀷鏀惧湪 subagent 鍖?
     - Catalog 鎺ュ彛鍦?agent 鍖呭唴瀹氫箟(鍙敤 List 蹇呰鏂规硶)
     - subagent.LaunchFork 涓嶈繑鍥炲埌 agent 涓?鑰屾槸鐢?agent 鏆撮湶鐨?RunToCompletion 鍏叡 API
4. 绠€鍖?agent_tool 鐩存帴 import subagent;subagent.LaunchFork 涔?import agent銆?*寰幆渚濊禆!** 杩欐潯璺蛋涓嶉€氥€?
5. **鐪熸鏂规**:
   - subagent 鍖呭彧鏀?Definition / Catalog / 鍔犺浇閫昏緫(绾暟鎹?
   - LaunchFork 鏀惧湪 agent 鍖呭唴(鍥犱负瀹冭鏋勯€?agent.Agent)
   - agent_tool 涔熸斁 agent 鍖?宸叉湁)
   - tui/skill_fork 璋?agent.LaunchFork(鎶?Definition 褰撳弬鏁颁紶鍏?

**閲嶆柊璋冩暣鏂囦欢缁撴瀯:**
- 鍒犻櫎 `internal/subagent/launch.go`(鏈换鍔″彇娑?
- 鏂板缓 `internal/agent/launch.go` 瀹炵幇 LaunchFork
- skills 鐨?fork 鍥炶皟鏀逛负璋?`agent.LaunchFork`

**楠岃瘉:** 瑙?T28 楠岃瘉

## T32: 闆嗘垚娴嬭瘯 - 瀹屾暣璺緞

**鏂囦欢:** `internal/agent/agent_tool_integration_test.go`(鏂板)
**渚濊禆:** T17, T20, T29
**姝ラ:**
1. 绔埌绔?mock:鏋勯€犱竴涓?mock provider 璁╀富 Agent 璋?Agent 宸ュ叿(subagent_type="Explore"),瀛?Agent 涔熻窇鍥炵函鏂囨湰
2. 楠岃瘉 tool_result 鍖呭惈瀛?Agent 鐨?finalText
3. 楠岃瘉瀛?Agent 宸ュ叿璋冪敤娌＄湅鍒?Agent 宸ュ叿(杩囨护鐢熸晥)
4. 楠岃瘉鍚庡彴璺緞:run_in_background=true 鈫?绔嬪嵆杩斿洖 async_launched JSON,涓?Agent 缁х画

**楠岃瘉:** `go test ./internal/agent/ -run TestAgentToolIntegration -v` 閫氳繃

## T33: 缂栬瘧涓庣患鍚堟祴璇?

**渚濊禆:** T1-T32
**姝ラ:**
1. `go build ./...`
2. `go vet ./...`
3. `go test ./...`

**楠岃瘉:** 鍏ㄩ儴鍛戒护閫氳繃,鏃犲け璐ョ敤渚?

## 鎵ц椤哄簭

```
T1 鈫?T2 鈫?T3
       鈫?
        T5 鈫?T6 鈫?T7
       鈫?
       T4
T8 鈫?T9
T10 鈫?T11 鈫?T14
T10 鈫?T12 鈫?T13
T14, T15 鈫?T16
T8, T12, T15 鈫?T17 鈫?T18
T19 鈫?T20 鈫?T21 鈫?T22
T19 鈫?T20 鈫?T23 鈫?T24
T6, T19, T23 鈫?T25 鈫?T26
T25 鈫?T27(鏈湡璺宠繃 ESC)
T15 鈫?T28
T30 鈫?T29
T29 鈫?T32
鎵€鏈?鈫?T33
```


