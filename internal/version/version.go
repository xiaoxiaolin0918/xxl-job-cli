package version

// Version is overridable via -ldflags "-X .../internal/version.Version=x.y.z".
var Version = "0.3.3"

const Name = "xxljob"

func UserAgent() string { return Name + "/" + Version }
