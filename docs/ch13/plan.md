# SubAgent 鏈哄埗 Plan

## 鏋舵瀯姒傝

鏈珷瀹炵幇鎷嗕负鍥涗釜灞傛锛?

1. **subagent 鍖?*锛堟柊澧?鏍稿績鏁版嵁灞傦級鈥斺€斿畾涔?Agent 瑙掕壊鐨勬暟鎹粨鏋勩€丮arkdown+YAML 瑙ｆ瀽銆丆atalog 澶氭潵婧愬姞杞姐€佸唴缃鑹?embed
2. **task 鍖?*锛堟柊澧?鍚庡彴杩愯灞傦級鈥斺€擿task.Manager` 绠＄悊鍚庡彴浠诲姟鐢熷懡鍛ㄦ湡,4 涓唴缃伐鍏?TaskList/TaskGet/TaskStop/SendMessage)
3. **agent 鍖呮墿灞?*鈥斺€旀柊澧?`RunToCompletion` 鏂规硶銆? 涓柊 Option銆丗ork 璺緞杈呭姪鍑芥暟 `buildForkedMessages`銆佸瓙 Agent 鏉冮檺鍗囩骇 callback
4. **宸ュ叿涓?TUI 闆嗘垚灞?*鈥斺€擜gent 宸ュ叿瀹炵幇銆佸伐鍏疯繃婊ゅ灞傞槻绾垮父閲忋€乀UI 鎺ュ叆 task notification銆丒SC 鍒囧悗鍙般€丼kill fork 鏀归€犱负澶嶇敤 SubAgent 搴曞骇

妯″潡鏋勬垚锛?

- `subagent.Definition` / `subagent.Catalog` / `subagent.SourceXxx` 鈥?鏁版嵁缁撴瀯涓庝笁灞傚姞杞?
- `subagent/builtin/*.md` 鈥?鍐呯疆 3 涓鑹叉枃浠?go:embed
- `task.Manager` / `task.BackgroundTask` 鈥?鍚庡彴浠诲姟绠＄悊涓庣敓鍛藉懆鏈?
- `task.*Tool` 鈥?4 涓唴缃伐鍏?娉ㄥ唽鍒?`tool.Registry`
- `agent.RunToCompletion` / `agent.WithSystemPrompt` / `agent.WithProvider` / `agent.WithMaxTurns` / `agent.WithPermissionMode` / `agent.WithApprovalUpgrader` 鈥?Agent 鍖呮墿灞?
- `agent/fork.go` 鈥?`BuildForkedMessages`銆丗ork Boilerplate 甯搁噺
- `agent/agent_tool.go` 鈥?Agent 宸ュ叿瀹炵幇
- `tool/filter.go` 鈥?`ALL_AGENT_DISALLOWED_TOOLS` / `ASYNC_AGENT_ALLOWED_TOOLS` 甯搁噺涓庤繃婊ゅ嚱鏁?
- `tui` 鏀瑰姩 鈥?TaskManager wiring銆丒SC 鍒囧悗鍙般€乣<task-notification>` 娉ㄥ叆銆佸瓙 Agent 瀹℃壒寮圭獥
- `tui/skill_fork.go` 鏀归€?鈥?澶嶇敤 `subagent.LaunchFork`

## 鏍稿績鏁版嵁缁撴瀯

### subagent.Definition

```go
// Definition 鏄竴涓?Agent 瑙掕壊鐨勫畬鏁村畾涔?浠?Markdown+YAML frontmatter 瑙ｆ瀽銆?
type Definition struct {
    Name           string         // frontmatter.name (-> agentType)
    Description    string         // frontmatter.description (-> whenToUse)
    Tools          []string       // frontmatter.tools 鐧藉悕鍗?绌鸿〃绀轰笉鏀剁獎
    DisallowedTools []string      // frontmatter.disallowedTools 榛戝悕鍗?
    Model          string         // "haiku" / "sonnet" / "opus" / "inherit";缂虹渷 "inherit"
    MaxTurns       int            // 0 琛ㄧず娌跨敤鍏ㄥ眬榛樿 (25)
    PermissionMode permission.Mode // permission.ParseMode 瑙ｆ瀽;"dontAsk" 鍗曠嫭澶勭悊(瑙?DontAsk 瀛楁)
    DontAsk        bool           // 鏄惁鍚敤"缁曡繃 Ask"鐨勫瓙 Agent 鍏滃簳妯″紡
    Background     bool           // 寮哄埗鍚庡彴
    SystemPrompt   string         // Markdown body(鍘?frontmatter 鍚庣殑鍏ㄦ枃)
    FilePath       string         // 瀹氫箟鏂囦欢缁濆璺緞(鐢ㄤ簬璋冭瘯)
    Source         Source         // SourceProject / SourceUser / SourceBuiltin / SourcePlugin
}

type Source int

const (
    SourceBuiltin Source = iota
    SourceUser
    SourceProject
    SourcePlugin // 鍗犱綅
)

func (s Source) String() string // "builtin" / "user" / "project" / "plugin"
```

### subagent.Catalog

```go
type Catalog struct {
    mu       sync.Mutex
    defs     map[string]*Definition // name -> 鏈€楂樹紭鍏堢骇瀹氫箟
    bySource map[Source][]*Definition // 鍚勫眰鐨勫壇鏈?鐢ㄤ簬 /agents 鍛戒护灞曠ず涓?debug)
}

func LoadCatalog(root string) *Catalog
// 椤哄簭鍔犺浇:builtin -> user -> project,浼樺厛绾ч珮鐨勮鐩栦綆鐨?
// 瑙ｆ瀽閿欒璧?stderr 璀﹀憡骞惰烦杩?杩斿洖闈?nil Catalog 鍗充娇鏃犱换浣曞畾涔夈€?

func (c *Catalog) Resolve(name string) (*Definition, bool)
func (c *Catalog) List() []*Definition // 鎸?name 鎺掑簭
func (c *Catalog) ListBySource(s Source) []*Definition

// LaunchFork 杩斿洖涓€涓?Fork 璺緞"鐢ㄧ殑涓存椂 Definition鈥斺€攏ame="__fork__",SystemPrompt="" (瀛?Agent 璧扮户鎵跨殑绯荤粺鎻愮ず),
// 浣?DisallowedTools 涓嶅簲鍖呭惈 Agent 宸ュ叿(Fork 瀛?Agent 宸ュ叿闆嗕繚鐣?Agent,闈?QuerySource 闃绘柇)銆?
func (c *Catalog) ForkDefinition() *Definition
```

### task.Manager 涓?BackgroundTask

```go
// BackgroundTask 鏄竴涓悗鍙板瓙 Agent 鐨勫畬鏁寸姸鎬佸揩鐓с€?
type BackgroundTask struct {
    ID           string                  // manager 鐢熸垚,濡?"task_<8 瀛楄妭鍗佸叚杩涘埗>"
    Name         string                  // F1 涓?Agent 宸ュ叿 name 鍙傛暟,鍙┖
    SubAgent     *agent.Agent
    Conv         *conversation.Conversation
    Task         string                  // 鍒濆浠诲姟鏂囨湰(SendMessage 涓嶆洿鏂版瀛楁)
    Status       Status                  // running/completed/failed/cancelled
    Result       string                  // 璺戝畬鐨勬渶缁堟枃鏈?
    Err          error
    StartTime    time.Time
    EndTime      time.Time
    Cancel       context.CancelFunc
    Usage        Usage                   // 绱 token
    ToolCount    int                     // 宸ュ叿璋冪敤绱
    LastActivity string                  // 鏈€杩戜竴娆″伐鍏峰悕
}

type Status int

const (
    StatusRunning Status = iota
    StatusCompleted
    StatusFailed
    StatusCancelled
)

type Usage struct {
    Input, Output, CacheWrite, CacheRead int64
}

// Manager 绠＄悊鍚庡彴浠诲姟銆傜嚎绋嬪畨鍏ㄣ€?
type Manager struct {
    mu     sync.Mutex
    tasks  map[string]*BackgroundTask
    byName map[string]string         // name -> id,寮卞紩鐢?鍚庡惎鍔ㄧ殑瑕嗙洊
    done   chan string               // 瀹屾垚浠诲姟鐨?id push 杩涘幓,TUI 娑堣垂;缂撳啿 32
}

func NewManager() *Manager

// Launch 璧蜂竴涓悗鍙?goroutine 璺?agent.RunToCompletion;Conv 搴旇鏄凡缁忚濉簡娑堟伅鐨勫瓙瀵硅瘽銆?
// 杩斿洖 ID;goroutine 鍐呴儴璺戝畬鍚庡啓 status/result + push 鍒?done銆?
func (m *Manager) Launch(parentCtx context.Context, ag *agent.Agent, conv *conversation.Conversation, name, task string) (id string)

// AdoptRunning 鎶婁竴涓鍦ㄥ墠鍙拌窇鐨?agent 绉讳氦鍒板悗鍙般€?
// 璋冪敤鏂瑰簲宸茬粡鎶?鐢ㄦ埛鐨?ESC / 120 绉掕秴鏃?瀵瑰簲鐨?cancel 鍑嗗濂?骞舵妸宸?partial 鏀堕泦鐨勪簨浠跺悙鍒?partial 鍐呫€?
// Manager 鎺ョ ev 浜嬩欢娴佺户缁秷璐?鐩村埌 Done 鎴?Err銆?
func (m *Manager) AdoptRunning(parentCtx context.Context, ag *agent.Agent, conv *conversation.Conversation, name string, ev <-chan agent.Event, cancel context.CancelFunc, partial *PartialState) (id string)

// PartialState 鏄墠鍙扳啋鍚庡彴绉讳氦鏃跺凡鏀堕泦鐨勪腑闂寸姸鎬併€?
type PartialState struct {
    LastAssistantText string
    ToolCount         int
    LastActivity      string
    Usage             Usage
}

func (m *Manager) Get(id string) (*BackgroundTask, bool)
func (m *Manager) List() []*BackgroundTask // 鎸?StartTime 鍗囧簭
func (m *Manager) Stop(id string) bool
// SubscribeDone 杩斿洖 done channel;TUI 鍦ㄤ富浜嬩欢寰幆閲?select 娑堣垂,
// 鏀跺埌 id 鍚庢煡 Get 鎷跨姸鎬?鎶?<task-notification> 鎷煎埌 runtime.PendingReminders銆?
func (m *Manager) SubscribeDone() <-chan string

// SendMessage 缁欎竴涓粛瀛樻椿鐨勫悗鍙?Agent 缁淳浠诲姟銆?
// 鎵句笉鍒?name -> ErrTaskNotFound;status != Completed -> ErrTaskBusy銆?
// 鎴愬姛鏃舵妸 message 鍔犲埌 Conv,閲嶆柊 Launch 涓€涓柊杞?杩斿洖鏂扮殑 id 杩樻槸鍚?id?鈥斺€旈€夋嫨**鍚?id**,
// 鐘舵€佷粠 Completed 閲嶇疆鍥?Running)銆?
func (m *Manager) SendMessage(parentCtx context.Context, name, message string) (id string, err error)
```

### agent 鍖呮墿灞?

```go
// 鏂板鏂规硶 ---

// RunToCompletion 鎵ц瀛?Agent 鐨?璺戝埌搴?寰幆銆?
// 澶嶇敤涓?Run 鐨勫嚑涔庢墍鏈夐€昏緫(streamOnce / executeBatched / 鏉冮檺鍒ゅ畾),鍖哄埆:
//   - 涓嶉€氳繃 channel 杩斿洖浜嬩欢(鍐呴儴娑堣垂),鏈€缁堣繑鍥?finalText
//   - maxTurns 鐢?a.maxTurns 鍐冲畾(鑻?0 鍒欑敤 maxIterations)
//   - 涓嶈Е鍙?memory update / 涓嶈Е鍙?compact reminder 绛変富瀵硅瘽涓撳睘閫昏緫(瀛?Agent 涓婁笅鏂囩煭,
//     涓嶉渶瑕?浣嗗唴閮ㄤ緷鐒惰蛋 manageContextAuto 闃叉瓒呴暱)
//   - 鎺ュ彈涓€涓彲閫夌殑 events 閫氶亾,鎶婂唴閮ㄤ簨浠?text/tool/approval)杞彂鍑哄幓鈥斺€擳askManager 鍊熸鑱氬悎 ToolCount/LastActivity,
//     TUI 鍊熸娓叉煋鍓嶅彴瀛?Agent 鐨勮繘搴?
func (a *Agent) RunToCompletion(ctx context.Context, conv *conversation.Conversation, task string, events chan<- Event) (finalText string, err error)

// 鏂板 Option ---

func WithSystemPrompt(text string) Option // 瀛?Agent 瑙掕壊 prompt
func WithProvider(p llm.Provider) Option
func WithMaxTurns(n int) Option
func WithPermissionMode(m permission.Mode) Option
func WithDontAsk(enabled bool) Option              // 瀛?Agent dontAsk 妯″紡
func WithApprovalUpgrader(fn ApprovalUpgrader) Option // 鍗囩骇鍒扮埗 TUI 鐨?callback
func WithParentRegistry(r *tool.Registry) Option   // 鏆傛椂涓?WithRegistry 绛変环,鏄惧紡鍖哄垎璇箟

// ApprovalUpgrader 鏄瓙 Agent 鎶婂鎵硅姹傚崌绾у埌鐖?TUI 鐨勫洖璋冦€?
// 瀹炵幇鏂?TaskManager 鎶婅姹傝浆鍙戝埌涓?TUI 鐨勪簨浠舵祦;鍓嶅彴 inline 妯″紡鐩存帴澶嶇敤鐜版湁 Approval 璺緞銆?
type ApprovalUpgrader func(ctx context.Context, req *ApprovalRequest) (permission.Outcome, bool)
```

`Agent` 缁撴瀯浣撴柊澧炲瓧娈?
- `systemPrompt string` 鈥?闈炵┖鏃?buildEnvText / BuildSystemPrompt 闃舵鐢ㄦ瑕嗙洊榛樿
- `maxTurns int` 鈥?0 琛ㄧず鐢ㄥ叏灞€ maxIterations
- `permissionMode permission.Mode` 鈥?瀛?Agent 鍚姩妯″紡(涓?Agent 鐢?TUI 鐨勮繍琛屾椂 mode)
- `dontAsk bool`
- `approvalUpgrader ApprovalUpgrader`

### fork.go 鍐呭

```go
const ForkBoilerplateTag = "<fork_boilerplate>"

// ForkBoilerplate 鏄?Fork 瀛?Agent 棣栨潯 user 娑堟伅鐨勫墠缂€,绾︽潫鍏惰涓恒€?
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

// BuildForkedMessages 鎶婄埗瀵硅瘽鍏嬮殕鍒?Fork 瀛愬璇?澶勭悊鎮┖ tool_use,杩藉姞 Boilerplate+task銆?
//
// 琛屼负:
//   1. 娣辨嫹璐?parentMsgs(鎵€鏈?Message + 鍐呴儴 ToolCalls/ToolResults 鍒囩墖)
//   2. 鎵弿鏈熬 assistant 娑堟伅鐨?ToolCalls,濡傛灉瀵瑰簲鐨?RoleTool 娑堟伅缂哄け,
//      鐢熸垚涓€鏉?placeholder ToolResults(姣忎釜 ID 瀵逛竴鏉?[forked, skipped]" 閿欒鍐呭)
//   3. 杩藉姞 user 娑堟伅 = ForkBoilerplate + task
//
// 杩斿洖鏂版秷鎭垪琛?鐩存帴鐢?conversation.NewFromMessages 瑁呰浇鍗冲彲銆?
func BuildForkedMessages(parentMsgs []llm.Message, task string) []llm.Message

// IsForkContext 鍒ゅ畾涓€涓?conversation 鐨勬秷鎭巻鍙叉槸鍚︽潵鑷?Fork(鐢?ForkBoilerplateTag 鎵弿)銆?
// QuerySource 妫€娴嬬殑鍏滃簳鏈哄埗鈥斺€攃aller 閾句涪澶辨椂闈犺繖涓€?
func IsForkContext(msgs []llm.Message) bool
```

### Agent 宸ュ叿

`internal/agent/agent_tool.go`锛?

```go
// AgentTool 鏄敞鍐屽埌 tool.Registry 鐨勭粺涓€ Agent 宸ュ叿銆?
type AgentTool struct {
    catalog       *subagent.Catalog
    taskMgr       *task.Manager
    parentAgent   *Agent                                     // 鍙?provider/registry/eng/runtime 绛?
    bgEnabled     bool                                       // N6 閰嶇疆寮€鍏?
}

func NewAgentTool(catalog *subagent.Catalog, mgr *task.Manager, parent *Agent, bgEnabled bool) tool.Tool

// Name 杩斿洖 "Agent"
// ReadOnly 杩斿洖 false(瀛?Agent 鍙兘鍋氫换浣曚簨)
// Description 鍒楀嚭宸茬煡鐨?subagent_type 鍚?浠?catalog.List() 娓叉煋

// Execute 涓绘祦绋?
//   1. 瑙ｆ瀽 args -> AgentArgs{prompt, description, subagent_type, model, run_in_background, name}
//   2. 鏍￠獙:prompt 闈炵┖銆乨escription 闈炵┖;
//   3. 妫€娴嬪祵濂?浠?ctx 鍙?ParentInfo,鑻?parent 宸叉槸瀛?Agent 鎴栧璇濆巻鍙插惈 fork tag -> 杩斿洖閿欒
//   4. Resolve 瀹氫箟:subagent_type 闈炵┖璧?catalog.Resolve,绌鸿蛋 catalog.ForkDefinition
//   5. 鍐冲畾 background:def.Background || args.RunInBackground || (鏄?fork)
//   6. 搴旂敤宸ュ叿杩囨护澶氬眰闃茬嚎 ApplyAgentToolFilter,寰楀埌 allowed []string
//   7. 閫?provider:args.Model 闈炵┖ -> 鍒?鍚﹀垯 def.Model 闈?inherit -> 鍒?鍚﹀垯鐢?parent
//   8. 鏋勯€犲瓙 Agent + 瀛?Conv(绌虹櫧鎴?Fork 璺緞瑁呭～娑堟伅)
//   9. 鍓嶅彴璺緞:寮€ ctx,WithTimeout 120s,璺?RunToCompletion;
//      - 瀹屾垚 鈫?杩斿洖 finalText
//      - 瓒呮椂/ESC 鈫?AdoptRunning,杩斿洖 {task_id, status:"timed_out_to_background"}
//   10. 鍚庡彴璺緞:Launch,杩斿洖 {task_id, status:"async_launched"}
```

### 宸ュ叿杩囨护澶氬眰闃茬嚎

`internal/tool/filter.go`:

```go
// ALL_AGENT_DISALLOWED_TOOLS 鏄换浣曞瓙 Agent 姘歌繙涓嶈兘鐢ㄧ殑宸ュ叿鍚嶅垪琛ㄣ€?
// 鏈湡鏈€灏忓垪琛?Agent銆傚悗缁彲鎵╁睍 AskUserQuestion / TaskStop / 绯荤粺绾ф晱鎰熷伐鍏枫€?
var ALL_AGENT_DISALLOWED_TOOLS = []string{"Agent"}

// CUSTOM_AGENT_DISALLOWED_TOOLS 鏄嚜瀹氫箟(user / project / plugin 鏉ユ簮)Agent 姣斿唴缃?Agent 澶氱鐢ㄧ殑宸ュ叿銆?
// 鏈湡涓虹┖銆?
var CUSTOM_AGENT_DISALLOWED_TOOLS = []string{}

// ASYNC_AGENT_ALLOWED_TOOLS 鏄悗鍙?Agent 宸ュ叿鐧藉悕鍗曘€?
// 涓嶅惈 Agent / TaskStop / SendMessage / TaskList / TaskGet 绛変换浣曞厓宸ュ叿銆?
var ASYNC_AGENT_ALLOWED_TOOLS = []string{
    "read_file", "write_file", "edit_file",
    "glob", "grep",
    "bash",
    "load_skill", "install_skill",
}
// MCP 宸ュ叿涓?Skill 宸ュ叿鎸夊伐鍏峰懡鍚嶇害瀹氬姩鎬佽瘑鍒?浠?"mcp__" 璧峰ご / 鏉ヨ嚜 RegisterSkillTool),
// 閫氳繃 IsAllowedInBackground 鍑芥暟璧板彟涓€鏉″垎鏀垽瀹氥€?

// FilterParams 鏄繃婊や竴涓?Agent 鐨勫伐鍏峰垪琛ㄧ殑鍙傛暟銆?
type FilterParams struct {
    All        []string // registry 鐨勫叏閮ㄥ伐鍏峰悕(鎸夋敞鍐岄『搴?
    Source     subagent.Source
    Background bool
    Allowed    []string // Agent 瀹氫箟 frontmatter.tools 鐧藉悕鍗?
    Disallowed []string // Agent 瀹氫箟 frontmatter.disallowedTools 榛戝悕鍗?
}

// ApplyAgentToolFilter 鎸?spec F30 椤哄簭杩囨护銆?
// 杩斿洖鏈€缁?allowed 鍒楄〃(浼犵粰 agent.WithAllowedTools)銆?
func ApplyAgentToolFilter(p FilterParams) []string
```

### TUI 闆嗘垚灞?

`internal/tui/tui.go` 鏀瑰姩锛?
- `TUIParams` 鍔?`TaskManager *task.Manager`(鐢?main 娉ㄥ叆)
- `Model` 鎸佹湁 `taskMgr *task.Manager`
- `Init()` 鏈熬鍚姩涓€涓?go-routine 娑堣垂 `taskMgr.SubscribeDone()`,鎶?`<task-notification>` 鎷兼垚 reminder 鎺ㄥ埌 `m.runtime.AppendReminders`
- 涓诲璇?Agent 閫氳繃 `agent.WithApprovalUpgrader(m.taskMgr.UpgradeApproval)` 璁╁瓙 Agent 瀹℃壒鍗囩骇鍥炰富 TUI

`internal/tui/stream.go` 鏀瑰姩锛?
- `updateStreaming` 鐩戝惉 ESC 閿?`tea.KeyPressMsg` "esc"):鑻?m.state==stateStreaming 涓斿綋鍓嶆湁杩愯涓殑 SubAgent 鈫?璋?`m.taskMgr.AdoptRunning`,鍒囧洖 idle 鎬?
- 鐩戝惉 SubAgent ApprovalRequest 杞彂鈥斺€擳askManager 閫氳繃 events channel 杞洖涓?TUI 璧扮幇鏈?Approval 璺緞

`internal/tui/skill_fork.go` 鏀归€狅細
- 鍒犻櫎鐜版湁 `runSubAgent` 鍐呯殑闆舵暎閫昏緫
- 鏀逛负璋?`subagent.LaunchFork(ctx, host, opts, conv)`,host 鎸佹湁 m.taskMgr / m.runtime / m.engine 绛?

## 妯″潡璁捐

### 妯″潡 A:subagent 鍖?

**鑱岃矗:**
- 鏁版嵁缁撴瀯 Definition
- Markdown+YAML 瑙ｆ瀽(澶嶇敤 skills/parser.go 鐨?parseFrontmatterAndBody鈥斺€旀娊鍒?internal/util/markdown 璁╀袱鏂瑰叡鐢?OR skills 涓?subagent 閮藉悇鑷湁涓€浠?
- 涓夊眰 + 鍐呯疆 embed 鍔犺浇

**瀵瑰鎺ュ彛:**
- `LoadCatalog(root string) *Catalog`
- `Catalog.Resolve(name) (*Definition, bool)` / `List()` / `ForkDefinition()`

**渚濊禆:**
- `internal/permission`(瑙ｆ瀽 PermissionMode 瀛楁)
- `gopkg.in/yaml.v3`
- 鏍囧噯搴?path/filepath銆乪mbed

**鍏抽敭璁捐:**
- Markdown 瑙ｆ瀽澶嶇敤 skills/parser.go 鐨?`parseFrontmatterAndBody`鈥斺€旀娊鍒?subagent/parser.go 鐙珛瀹炵幇涓€浠?閬垮厤浜掔浉渚濊禆),鍐呭鍑犱箮涓€鑷?
- 鍐呯疆鏂囦欢 `subagent/builtin/general-purpose.md` / `explore.md` / `plan.md` 鐢?`//go:embed builtin/*.md` 鍔犺浇
- 鍔犺浇閿欒缁熶竴 stderr `fmt.Fprintf(os.Stderr, "subagent %s: ... skipped\n", ...)`

### 妯″潡 B:task 鍖?

**鑱岃矗:**
- 鍚庡彴浠诲姟鐢熷懡鍛ㄦ湡绠＄悊
- 4 涓唴缃伐鍏?TaskList/TaskGet/TaskStop/SendMessage)

**瀵瑰鎺ュ彛:**
- `NewManager() *Manager`
- `Launch / AdoptRunning / Get / List / Stop / SendMessage / SubscribeDone`
- `NewTaskListTool(m *Manager) tool.Tool` 绛夊洓涓伐鍘?

**渚濊禆:**
- `internal/agent`(*agent.Agent)
- `internal/conversation`
- `internal/tool`
- `internal/llm`

**鍏抽敭璁捐:**
- `done` channel 缂撳啿 32 澶熷ぇ,姝ｅ父鍦烘櫙涓嶅彲鑳藉～婊?鐪熸弧浜?push 璧?select default 涓㈠純 +
  stderr 璀﹀憡(涓?TUI 婕忎竴鏉￠€氱煡涓嶈嚧鍛?
- `Launch` goroutine 鍖?`defer recover()`,panic 杞?status=failed
- `Stop` 璋?`task.Cancel`,Cancel 鏄?Launch 鏃?derive 鐨?context.WithCancel
- `SendMessage`:浠呭綋 status==Completed 鏃跺厑璁?鍚﹀垯 ErrTaskBusy銆傞噸鏂?Launch 鏃剁敤 *鍚?id*,status 浠?Completed 閲嶇疆鍥?Running

### 妯″潡 C:agent 鍖呮墿灞?

**鑱岃矗:**
- 鏂板 `RunToCompletion` 鏂规硶
- 鏂板 5 涓?Option
- Fork 璺緞杈呭姪

**瀵瑰鏂板鎺ュ彛:**
- `Agent.RunToCompletion(ctx, conv, task, events) (string, error)`
- `WithSystemPrompt / WithProvider / WithMaxTurns / WithPermissionMode / WithDontAsk / WithApprovalUpgrader`
- `BuildForkedMessages`
- `IsForkContext`

**鍏抽敭璁捐:**
- `RunToCompletion` 涓?`Run` 鍏辩敤 `streamOnce` / `executeBatched` / `manageContextAuto` /
  `recordReadFileIfApplicable`,閫氳繃鎶藉叕鍏?helper 瀹炵幇鍏变韩(鎶?Run 鐨勫惊鐜綋鎶藉埌
  `runIter(ctx, conv, mode, iter, ...)`,Run 涓?RunToCompletion 閮借皟瀹?
- 瀛?Agent 鐨?`permissionMode` + `dontAsk` 鍐崇瓥鐐瑰湪 `executeBatched` 鐨?`runGuarded` 鍐呭涓€灞傜煭璺?
  ```go
  if a.dontAsk {
      // 瑙掕壊瀹氫箟 dontAsk:璧?sandbox/榛戝悕鍗?瑙勫垯鍚?榛樿 Allow 鑰岄潪 Ask
      if d == permission.Ask { d = permission.Allow }
  }
  ```
- 鍗囩骇鍒扮埗 TUI 鐨?callback 鍦?`requestApproval` 閲岃皟:
  ```go
  if a.approvalUpgrader != nil {
      outcome, ok := a.approvalUpgrader(ctx, &req)
      if ok { return outcome, true }
  }
  // 鍚﹀垯璧伴粯璁?emit Approval event 璺緞(涓?Agent inline 瀛?Agent 璺緞)
  ```

**Fork Boilerplate 娉ㄥ叆绛栫暐:**
- `BuildForkedMessages` 鎶?Boilerplate 鍐欏湪 user 娑堟伅寮€澶?涓?ch13 README 涓€鑷?
- `IsForkContext` 鐢?strings.Contains 鎵弿 *鎵€鏈? 鍘嗗彶 user 娑堟伅鍐呭瀵绘壘 `<fork_boilerplate>`(QuerySource 鍏滃簳)

### 妯″潡 D:Agent 宸ュ叿涓?TUI 闆嗘垚

**鑱岃矗:**
- 鎶?Agent 宸ュ叿娉ㄥ唽鍒?registry
- TUI 鎺ュ叆 task notification
- 鏀归€?Skill fork

**瀵瑰鎺ュ彛:**
- `agent.NewAgentTool(catalog, taskMgr, parentAgent, bgEnabled) tool.Tool`
- `subagent.LaunchFork(ctx, host, opts) (...)` 鍏叡 Fork 鍚姩鍑芥暟(Skill fork 涓?Agent 宸ュ叿閮借皟)

**鍏抽敭璁捐:**
- `AgentTool.Execute` 鍦ㄥ墠鍙?inline 璺緞杩斿洖缁撴灉鏃惰灏忓績:
  - 鍓嶅彴璺戝畬杩斿洖 finalText 浣滀负 tool_result content
  - 涓€旇秴鏃跺垏鍚庡彴 鈫?杩斿洖 JSON `{"task_id":"...","status":"timed_out_to_background"}`
- 宓屽闃绘柇:`AgentTool.Execute` 鍏ュ彛妫€鏌?ctx 鏄惁鎼哄甫 `parentAgentCtxKey`(瀛?Agent 鍚姩鏃跺鍏?;鑻ユ湁 鈫?杩斿洖缁撴瀯鍖栭敊璇?
  - 涓嶄緷璧?ctx 鍗曞€?涔熸壂 conv 鍘嗗彶鏄惁鍚?Fork tag(IsForkContext)
- TUI 鐨?task notification 娉ㄥ叆:
  - `Init()` 寮€ `go m.consumeTaskDone()`
  - `consumeTaskDone` 鎺?`done` channel,Get 鎷跨姸鎬?娓叉煋鎴?`<task-notification>` 鍧?璋?`m.runtime.AppendReminders` 鎺ㄥ叆
  - 涓诲璇濅笅涓€娆?Run 鑷姩鎷垮埌(宸叉湁鏈哄埗)

## 妯″潡浜や簰

### 鍚姩鏈?wiring

```
main.go
  鈹溾攢鈹€ NewDefaultRegistry()  鈫?registry
  鈹溾攢鈹€ NewEngine(root)       鈫?engine
  鈹溾攢鈹€ NewSessionRuntime     鈫?runtime
  鈹溾攢鈹€ skills.LoadCatalog    鈫?skillCatalog
  鈹溾攢鈹€ hook.Load             鈫?hookEngine
  鈹溾攢鈹€ subagent.LoadCatalog  鈫?subagentCatalog       鈫?鏂板
  鈹溾攢鈹€ task.NewManager()     鈫?taskMgr               鈫?鏂板
  鈹溾攢鈹€ registry.Register(task.NewTaskListTool(taskMgr))    鈫?鏂板
  鈹溾攢鈹€ registry.Register(task.NewTaskGetTool(taskMgr))     鈫?鏂板
  鈹溾攢鈹€ registry.Register(task.NewTaskStopTool(taskMgr))    鈫?鏂板
  鈹溾攢鈹€ registry.Register(task.NewSendMessageTool(taskMgr)) 鈫?鏂板
  鈹溾攢鈹€ tui.New(..., TUIParams{TaskMgr: taskMgr, SubAgentCatalog: subagentCatalog, ...})
  鈹?    鈹?
  鈹?    鈹斺攢鈹€ 鍦?tui.New 鍐?Agent 宸ュ叿鐨勬敞鍐岃鎺ㄨ繜鍒颁富 Agent 鏋勯€犲悗(鍥犱负瑕佹妸 parentAgent 娉ㄥ叆),
  鈹?        鎴栬€?Agent 宸ュ叿 lazy 鎷?鎶?catalog/taskMgr 鍐欐,parentAgent 閫氳繃鍑芥暟 / 鎸佹湁 *Model 鎷?
```

**绠€鍖栨柟妗?** Agent 宸ュ叿鍦?main.go 娉ㄥ唽,parentAgent 瀛楁鍦?tui.New 鍚庡洖濉?
```go
agentTool := agent.NewAgentTool(subagentCatalog, taskMgr, nil, cfg.EnableSubAgentBackground)
registry.Register(agentTool)
// 鍐?tui.New(...)
// 鍐?agentTool.SetParent(m.agent)
```

### 杩愯鏃?涓?Agent 璋?Agent 宸ュ叿(鍓嶅彴,瀹氫箟寮?

```
LLM 娴佸紡浜у嚭 tool_use:{name:"Agent",input:{prompt:"...",subagent_type:"Explore"}}
    鈫?
agent.executeBatched 鈫?璺敱鍒?AgentTool.Execute(ctx, args)
    鈫?
AgentTool.Execute:
    1. 瑙ｆ瀽鍙傛暟 -> AgentArgs
    2. 闃插祵濂?妫€娴?ctx / Conv 鏄惁鏉ヨ嚜 Fork 鈫?鍚?
    3. Resolve("Explore") 鈫?def
    4. background = def.Background || args.RunInBackground 鈫?false
    5. ApplyAgentToolFilter -> allowed
    6. provider = (def.Model=="haiku") ? llm.New(haiku) : parent.Provider
    7. subRuntime := NewSessionRuntime(200000)
    8. subAgent := agent.New(provider, registry, version, engine,
           WithRuntime(subRuntime),
           WithAllowedTools(allowed),
           WithSystemPrompt(def.SystemPrompt),  鈫?鏂?
           WithMaxTurns(def.MaxTurns),
           WithPermissionMode(def.PermissionMode),
           WithDontAsk(def.DontAsk),
           WithApprovalUpgrader(parent.taskMgr.UpgradeApproval),
           WithHookEngine(parent.hookEngine))
    9. subConv := conversation.New()
    10. timeoutCtx, cancel := context.WithTimeout(ctx, 120s)
        events := make(chan agent.Event, 32)
        go func() {  // 鍓嶅彴璺緞:鎶?events 杞彂鍒颁富 TUI(鍙€?鏈湡鏆備笉娓叉煋鍓嶅彴瀛愯繘搴?鍙湪鐘舵€佽鏄剧ず涓€鏉?"鈼?subAgent 璺戜腑")
            for ev := range events { ... }
        }()
        finalText, err := subAgent.RunToCompletion(timeoutCtx, subConv, args.Prompt, events)
    11. timeoutCtx.Err() == DeadlineExceeded?
         - 鏄?鈫?AdoptRunning(ctx, subAgent, subConv, args.Name, events, cancel, partial)
              鈫?杩斿洖 JSON {"task_id": "task_xxx", "status": "timed_out_to_background"}
         - 鍚?鈫?杩斿洖 finalText 浣滀负 tool_result content
```

### 杩愯鏃?涓?Agent 璋?Agent 宸ュ叿(鍚庡彴,鏄惧紡)

```
AgentTool.Execute:
    ...
    10. taskID := taskMgr.Launch(ctx, subAgent, subConv, args.Name, args.Prompt)
    11. 杩斿洖 JSON {"task_id": "task_xxx", "status": "async_launched"}
```

### 鍚庡彴浠诲姟瀹屾垚閫氱煡

```
taskMgr.Launch goroutine:
    finalText, err := subAgent.RunToCompletion(ctx, conv, task, nil)
    task.Result = finalText
    task.Err = err
    task.Status = StatusCompleted (or Failed/Cancelled)
    select {
    case m.done <- taskID:
    default: // 缂撳啿婊?涓㈠純 + stderr 璀﹀憡
    }
    鈫?
tui.consumeTaskDone (goroutine):
    for taskID := range taskMgr.SubscribeDone() {
        t := taskMgr.Get(taskID)
        notification := buildTaskNotification(t)  // <task-notification>...</task-notification>
        m.runtime.AppendReminders([]string{notification})
        // 涓嶄富鍔ㄥ敜閱掍富瀵硅瘽:绛変富 Agent 涓嬫 Run 鑷劧 take reminder
    }
    鈫?
涓嬩竴娆?m.beginTurn 鈫?m.agent.Run 鈫?buildReminder takes pendingReminders 鈫?娉ㄥ叆 reminder 鍖?
```

### Fork 璺緞

```
AgentTool.Execute (subagent_type 绌?:
    1. def = catalog.ForkDefinition()  // name="__fork__"
    2. background = true (Fork 寮哄埗)
    3. allowed = ApplyAgentToolFilter(...)
       娉ㄦ剰:杩欓噷 def.DisallowedTools 涓嶅惈 "Agent" 鈫?Fork 瀛?Agent 宸ュ叿闆嗕繚鐣?Agent
    4. forkedMsgs := BuildForkedMessages(parentConv.Messages(), args.Prompt)
    5. subConv := conversation.NewFromMessages(forkedMsgs, ...)
    6. subAgent := agent.New(..., WithAllowedTools(allowed), WithSystemPrompt("")) // 缁ф壙涓荤郴缁熸彁绀?
    7. taskID := taskMgr.Launch(ctx, subAgent, subConv, args.Name, args.Prompt)
    8. 杩斿洖 {"task_id": "...", "status": "async_launched"}
```

### Fork 瀛?Agent 璋?Agent 宸ュ叿琚樆鏂?

```
Fork 瀛?Agent 璺戝姩涓?LLM 鍙堜骇 tool_use:{name:"Agent", input:{...}}
    鈫?
subAgent.executeBatched 鈫?AgentTool.Execute(subCtx, args)
    鈫?
AgentTool.Execute:
    妫€娴?IsForkContext(subConv.Messages()) 鈫?true(娑堟伅涓惈 <fork_boilerplate>)
    鈫?杩斿洖 ToolResult{IsError:true, Content:"Fork 瀛?Agent 涓嶈兘鍐嶅惎鍔?Agent(妫€娴嬪埌 fork boilerplate)"}
```

娉?鐢变簬 `ALL_AGENT_DISALLOWED_TOOLS=[Agent]` 宸茬粡鎶?Agent 宸ュ叿浠庡瓙 Agent 宸ュ叿鍒楄〃閲屽墧闄?鐞嗚涓?Fork 瀛?Agent 鐨?LLM 鐪嬩笉鍒?Agent 宸ュ叿銆備絾 Fork 璺緞**鏁呮剰淇濈暀**(涓轰簡 prompt cache 涓€鑷存€?,闈?QuerySource + Boilerplate 鍏滃簳鎷︽埅銆?

**缁撹:** Fork 瀛?Agent 宸ュ叿鍒楄〃 = 鐖跺伐鍏峰垪琛?- DisallowedTools - 鍚庡彴鐧藉悕鍗曚氦闆?- 浣嗕笉鍘婚櫎 Agent 宸ュ叿銆?

### Skill fork 鏀归€?

```
tui.Model.Execute("/foo") 鈫?skills.Executor.Execute 鈫?fork closure m.runSubAgent
    鈫?(鏀归€犲悗)
m.runSubAgent(ctx, conv, opts):
    return subagent.LaunchFork(ctx, subagent.FromTUI(m), subagent.ForkLaunchOpts{
        AllowedTools: opts.AllowedTools,
        Model:        opts.Model,
        Conv:         conv,              // skills 宸叉瀯閫犲ソ鐨?forkConv
        SystemPrompt: "",                // 璧扮户鎵?
        Background:   false,             // skills 浠嶈蛋鍓嶅彴鍚屾(杩斿洖 finalText 缁?host)
        EventsSink:   nil,
    })
```

`subagent.LaunchFork` 鍐呴儴:鍋氫笌 `AgentTool.Execute` 鍓嶅彴璺緞鐩稿悓鐨?wiring,鍙槸涓嶈 catalog Definition銆?

## 鏂囦欢缁勭粐

```
tilcode/
鈹溾攢鈹€ internal/
鈹?  鈹溾攢鈹€ subagent/                       鈫?鏂板鍖?
鈹?  鈹?  鈹溾攢鈹€ doc.go                      鍖呮敞閲?
鈹?  鈹?  鈹溾攢鈹€ definition.go               Definition / Source 绫诲瀷
鈹?  鈹?  鈹溾攢鈹€ parser.go                   parseFrontmatterAndBody + validateMeta
鈹?  鈹?  鈹溾攢鈹€ parser_test.go
鈹?  鈹?  鈹溾攢鈹€ catalog.go                  Catalog + LoadCatalog / Resolve / List / ForkDefinition
鈹?  鈹?  鈹溾攢鈹€ catalog_test.go
鈹?  鈹?  鈹溾攢鈹€ embed.go                    go:embed builtin/*.md + builtinDefs() loader
鈹?  鈹?  鈹溾攢鈹€ launch.go                   LaunchFork / Definition 鍏敤 wiring 杈呭姪
鈹?  鈹?  鈹溾攢鈹€ launch_test.go
鈹?  鈹?  鈹斺攢鈹€ builtin/
鈹?  鈹?      鈹溾攢鈹€ general-purpose.md
鈹?  鈹?      鈹溾攢鈹€ explore.md
鈹?  鈹?      鈹斺攢鈹€ plan.md
鈹?  鈹?
鈹?  鈹溾攢鈹€ task/                           鈫?鏂板鍖?
鈹?  鈹?  鈹溾攢鈹€ doc.go
鈹?  鈹?  鈹溾攢鈹€ manager.go                  Manager + BackgroundTask + Launch / Adopt / Stop / SendMessage
鈹?  鈹?  鈹溾攢鈹€ manager_test.go
鈹?  鈹?  鈹斺攢鈹€ tools.go                    NewTaskListTool / NewTaskGetTool / NewTaskStopTool / NewSendMessageTool
鈹?  鈹?  鈹斺攢鈹€ tools_test.go
鈹?  鈹?
鈹?  鈹溾攢鈹€ agent/                          鈫?鐜版湁鍖呮墿灞?
鈹?  鈹?  鈹溾攢鈹€ agent.go                    鐜版湁,鍔?systemPrompt/maxTurns/permissionMode/dontAsk/approvalUpgrader 瀛楁;Run 鎶藉嚭 runIter
鈹?  鈹?  鈹溾攢鈹€ runtime.go                  鐜版湁,鍔?WithSystemPrompt/WithMaxTurns/WithPermissionMode/WithDontAsk/WithApprovalUpgrader/WithProvider 閫夐」
鈹?  鈹?  鈹溾攢鈹€ run_to_completion.go        鈫?鏂板 RunToCompletion 瀹炵幇
鈹?  鈹?  鈹溾攢鈹€ fork.go                     鈫?鏂板 BuildForkedMessages / IsForkContext / ForkBoilerplate
鈹?  鈹?  鈹溾攢鈹€ fork_test.go
鈹?  鈹?  鈹溾攢鈹€ agent_tool.go               鈫?鏂板 NewAgentTool + Execute 閫昏緫
鈹?  鈹?  鈹溾攢鈹€ agent_tool_test.go
鈹?  鈹?  鈹溾攢鈹€ permission_upgrade.go       鈫?鏂板 ApprovalUpgrader 绫诲瀷 + DefaultUpgrader
鈹?  鈹?  鈹溾攢鈹€ agent_test.go               琛?RunToCompletion / dontAsk / approvalUpgrader 娴嬭瘯
鈹?  鈹?  鈹斺攢鈹€ ...鍏朵粬涓嶅姩
鈹?  鈹?
鈹?  鈹溾攢鈹€ tool/                           鈫?鐜版湁鍖呮墿灞?
鈹?  鈹?  鈹溾攢鈹€ filter.go                   鈫?鏂板 ALL_AGENT_DISALLOWED / ASYNC_AGENT_ALLOWED / ApplyAgentToolFilter
鈹?  鈹?  鈹溾攢鈹€ filter_test.go
鈹?  鈹?  鈹斺攢鈹€ ...鍏朵粬涓嶅姩
鈹?  鈹?
鈹?  鈹溾攢鈹€ tui/                            鈫?鐜版湁鍖呮敼鍔?
鈹?  鈹?  鈹溾攢鈹€ tui.go                      鍔?TaskMgr / SubAgentCatalog 瀛楁 + consumeTaskDone goroutine + AgentTool 娉ㄥ唽
鈹?  鈹?  鈹溾攢鈹€ stream.go                   updateStreaming 鍔?ESC 鈫?AdoptRunning 鍒嗘敮;瀛?Agent ApprovalRequest 杞彂
鈹?  鈹?  鈹溾攢鈹€ tasks.go                    鈫?鏂板 consumeTaskDone + buildTaskNotification + ESC 鍒囧悗鍙拌緟鍔?
鈹?  鈹?  鈹溾攢鈹€ skill_fork.go               鈫?鏀归€犱负澶嶇敤 subagent.LaunchFork
鈹?  鈹?  鈹斺攢鈹€ ...
鈹?  鈹?
鈹?  鈹斺攢鈹€ config/                         鈫?鐜版湁,鍔犻厤缃」
鈹?      鈹斺攢鈹€ config.go                   鍔?EnableSubAgentBackground bool(榛樿 true)
鈹?
鈹斺攢鈹€ cmd/tilcode/main.go                 鈫?鍔?subagent.LoadCatalog / task.NewManager / 4 涓伐鍏锋敞鍐?/ Agent 宸ュ叿娉ㄥ唽
```

## 鎶€鏈喅绛?

| 鍐崇瓥鐐?| 閫夋嫨 | 鐞嗙敱 |
|--------|------|------|
| RunToCompletion 涓?Run 鍏崇郴 | 鍏辩敤搴曞眰 helper(`runIter`/`streamOnce`),涓嶉噸鏂板啓涓€閬嶅惊鐜?| 閬垮厤涓ゅ寰幆閫昏緫婕傜Щ;涓诲璇濅笌瀛?Agent 鍦?ReAct 灞傞潰琛屼负搴斾竴鑷?|
| 瀛?Agent 鏄惁鐙珛 PermissionEngine | 鏆傚叡浜悓涓€ Engine,浣嗗鍔?WithApprovalUpgrader 璁╁鎵瑰崌绾у洖涓?TUI | 鏈湡鏉冮檺瑙勫垯鍏ㄥ眬涓€鑷?鐙珛 Engine 鏄负闅旂瑙勫垯闆嗗噯澶囩殑棰勭暀鎵╁睍鐐?|
| Fork 寮哄埗鍚庡彴 | 鏄?| ch13 README 璁捐;Fork 涓婁笅鏂囬暱,鍓嶅彴鍚屾浼氶樆濉炵敤鎴?骞惰 Fork 鎵嶆湁鎰忎箟 |
| 鍚庡彴閫氱煡褰㈠紡 | system reminder 娉ㄥ叆(`<task-notification>`),涓嶇洿鎺?push 鍒?LLM | 涓?ch12 PendingReminders 涓€鑷?涓嶆墦鏂敤鎴峰綋鍓嶆搷浣?涓?Agent 涓嬫 turn 鑷劧娑堣垂 |
| 宓屽闃绘柇涓夐亾闂?| `ALL_AGENT_DISALLOWED_TOOLS` 鍏ㄥ眬 + Fork 璺緞 QuerySource + Boilerplate 鏍囪鎵弿 | 鍗曚竴闂搁棬澶辨晥(瀵硅瘽鍘嬬缉銆佸伐鍏峰垪琛ㄦ紓绉?浠嶈兘鍏滃簳;瀹氫箟寮忛潬宸ュ叿杩囨护,Fork 闈犲弻闂?|
| 鍚庡彴鐧藉悕鍗曠矑搴?| 鍒楀叿浣撳伐鍏峰悕 + MCP/Skill 宸ュ叿鎸夊懡鍚嶇害瀹氬姩鎬佽瘑鍒?| ch13 README 鍚屾鍋氭硶;涓嶉渶瑕佷负姣忎釜 MCP 宸ュ叿鍒楀湪鐧藉悕鍗曢噷 |
| done channel 缂撳啿 32 | 澶熷ぇ | 姝ｅ父鍦烘櫙涓€浼氬効涓嶄細鏈?32 涓换鍔″悓鏃惰窇瀹?鐪熸弧鍒欎涪寮?+ stderr |
| SendMessage 鍚?id 澶嶇敤 | 鏄?| 鐘舵€佽涔変笂鏄?璇ヤ换鍔＄户缁?,鑰岄潪"鏂颁换鍔?;UI/鏌ヨ浣撻獙鏇磋繛璐?|
| 閰嶇疆寮€鍏?EnableSubAgentBackground | 榛樿 true | 鍚庡彴鏄牳蹇冭兘鍔?榛樿寮€鍚?鍏抽棴鍚庢墍鏈夊瓙 Agent 寮哄埗鍓嶅彴,涓昏渚?CI / 璋冭瘯鐢?|
| Markdown 瑙ｆ瀽鍣ㄥ鐢?| 涓嶅叡浜?subagent 鍖呯嫭绔嬪疄鐜颁竴浠?鍑犱箮涓?skills/parser.go 涓€鑷? | 閬垮厤鎶藉叕鍏卞寘瀵艰嚧寰幆渚濊禆;涓や釜鍖呭瓧娈典笉涓€鏍?澶嶇敤鏀剁泭鏈夐檺 |
| Agent 宸ュ叿鐨?parent 娉ㄥ叆鏃舵満 | main.go 娉ㄥ唽鏃朵负 nil,tui.New 鍚?SetParent 鍥炲～ | tool.Registry 鍦?tui.New 涔嬪墠宸叉瀯閫?Agent 宸ュ叿鐨?parent 渚濊禆 m.agent 鍙嶆帹 |
| ESC 鍒囧悗鍙?vs Ctrl+C | ESC 鍒囧悗鍙?Ctrl+C 浠嶆槸鍙栨秷(娌跨敤鐜版湁) | ESC 鍦?TUI 宸茬粡鍋?鍙栨秷閫夋嫨"鐢ㄩ€?浣嗘祦寮忔€佷笅 ESC 杞负鍒囧悗鍙版槸 ch13 README 璁捐 |


