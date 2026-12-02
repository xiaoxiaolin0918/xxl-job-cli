package config

// Windows mandatory integrity RIDs (S-1-16-*). An unlabeled object is Medium.
const (
	integrityUntrusted = 0x0000
	integrityLow       = 0x1000
	integrityMedium    = 0x2000
	integrityHigh      = 0x3000
	integritySystem    = 0x4000
)

// processIntegrityFn and objectIntegrityFn are production implementations,
// overridable in tests. A false ok means "could not determine"; callers must
// not treat that as a mismatch.
var (
	processIntegrityFn = processIntegrityLevel
	objectIntegrityFn  = objectIntegrityLevel
)

// WriteUpBlocked reports a Windows No-Write-Up condition: the current process
// integrity is lower than the destination path (or its nearest existing
// ancestor). If either level cannot be determined, it returns false so the
// caller keeps the generic ACL hint instead of misreporting.
func WriteUpBlocked(path string) bool {
	proc, ok := processIntegrityFn()
	if !ok {
		return false
	}
	obj, ok := objectIntegrityFn(path)
	if !ok {
		return false
	}
	return proc < obj
}

// SessionPersistHint is the default ok-json hint when local session
// persistence fails for a reason that is not a detected integrity mismatch.
func SessionPersistHint() string {
	return sessionPersistHintACL
}

// SessionPersistHintFor returns an integrity-specific hint when
// WriteUpBlocked(path) is true, otherwise the default ACL hint.
func SessionPersistHintFor(path string) string {
	if WriteUpBlocked(path) {
		return sessionPersistHintWriteUp
	}
	return sessionPersistHintACL
}

// SessionPersistHintForLang is SessionPersistHintFor with a zh/en hint.
func SessionPersistHintForLang(path, lang string) string {
	if lang == "zh" {
		if WriteUpBlocked(path) {
			return sessionPersistHintWriteUpZH
		}
		return sessionPersistHintACLZH
	}
	return SessionPersistHintFor(path)
}

const (
	sessionPersistHintACL = "Admin login succeeded; only local session persistence failed. Fix the directory ACL, or write the session elsewhere with --session-path / XXLJOB_SESSION_PATH (or a writable --config dir)."

	sessionPersistHintWriteUp = "Admin login succeeded; only local session persistence failed. The current process integrity level is lower than the session directory (Windows No-Write-Up), which is common for a Low-integrity sandbox or Agent. This is not a login failure, and writing the same folder again will not help. No writable ancestor or process CWD was found for a .xxljob session fallback. Point --session-path / XXLJOB_SESSION_PATH at a directory the current process can write, for example a folder created by this sandbox under a Low-integrity workspace root."

	sessionPersistHintACLZH = "请修复目录 ACL，或使用 --session-path / XXLJOB_SESSION_PATH（或可写的 --config 目录）把会话写到别处。"

	sessionPersistHintWriteUpZH = "当前进程的完整性级别低于会话目录（Windows No-Write-Up），常见于低完整性沙箱或 Agent。这不是登录失败，也无法通过改写同一目录解决。未找到可写的祖先目录或进程 CWD 来回退到 .xxljob。请把 --session-path / XXLJOB_SESSION_PATH 指到当前进程可写的目录，例如带低完整性标签的工作区根下、由该沙箱创建的目录。"
)
