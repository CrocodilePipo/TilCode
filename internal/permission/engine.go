package permission

import (
	"fmt"
	"os"
	"path/filepath"

	"tilcode/internal/llm"
)

type Engine struct {
	root      string
	user      RuleSet
	project   RuleSet
	local     RuleSet
	localPath string
	startMode Mode
}

func NewEngine(root string) (*Engine, error) {
	resolved, err := resolveRoot(root)
	if err != nil {
		return &Engine{root: root, startMode: ModeDefault}, err
	}

	e := &Engine{
		root:      resolved,
		localPath: filepath.Join(resolved, ".tilcode", "settings.local.yaml"),
		startMode: ModeDefault,
	}

	userSettings, userOK := loadLayer(userSettingsPath())
	projectSettings, projectOK := loadLayer(filepath.Join(resolved, ".tilcode", "settings.yaml"))
	localSettings, localOK := loadLayer(e.localPath)

	if userOK {
		e.user = toRuleSet(userSettings)
	}
	if projectOK {
		e.project = toRuleSet(projectSettings)
	}
	if localOK {
		e.local = toRuleSet(localSettings)
	}

	for _, settings := range []Settings{localSettings, projectSettings, userSettings} {
		if mode, ok := ParseMode(settings.DefaultMode); ok {
			e.startMode = mode
			break
		}
	}
	return e, nil
}

func loadLayer(path string) (Settings, bool) {
	if path == "" {
		return Settings{}, false
	}
	settings, err := loadSettings(path)
	return settings, err == nil
}

func userSettingsPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".tilcode", "settings.yaml")
}

func (e *Engine) Check(mode Mode, call llm.ToolCall, readOnly bool) (Decision, string) {
	if e == nil {
		return modeFallback(mode, categorize(call.Name, readOnly))
	}
	cat := categorize(call.Name, readOnly)
	friendly := friendlyName(call.Name)
	target, isFile, ok := extractTarget(call)

	if call.Name == "bash" && target != "" && hitsBlacklist(target) {
		return Deny, "blocked by dangerous command blacklist: " + target
	}
	if isFile {
		if !ok {
			return Deny, "unable to parse file path argument; denied for safety"
		}
		if !e.sandboxOK(target) {
			return Deny, "path is outside the project directory: " + target
		}
		target = e.relTarget(target)
	}

	for _, layer := range []RuleSet{e.local, e.project, e.user} {
		if d, hit := layer.match(friendly, target); hit {
			if d == Deny {
				return Deny, fmt.Sprintf("matched deny rule: %s(%s)", friendly, target)
			}
			return Allow, ""
		}
	}
	return modeFallback(mode, cat)
}

func modeFallback(mode Mode, cat Category) (Decision, string) {
	if cat == CategoryRead || mode == ModeBypass || (mode == ModeAcceptEdits && cat == CategoryWrite) {
		return Allow, ""
	}
	return Ask, fmt.Sprintf("%s mode requires approval for %s operations", mode.String(), cat.String())
}

func (e *Engine) StartMode() Mode {
	if e == nil {
		return ModeDefault
	}
	return e.startMode
}

func (e *Engine) relTarget(target string) string {
	if e == nil || e.root == "" {
		return filepath.ToSlash(target)
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(e.root, target)
	}
	rel, err := filepath.Rel(e.root, target)
	if err != nil {
		return filepath.ToSlash(target)
	}
	return filepath.ToSlash(rel)
}
