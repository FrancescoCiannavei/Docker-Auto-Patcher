package logging

// A struct instead of a string type so a bare string literal can't be passed as a Level
type Level struct {
	name string
}

func (l Level) String() string { return l.name }

var (
	LevelTrace  = Level{"TRACE"}  // Development only, never commit calls at this level
	LevelDebug  = Level{"DEBUG"}  // Anything that happens, trim down before production
	LevelInfo   = Level{"INFO"}   // User-driven actions and scheduled operations
	LevelNotice = Level{"NOTICE"} // Notable events that aren't errors, the usual production level
	LevelWarn   = Level{"WARN"}   // Events that could turn into an error (slow calls, near capacity)
	LevelError  = Level{"ERROR"}  // Error conditions, e.g. failed API calls
	LevelFatal  = Level{"FATAL"}  // The program can't continue and should exit
)
