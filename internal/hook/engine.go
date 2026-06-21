package hook

import (
	"context"
	"fmt"
	"os"
	"sync"
)

type Engine struct {
	rules    []Rule
	sources  []string
	executor *Executor

	mu        sync.Mutex
	onceFired map[string]bool
}

type DispatchResult struct {
	Blocked          bool
	Reason           string
	BlockingHookName string
	InjectedPrompts  []string
}

func NewEngine(rules []Rule, sources []string) *Engine {
	cp := append([]Rule(nil), rules...)
	src := append([]string(nil), sources...)
	return &Engine{
		rules:     cp,
		sources:   src,
		executor:  NewExecutor(),
		onceFired: make(map[string]bool),
	}
}

func (e *Engine) Dispatch(ctx context.Context, event Event, payload Payload) DispatchResult {
	var out DispatchResult
	if e == nil {
		return out
	}
	blocking := IsBlocking(event)
	for _, rule := range e.Rules() {
		if rule.Event != event {
			continue
		}
		if rule.OnlyOnce && e.wasOnceFired(rule.Name) {
			continue
		}
		if !EvalCondition(rule.If, payload) {
			continue
		}
		e.markOnceFired(rule)
		if rule.Async {
			go func(rule Rule) {
				result := e.executor.Run(ctx, rule, payload, false)
				logHookFailure(rule, result.Err)
			}(rule)
			continue
		}
		result := e.executor.Run(ctx, rule, payload, blocking)
		logHookFailure(rule, result.Err)
		if result.Prompt != "" {
			out.InjectedPrompts = append(out.InjectedPrompts, result.Prompt)
		}
		if result.Blocked && blocking {
			out.Blocked = true
			out.Reason = result.Reason
			out.BlockingHookName = rule.Name
			return out
		}
	}
	return out
}

func (e *Engine) ResetForNewSession() {
	if e == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onceFired = make(map[string]bool)
}

func (e *Engine) Sources() []string {
	if e == nil {
		return nil
	}
	return append([]string(nil), e.sources...)
}

func (e *Engine) Rules() []Rule {
	if e == nil {
		return nil
	}
	return append([]Rule(nil), e.rules...)
}

func (e *Engine) Summaries() []Summary {
	rules := e.Rules()
	out := make([]Summary, 0, len(rules))
	for _, rule := range rules {
		out = append(out, rule.Summary())
	}
	return out
}

func (e *Engine) wasOnceFired(name string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.onceFired[name]
}

func (e *Engine) markOnceFired(rule Rule) {
	if !rule.OnlyOnce {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onceFired[rule.Name] = true
}

func logHookFailure(rule Rule, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "[hook %s] %s failed: %v\n", rule.Name, rule.Event, err)
	}
}
