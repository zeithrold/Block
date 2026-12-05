package launcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zeithrold/block/internal/gamesession"
)

type arguments struct {
	JVM  []argument `json:"jvm"`
	Game []argument `json:"game"`
}

type argument struct {
	Rules  []rule
	Values []string
}

func (a argument) MarshalJSON() ([]byte, error) {
	if len(a.Rules) == 0 && len(a.Values) == 1 {
		return json.Marshal(a.Values[0])
	}
	return json.Marshal(struct {
		Rules []rule   `json:"rules"`
		Value []string `json:"value"`
	}{a.Rules, a.Values})
}

func (a *argument) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		a.Values = []string{value}
		return nil
	}
	var entry struct {
		Rules []rule          `json:"rules"`
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(data, &entry); err != nil {
		return err
	}
	if len(entry.Value) == 0 {
		return errors.New("conditional argument is missing its value")
	}
	a.Rules = entry.Rules
	if entry.Value[0] == '"' {
		var value string
		if err := json.Unmarshal(entry.Value, &value); err != nil {
			return err
		}
		a.Values = []string{value}
		return nil
	}
	return json.Unmarshal(entry.Value, &a.Values)
}

func (p *Plan) arguments(root *os.Root, m Manifest, platform platform) error {
	manifestJVM, err := expandRules(m.Arguments.JVM, platform)
	if err != nil {
		return err
	}
	if !slices.Contains(manifestJVM, "-cp") && !slices.Contains(manifestJVM, "-classpath") &&
		!slices.Contains(manifestJVM, "--class-path") {
		p.jvm = append(p.jvm, "-cp", "${classpath}")
	}
	if len(p.natives) > 0 && !slices.ContainsFunc(manifestJVM, func(arg string) bool { return strings.HasPrefix(arg, "-Djava.library.path=") }) {
		p.jvm = append(p.jvm, "-Djava.library.path=${natives_directory}")
	}
	p.jvm = append(p.jvm, manifestJVM...)
	logging := m.Logging.Client
	if logging.Argument != "" {
		if !ValidVersionID(logging.File.ID) {
			return fmt.Errorf("invalid logging file ID %q", logging.File.ID)
		}
		relative := filepath.Join("assets", "log_configs", logging.File.ID)
		if err := p.needFile(root, relative); err != nil {
			return err
		}
		p.vars["path"] = filepath.Join(p.workspace.root, relative)
		p.jvm = append(p.jvm, logging.Argument)
	}
	p.game = strings.Fields(m.LegacyArgs)
	game, err := expandRules(m.Arguments.Game, platform)
	p.game = append(p.game, game...)
	return err
}

func expandRules(args []argument, platform platform) ([]string, error) {
	var result []string
	for _, arg := range args {
		ok, err := allowed(arg.Rules, platform)
		if err != nil {
			return nil, err
		}
		if ok {
			result = append(result, arg.Values...)
		}
	}
	return result, nil
}

var placeholder = regexp.MustCompile(`\$\{([^{}]+)\}`)

func (p Plan) args(session gamesession.Session, natives, injector string) ([]string, error) {
	vars := map[string]string{
		"auth_player_name": session.Player, "auth_uuid": session.UUID, "auth_access_token": session.AccessToken,
		"auth_session": session.AccessToken, "user_type": session.Type, "auth_xuid": session.XUID,
		"clientid": session.ClientID, "user_properties": "{}", "profile_properties": "{}",
		"natives_directory": natives, "auth_client_id": session.ClientID,
	}
	var unknown string
	expand := func(value string) string {
		return placeholder.ReplaceAllStringFunc(value, func(match string) string {
			key := match[2 : len(match)-1]
			if value, ok := vars[key]; ok {
				return value
			}
			if value, ok := p.vars[key]; ok {
				return value
			}
			unknown = key
			return match
		})
	}
	var args []string
	for _, arg := range p.jvm {
		args = append(args, expand(arg))
	}
	if heap := p.settings.Java.MaxHeapMiB; heap != nil {
		args = append(args, fmt.Sprintf("-Xmx%dm", *heap))
	}
	args = append(args, p.settings.Java.JVMArgs...)
	if injector != "" {
		args = append(args, "-javaagent:"+injector+"="+session.AuthlibServer)
	}
	args = append(args, p.mainClass)
	for _, arg := range p.game {
		args = append(args, expand(arg))
	}
	if unknown != "" {
		return nil, fmt.Errorf("version %q uses unsupported launch variable %q", p.Version, unknown)
	}
	return args, nil
}
