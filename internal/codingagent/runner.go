package codingagent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/provider"
	"github.com/LynnColeArt/darwin-go-del/internal/tools"
)

type Request struct {
	RunID            string
	WorkspaceRoot    string
	PromptBundle     agent.PromptBundle
	ToolBundle       agent.ToolBundle
	ProblemStatement string
	TestDescription  string
	Model            string
	MaxSteps         int
	Timeout          time.Duration
	Registry         *tools.Registry
	ArtifactDir      string
}

type Step struct {
	Index       int            `json:"index"`
	ActionType  string         `json:"action_type"`
	ToolName    string         `json:"tool_name,omitempty"`
	ToolInput   map[string]any `json:"tool_input,omitempty"`
	ToolResult  tools.Result   `json:"tool_result,omitempty"`
	RawResponse string         `json:"raw_response"`
	ParsedJSON  map[string]any `json:"parsed_json"`
}

type Result struct {
	SystemPrompt string `json:"system_prompt"`
	UserPrompt   string `json:"user_prompt"`
	Steps        []Step `json:"steps"`
	FinalSummary string `json:"final_summary,omitempty"`
	Completed    bool   `json:"completed"`
	SessionPath  string `json:"session_path,omitempty"`
}

type actionEnvelope struct {
	ActionType   string         `json:"action_type"`
	ToolName     string         `json:"tool_name,omitempty"`
	ToolInput    map[string]any `json:"tool_input,omitempty"`
	FinalSummary string         `json:"final_summary,omitempty"`
}

func Run(ctx context.Context, client provider.Client, req Request) (Result, error) {
	if client == nil {
		return Result{}, fmt.Errorf("provider client is required")
	}
	if req.Registry == nil {
		return Result{}, fmt.Errorf("tool registry is required")
	}
	if req.WorkspaceRoot == "" {
		return Result{}, fmt.Errorf("workspace root is required")
	}
	if req.ProblemStatement == "" {
		return Result{}, fmt.Errorf("problem statement is required")
	}
	if req.MaxSteps <= 0 {
		req.MaxSteps = 8
	}

	renderedPrompt, err := renderPrompt(req)
	if err != nil {
		return Result{}, err
	}
	toolSpecs, err := req.Registry.SpecsForBundle(req.ToolBundle)
	if err != nil {
		return Result{}, err
	}

	systemPrompt := strings.TrimSpace(renderedPrompt.SystemPrompt + "\n\n" + buildToolInstructions(toolSpecs))
	messages := []provider.Message{
		{Role: "user", Content: renderedPrompt.UserPrompt},
	}

	result := Result{
		SystemPrompt: systemPrompt,
		UserPrompt:   renderedPrompt.UserPrompt,
	}
	for stepIndex := 0; stepIndex < req.MaxSteps; stepIndex++ {
		response, err := client.GenerateStructured(ctx, provider.StructuredRequest{
			SystemPrompt: systemPrompt,
			Messages:     messages,
			Model:        req.Model,
			Timeout:      req.Timeout,
			SchemaName:   "coding_agent_action",
			RequiredFields: []string{
				"action_type",
			},
			StrictJSON: true,
		})
		if err != nil {
			return Result{}, fmt.Errorf("generate coding agent action: %w", err)
		}

		action, err := decodeAction(response.ParsedJSON)
		if err != nil {
			return Result{}, err
		}

		step := Step{
			Index:       stepIndex + 1,
			ActionType:  action.ActionType,
			ToolName:    action.ToolName,
			ToolInput:   action.ToolInput,
			RawResponse: response.RawText,
			ParsedJSON:  response.ParsedJSON,
		}

		messages = append(messages, provider.Message{
			Role:    "assistant",
			Content: response.RawText,
		})

		switch action.ActionType {
		case "final":
			if strings.TrimSpace(action.FinalSummary) == "" {
				return Result{}, fmt.Errorf("final action requires final_summary")
			}
			step.Finalize()
			result.Steps = append(result.Steps, step)
			result.FinalSummary = action.FinalSummary
			result.Completed = true
			return persistIfRequested(req, result)
		case "tool_call":
			if action.ToolName == "" {
				return Result{}, fmt.Errorf("tool_call action requires tool_name")
			}
			toolResult, invokeErr := req.Registry.Invoke(ctx, action.ToolName, action.ToolInput)
			if invokeErr != nil {
				toolResult = tools.Result{Error: invokeErr.Error()}
			}
			step.ToolResult = toolResult
			result.Steps = append(result.Steps, step)

			toolFeedback := buildToolFeedback(action.ToolName, action.ToolInput, toolResult)
			messages = append(messages, provider.Message{
				Role:    "user",
				Content: toolFeedback,
			})
		default:
			return Result{}, fmt.Errorf("unsupported action_type %q", action.ActionType)
		}
	}

	return persistIfRequested(req, result)
}

