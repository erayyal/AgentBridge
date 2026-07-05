package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/agentbridge/agentbridge/internal/providers"
)

type Store struct {
	root string
}

type Session struct {
	ID        string     `json:"id"`
	Objective string     `json:"objective"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Path      string     `json:"path"`
	Steps     []StepMeta `json:"steps"`
}

type StepMeta struct {
	ID        string    `json:"id"`
	Sequence  int       `json:"sequence"`
	Path      string    `json:"path"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model,omitempty"`
	Mode      string    `json:"mode,omitempty"`
	Success   bool      `json:"success"`
	CreatedAt time.Time `json:"created_at"`
}

type StepRecord struct {
	ID             string
	Sequence       int
	RequestPrompt  string
	HandoffContext string
	Result         providers.ProviderResult
	ChangedFiles   string
	GitDiff        string
}

func NewStore(root string) Store {
	return Store{root: root}
}

func (s Store) Create(objective string, now time.Time) (Session, error) {
	if err := os.MkdirAll(s.root, 0o700); err != nil {
		return Session{}, err
	}
	id := now.Format("20060102-150405") + "-" + slugify(objective)
	if id == now.Format("20060102-150405")+"-" {
		id += "session"
	}
	path := filepath.Join(s.root, id)
	session := Session{
		ID:        id,
		Objective: objective,
		CreatedAt: now.UTC(),
		UpdatedAt: now.UTC(),
		Path:      path,
		Steps:     []StepMeta{},
	}
	if err := os.MkdirAll(filepath.Join(path, "steps"), 0o700); err != nil {
		return Session{}, err
	}
	if err := writeFile(filepath.Join(path, "decisions.md"), "# Decisions\n\n- No decisions recorded yet.\n"); err != nil {
		return Session{}, err
	}
	if err := s.save(session); err != nil {
		return Session{}, err
	}
	return session, nil
}

func (s Store) Load(id string) (Session, error) {
	path := filepath.Join(s.root, id, "session.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return Session{}, err
	}
	var sess Session
	if err := json.Unmarshal(data, &sess); err != nil {
		return Session{}, err
	}
	if sess.Path == "" {
		sess.Path = filepath.Join(s.root, id)
	}
	return sess, nil
}

func (s Store) SaveStep(sessionID string, record StepRecord, now time.Time) (StepMeta, error) {
	sess, err := s.Load(sessionID)
	if err != nil {
		return StepMeta{}, err
	}
	sequence := record.Sequence
	if sequence <= 0 {
		sequence = len(sess.Steps) + 1
	}
	stepID := record.ID
	if stepID == "" {
		stepID = "step"
	}
	dirName := fmt.Sprintf("%03d-%s", sequence, slugify(stepID))
	stepPath := filepath.Join(sess.Path, "steps", dirName)
	if err := os.MkdirAll(stepPath, 0o700); err != nil {
		return StepMeta{}, err
	}

	summary := buildSummary(record)
	handoff := buildHandoff(record)
	resultJSON, err := json.MarshalIndent(record.Result, "", "  ")
	if err != nil {
		return StepMeta{}, err
	}
	resultJSON = append(resultJSON, '\n')
	rawOutput := record.Result.Stdout
	if record.Result.Stderr != "" {
		rawOutput += "\n--- stderr ---\n" + record.Result.Stderr
	}

	files := map[string][]byte{
		"summary.md":           []byte(summary),
		"handoff-context.md":   []byte(handoff),
		"provider-result.json": resultJSON,
		"raw-output.txt":       []byte(rawOutput),
		"changed-files.txt":    []byte(record.ChangedFiles),
		"git-diff.patch":       []byte(record.GitDiff),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(stepPath, name), data, 0o600); err != nil {
			return StepMeta{}, err
		}
	}

	meta := StepMeta{
		ID:        stepID,
		Sequence:  sequence,
		Path:      stepPath,
		Provider:  record.Result.Provider,
		Model:     record.Result.Model,
		Mode:      record.Result.Mode,
		Success:   record.Result.Success,
		CreatedAt: now.UTC(),
	}
	sess.Steps = append(sess.Steps, meta)
	sess.UpdatedAt = now.UTC()
	if err := s.save(sess); err != nil {
		return StepMeta{}, err
	}
	return meta, nil
}

func (s Store) BuildContext(sessionID string, inputFrom []string) (string, error) {
	sess, err := s.Load(sessionID)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# AgentBridge Session Context\n\nSession: %s\nObjective: %s\n\n", sess.ID, sess.Objective)
	for _, step := range sess.Steps {
		if len(inputFrom) > 0 && !contains(inputFrom, step.ID) {
			continue
		}
		summaryPath := filepath.Join(step.Path, "summary.md")
		data, err := os.ReadFile(summaryPath)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "## Step %03d: %s\n\n%s\n\n", step.Sequence, step.ID, string(data))
	}
	return b.String(), nil
}

func (s Store) List() ([]Session, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var sessions []Session
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		sess, err := s.Load(entry.Name())
		if err == nil {
			sessions = append(sessions, sess)
		}
	}
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].CreatedAt.After(sessions[j].CreatedAt)
	})
	return sessions, nil
}

func (s Store) save(sess Session) error {
	data, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(sess.Path, "session.json"), data, 0o600)
}

func writeFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

func buildSummary(record StepRecord) string {
	status := "failed"
	if record.Result.Success {
		status = "succeeded"
	}
	output := strings.TrimSpace(record.Result.Stdout)
	if output == "" {
		output = strings.TrimSpace(record.Result.Stderr)
	}
	if output == "" {
		output = "No provider output captured."
	}
	return fmt.Sprintf(`# Step Summary

- Step: %s
- Provider: %s
- Model: %s
- Mode: %s
- Status: %s

## Output Summary

%s
`, record.ID, record.Result.Provider, record.Result.Model, record.Result.Mode, status, truncate(output, 2000))
}

func buildHandoff(record StepRecord) string {
	return fmt.Sprintf(`# Handoff Context

## Current Step

- Step: %s
- Provider: %s
- Mode: %s
- Success: %t

## Prior Context

%s

## Provider Result

See provider-result.json and raw-output.txt in this step folder.
`, record.ID, record.Result.Provider, record.Result.Mode, record.Result.Success, strings.TrimSpace(record.HandoffContext))
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	re := regexp.MustCompile(`[^a-z0-9]+`)
	value = re.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	if len(value) > 48 {
		value = strings.Trim(value[:48], "-")
	}
	return value
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max] + "\n\n[truncated]"
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
