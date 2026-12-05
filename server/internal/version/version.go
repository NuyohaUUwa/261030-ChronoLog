package version

// Version 为 ChronoLog 服务端应用版本号，可在构建时通过 -ldflags "-X chronolog/server/internal/version.Version=..." 覆盖。
var Version = "1.2.0"
