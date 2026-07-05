package workflow

import (
	"fmt"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

type Workflow struct {
	Version int    `yaml:"version"`
	Name    string `yaml:"name"`
	Steps   []Step `yaml:"steps"`
}

type Step struct {
	ID              string   `yaml:"id"`
	Provider        string   `yaml:"provider"`
	Model           string   `yaml:"model"`
	Mode            string   `yaml:"mode"`
	Prompt          string   `yaml:"prompt"`
	InputFrom       []string `yaml:"input_from"`
	ContinueOnError bool     `yaml:"continue_on_error"`
}

func Load(path string) (Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Workflow{}, err
	}
	var wf Workflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return Workflow{}, err
	}
	if err := wf.Validate(); err != nil {
		return Workflow{}, err
	}
	return wf, nil
}

func (wf Workflow) Validate() error {
	if len(wf.Steps) == 0 {
		return fmt.Errorf("workflow must define at least one step")
	}
	seen := map[string]bool{}
	for i, step := range wf.Steps {
		prefix := fmt.Sprintf("steps[%d]", i)
		if strings.TrimSpace(step.ID) == "" {
			return fmt.Errorf("%s.id is required", prefix)
		}
		if seen[step.ID] {
			return fmt.Errorf("%s.id %q is duplicated", prefix, step.ID)
		}
		seen[step.ID] = true
		if strings.TrimSpace(step.Provider) == "" {
			return fmt.Errorf("%s.provider is required", prefix)
		}
		if strings.TrimSpace(step.Mode) == "" {
			return fmt.Errorf("%s.mode is required", prefix)
		}
		if strings.TrimSpace(step.Prompt) == "" {
			return fmt.Errorf("%s.prompt is required", prefix)
		}
		for _, input := range step.InputFrom {
			if !seen[input] {
				return fmt.Errorf("%s.input_from references unknown or later step %q", prefix, input)
			}
		}
	}
	return nil
}
