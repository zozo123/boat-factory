package boatfactory

import _ "embed"

//go:embed THEORY.md
var TheoryMD string

//go:embed sources.lock.json
var SourcesLockJSON []byte

//go:embed engine.lock.json
var EngineLockJSON []byte
