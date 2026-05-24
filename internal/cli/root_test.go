package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func executeTestCommand(t *testing.T, args ...string) (map[string]any, error) {
	t.Helper()

	return executeTestCommandWithInput(t, "", args...)
}

func executeTestCommandWithInput(t *testing.T, input string, args ...string) (map[string]any, error) {
	t.Helper()

	var Stdout bytes.Buffer
	var Stderr bytes.Buffer
	Command := NewRootCommand(&Stdout, &Stderr, args)
	Command.SetIn(strings.NewReader(input))

	Err := Command.Execute()
	if Stderr.Len() > 0 {
		t.Fatalf("unexpected stderr: %s", Stderr.String())
	}
	if Stdout.Len() == 0 {
		return nil, Err
	}

	var Response map[string]any
	if DecodeErr := json.Unmarshal(Stdout.Bytes(), &Response); DecodeErr != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", DecodeErr, Stdout.String())
	}
	return Response, Err
}

func TestHelpCommandsOutputJSON(t *testing.T) {
	Commands := [][]string{
		{"--help"},
		{"config", "--help"},
		{"config", "init", "--help"},
		{"config", "show", "--help"},
		{"config", "set", "--help"},
		{"auth", "--help"},
		{"auth", "status", "--help"},
		{"auth", "import-cookies", "--help"},
		{"get-post", "--help"},
		{"search-posts", "--help"},
		{"search-users", "--help"},
	}

	for _, Args := range Commands {
		Response, Err := executeTestCommand(t, Args...)
		if Err != nil {
			t.Fatalf("%v returned error: %v", Args, Err)
		}
		if Response["ok"] != true {
			t.Fatalf("%v did not return ok=true: %#v", Args, Response)
		}
		if _, OK := Response["help"].(map[string]any); !OK {
			t.Fatalf("%v did not return help data: %#v", Args, Response)
		}
	}
}

func TestSearchHelpIncludesCursorFlag(t *testing.T) {
	for _, Args := range [][]string{
		{"search-posts", "--help"},
		{"search-users", "--help"},
	} {
		Response, Err := executeTestCommand(t, Args...)
		if Err != nil {
			t.Fatalf("%v returned error: %v", Args, Err)
		}

		Help, OK := Response["help"].(map[string]any)
		if !OK {
			t.Fatalf("%v did not return help data: %#v", Args, Response)
		}
		Flags, OK := Help["flags"].([]any)
		if !OK {
			t.Fatalf("%v did not return flags: %#v", Args, Response)
		}

		Found := false
		for _, Flag := range Flags {
			FlagData, OK := Flag.(map[string]any)
			if OK && FlagData["name"] == "cursor" {
				Found = true
				break
			}
		}
		if !Found {
			t.Fatalf("%v help did not include --cursor: %#v", Args, Response)
		}
	}
}

func TestConfigCommandsOutputJSON(t *testing.T) {
	ConfigPath := filepath.Join(t.TempDir(), "config.json")

	Response, Err := executeTestCommand(t, "--config", ConfigPath, "config", "init")
	if Err != nil {
		t.Fatalf("config init returned error: %v", Err)
	}
	if Response["ok"] != true {
		t.Fatalf("config init did not return ok=true: %#v", Response)
	}

	Response, Err = executeTestCommand(t, "--config", ConfigPath, "config", "set", "auth.cookies", "secret=value")
	if Err != nil {
		t.Fatalf("config set returned error: %v", Err)
	}
	if Response["ok"] != true {
		t.Fatalf("config set did not return ok=true: %#v", Response)
	}

	Response, Err = executeTestCommand(t, "--config", ConfigPath, "config", "show")
	if Err != nil {
		t.Fatalf("config show returned error: %v", Err)
	}

	Data, OK := Response["data"].(map[string]any)
	if !OK {
		t.Fatalf("config show did not return data: %#v", Response)
	}
	Config, OK := Data["config"].(map[string]any)
	if !OK {
		t.Fatalf("config show did not return config: %#v", Response)
	}
	Auth, OK := Config["auth"].(map[string]any)
	if !OK {
		t.Fatalf("config show did not return auth config: %#v", Response)
	}
	if Auth["cookies"] != "********" {
		t.Fatalf("config show leaked cookies: %#v", Response)
	}
	if Auth["cookies_set"] != true {
		t.Fatalf("config show did not report cookies_set: %#v", Response)
	}
}

