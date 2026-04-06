package codingagent

import (
	"github.com/LynnColeArt/darwin-go-del/internal/agent"
	"github.com/LynnColeArt/darwin-go-del/internal/prompt"
)

func promptRenderCodingTask(bundle agent.PromptBundle, workspaceRoot, problemStatement, testDescription string) (prompt.RenderedPrompt, error) {
	return prompt.RenderCodingTask(bundle, prompt.CodingTaskInput{
		WorkspaceRoot:    workspaceRoot,
		ProblemStatement: problemStatement,
		TestDescription:  testDescription,
	})
}
