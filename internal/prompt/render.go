package prompt

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
)

type RenderedPrompt struct {
	SystemPrompt string `json:"system_prompt"`
	UserPrompt   string `json:"user_prompt"`
}

type CodingTaskInput struct {
	WorkspaceRoot    string
	ProblemStatement string
	TestDescription  string
}

type MutationInput struct {
	AgentID             string
	ParentAgentID       string
	Generation          int
	PromptBundleRef     string
	ToolBundleRef       string
	WorkspaceManifest   string
	PolicyConfigRef     string
	BenchmarkSummary    string
	ImprovementGoal     string
	RecentFailures      []string
	ConstraintSummaries []string
}

func RenderCodingTask(bundle agent.PromptBundle, input CodingTaskInput) (RenderedPrompt, error) {
	systemPrompt, err := renderTemplate("system_prompt", bundle.SystemPrompt, input)
	if err != nil {
		return RenderedPrompt{}, err
	}
	userPrompt, err := renderTemplate("coding_prompt", bundle.CodingPrompt, input)
	if err != nil {
		return RenderedPrompt{}, err
	}
	return RenderedPrompt{
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
	}, nil
}

func RenderMutation(bundle agent.PromptBundle, input MutationInput) (RenderedPrompt, error) {
	systemPrompt, err := renderTemplate("system_prompt", bundle.SystemPrompt, input)
	if err != nil {
		return RenderedPrompt{}, err
	}
	userPrompt, err := renderTemplate("mutation_prompt", bundle.MutationPrompt, input)
	if err != nil {
		return RenderedPrompt{}, err
	}
	return RenderedPrompt{
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
	}, nil
}

func renderTemplate(name, source string, data any) (string, error) {
	tpl, err := template.New(name).Funcs(template.FuncMap{
		"joinLines": func(values []string) string {
			return strings.Join(values, "\n")
		},
		"bulletList": func(values []string) string {
			if len(values) == 0 {
				return "- none"
			}
			lines := make([]string, 0, len(values))
			for _, value := range values {
				lines = append(lines, "- "+value)
			}
			return strings.Join(lines, "\n")
		},
	}).Option("missingkey=error").Parse(source)
	if err != nil {
		return "", fmt.Errorf("parse template %s: %w", name, err)
	}

	var buffer bytes.Buffer
	if err := tpl.Execute(&buffer, data); err != nil {
		return "", fmt.Errorf("render template %s: %w", name, err)
	}
	return strings.TrimSpace(buffer.String()), nil
}
