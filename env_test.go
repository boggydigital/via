package via

import (
	"testing"

	"github.com/boggydigital/testo"
)

func getenvFromMap(vars map[string]string) func(string) string {

	return func(key string) string {
		return vars[key]
	}
}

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

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsFallsBackToCommandIndependentEnv(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_OS": "Linux"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"Linux"})
}

func TestReadEnvArgsCommandScopedWinsOverIndependent(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS", "MYAPP_OS": "Linux"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsSkipsWhenUserProvidedValues(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS"})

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

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "1,2,3"})

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv|OptMultiple)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"1", "2", "3"})
}

func TestReadEnvArgsSingleValueNotSplit(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsValidatesAgainstFixedSet(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "Solaris"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}

func TestReadEnvArgsPrefixMatchAgainstFixedSet(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "win"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestReadEnvArgsAmbiguousValueIsError(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "win"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "Windows-Server")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}

func TestReadEnvArgsFlagPresenceFromEnv(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "1"})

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

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "1"})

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

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{})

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

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "false"})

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

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "0"})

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

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "Windows,macOS"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, "Windows", "macOS", "Linux")

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}

func TestReadEnvArgsIntValueAccepted(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "123"})

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv|OptInt)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, false)

	testo.DeepEqual(t, request.arguments["id"], []string{"123"})
}

func TestReadEnvArgsIntValueInvalid(t *testing.T) {

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "notanint"})

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv|OptInt)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	testo.Error(t, err, true)
}
