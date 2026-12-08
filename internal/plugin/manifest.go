package plugin

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const ManifestFile = "manifest.json"
const APIVersion = 1

var (
	pluginIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	semverPattern   = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$`)
)

type Dependency struct {
	ID       string `json:"id"`
	Version  string `json:"version,omitempty"`
	Required bool   `json:"required,omitempty"`
}

type Manifest struct {
	SchemaVersion int             `json:"schemaVersion"`
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Version       string          `json:"version"`
	Author        string          `json:"author,omitempty"`
	Description   string          `json:"description,omitempty"`
	Entry         string          `json:"entry"`
	Dependencies  []Dependency    `json:"dependencies,omitempty"`
	Permissions   []string        `json:"permissions,omitempty"`
	APIVersion    int             `json:"apiVersion,omitempty"`
	ConfigSchema  json.RawMessage `json:"configSchema,omitempty"`
}

func (m *Manifest) Validate() error {
	if m.SchemaVersion != 1 {
		return fmt.Errorf("schemaVersion must be 1")
	}
	if !pluginIDPattern.MatchString(m.ID) {
		return fmt.Errorf("invalid plugin id %q", m.ID)
	}
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("plugin name is required")
	}
	if !semverPattern.MatchString(m.Version) {
		return fmt.Errorf("invalid semantic version %q", m.Version)
	}
	if m.Entry == "" || strings.Contains(m.Entry, "\\") || strings.HasPrefix(m.Entry, "/") || strings.Contains(m.Entry, "..") {
		return fmt.Errorf("invalid entry path")
	}
	if m.APIVersion == 0 {
		m.APIVersion = APIVersion
	}
	if m.APIVersion != APIVersion {
		return fmt.Errorf("unsupported apiVersion %d", m.APIVersion)
	}
	seen := map[string]bool{m.ID: true}
	for _, d := range m.Dependencies {
		if !pluginIDPattern.MatchString(d.ID) {
			return fmt.Errorf("invalid dependency id %q", d.ID)
		}
		if seen[d.ID] {
			return fmt.Errorf("duplicate or cyclic self dependency %q", d.ID)
		}
		seen[d.ID] = true
	}
	return nil
}
