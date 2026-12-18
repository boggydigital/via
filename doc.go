// Package via is a CLI-objectives parser: it parses raw CLI args into a
// request (command, arguments), validates it, and builds a cli:// URL
// that the application's handler receives.
//
// Default arguments: when the default command is used, a bare first token is
// consumed as the command if it prefix-matches one — e.g. a command named
// "download" turns a default-argument value "d" into that command. This is
// the accepted prefix trade-off: commands win over bare values.
//
// Integer values: OptInt parameters store the canonical form — "007" is
// stored as "7". The raw input is validated but never preserved.
//
// The "-key=value" form is supported: "-key=value" consumes the value in
// the same token. The token is split on the first "=".
//
// The entry-point flag "-<command>" invokes a built-in command — the flag
// is the command name itself, dash-prefixed. The flag follows the same prefix
// rules as commands: exact > unique prefix match, case-insensitive.
//
// Strict mode: NewStrictServer creates a server that matches exactly — no
// prefix matching, case-insensitive. Use it when the user's input must match
// the command, parameter, or value exactly.
//
// Logging: via logs at standard slog levels — Debug for lifecycle and
// per-operation detail, Warn for usage-level problems, and Error for
// failures — through the default slog logger. via never configures or
// enables logging: the application owns that decision. To enable debug
// output, the application sets the default logger however it wants and
// enables it with its own env var, e.g.:
//
//	if os.Getenv("VANGOGH_DEBUG") == "true" {
//	    slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})))
//	}
package via
