package via

import (
	"os"
	"testing"

	"github.com/boggydigital/testo"
)

func TestArgEnvCommandScoped(t *testing.T) {

	testo.EqualValues(t, argEnv("myapp", "cleanup", "id"), "MYAPP_CLEANUP_ID")
}

func TestArgEnvCommandIndependent(t *testing.T) {

	testo.EqualValues(t, argEnv("myapp", "", "id"), "MYAPP_ID")
}

func TestArgEnvEmptyArg(t *testing.T) {

	testo.EqualValues(t, argEnv("myapp", "cleanup", ""), "")
}

func TestArgEnvEmptyAppName(t *testing.T) {

	testo.EqualValues(t, argEnv("", "cleanup", "id"), "CLEANUP_ID")
}

func TestReadEnvArgsFillsFromCommandScopedEnv(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "macOS")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsFallsBackToCommandIndependentEnv(t *testing.T) {

	os.Setenv("MYAPP_OS", "Linux")

	defer os.Unsetenv("MYAPP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"Linux"})
}

func TestReadEnvArgsCommandScopedWinsOverIndependent(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "macOS")

	os.Setenv("MYAPP_OS", "Linux")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	defer os.Unsetenv("MYAPP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsSkipsWhenUserProvidedValues(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "macOS")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	request.arguments["os"] = append(request.arguments["os"], "Windows")

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestReadEnvArgsSplitsMultipleValues(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ID", "1,2,3")

	defer os.Unsetenv("MYAPP_CLEANUP_ID")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv|OptMultiple)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1", "2", "3"})
}

func TestReadEnvArgsSingleValueNotSplit(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "macOS")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsValidatesAgainstFixedSet(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "Solaris")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}

func TestReadEnvArgsPrefixMatchAgainstFixedSet(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "win")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestReadEnvArgsAmbiguousValueIsError(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "win")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "Windows-Server")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}

func TestReadEnvArgsFlagPresenceFromEnv(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ALL", "1")

	defer os.Unsetenv("MYAPP_CLEANUP_ALL")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv|OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	_, ok := request.arguments["all"]

	testo.EqualValues(t, ok, true)
}

func TestReadEnvArgsFlagSkippedWhenUserProvided(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ALL", "1")

	defer os.Unsetenv("MYAPP_CLEANUP_ALL")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv|OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	request.arguments["all"] = []string{}

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	_, ok := request.arguments["all"]

	testo.EqualValues(t, ok, true)
}

func TestReadEnvArgsFlagNotSetWhenEnvAbsent(t *testing.T) {

	os.Unsetenv("MYAPP_CLEANUP_ALL")

	os.Unsetenv("MYAPP_ALL")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv|OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	_, ok := request.arguments["all"]

	testo.EqualValues(t, ok, false)
}

func TestReadEnvArgsFlagNotSetWhenEnvFalse(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ALL", "false")

	defer os.Unsetenv("MYAPP_CLEANUP_ALL")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv|OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	_, ok := request.arguments["all"]

	testo.EqualValues(t, ok, false)
}

func TestReadEnvArgsFlagNotSetWhenEnvZero(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ALL", "0")

	defer os.Unsetenv("MYAPP_CLEANUP_ALL")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv|OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	_, ok := request.arguments["all"]

	testo.EqualValues(t, ok, false)
}

func TestReadEnvArgsRejectsCommaInSingleValue(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_OS", "Windows,macOS")

	defer os.Unsetenv("MYAPP_CLEANUP_OS")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}

func TestReadEnvArgsIntValueAccepted(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ID", "123")

	defer os.Unsetenv("MYAPP_CLEANUP_ID")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv|OptInt)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"123"})
}

func TestReadEnvArgsIntValueInvalid(t *testing.T) {

	os.Setenv("MYAPP_CLEANUP_ID", "notanint")

	defer os.Unsetenv("MYAPP_CLEANUP_ID")

	s := NewServer("myapp")

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv|OptInt)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}
