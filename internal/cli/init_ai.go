package cli

import _ "embed"

//go:embed ai/AGENTS.md
var scaffoldAgentsMD string

func appendAIGuideFiles(files []scaffoldFile) []scaffoldFile {
	return append(files,
		scaffoldFile{relPath: "AGENTS.md", content: scaffoldAgentsMD},
	)
}
