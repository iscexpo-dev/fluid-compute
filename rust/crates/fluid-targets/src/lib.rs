use std::fmt;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Target {
    pub triple: &'static str,
    pub operating_system: &'static str,
    pub architecture: &'static str,
    pub initial_linux_worker_target: bool,
}

pub const SUPPORTED_TARGETS: &[Target] = &[
    Target { triple: "aarch64-apple-darwin", operating_system: "macOS", architecture: "aarch64", initial_linux_worker_target: false },
    Target { triple: "x86_64-apple-darwin", operating_system: "macOS", architecture: "x86_64", initial_linux_worker_target: false },
    Target { triple: "x86_64-unknown-linux-gnu", operating_system: "Linux", architecture: "x86_64", initial_linux_worker_target: true },
    Target { triple: "aarch64-unknown-linux-gnu", operating_system: "Linux", architecture: "aarch64", initial_linux_worker_target: true },
    Target { triple: "x86_64-pc-windows-msvc", operating_system: "Windows", architecture: "x86_64", initial_linux_worker_target: false },
    Target { triple: "aarch64-pc-windows-msvc", operating_system: "Windows", architecture: "aarch64", initial_linux_worker_target: false },
    Target { triple: "x86_64-pc-windows-gnu", operating_system: "Windows", architecture: "x86_64", initial_linux_worker_target: false },
];

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct UnknownHostTarget {
    pub os: &'static str,
    pub arch: &'static str,
}

impl fmt::Display for UnknownHostTarget {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "unsupported host platform: {} / {}", self.os, self.arch)
    }
}

impl std::error::Error for UnknownHostTarget {}

pub fn host_triple() -> Result<&'static str, UnknownHostTarget> {
    #[cfg(all(target_os = "macos", target_arch = "aarch64"))]
    { Ok("aarch64-apple-darwin") }
    #[cfg(all(target_os = "macos", target_arch = "x86_64"))]
    { Ok("x86_64-apple-darwin") }
    #[cfg(all(target_os = "linux", target_arch = "x86_64"))]
    { Ok("x86_64-unknown-linux-gnu") }
    #[cfg(all(target_os = "linux", target_arch = "aarch64"))]
    { Ok("aarch64-unknown-linux-gnu") }
    #[cfg(all(target_os = "windows", target_arch = "x86_64"))]
    { Ok("x86_64-pc-windows-msvc") }
    #[cfg(all(target_os = "windows", target_arch = "aarch64"))]
    { Ok("aarch64-pc-windows-msvc") }
    #[cfg(not(any(
        all(target_os = "macos", target_arch = "aarch64"),
        all(target_os = "macos", target_arch = "x86_64"),
        all(target_os = "linux", target_arch = "x86_64"),
        all(target_os = "linux", target_arch = "aarch64"),
        all(target_os = "windows", target_arch = "x86_64"),
        all(target_os = "windows", target_arch = "aarch64")
    )))]
    { Err(UnknownHostTarget { os: std::env::consts::OS, arch: std::env::consts::ARCH }) }
}

pub fn resolve_target(value: &str) -> Result<&'static str, String> {
    if value == "host" {
        return host_triple().map_err(|err| err.to_string());
    }
    SUPPORTED_TARGETS
        .iter()
        .find(|target| target.triple == value)
        .map(|target| target.triple)
        .ok_or_else(|| format!("unsupported target `{value}`; run `fluid rust targets` to list supported targets"))
}

pub fn target_metadata(triple: &str) -> Option<&'static Target> {
    SUPPORTED_TARGETS.iter().find(|target| target.triple == triple)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn known_targets_are_unique() {
        for (index, target) in SUPPORTED_TARGETS.iter().enumerate() {
            assert!(!SUPPORTED_TARGETS[index + 1..].iter().any(|other| other.triple == target.triple));
        }
    }

    #[test]
    fn resolves_host_keyword() {
        assert!(resolve_target("host").is_ok());
    }

    #[test]
    fn rejects_unknown_target() {
        assert!(resolve_target("made-up-target").is_err());
    }
}
