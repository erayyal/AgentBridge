package providers

func CodexDefinition() Definition {
	return Definition{
		Name:            "codex",
		Executable:      "codex",
		DefaultModel:    "gpt-5.5",
		SuggestedModels: []string{"gpt-5.5", "gpt-5-codex"},
		VersionCommands: [][]string{{"--version"}, {"version"}},
		Args:            []string{"exec", "--sandbox", "workspace-write", "{{prompt}}"},
	}
}
