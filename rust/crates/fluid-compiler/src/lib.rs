use anyhow::{Context, Result, bail};
use serde::{Deserialize, Serialize};
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum BuildProfile {
    Debug,
    Release,
}

impl BuildProfile {
    fn cargo_flag(self) -> Option<&'static str> {
        match self {
            Self::Debug => None,
            Self::Release => Some("--release"),
        }
    }

    pub fn directory(self) -> &'static str {
        match self {
            Self::Debug => "debug",
            Self::Release => "release",
        }
    }
}

#[derive(Debug, Clone)]
pub struct BuildOptions {
    pub manifest_path: PathBuf,
    pub target: String,
    pub profile: BuildProfile,
    pub package: Option<String>,
    pub locked: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BuildReport {
    pub manifest_path: PathBuf,
    pub target: String,
    pub profile: BuildProfile,
    pub command: Vec<String>,
    pub target_directory: PathBuf,
}

pub fn build(options: &BuildOptions) -> Result<BuildReport> {
    let manifest_path = options.manifest_path.canonicalize().with_context(|| {
        format!("cannot resolve Cargo manifest {}", options.manifest_path.display())
    })?;
    if !manifest_path.is_file() || manifest_path.file_name().is_none_or(|name| name != "Cargo.toml") {
        bail!("manifest path must point to an existing Cargo.toml file");
    }

    let target = fluid_targets::resolve_target(&options.target)
        .map_err(anyhow::Error::msg)?;

    let project_dir = manifest_path.parent().unwrap_or_else(|| Path::new("."));
    let target_directory = project_dir.join("target");
    let mut args = vec!["build".to_string(), "--manifest-path".to_string(), manifest_path.display().to_string(), "--target".to_string(), target.to_string(), "--target-dir".to_string(), target_directory.display().to_string()];
    if let Some(flag) = options.profile.cargo_flag() {
        args.push(flag.to_string());
    }
    if options.locked {
        args.push("--locked".to_string());
    }
    if let Some(package) = &options.package {
        args.push("--package".to_string());
        args.push(package.clone());
    }

    let status = Command::new("cargo")
        .args(&args)
        .stdin(Stdio::null())
        .status()
        .context("failed to start Cargo; install Rust stable and ensure `cargo` is on PATH")?;
    if !status.success() {
        bail!("Cargo build failed with status {status}");
    }

    let target_directory = target_directory.join(target).join(options.profile.directory());

    Ok(BuildReport {
        manifest_path,
        target: target.to_string(),
        profile: options.profile,
        command: std::iter::once("cargo".to_string()).chain(args).collect(),
        target_directory,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn profile_directory_is_stable() {
        assert_eq!(BuildProfile::Debug.directory(), "debug");
        assert_eq!(BuildProfile::Release.directory(), "release");
    }
}
