package usage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const Note = "Local estimates only. Exact subscription quota may not be available unless a provider CLI exposes it."

type Tracker struct {
	path string
}

type Record struct {
	Provider  string
	Model     string
	Mode      string
	Success   bool
	StartedAt time.Time
}

type Report struct {
	Note      string                   `json:"note"`
	Providers map[string]ProviderUsage `json:"providers"`
}

type ProviderUsage struct {
	Provider          string     `json:"provider"`
	LocalRequestCount int        `json:"local_request_count"`
	LastUsedAt        *time.Time `json:"last_used_at,omitempty"`
	LastModel         string     `json:"last_model,omitempty"`
	LastMode          string     `json:"last_mode,omitempty"`
	LastSuccess       bool       `json:"last_success"`
}

func NewTracker(path string) Tracker {
	return Tracker{path: path}
}

func (t Tracker) Record(record Record) error {
	report, err := t.Load()
	if err != nil {
		return err
	}
	entry := report.Providers[record.Provider]
	entry.Provider = record.Provider
	entry.LocalRequestCount++
	entry.LastModel = record.Model
	entry.LastMode = record.Mode
	entry.LastSuccess = record.Success
	started := record.StartedAt.UTC()
	entry.LastUsedAt = &started
	report.Providers[record.Provider] = entry
	return t.Save(report)
}

func (t Tracker) Load() (Report, error) {
	data, err := os.ReadFile(t.path)
	if os.IsNotExist(err) {
		return Report{Note: Note, Providers: map[string]ProviderUsage{}}, nil
	}
	if err != nil {
		return Report{}, err
	}
	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		return Report{}, err
	}
	if report.Note == "" {
		report.Note = Note
	}
	if report.Providers == nil {
		report.Providers = map[string]ProviderUsage{}
	}
	return report, nil
}

func (t Tracker) Save(report Report) error {
	if report.Note == "" {
		report.Note = Note
	}
	if report.Providers == nil {
		report.Providers = map[string]ProviderUsage{}
	}
	if err := os.MkdirAll(filepath.Dir(t.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(t.path, data, 0o600)
}

func (r Report) SortedProviders() []ProviderUsage {
	values := make([]ProviderUsage, 0, len(r.Providers))
	for _, value := range r.Providers {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool {
		return values[i].Provider < values[j].Provider
	})
	return values
}
