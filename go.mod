module github.com/voicetel/voiceml-cli

go 1.26.0

require (
	github.com/chzyer/readline v1.5.1
	github.com/pelletier/go-toml/v2 v2.4.3
	github.com/voicetel/voiceml-go-sdk v0.9.18
	golang.org/x/term v0.49.0
)

require golang.org/x/sys v0.51.0

// Historical pre-rename releases; use v0.7.0 or later.
retract (
	v0.6.6
	v0.6.4
	v0.6.3
)
