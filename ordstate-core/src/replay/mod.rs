// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//! Canonical input-log replay codec and pure-Rust SHA-256 `config_digest`.

pub mod codec;
pub mod sha256;

pub use codec::{MAX_RECORD_BYTES, REPLAY_SCHEMA_VERSION};
pub use sha256::compute_config_digest;