func TestDefaultConfigPathUsesHomeDotXsearch(t *testing.T) {
	HomeDir := t.TempDir()
	t.Setenv("HOME", HomeDir)
	t.Setenv(envConfigPath, "")

	ConfigPath := filepath.Join(HomeDir, ".xsearch", "config.json")
	Response, Err := executeTestCommand(t, "config", "init")
	if Err != nil {
		t.Fatalf("config init returned error: %v", Err)
	}

	Data, OK := Response["data"].(map[string]any)
	if !OK {
		t.Fatalf("config init did not return data: %#v", Response)
	}
	if Data["path"] != ConfigPath {
		t.Fatalf("config init reported wrong path: got %v want %v", Data["path"], ConfigPath)
	}

	DirInfo, Err := os.Stat(filepath.Dir(ConfigPath))
	if Err != nil {
		t.Fatalf("failed to stat config dir: %v", Err)
	}
	if Mode := DirInfo.Mode().Perm(); Mode != 0700 {
		t.Fatalf("config dir mode = %o, want 0700", Mode)
	}

	FileInfo, Err := os.Stat(ConfigPath)
	if Err != nil {
		t.Fatalf("failed to stat config file: %v", Err)
	}
	if Mode := FileInfo.Mode().Perm(); Mode != 0600 {
		t.Fatalf("config file mode = %o, want 0600", Mode)
	}

	Response, Err = executeTestCommand(t, "config", "show")
	if Err != nil {
		t.Fatalf("config show returned error: %v", Err)
	}
	Data, OK = Response["data"].(map[string]any)
	if !OK {
		t.Fatalf("config show did not return data: %#v", Response)
	}
	if Data["path"] != ConfigPath {
		t.Fatalf("config show reported wrong path: got %v want %v", Data["path"], ConfigPath)
	}
}

func TestImportCookiesFromJSONObject(t *testing.T) {
	ConfigPath := initTestConfig(t)
	CookiesPath := filepath.Join(t.TempDir(), "cookies.json")
	Input := `{
		"cookies": [
			{"name": "auth_token", "value": "abc%20123", "domain": ".x.com", "path": "/"},
			{"name": "ct0", "value": "csrf", "domain": ".twitter.com", "path": "/"},
			{"name": "other", "value": "ignored", "domain": ".example.com", "path": "/"},
			{"name": "", "value": "ignored", "domain": ".x.com", "path": "/"}
		]
	}`
	if err := os.WriteFile(CookiesPath, []byte(Input), 0600); err != nil {
		t.Fatalf("failed to write cookies file: %v", err)
	}

	Response, Err := executeTestCommand(t, "--config", ConfigPath, "auth", "import-cookies", CookiesPath)
	if Err != nil {
		t.Fatalf("import-cookies returned error: %v", Err)
	}
	assertImportResponse(t, Response, "file", 2)
	assertStoredCookies(t, ConfigPath, "auth_token=abc%20123; ct0=csrf")
}

func TestImportCookiesFromRawJSONArray(t *testing.T) {
	ConfigPath := initTestConfig(t)
	CookiesPath := filepath.Join(t.TempDir(), "cookies.json")
	Input := `[
		{"name": "auth_token", "value": "abc", "domain": ".x.com", "path": "/"},
		{"name": "ct0", "value": "csrf", "domain": ".x.com", "path": "/"}
	]`
	if err := os.WriteFile(CookiesPath, []byte(Input), 0600); err != nil {
		t.Fatalf("failed to write cookies file: %v", err)
	}

	Response, Err := executeTestCommand(t, "--config", ConfigPath, "auth", "import-cookies", CookiesPath)
	if Err != nil {
		t.Fatalf("import-cookies returned error: %v", Err)
	}
	assertImportResponse(t, Response, "file", 2)
	assertStoredCookies(t, ConfigPath, "auth_token=abc; ct0=csrf")
}

func TestImportCookiesFromHeaderString(t *testing.T) {
	ConfigPath := initTestConfig(t)
	CookiesPath := filepath.Join(t.TempDir(), "cookies.txt")
	if err := os.WriteFile(CookiesPath, []byte("auth_token=abc; ct0=csrf; twid=u%3D1"), 0600); err != nil {
		t.Fatalf("failed to write cookies file: %v", err)
	}

	Response, Err := executeTestCommand(t, "--config", ConfigPath, "auth", "import-cookies", CookiesPath)
	if Err != nil {
		t.Fatalf("import-cookies returned error: %v", Err)
	}
	assertImportResponse(t, Response, "file", 3)
	assertStoredCookies(t, ConfigPath, "auth_token=abc; ct0=csrf; twid=u%3D1")
}

