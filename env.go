package via

import (
	"log/slog"
	"strings"
)

// isFalseValue reports whether an env value disables a flag.
func isFalseValue(val string) bool {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "0", "false":
		return true
	}
	return false
}

// argEnv returns the env key for an argument: command-scoped (APP_CMD_ARG)
// when a command is given, command-independent (APP_ARG) otherwise.
func argEnv(appName, command, arg string) string {

	if arg == "" {
		return ""
	}

	envKey := strings.ToUpper(arg)

	if command != "" {
		envKey = strings.ToUpper(command) + "_" + envKey
	}

	if appName != "" {
		envKey = strings.ToUpper(appName) + "_" + envKey
	}

	return strings.NewReplacer("-", "_").Replace(envKey)
}

// readEnvArgs fills in argument values from environment variables for
// parameters that read from env and were not provided by the user.
// Returns an error if an env value is invalid for the parameter.
func readEnvArgs(server *Server, req *request) error {

	command := server.commandByVerb(req.command)

	if command == nil {
		return nil
	}

	for _, param := range command.parameters {

		if !param.supportsEnvValues() {
			continue
		}

		envKey := argEnv(server.appName, req.command, param.name)
		envVal := server.getenv(envKey)

		if envVal == "" {
			envKey = argEnv(server.appName, "", param.name)
			envVal = server.getenv(envKey)
		}

		if param.isFlag() {
			if _, ok := req.arguments[param.name]; ok {
				continue // user already provided the flag — skip env
			}
			if envVal != "" && !isFalseValue(envVal) {
				req.arguments[param.name] = []string{}
			}
			continue
		}

		if len(req.arguments[param.name]) > 0 {
			continue // user provided values — skip env
		}

		if envVal == "" {
			continue
		}

		var values []string

		if param.allowsMultipleValues() && strings.Contains(envVal, ",") {
			values = strings.Split(envVal, ",")
		} else {
			if strings.Contains(envVal, ",") {
				return ErrEnvValInvalid(envVal, param.name, envKey)
			}
			values = []string{envVal}
		}

		for _, v := range values {

			if len(param.values) > 0 {
				name, err := uniquePrefix(param.values, v, "value")
				if err != nil {
					return ErrEnvValAmbiguous(v, param.name, envKey, err)
				}
				if name == "" {
					return ErrEnvValInvalid(v, param.name, envKey)
				}
				v = name
			}

			if err := param.validateIntConstraint(v); err != nil {
				return ErrEnvValInvalid(v, param.name, envKey)
			}
			req.arguments[param.name] = append(req.arguments[param.name], v)
		}

		slog.Debug("via: env", "param", param.name, "key", envKey, "values", values)
	}
	return nil
}
