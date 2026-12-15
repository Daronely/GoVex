package cli

import _ "embed"

var (
	//go:embed ai/AGENTS.md
	scaffoldAgentsMD string

	//go:embed ai/llms.txt
	scaffoldLLMsTxt string
)

func appendAIGuideFiles(files []scaffoldFile) []scaffoldFile {
	return append(files,
		scaffoldFile{relPath: "AGENTS.md", content: scaffoldAgentsMD},
		scaffoldFile{relPath: "llms.txt", content: scaffoldLLMsTxt},
	)
}
