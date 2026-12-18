package via

import (
	"testing"
)

func getenvFromMap(vars map[string]string) func(string) string {

	return func(key string) string {
		return vars[key]
	}
}

func TestArgEnvCommandScoped(t *testing.T) {

	t.Parallel()

	equalValues(t, argEnv("myapp", "cleanup", "id"), "MYAPP_CLEANUP_ID")
}

func TestArgEnvCommandIndependent(t *testing.T) {

	t.Parallel()

	equalValues(t, argEnv("myapp", "", "id"), "MYAPP_ID")
}

func TestArgEnvEmptyArg(t *testing.T) {

	t.Parallel()

	equalValues(t, argEnv("myapp", "cleanup", ""), "")
}

func TestArgEnvEmptyAppName(t *testing.T) {

	t.Parallel()

	equalValues(t, argEnv("", "cleanup", "id"), "CLEANUP_ID")
}

func TestReadEnvArgsFillsFromCommandScopedEnv(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsFallsBackToCommandIndependentEnv(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_OS": "Linux"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"Linux"})
}

func TestReadEnvArgsCommandScopedWinsOverIndependent(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS", "MYAPP_OS": "Linux"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsSkipsWhenUserProvidedValues(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	request.arguments["os"] = append(request.arguments["os"], "Windows")

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestReadEnvArgsSplitsMultipleValues(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "1,2,3"})

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv, OptMultiple)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"1", "2", "3"})
}

func TestReadEnvArgsSingleValueNotSplit(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "macOS"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"macOS"})
}

func TestReadEnvArgsValidatesAgainstFixedSet(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "Solaris"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, true)
}

func TestReadEnvArgsPrefixMatchAgainstFixedSet(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "win"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["os"], []string{"Windows"})
}

func TestReadEnvArgsAmbiguousValueIsError(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "win"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "Windows-Server"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, true)
}

func TestReadEnvArgsFlagPresenceFromEnv(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "1"})

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv, OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, true)
}

func TestReadEnvArgsFlagSkippedWhenUserProvided(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "1"})

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv, OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	request.arguments["all"] = []string{}

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, true)
}

func TestReadEnvArgsFlagNotSetWhenEnvAbsent(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{})

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv, OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, false)
}

func TestReadEnvArgsFlagNotSetWhenEnvFalse(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "false"})

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv, OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, false)
}

func TestReadEnvArgsFlagNotSetWhenEnvZero(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "0"})

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv, OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, false)
}

func TestReadEnvArgsFlagNotSetWhenEnvOff(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": "off"})

	c := s.Cmd("cleanup", nil)

	c.Param("all", OptEnv, OptFlag)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	_, ok := request.arguments["all"]

	equalValues(t, ok, false)
}

func TestReadEnvArgsFlagOnWithOnAndTrue(t *testing.T) {

	t.Parallel()

	for _, value := range []string{"on", "true"} {
		s := NewServer("myapp")

		s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": value})

		c := s.Cmd("cleanup", nil)

		c.Param("all", OptEnv, OptFlag)

		request := &request{arguments: make(map[string][]string)}

		request.command = "cleanup"

		err := readEnvArgs(s, request)

		hasError(t, err, false)

		_, ok := request.arguments["all"]

		equalValues(t, ok, true)
	}
}

func TestReadEnvArgsRejectsCommaInSingleValue(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_OS": "Windows,macOS"})

	c := s.Cmd("cleanup", nil)

	c.Param("os", OptEnv, Values("Windows", "macOS", "Linux"))

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, true)
}

func TestReadEnvArgsIntValueAccepted(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "123"})

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv, OptInt)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"123"})
}

func TestReadEnvArgsIntValueCanonicalized(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "007"})

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv, OptInt)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, false)

	deepEqual(t, request.arguments["id"], []string{"7"})
}

func TestReadEnvArgsIntValueInvalid(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ID": "notanint"})

	c := s.Cmd("cleanup", nil)

	c.Param("id", OptEnv, OptInt)

	request := &request{arguments: make(map[string][]string)}

	request.command = "cleanup"

	err := readEnvArgs(s, request)

	hasError(t, err, true)
}

func TestHyphenatedParameterEnvKeyIsShellSafe(t *testing.T) {

	t.Parallel()

	equalValues(t, argEnv("app", "cleanup", "lang-code"), "APP_CLEANUP_LANG_CODE")
}

func TestReadEnvArgsFlagRejectsUnrecognizedValue(t *testing.T) {

	t.Parallel()

	for _, value := range []string{"banana", "no"} {
		s := NewServer("myapp")

		s.getenv = getenvFromMap(map[string]string{"MYAPP_CLEANUP_ALL": value})

		c := s.Cmd("cleanup", nil)

		c.Param("all", OptEnv, OptFlag)

		request := &request{arguments: make(map[string][]string)}

		request.command = "cleanup"

		err := readEnvArgs(s, request)

		hasError(t, err, true)
	}
}

func TestReadEnvArgsNoCommand(t *testing.T) {

	t.Parallel()

	s := NewServer("myapp")

	request := &request{arguments: make(map[string][]string)}

	request.command = "nonexistent"

	err := readEnvArgs(s, request)

	hasError(t, err, false)
}
