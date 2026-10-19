package runbook

import (
	"strings"
	"time"
)

// StepType identifies the kind of step to execute.
type StepType string

const (
	StepShell StepType = "shell"
	StepSSH   StepType = "ssh"
	StepHTTP  StepType = "http"
)

// ErrorPolicy determines what happens when a step fails.
type ErrorPolicy string

const (
	PolicyAbort    ErrorPolicy = "abort"
	PolicyContinue ErrorPolicy = "continue"
	PolicyRetry    ErrorPolicy = "retry"
)

// NeedsKeychain reports whether this runbook references any secret that
// only resolves through the user's login keychain (op:// URI). Runbooks
// that need keychain access can't be scheduled via cron on macOS — the
// cron-launched session lacks keychain reachability — and must instead
// be installed as LaunchAgents that run inside the user's GUI session.
//
// We scan op:// in: variable defaults, SSH key files, Slack webhook,
// and Email password. Other fields can technically hold op:// references
// (e.g. inline shell command env values) but the engine doesn't resolve
// those automatically — only declared secret-bearing fields count.
func (r *Runbook) NeedsKeychain() bool {
	if r == nil {
		return false
	}
	for _, v := range r.Variables {
		if strings.HasPrefix(v.Default, "op://") {
			return true
		}
	}
	for _, s := range r.Steps {
		if s.SSH != nil && strings.HasPrefix(s.SSH.KeyFile, "op://") {
			return true
		}
	}
	if r.Notify != nil {
		if r.Notify.Slack != nil && strings.HasPrefix(r.Notify.Slack.Webhook, "op://") {
			return true
		}
		if r.Notify.Email != nil && strings.HasPrefix(r.Notify.Email.Password, "op://") {
			return true
		}
	}
	return false
}

// Runbook is a named sequence of steps loaded from a YAML definition.
type Runbook struct {
	Name        string        `yaml:"name"`
	Summary     string        `yaml:"summary,omitempty"`
	Description string        `yaml:"description"`
	Variables   []VariableDef `yaml:"variables"`
	Steps       []Step        `yaml:"steps"`
	Notify      *NotifyConfig `yaml:"notify,omitempty"`
	Log         *LogConfig    `yaml:"log,omitempty"`
	FilePath    string        `yaml:"-"` // resolved path on disk
}

// DisplaySummary returns the concise summary if non-empty, falling back to Description.
func (r *Runbook) DisplaySummary() string {
	if r == nil {
		return ""
	}
	if s := strings.TrimSpace(r.Summary); s != "" {
		return s
	}
	return r.Description
}

// LogConfig controls automatic run output logging.
type LogConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Mode     string `yaml:"mode,omitempty"`     // "new" (default) or "append"
	Dir      string `yaml:"dir,omitempty"`      // defaults to ~/.runbook/logs/
	Filename string `yaml:"filename,omitempty"` // Go time format template, defaults to {name}-{timestamp}
}

// NotifyConfig controls notifications sent after a runbook completes.
type NotifyConfig struct {
	On      string       `yaml:"on,omitempty"` // "always", "failure", "success" (default: "always")
	Slack   *SlackConfig `yaml:"slack,omitempty"`
	Desktop bool         `yaml:"desktop,omitempty"` // native OS notification (macOS/Linux/Windows)
	MacOS   bool         `yaml:"macos,omitempty"`   // deprecated: use desktop
	Email   *EmailConfig `yaml:"email,omitempty"`
}

// SlackConfig holds Slack webhook notification settings.
type SlackConfig struct {
	Webhook string `yaml:"webhook"` // URL or op:// reference
	Channel string `yaml:"channel,omitempty"`
}

// EmailConfig holds SMTP email notification settings.
type EmailConfig struct {
	To       string `yaml:"to"`
	From     string `yaml:"from"`
	Host     string `yaml:"host"` // host:port
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"` // can be op:// reference
}

// VariableDef defines a variable that a runbook accepts.
type VariableDef struct {
	Name     string `yaml:"name"`
	Default  string `yaml:"default"`
	Required bool   `yaml:"required"`
	Prompt   string `yaml:"prompt"`
	Secret   bool   `yaml:"secret,omitempty"` // resolve op:// refs via 1Password + keychain
}

// Step is a single unit of work within a runbook.
type Step struct {
	Name      string        `yaml:"name"`
	Type      StepType      `yaml:"type"`
	Shell     *ShellStep    `yaml:"shell,omitempty"`
	SSH       *SSHStep      `yaml:"ssh,omitempty"`
	HTTP      *HTTPStep     `yaml:"http,omitempty"`
	Condition string        `yaml:"condition,omitempty"`
	OnError   ErrorPolicy   `yaml:"on_error,omitempty"`
	Retries   int           `yaml:"retries,omitempty"`
	Timeout   Duration      `yaml:"timeout,omitempty"`
	Parallel  bool          `yaml:"parallel,omitempty"`
	Confirm   string        `yaml:"confirm,omitempty"`
	Capture   string        `yaml:"capture,omitempty"`
}

// ShellStep runs a command in the local shell.
type ShellStep struct {
	Command string `yaml:"command"`
	Dir     string `yaml:"dir,omitempty"`
}

// SSHStep runs a command on a remote host.
type SSHStep struct {
	Host      string `yaml:"host"`
	User      string `yaml:"user"`
	Port      int    `yaml:"port,omitempty"`
	KeyFile   string `yaml:"key_file,omitempty"`
	Command   string `yaml:"command"`
	AgentAuth bool   `yaml:"agent_auth,omitempty"`
}

// HTTPStep makes an HTTP request.
type HTTPStep struct {
	Method  string            `yaml:"method"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers,omitempty"`
	Body    string            `yaml:"body,omitempty"`
}

// Duration wraps time.Duration for YAML unmarshaling of strings like "5m", "30s".
type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	dur, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	d.Duration = dur
	return nil
}