func renderPrompt(req Request) (struct {
	SystemPrompt string
	UserPrompt   string
}, error) {
	rendered, err := promptRender(req)
	if err != nil {
		return struct {
			SystemPrompt string
			UserPrompt   string
		}{}, err
	}
	return struct {
		SystemPrompt string
		UserPrompt   string
	}{
		SystemPrompt: rendered.SystemPrompt,
		UserPrompt:   rendered.UserPrompt,
	}, nil
}

func promptRender(req Request) (struct {
	SystemPrompt string
	UserPrompt   string
}, error) {
	rendered, err := promptRenderCodingTask(req.PromptBundle, req.WorkspaceRoot, req.ProblemStatement, req.TestDescription)
	if err != nil {
		return struct {
			SystemPrompt string
			UserPrompt   string
		}{}, err
	}
	return struct {
		SystemPrompt string
		UserPrompt   string
	}{
		SystemPrompt: rendered.SystemPrompt,
		UserPrompt:   rendered.UserPrompt,
	}, nil
}

func decodeAction(parsed map[string]any) (actionEnvelope, error) {
	actionType, ok := parsed["action_type"].(string)
	if !ok || strings.TrimSpace(actionType) == "" {
		return actionEnvelope{}, fmt.Errorf("action_type must be a non-empty string")
	}
	action := actionEnvelope{
		ActionType: actionType,
	}
	if toolName, ok := parsed["tool_name"].(string); ok {
		action.ToolName = toolName
	}
	if toolInput, ok := parsed["tool_input"].(map[string]any); ok {
		action.ToolInput = toolInput
	}
	if finalSummary, ok := parsed["final_summary"].(string); ok {
		action.FinalSummary = finalSummary
	}
	return action, nil
}

func buildToolInstructions(specs []tools.Spec) string {
	data, _ := json.MarshalIndent(specs, "", "  ")
	return strings.TrimSpace(`You have access to explicit tools.

Available tools:
` + string(data) + `

At every step, return strict JSON in one of these forms:
{"action_type":"tool_call","tool_name":"editor","tool_input":{"command":"view","path":"/workspace/README.md"}}
{"action_type":"final","final_summary":"describe what you changed or what blocked you"}

Only use listed tools. Do not invent new tools or free-form shell access outside the bash tool.`)
}

func buildToolFeedback(toolName string, toolInput map[string]any, result tools.Result) string {
	inputJSON, _ := json.Marshal(toolInput)
	output := strings.TrimSpace(result.Output)
	if result.Error != "" {
		if output != "" {
			output += "\n"
		}
		output += "Error: " + result.Error
	}
	if output == "" {
		output = "(no output)"
	}
	return fmt.Sprintf("Tool result for %s with input %s:\n%s", toolName, string(inputJSON), output)
}

func persistIfRequested(req Request, result Result) (Result, error) {
	if req.ArtifactDir == "" || req.RunID == "" {
		return result, nil
	}
	sessionDir := filepath.Join(req.ArtifactDir, "runs", req.RunID, "coding_agent")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return Result{}, err
	}
	sessionPath := filepath.Join(sessionDir, "session.json")
	file, err := os.Create(sessionPath)
	if err != nil {
		return Result{}, err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		return Result{}, err
	}
	result.SessionPath = sessionPath
	return result, nil
}

func (s *Step) Finalize() {}
