# SubAgent 鏈哄埗 Spec

## 鑳屾櫙

TilCode 鐩墠鏄崟 Agent 鏋舵瀯锛氭墍鏈変换鍔″湪鍚屼竴涓璇濅笂涓嬫枃閲屾墽琛屻€傝繖瀵艰嚧涓や釜闂锛?
1. **涓婁笅鏂囨薄鏌?*锛氶暱浠诲姟鍚庡啀鍋氭棤鍏充换鍔?鍓嶅簭涓棿缁撴灉(璇昏繃鐨勬枃浠躲€乨iff銆侀敊璇洖鏀?鎴愪负鍚庣画浠诲姟鐨勫櫔澹?token 椋欏崌銆佸搷搴旇川閲忎笅闄?2. **鏃犳硶骞惰**锛氭病鏈夋妸鐙珛瀛愪换鍔″垎鍙戝嚭鍘诲苟琛屾墽琛岀殑鏈哄埗,涓诲璇濊闀夸换鍔￠樆濉?
TilCode 宸茬粡鏈夈€屽瓙 Agent 闆忓舰銆嶏細

- ch11 Skill fork 妯″紡閫氳繃 `agent.WithAllowedTools` 鍒涘缓鍙楅檺瀛?Agent(tui/skill_fork.go `runSubAgent`),璧?`subAgent.Run(...)` 璺戝畬涓€杞?- `Conversation.NewFromMessages` / `ReplaceMessages` 宸叉敮鎸佹繁鎷疯礉娑堟伅鍒楄〃

浣嗚繕缂猴細
- 娌℃湁缁熶竴鐨勩€佸彲琚富 Agent 涓诲姩璋冪敤鐨?**Agent 宸ュ叿**鈥斺€斿瓙 Agent 鍙兘鐢?Skill fork 瑙﹀彂
- 娌℃湁 **瑙掕壊瀹氫箟鏂囦欢** 鍔犺浇鏈哄埗(Agent 瑙掕壊鍏ㄩ儴鍐欐鍦?fork closure 閲?
- 娌℃湁 **鍚庡彴浠诲姟绠＄悊**鈥斺€旀墍鏈夊瓙 Agent 褰撳墠閮芥槸闃诲鍓嶅彴妯″紡
- 娌℃湁 **宸ュ叿杩囨护澶氬眰闃茬嚎**鈥斺€斿瓙 Agent 鐞嗚涓婂彲浠ユ棤闄愬祵濂?- Skill fork 涓庢湭鏉?SubAgent 宸ュ叿涓ゅ浠ｇ爜骞跺瓨

鏈珷鎶婁笂杩拌兘鍔涜ˉ榻?璁?TilCode 浠庡崟 Agent 杩涘寲鍒板彲鍒嗗彂浠诲姟鐨勪富浠庢灦鏋勩€?
## 鐩爣

- **G1**:鎻愪緵缁熶竴鐨?Agent 宸ュ叿,涓?Agent 閫氳繃 `subagent_type` 鍙傛暟閫夋嫨棰勫畾涔夎鑹叉垨鐣欑┖璧?Fork 璺緞;宸ュ叿鍒楄〃瀵规ā鍨嬪缁堢ǔ瀹?涓嶅洜瑙掕壊瀹氫箟澧炲噺鑰屽彉鍖?
- **G2**:瀛?Agent 鎷ユ湁鐙珛鐨勮繍琛屾椂鐘舵€佲€斺€?*娑堟伅**銆?*鏉冮檺璐︽湰**(鐙珛 Engine 鍐崇瓥鐘舵€?銆?*鏂囦欢璇荤紦瀛?*銆?*token 璁℃暟**;鍏变韩鍩虹璁炬柦鈥斺€擫LM 瀹㈡埛绔€丠ook 寮曟搸銆佹枃浠剁郴缁熴€乼ool.Registry
- **G3**:鏀寔涓ょ鍒涘缓妯″紡:
  - **瀹氫箟寮?*:鎸囧畾 `subagent_type`,浠庣┖鐧藉璇?+ 棰勫畾涔夎鑹?prompt 鍚姩
  - **Fork 寮?*:涓嶆寚瀹?`subagent_type`,鍏嬮殕鐖跺璇濆巻鍙插苟娉ㄥ叆 Fork Boilerplate,鍊?prompt cache 闄嶉娆¤姹傛垚鏈?- **G4**:瑙掕壊瀹氫箟涓?Markdown + YAML frontmatter 鏂囦欢;鏀寔澶氭潵婧愬姞杞?浼樺厛绾?椤圭洰绾?> 鐢ㄦ埛绾?> 鍐呯疆 > 鎻掍欢;鍚屽悕瀹氫箟鎸?source 浼樺厛绾ц鐩?鍓嶈€呰鐩栧悗鑰?- **G5**:瀛?Agent 浠?**RunToCompletion** 妯″紡鎵ц鈥斺€斾换鍔＄洿鎺ユ敞鍏ュ璇?妯″瀷涓嶅啀璋冨伐鍏峰嵆缁撴潫,杩斿洖鏈€鍚庝竴鏉?assistant 鏂囨湰浣滀负缁撴灉
- **G6**:瀛?Agent 鍦ㄥ伐鍏疯皟鐢ㄦ椂閬囧埌鏉冮檺鍒ゅ畾,鎸?**涓夊眰鍗囩骇閾?* 澶勭悊:鈶?鐖跺璇濆凡鎵瑰噯璐︽湰 鈫?鈶?瑙掕壊 frontmatter 鐨?`permissionMode` 鍏滃簳 鈫?鈶?浠嶆棤娉曞喅瀹氭椂鍗囩骇鍒颁富 TUI 璇㈤棶鐢ㄦ埛(瀛?Agent 鏆傚仠銆佺敤鎴峰搷搴斻€佸瓙缁х画)
- **G7**:鏀寔鍚庡彴浠诲姟:涓夌杩涘叆鏂瑰紡鈥斺€斺憼 鏄惧紡 `run_in_background:true`銆佲憽 鍓嶅彴瓒呮椂 120 绉掕嚜鍔ㄥ垏鍚庡彴銆佲憿 ESC 鎵嬪姩鍒囧悗鍙?Fork 璺緞鏃犳潯浠跺悗鍙?Fork Boilerplate 娉ㄥ叆鍒板瓙 Agent 棣栨潯娑堟伅绾︽潫鍏惰涓?- **G8**:鍚庡彴浠诲姟璺戝畬閫氳繃 `<task-notification>` 鑷姩娉ㄥ叆涓诲璇?涓?Agent 涓嬫 turn 鍗崇湅鍒?;涓?Agent 鍙€氳繃 `TaskList`/`TaskGet`/`TaskStop` 宸ュ叿涓诲姩鏌ヨ鍜屾搷鎺?鍙€氳繃 `SendMessage` 缁欏凡璺戝畬鐨勩€佷粛瀛樻椿鐨勫悗鍙?Agent 缁淳浠诲姟
- **G9**:宸ュ叿杩囨护澶氬眰闃茬嚎闃绘柇瀛?Agent 鏃犻檺宓屽鈥斺€斿叏灞€绂佹鍒楄〃(瀛?Agent 姘歌繙涓嶈兘鐢?Agent 宸ュ叿)銆佸悗鍙扮櫧鍚嶅崟(鍚庡彴 Agent 鍙兘鐢ㄥ熀纭€璇诲啓缃戠粶宸ュ叿)銆佸畾涔夊眰 `tools`/`disallowedTools` 涓氬姟绾︽潫
- **G10**:澶嶇敤 SubAgent 搴曞骇缁熶竴 Skill fork 璺緞鈥斺€擿tui/skill_fork.go` 鐨?`runSubAgent` 鏀逛负璋冪敤 SubAgent 鍏叡鍚姩鍑芥暟,涓ゆ潯璺緞璧板悓涓€娈?agent 鏋勯€犻€昏緫
- **G11**:鍐呯疆 3 涓鑹测€斺€擿general-purpose`(鍏ㄥ伐鍏?銆乣Explore`(鍙鎺㈢储,haiku)銆乣Plan`(鍙瑙勫垝);鎻掍欢绾т繚鐣欐帴鍙ｅ崰浣嶄絾鏈湡涓嶅疄鐜扮湡鎻掍欢鍔犺浇,鍔犺浇椤哄簭閲屾彃浠舵潵婧愭亽涓虹┖

## 鍔熻兘闇€姹?
### Agent 宸ュ叿

- **F1**:鏂板缓 `Agent` 宸ュ叿,鍙傛暟(JSON Schema):
  - `prompt`(string,蹇呭～):浜ょ粰瀛?Agent 鐨勪换鍔℃寚浠?  - `description`(string,蹇呭～):涓€鍙ヨ瘽鎻忚堪浠诲姟,渚?UI 灞曠ず
  - `subagent_type`(string,鍙€?:鎸囧畾棰勫畾涔夎鑹插悕,鐣欑┖鏃惰蛋 Fork 璺緞
  - `model`(string,鍙€?:妯″瀷瑕嗙洊,鍙栧€?`haiku` / `sonnet` / `opus` / `inherit`;鐣欑┖娌跨敤 Agent 瀹氫箟鐨?model
  - `run_in_background`(bool,鍙€?:true 鏃跺己鍒跺悗鍙板惎鍔?Fork 璺緞蹇界暐姝ゅ瓧娈?鏃犳潯浠跺悗鍙?
  - `name`(string,鍙€?:缁欐湰娆″惎鍔ㄧ殑瀛?Agent 鍛藉悕,渚?SendMessage 鐢?鍚屽悕鍚庡惎鍔ㄧ殑瑕嗙洊鍓嶉潰鐨勫急寮曠敤
- **F2**:Agent 宸ュ叿鐨?`Execute`:
  - subagent_type 闈炵┖:`catalog.Resolve(name)` 鍙栧畾涔?涓嶅瓨鍦ㄥ垯杩斿洖缁撴瀯鍖栭敊璇€屾湭鐭?subagent_type: X銆?  - subagent_type 涓虹┖:璧?Fork 璺緞,浠?`catalog` 鍙栥€宖ork 榛樿鍩虹瀹氫箟銆?prompt body=Fork Boilerplate)
  - 鎸?`run_in_background` 涓?Fork 寮哄埗瑙勫垯,閫夋嫨 inline 璺?闃诲杩斿洖 finalText)鎴?background 璺?杩斿洖 `{task_id, status:"async_launched"}`)
- **F3**:Agent 宸ュ叿琚叏灞€绂佹鍒楄〃 `ALL_AGENT_DISALLOWED_TOOLS` 鏍囪鈥斺€斾换浣曞瓙 Agent 閮界湅涓嶅埌 Agent 宸ュ叿,浠庢牴婧愪笂鏂粷宓屽

### Agent 瀹氫箟鏂囦欢

- **F4**:Agent 瀹氫箟鏂囦欢鏄?Markdown,浠?`---` frontmatter 鍧楀紑澶淬€佺揣璺熸鏂?瀛?Agent 绯荤粺鎻愮ず);frontmatter YAML 瀛楁:
  - `name`(蹇呭～):瑙掕壊鍚?灏忓啓瀛楁瘝 / 鏁板瓧 / 杩炲瓧绗?闀垮害 1-32
  - `description`(蹇呭～):涓€鍙ヨ瘽鎻忚堪,鐢ㄤ簬 Agent 宸ュ叿鐨?`subagent_type` 鏂囨。涓?UI 鍒楄〃
  - `tools`(鍙€?string array):宸ュ叿鐧藉悕鍗?  - `disallowedTools`(鍙€?string array):宸ュ叿榛戝悕鍗?  - `model`(鍙€?:`haiku` / `sonnet` / `opus` / `inherit`,缂虹渷 `inherit`
  - `maxTurns`(鍙€?int):鏈€澶ц凯浠ｈ疆鏁?缂虹渷缁ф壙鍏ㄥ眬 `maxIterations=25`
  - `permissionMode`(鍙€?:`default` / `acceptEdits` / `plan` / `bypassPermissions` / `dontAsk`,缂虹渷 `default`;`dontAsk` 鏄瓙 Agent 涓撳睘鈥斺€旇嚜鍔ㄦ壒鍑嗘墍鏈夎鍒欐湭鍛戒腑鐨勫伐鍏?  - `background`(鍙€?bool):缂虹渷 false;true 鏃?Agent 宸ュ叿蹇界暐 `run_in_background` 鍙傛暟銆佸己鍒跺悗鍙?- **F5**:Catalog 涓夊眰鍔犺浇(鏈湡鎻掍欢绾ф亽涓虹┖),椤哄簭:
  1. 椤圭洰绾?`<root>/.tilcode/agents/*.md`
  2. 鐢ㄦ埛绾?`~/.tilcode/agents/*.md`
  3. 鍐呯疆绾?浜岃繘鍒?embed 鐨?`subagent/builtin/*.md`
- **F6**:鍚屽悕瀹氫箟鎸?source 浼樺厛绾ц鐩栤€斺€旈」鐩骇 > 鐢ㄦ埛绾?> 鍐呯疆绾?`Resolve(name)` 杩斿洖浼樺厛绾ф渶楂樼殑鐗堟湰
- **F7**:Catalog 鍚姩鏈熷姞杞?鍔犺浇澶辫触鐨勫崟涓枃浠?frontmatter 涓嶅悎娉曘€乶ame 閲嶅悕浠ュ鐨勫瓧娈甸敊)璧?stderr 璀﹀憡骞惰烦杩?涓嶉樆鏂惎鍔?- **F8**:鏈珷涓嶅紩鍏ユ彃浠跺姞杞藉櫒鈥斺€擿SourcePlugin` 甯搁噺淇濈暀渚涙湭鏉ユ墿灞?鍔犺浇椤哄簭閲岀鍥涘眰鎭掍负绌哄垏鐗?
### 瀛?Agent 杩愯鏃?
- **F9**:鎵╁睍 `agent.Agent` 澧炲姞 `RunToCompletion(ctx, conv, task) (string, error)` 鏂规硶:
  - 鎶?`task` 浣滀负 user 娑堟伅杩藉姞鍒?conv
  - 杩涘叆 ReAct 寰幆,maxTurns 鐢?`Agent.maxTurns` 鍐冲畾(瀛?Agent 鐢?frontmatter,涓?Agent 涓嶅彉=25)
  - 妯″瀷涓嶅啀璋冨伐鍏锋椂缁撴潫寰幆,鍙栨湯灏?assistant 鏂囨湰杩斿洖
  - 瑙﹁揪 maxTurns 鏃惰繑鍥炴渶鍚庝竴鏉?assistant 鏂囨湰 + 銆岃揪鍒版渶澶ц疆鏁般€嶉敊璇?  - 鍚屼竴娈靛惊鐜唬鐮佷笌涓诲璇?Run 鍏辩敤,涓嶉噸澶嶅疄鐜?- **F10**:鏂板 Agent 閫夐」:
  - `WithSystemPrompt(text)`:瀛?Agent 鍚姩鏃舵妸 text 浣滀负 system prompt 娉ㄥ叆(瑕嗙洊榛樿 TilCode 涓?Agent 绯荤粺鎻愮ず)
  - `WithProvider(p)`:璁╁瓙 Agent 鐢ㄤ笌鐖朵笉鍚岀殑 provider(model 瑕嗙洊鏃跺垏鎹?
  - `WithMaxTurns(n)`:闄愬埗鏈?Agent 鐨勬渶澶ц凯浠ｈ疆鏁?  - `WithPermissionMode(m)`:瀛?Agent 鍚姩妯″紡
  - `WithParentEngine(eng *permission.Engine)`:瀛愮敤鐖?Engine 鍋氭潈闄愬喅绛栦竴绾ф煡鎵?鏈湡鎵€鏈?Agent 鍏变韩鍚屼竴 Engine,浣嗗鍔犳樉寮忓弬鏁伴鐣欓殧绂绘墿灞?
- **F11**:瀛?Agent 鐨勮繍琛屾椂鐘舵€侀殧绂烩€斺€旂嫭绔?`SessionRuntime`銆佺嫭绔?`Conversation`銆佺嫭绔?token 璁℃暟;浣嗗叡浜?`Provider`(闄ら潪 WithProvider 瑕嗙洊)銆乣Registry`銆乣PermissionEngine`銆乣HookEngine`

### 鏉冮檺鍐崇瓥

- **F12**:瀛?Agent 宸ュ叿璋冪敤鏉冮檺鍐崇瓥涓夊眰閾?鍦?`runGuarded` 鍐呭垎鏀?:
  1. 鐖跺璇濆凡鎵瑰噯璐︽湰鈥斺€旂埗 Engine 宸茬粡 `PersistLocalAllow` 杩囩殑绮剧‘瑙勫垯鍖归厤 鈫?Allow
  2. 瀛愯鑹?`permissionMode` 鍏滃簳鈥斺€擿dontAsk` 妯″紡鐩存帴鏀捐鎵€鏈?Allow/Ask 绫昏鍒欐湭鍛戒腑鐨?`acceptEdits` 鏀捐鍐?`bypassPermissions` 鍏?Allow(榛戝悕鍗?娌欑浠嶆嫤);鍏朵粬妯″紡浠嶈蛋鍘?`modeFallback`
  3. 涓夊眰涔嬪浠嶆槸 Ask鈥斺€斿崌绾у埌涓?TUI:瀛?Agent 鏆傚仠,涓?TUI 寮瑰鎵规(鏍囨敞 `[鏉ヨ嚜 SubAgent X]`),鐢ㄦ埛鍝嶅簲鍚庡瓙 Agent 缁х画;Outcome 娌跨敤鐜版湁涓夐€変竴(DenyOnce/AllowOnce/AllowForever)
- **F13**:鍗囩骇鍒颁富 TUI 鐨勯€氫俊鏈哄埗鈥斺€斿瓙 Agent 鎶?`ApprovalRequest` emit 鍒拌嚜宸辩殑浜嬩欢娴?浜嬩欢娴佽 TaskManager / SkillFork host 杞彂鍒颁富 TUI 鐨?Approval 寮圭獥;涓?TUI 鍝嶅簲鍚?Outcome 閫氳繃 `Respond` channel 鍥炰紶

### 鍚庡彴浠诲姟绠＄悊

- **F14**:鏂板缓 `task.Manager`,鎸佹湁 `map[string]*BackgroundTask`,鎻愪緵 `Launch(ctx, agent, taskText) (taskID, error)`銆乣Get(id) *Task`銆乣List() []*Task`銆乣Stop(id)`銆乣AdoptRunning(...)`銆乣SubscribeDone() <-chan string`
- **F15**:`BackgroundTask` 瀛楁:
  - `ID`(string,manager 鐢熸垚)
  - `Name`(string,鍙€?F1 鐨?`name` 瀛楁)
  - `SubAgent`(*Agent)
  - `Conv`(*Conversation,瀛愬璇?
  - `Task`(string,鍒濆浠诲姟)
  - `Status`(`running` / `completed` / `failed` / `cancelled`)
  - `Result`(string,璺戝畬鍚庡～)
  - `Err`(error)
  - `StartTime` / `EndTime`
  - `Cancel`(context.CancelFunc)
  - `Usage`(*TokenUsage,token 璁℃暟)
  - `ToolCount`(int,宸ュ叿璋冪敤娆℃暟璁℃暟鍣?
  - `LastActivity`(string,鏈€杩戜竴娆″伐鍏峰悕)
- **F16**:`Launch` 鍐呴儴 goroutine:`SubAgent.RunToCompletion(ctx, conv, task)` 鈫?status 缁堟€?鈫?鎺?`taskID` 鍒?`done` channel 鈫?TUI 娑堣垂鍚庢敞鍏?`<task-notification>`
- **F17**:涓夌杩涘叆鍚庡彴鐨勬柟寮?
  1. **鏄惧紡**:Agent 宸ュ叿 `run_in_background:true` 鈫?鐩存帴璋?`Launch`,宸ュ叿 result 绔嬪埢杩斿洖 `{task_id, status:"async_launched"}`
  2. **瓒呮椂鑷姩**:Agent 宸ュ叿榛樿鍓嶅彴 inline 璺?浣嗗墠鍙?Run 鍚姩鍚庡紑璁℃椂鍣?120 绉?甯搁噺 `autoBackgroundMs`),瓒呮椂鍒?
     - 鍙栨秷鍓嶅彴 channel 娑堣垂
     - 璋?`Manager.AdoptRunning(agent, conv, ctx, cancel, ev_channel, partial)` 鎺ョ浜嬩欢娴佺户缁悗鍙拌窇
     - Agent 宸ュ叿 result 鏀硅繑鍥?`{task_id, status:"timed_out_to_background"}`
  3. **ESC 鎵嬪姩鍒?*:鐢ㄦ埛鍦ㄥ墠鍙板瓙 Agent 璺戝姩鏈熼棿鎸?ESC 鈫?TUI 璋?`Manager.AdoptRunning(...)`,涓庤秴鏃惰矾寰勮蛋鍚屼竴閫昏緫
- **F18**:Fork 璺緞 `run_in_background` 瀛楁琚己鍒惰涓?true(浠ｇ爜鍐?override)
- **F19**:鍚庡彴浠诲姟瀹屾垚鏃?Manager 鎶?`taskID` push 鍒?`Done` channel;TUI 鍦ㄤ富浜嬩欢寰幆娑堣垂,鎶婂涓嬫枃鏈綔涓?system reminder 鎷煎埌涓诲璇濅笅涓€娆?reminder 鍖?涓嶆墦鏂綋鍓嶅璇?:
  ```
  <task-notification>
  Task X (name="Y"): completed
  Result: <鏈€缁堟枃鏈?
  </task-notification>
  ```

### 鍚庡彴浠诲姟宸ュ叿

- **F20**:鏂板 4 涓唴缃伐鍏?
  - `TaskList`:鏃犲弬,杩斿洖褰撳墠 manager 涓墍鏈夐潪 Terminated 浠诲姟鐨勭畝瑕佸垪琛?id銆乶ame銆乻tatus銆乼ool_count銆乴ast_activity)
  - `TaskGet`:`{task_id}`,杩斿洖鎸囧畾浠诲姟鐨勫畬鏁寸姸鎬?鍚?Result / Err)
  - `TaskStop`:`{task_id}`,璋?manager.Stop 瑙﹀彂鍙栨秷;杩斿洖 `{status:"cancellation_requested"}`
  - `SendMessage`:`{name, message}`,鎸?name 鎵惧埌浠嶅瓨娲荤殑鍚庡彴 Agent(status=completed,Conv 浠嶅湪鍐呭瓨),鎶?message 浣滀负鏂?user 娑堟伅杩藉姞鍒?Conv 骞堕噸鏂?`Launch` 涓€杞窇鍔?鎵句笉鍒?/ 宸?cancelled 杩斿洖閿欒
- **F21**:鏈湡涓嶅疄鐜?`TaskCreate`(涓昏缁?Hook 鐢?Hook 鏆傛湭闇€瑕?SubAgent action);淇濈暀 manager API,Hook subagent stub 涔熷彲鏆傛湭瀵规帴

### Fork 璺緞

- **F22**:`buildForkedMessages(parentConv)` 鍋氫笁浠朵簨:
  1. 娣辨嫹璐?parentConv 鐨勫叏閮ㄦ秷鎭?  2. 鎶婃湯灏?assistant 涓湭瀹屾垚鐨?`tool_use`(鏃犲搴?ToolResult)鍖呰涓?placeholder ToolResult,浣挎秷鎭牸寮忓悎娉?  3. 鍦ㄦ湯灏捐拷鍔?user 娑堟伅,鍐呭 = Fork Boilerplate + 浠诲姟鏂囨湰
- **F23**:Fork Boilerplate 鏄竴娈?`<fork_boilerplate>` 鍖呰９鐨勬寚浠?鏍稿績绾︽潫:
  - 涓嶈兘鍐?Fork(鍐?Fork 浼氳 QuerySource 鎷︽埅 / Boilerplate 鏍囪鎵弿鍏滃簳)
  - 涓嶈瀵硅瘽 / 鎻愰棶 / 璇锋眰纭
  - 鐩存帴浣跨敤宸ュ叿
  - 涓ユ牸闄愬埗鍦ㄥ垎閰嶇殑浠诲姟鑼冨洿鍐?  - 鏈€缁堟姤鍛婁互 `Scope:` 寮€澶?500 瀛椾互鍐?- **F24**:Fork 瀛?Agent 宓屽闃绘柇涓夐亾闂?
  1. **宸ュ叿鍒楄〃灞?*:Fork 瀛?Agent 鐨勫伐鍏峰垪琛ㄤ繚鐣?Agent 宸ュ叿(缁ф壙鑷埗),浣嗚皟鐢?Agent 宸ュ叿鏃?  2. **QuerySource 妫€娴?*:Agent 宸ュ叿鍏ュ彛妫€娴?caller 鏉ユ簮(妫€鏌ョ埗閾?,鑻?caller 鏄?Fork 璺緞浜х敓,鐩存帴 IsError=true 杩斿洖銆孎ork 瀛?Agent 涓嶈兘鍐嶅惎鍔?Agent銆?  3. **Boilerplate 鏍囪鎵弿**:瀵硅瘽鍘嗗彶閲屽鏋滃惈 `<fork_boilerplate>` 鏍囪(QuerySource 澶辨晥鍏滃簳),涔熻瀹氭槸 Fork 宓屽
- **F25**:瀹氫箟寮忓瓙 Agent 涓嶈蛋 Boilerplate(浠庣┖鐧藉惎鍔?;宓屽闃绘柇闈?`ALL_AGENT_DISALLOWED_TOOLS` 鍏ㄥ眬绂佹 Agent 宸ュ叿

### 宸ュ叿杩囨护澶氬眰闃茬嚎

- **F26**:鍏ㄥ眬绂佹鍒楄〃 `ALL_AGENT_DISALLOWED_TOOLS = [Agent]`(鏈湡鑼冨洿鏈€灏?鍚庣画鍙姞 AskUserQuestion / TaskStop);鎵€鏈夊瓙 Agent 鍚姩鏃朵粠宸ュ叿鍒楄〃涓墧闄よ繖浜?- **F27**:鑷畾涔?Agent 棰濆闄愬埗 `CUSTOM_AGENT_DISALLOWED_TOOLS`:鏈湡涓虹┖,鎺ュ彛棰勭暀(鐢ㄤ簬灏嗘潵鐢ㄦ埛鑷畾涔?Agent 涓€寰嬩笉鍙闂煇浜涙牳蹇冨伐鍏?
- **F28**:鍚庡彴 Agent 鐧藉悕鍗?`ASYNC_AGENT_ALLOWED_TOOLS`,鍙垪鍩虹宸ュ叿:
  `read_file, write_file, edit_file, glob, grep, bash, load_skill, install_skill`
  浠ュ強鎵€鏈?MCP / Skill 宸ュ叿銆侳ork/run_in_background 浠绘剰涓€绉嶆垚绔嬬殑瀛?Agent 宸ュ叿闆嗗啀鍙犲姞姝ょ櫧鍚嶅崟浜ら泦銆?- **F29**:Agent 瀹氫箟灞?`tools`(鐧藉悕鍗?涓?`disallowedTools`(榛戝悕鍗?缁勫悎搴旂敤鈥斺€旂櫧鍚嶅崟鍏堢‘瀹氳寖鍥?榛戝悕鍗曞啀鎺掗櫎
- **F30**:宸ュ叿杩囨护鍚堝苟鎵ц椤哄簭(鍦?Agent 宸ュ叿鐨?`Execute` 鍐?瀛?Agent 鏋勯€犳椂):
  1. 璧风偣 = registry 鐨勫叏閮ㄥ伐鍏?  2. 鍘绘帀 `ALL_AGENT_DISALLOWED_TOOLS`
  3. 濡傛灉鏄悗鍙?鈫?鍙栦氦闆?`ASYNC_AGENT_ALLOWED_TOOLS`
  4. 搴旂敤瀹氫箟鐨?`disallowedTools` 榛戝悕鍗?  5. 搴旂敤瀹氫箟鐨?`tools` 鐧藉悕鍗?绌虹櫧鍚嶅崟 = 涓嶅啀鏀剁獎)
  6. 娉ㄥ叆鍒板瓙 Agent 鐨?`WithAllowedTools(allowed)`
- **F31**:宸ュ叿鍒楄〃瀵规ā鍨嬬ǔ瀹氣€斺€斾互涓婅繃婊ゅ彧鍙戠敓鍦ㄥ瓙 Agent 鏋勯€犳椂,涓?Agent 鐪嬪埌鐨勫伐鍏峰垪琛ㄤ笉鍙?
### 鍐呯疆瑙掕壊涓?Skill fork 鏀归€?
- **F32**:鍐呯疆 3 涓鑹叉枃浠?embed 鍒颁簩杩涘埗:
  - `general-purpose.md`:鏃?disallowedTools,鐢?`inherit` 妯″瀷,maxTurns=30,permissionMode=default
  - `explore.md`:disallowedTools=[write_file, edit_file],model=haiku,maxTurns=30,permissionMode=default
  - `plan.md`:disallowedTools=[Agent, write_file, edit_file],maxTurns=15,permissionMode=plan(plan 鏄凡鏈夌殑鏉冮檺妯″紡)
- **F33**:Skill fork 鏀归€犫€斺€擿tui/skill_fork.go` 鐨?`runSubAgent` 鏀逛负:
  1. 鏋勯€犱竴涓复鏃?`subagent.Definition`(name="skill-fork-<skillname>",disallowedTools=skill.AllowedTools 鍙嶆帹 / 绛夊悓 skill 鑷韩鐨?AllowedTools),灏嗗叾褰?Fork 璺緞璧?  2. 澶嶇敤 `agent.RunToCompletion` 涓?SubAgent 鐨勫伐鍏疯繃婊ゃ€佹秷鎭濉矾寰?  3. 杩斿洖 finalText 琛屼负涓嶅彉(host.AppendAssistantMessage 浠嶇敱 Executor 璋?

## 闈炲姛鑳介渶姹?
- **N1**:宸ュ叿鍒楄〃绋冲畾鈥斺€斾富 Agent 鐪嬪埌鐨勫伐鍏烽泦涓嶅洜 `.tilcode/agents/` 澧炲噺鎴?Agent 宸ュ叿琚皟鐢ㄨ€屽彉鍖?闃叉 prompt cache 鎶栧姩)
- **N2**:Fork 璺緞棣栨璇锋眰鍛戒腑 prompt cache鈥斺€擿buildForkedMessages` 鎷兼帴鐨勬秷鎭垪琛ㄤ笌鐖跺璇濇湯灏惧畬鍏ㄤ竴鑷?绯荤粺鎻愮ず涓€鑷?- **N3**:瀛?Agent 宕╂簝涓嶅奖鍝嶄富绋嬪簭鈥斺€擿Manager.Launch` 鐨?goroutine 鍖?recover,浠讳綍 panic 杞?`status=failed` + 閿欒淇℃伅鍥炵亴
- **N4**:鍚姩鏈?fail-fast鈥斺€斿唴缃畾涔?embed 瑙ｆ瀽澶辫触绔嬪埢 panic(浠ｇ爜 bug),鐢ㄦ埛/椤圭洰绾у畾涔夋枃浠惰В鏋愬け璐ヤ粎 stderr 璀﹀憡骞惰烦杩?- **N5**:涓庣幇鏈?ch11 Skill 绯荤粺銆乧h12 Hook 绯荤粺銆乧h08 鏉冮檺绯荤粺銆乧h04 涓?Agent loop 鍗忓悓,涓嶇牬鍧忔棦鏈夋祴璇?- **N6**:閰嶇疆 `enableSubAgentBackground`(bool,榛樿 true)鍏抽棴鍚?Agent 宸ュ叿鐨?`run_in_background:true` / 瓒呮椂鍒囧悗鍙?/ ESC 鍒囧悗鍙板叏閮ㄥけ鏁?鎵€鏈?SubAgent 寮哄埗鍓嶅彴鍚屾;Fork 璺緞鍦ㄦ妯″紡涓嬫姤閿欍€屽悗鍙扮鐢?鏃犳硶 Fork銆?- **N7**:`<task-notification>` 娉ㄥ叆涓诲璇濅笉娑堣€椾富 Agent 鐨勫伐鍏疯皟鐢ㄩ厤棰?涓嶅嚭鐜板湪鐢ㄦ埛瑙嗙獥(鍙妯″瀷鍙)

## 涓嶅仛鐨勪簨

- Worktree 鏂囦欢闅旂(鐙珛绔犺妭)
- 澶?Agent 鍥㈤槦缂栨帓(CrewAI / AutoGen 骞崇瓑鍗忎綔椋庢牸)
- 鍚庡彴浠诲姟璺ㄤ細璇濇寔涔呭寲鈥斺€斾富绋嬪簭閫€鍑哄悗浠诲姟鍏ㄩ儴涓㈠け
- 鐪熸鐨勬彃浠剁郴缁?`SourcePlugin` 鍗犱綅)
- 瀛?Agent 杈撳嚭 schema 寮哄埗缁撴瀯鍖?杩斿洖绾枃鏈嵆鍙?
- Verification Agent 鍐呯疆寮€鍏?`enableVerificationAgent` 涓嶅疄鐜?
- `TaskCreate` 宸ュ叿(鏈湡浠?List/Get/Stop/SendMessage)
- 璺?SubAgent token 鐢ㄩ噺姹囨€诲埌 /status(鍙湪 Manager 鍐呴儴璁板綍)

## 楠屾敹鏍囧噯

- **AC1**:Agent 宸ュ叿娉ㄥ唽鎴愬姛,涓?Agent 鐨勫伐鍏峰垪琛ㄩ噷 schema 涓€鑷?瀛?Agent 鐪嬩笉鍒?Agent 宸ュ叿
- **AC2**:`Agent` 宸ュ叿璋冪敤 `{prompt:"...",subagent_type:"Explore"}` 鏃?涓?Agent 鐪嬪埌鐨?tool_result 鏄?Explore 瀛?Agent 鐨勬渶鍚庝竴鏉?assistant 鏂囨湰
- **AC3**:`Agent` 宸ュ叿璋冪敤 `{prompt:"...",subagent_type:"non-existent"}` 鏃?涓?Agent 鐪嬪埌鐨?tool_result 鏄粨鏋勫寲閿欒銆屾湭鐭?subagent_type銆?- **AC4**:`Agent` 宸ュ叿璋冪敤涓嶄紶 subagent_type 鏃?瀛?Agent 鏀跺埌鐨勯鏉?user 娑堟伅浠?`<fork_boilerplate>` 璧峰ご,涓旀秷鎭垪琛ㄥ墠缂€涓庣埗瀵硅瘽涓€鑷?鍙敱娴嬭瘯鏂█)
- **AC5**:Fork 瀛?Agent 鐨勫伐鍏峰垪琛ㄩ噷浠嶆湁 Agent 宸ュ叿(F22 璁捐),浣嗚皟鐢?Agent 宸ュ叿浼氳 QuerySource 鎷︽埅,tool_result 鍚€孎ork 瀛?Agent 涓嶈兘鍐嶅惎鍔?Agent銆?- **AC6**:瀹氫箟寮忓瓙 Agent 鐨勫伐鍏峰垪琛ㄩ噷娌℃湁 Agent 宸ュ叿(琚?`ALL_AGENT_DISALLOWED_TOOLS` 鍓旈櫎)
- **AC7**:瀛?Agent 瑙掕壊 frontmatter 鍐?`permissionMode: dontAsk`,Bash 绛夐渶瑕?Ask 鐨勫伐鍏风洿鎺ユ斁琛?鏃犲鎵瑰脊绐?- **AC8**:瀛?Agent 瑙掕壊 frontmatter 涓嶅啓 dontAsk,Bash 宸ュ叿瑙﹀彂瀹℃壒,寮圭獥甯?`[鏉ヨ嚜 SubAgent X]` 鏍囪瘑
- **AC9**:`run_in_background:true` 鏃?tool_result 绔嬪嵆杩斿洖 `{task_id, status:"async_launched"}`,涓?Agent 涓嶉樆濉?- **AC10**:鍓嶅彴瀛?Agent 璺戣秴杩?120 绉?鑷姩鍒囧悗鍙?涓?Agent 鐪嬪埌 tool_result 鍚?`status:"timed_out_to_background"`
- **AC11**:鍓嶅彴瀛?Agent 璺戝姩鏈熼棿鐢ㄦ埛鎸?ESC,鍒囧埌鍚庡彴,TUI 缁х画鎺ユ敹涓?Agent 杈撳叆
- **AC12**:鍚庡彴瀛?Agent 璺戝畬,涓?Agent 涓嬫 Run 鐨?reminder 鍖哄嚭鐜?`<task-notification>` 鍧?鍚?Result
- **AC13**:`TaskList` 宸ュ叿杩斿洖褰撳墠鍚庡彴浠诲姟鍒楄〃,瀛楁鍚?id/name/status/tool_count
- **AC14**:`TaskGet({task_id})` 杩斿洖 Result;`TaskStop({task_id})` 瑙﹀彂鍙栨秷,浠诲姟 status 鍙?cancelled
- **AC15**:`SendMessage({name,message})` 璁╀竴涓粛瀛樻椿鐨勫悗鍙?Agent 鎺ュ埌鏂颁换鍔″苟閲嶆柊璺戝姩,璺戝畬缁撴灉浣滀负鏂?`<task-notification>` 娉ㄥ叆涓诲璇?- **AC16**:椤圭洰绾?`.tilcode/agents/explore.md` 瑕嗙洊鍐呯疆 `explore`,`Resolve("explore")` 杩斿洖椤圭洰绾х増鏈?- **AC17**:Skill fork 妯″紡璋冪敤璧?SubAgent 搴曞骇鈥斺€擿tui/skill_fork.go` 鐨?`runSubAgent` 鍐呴儴鍙槸瑁呴グ鍙傛暟鍚庤皟 `subagent.LaunchFork(...)`(鎴栧悓绛夊叕鍏卞嚱鏁?
- **AC18**:N6 閰嶇疆寮€鍏?`enableSubAgentBackground:false` 鏃?Fork 璺緞璋冪敤 Agent 宸ュ叿杩斿洖缁撴瀯鍖栭敊璇?- **AC19**:`<fork_boilerplate>` 鍑虹幇鍦ㄥ璇濆巻鍙查噷 + Agent 宸ュ叿琚皟鐢?鈫?鎷︽埅(QuerySource 澶辨晥鍏滃簳)
- **AC20**:瀛?Agent panic 鈫?status=failed,涓?Agent 鏀跺埌 `<task-notification>` 鍚敊璇弿杩?涓荤▼搴忎笉宕?- **AC21**:鍏ㄦ柊椤圭洰绾ц嚜瀹氫箟 Agent(`.tilcode/agents/<name>.md`)琚?Catalog 鍔犺浇;`subagent_type=<name>` 璋冪敤鏃?frontmatter 鐨?disallowedTools / permissionMode / maxTurns / SystemPrompt 鍏ㄩ儴鐢熸晥鈥斺€斿瓙 Agent 鐪嬩笉鍒伴粦鍚嶅崟宸ュ叿銆佹寜鎸囧畾 mode 鍐崇瓥銆佷笉瓒?turns銆佹寜 SystemPrompt 琛屼簨
- **AC22**:Agent 瀹氫箟 frontmatter 鐨勯潪娉曞瓧娈?unknown model / unknown permissionMode)鍦ㄥ姞杞芥椂 stderr 璀﹀憡骞?fallback 鍒伴粯璁ゅ€?model鈫抜nherit, mode鈫抎efault),TilCode 涓嶉樆鏂惎鍔?璇?Agent 浠嶅彲琚?Resolve 涓庤皟鐢?