func TestImportCookiesFromStdin(t *testing.T) {
	ConfigPath := initTestConfig(t)

	Response, Err := executeTestCommandWithInput(
		t,
		"auth_token=abc; ct0=csrf",
		"--config", ConfigPath, "auth", "import-cookies", "-",
	)
	if Err != nil {
		t.Fatalf("import-cookies returned error: %v", Err)
	}
	assertImportResponse(t, Response, "stdin", 2)
	assertStoredCookies(t, ConfigPath, "auth_token=abc; ct0=csrf")
}

func TestImportCookiesInvalidJSON(t *testing.T) {
	ConfigPath := initTestConfig(t)
	CookiesPath := filepath.Join(t.TempDir(), "cookies.json")
	if err := os.WriteFile(CookiesPath, []byte(`{"cookies": [`), 0600); err != nil {
		t.Fatalf("failed to write cookies file: %v", err)
	}

	_, Err := executeTestCommand(t, "--config", ConfigPath, "auth", "import-cookies", CookiesPath)
	assertCodedError(t, Err, errorCodeInvalidCookiesFormat)
}

func TestImportCookiesEmpty(t *testing.T) {
	ConfigPath := initTestConfig(t)
	CookiesPath := filepath.Join(t.TempDir(), "cookies.json")
	if err := os.WriteFile(CookiesPath, []byte(`{"cookies": [{"name": "", "value": ""}]}`), 0600); err != nil {
		t.Fatalf("failed to write cookies file: %v", err)
	}

	_, Err := executeTestCommand(t, "--config", ConfigPath, "auth", "import-cookies", CookiesPath)
	assertCodedError(t, Err, errorCodeCookiesEmpty)
}

func initTestConfig(t *testing.T) string {
	t.Helper()

	ConfigPath := filepath.Join(t.TempDir(), "config.json")
	if _, Err := executeTestCommand(t, "--config", ConfigPath, "config", "init"); Err != nil {
		t.Fatalf("config init returned error: %v", Err)
	}
	return ConfigPath
}

func assertImportResponse(t *testing.T, response map[string]any, source string, count int) {
	t.Helper()

	if response["ok"] != true {
		t.Fatalf("import did not return ok=true: %#v", response)
	}
	Data, OK := response["data"].(map[string]any)
	if !OK {
		t.Fatalf("import did not return data: %#v", response)
	}
	if Data["imported"] != true || Data["source"] != source || Data["cookies"] != "[redacted]" || Data["count"] != float64(count) {
		t.Fatalf("unexpected import response: %#v", response)
	}
	ResponseJSON, Err := json.Marshal(response)
	if Err != nil {
		t.Fatalf("failed to marshal response: %v", Err)
	}
	if strings.Contains(string(ResponseJSON), "auth_token=") || strings.Contains(string(ResponseJSON), "ct0=") {
		t.Fatalf("import response leaked cookies: %s", string(ResponseJSON))
	}
}

func assertStoredCookies(t *testing.T, configPath string, want string) {
	t.Helper()

	Config, Err := readConfig(configPath)
	if Err != nil {
		t.Fatalf("failed to read config: %v", Err)
	}
	if Config.Auth.Cookies != want {
		t.Fatalf("stored cookies = %q, want %q", Config.Auth.Cookies, want)
	}
}

func assertCodedError(t *testing.T, err error, wantCode string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected error with code %s", wantCode)
	}
	Coded, OK := err.(codedError)
	if !OK {
		t.Fatalf("error type = %T, want codedError", err)
	}
	if Coded.code != wantCode {
		t.Fatalf("error code = %s, want %s", Coded.code, wantCode)
	}

	var Buffer bytes.Buffer
	if WriteErr := writeError(&Buffer, err); WriteErr != nil {
		t.Fatalf("failed to write JSON error: %v", WriteErr)
	}
	var Response map[string]any
	if DecodeErr := json.Unmarshal(Buffer.Bytes(), &Response); DecodeErr != nil {
		t.Fatalf("error output is not JSON: %v\n%s", DecodeErr, Buffer.String())
	}
	ErrorData, OK := Response["error"].(map[string]any)
	if !OK {
		t.Fatalf("error output missing error data: %#v", Response)
	}
	if ErrorData["code"] != wantCode {
		t.Fatalf("JSON error code = %v, want %s", ErrorData["code"], wantCode)
	}
}
