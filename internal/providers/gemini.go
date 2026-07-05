package providers

func GeminiDefinition() Definition {
	return Definition{
		Name:            "gemini",
		Executable:      "gemini",
		DefaultModel:    "gemini-pro",
		SuggestedModels: []string{"gemini-pro", "gemini-2.5-pro"},
		VersionCommands: [][]string{{"--version"}, {"version"}},
		Args:            []string{"-p", "{{prompt}}"},
	}
}
