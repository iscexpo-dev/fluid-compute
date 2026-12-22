use anyhow::{Context, Result};
use clap::{Args, Parser, Subcommand, ValueEnum};
use fluid_compiler::{BuildOptions, BuildProfile};
use std::path::PathBuf;
use std::process::Command;

#[derive(Debug, Parser)]
#[command(name = "fluid", version, about = "Fluid Compute developer CLI")]
struct Cli {
    #[command(subcommand)]
    command: Commands,
}

#[derive(Debug, Subcommand)]
enum Commands {
    /// Inspect the local Rust toolchain.
    Rust {
        #[command(subcommand)]
        command: RustCommands,
    },
    /// Compile a Rust function using Cargo.
    Build(BuildArgs),
}

#[derive(Debug, Subcommand)]
enum RustCommands {
    /// Check required tools and report the host target.
    Doctor,
    /// List target triples known to Fluid.
    Targets,
}

#[derive(Debug, Args)]
struct BuildArgs {
    /// Path to the function's Cargo.toml.
    #[arg(long, default_value = "Cargo.toml")]
    manifest_path: PathBuf,
    /// Target triple, or `host` for the current machine.
    #[arg(long, default_value = "host")]
    target: String,
    /// Build profile.
    #[arg(long, value_enum, default_value_t = ProfileArg::Release)]
    profile: ProfileArg,
    /// Optional Cargo package selector.
    #[arg(long)]
    package: Option<String>,
    /// Require Cargo.lock to be up to date.
    #[arg(long, default_value_t = false, action = clap::ArgAction::Set)]
    locked: bool,
}

#[derive(Debug, Clone, Copy, ValueEnum)]
enum ProfileArg {
    Debug,
    Release,
}

impl From<ProfileArg> for BuildProfile {
    fn from(value: ProfileArg) -> Self {
        match value {
            ProfileArg::Debug => Self::Debug,
            ProfileArg::Release => Self::Release,
        }
    }
}

fn main() -> Result<()> {
    let cli = Cli::parse();
    match cli.command {
        Commands::Rust { command } => match command {
            RustCommands::Doctor => rust_doctor(),
            RustCommands::Targets => list_targets(),
        },
        Commands::Build(args) => run_build(args),
    }
}

fn rust_doctor() -> Result<()> {
    println!("Fluid Compute Rust toolchain doctor");
    println!("Host: {} / {}", std::env::consts::OS, std::env::consts::ARCH);
    match fluid_targets::host_triple() {
        Ok(triple) => println!("Host target: {triple}"),
        Err(error) => println!("Host target: {error}"),
    }
    check_command("rustc", &["--version"])?;
    check_command("cargo", &["--version"])?;
    match Command::new("rustup").args(["target", "list", "--installed"]).status() {
        Ok(status) if status.success() => {}
        Ok(_) => println!("Note: `rustup target list --installed` returned a non-zero status."),
        Err(_) => println!("Note: rustup is not available; target components may need manual management."),
    }
    Ok(())
}

fn check_command(program: &str, args: &[&str]) -> Result<()> {
    let status = Command::new(program).args(args).status()
        .with_context(|| format!("{program} not found; install Rust stable using rustup"))?;
    if !status.success() {
        anyhow::bail!("{program} returned a non-zero status");
    }
    Ok(())
}

fn list_targets() -> Result<()> {
    println!("Target triple\tOS\tArchitecture\tinitial Linux worker target");
    for target in fluid_targets::SUPPORTED_TARGETS {
        println!("{}\t{}\t{}\t{}", target.triple, target.operating_system, target.architecture,
            if target.initial_linux_worker_target { "yes" } else { "no" });
    }
    Ok(())
}

fn run_build(args: BuildArgs) -> Result<()> {
    let options = BuildOptions {
        manifest_path: args.manifest_path,
        target: args.target,
        profile: args.profile.into(),
        package: args.package,
        locked: args.locked,
    };
    let report = fluid_compiler::build(&options)?;
    println!("Build completed");
    println!("Target: {}", report.target);
    println!("Profile: {:?}", report.profile);
    println!("Output directory: {}", report.target_directory.display());
    Ok(())
}
