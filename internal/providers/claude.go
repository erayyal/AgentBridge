package providers

func ClaudeDefinition() Definition {
	return Definition{
		Name:            "claude",
		Executable:      "claude",
		DefaultModel:    "sonnet",
		SuggestedModels: []string{"sonnet", "opus", "haiku"},
		VersionCommands: [][]string{{"--version"}, {"version"}},
		Args:            []string{"-p", "{{prompt}}"},
	}
}
