package version

// Version is overridable via -ldflags "-X .../internal/version.Version=x.y.z".
var Version = "0.3.5"

const Name = "xxljob"

func UserAgent() string { return Name + "/" + Version }
