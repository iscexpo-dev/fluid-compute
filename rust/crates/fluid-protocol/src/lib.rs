use serde::{Deserialize, Serialize};

pub const PROTOCOL_VERSION: u16 = 1;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Envelope {
    pub protocol_version: u16,
    pub invocation_id: String,
    pub sequence: u64,
    pub frame: Frame,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "type", rename_all = "snake_case")]
pub enum Frame {
    InvocationStart { method: String, path: String, deadline_unix_ms: Option<u64> },
    RequestHeaders { headers: Vec<(String, String)> },
    RequestBodyChunk { bytes: Vec<u8> },
    RequestBodyComplete,
    ResponseHeaders { status: u16, headers: Vec<(String, String)> },
    ResponseBodyChunk { bytes: Vec<u8> },
    ResponseComplete,
    InvocationCancel { reason: String },
    InvocationError { code: String, message: String },
    WorkerHeartbeat { worker_id: String },
    WorkerCapacity { worker_id: String, in_flight: u32, concurrency_limit: u32 },
}

impl Envelope {
    pub fn validate(&self) -> Result<(), ProtocolError> {
        if self.protocol_version != PROTOCOL_VERSION {
            return Err(ProtocolError::UnsupportedVersion(self.protocol_version));
        }
        if self.invocation_id.trim().is_empty() {
            return Err(ProtocolError::MissingInvocationId);
        }
        Ok(())
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ProtocolError {
    UnsupportedVersion(u16),
    MissingInvocationId,
}

impl std::fmt::Display for ProtocolError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::UnsupportedVersion(version) => write!(f, "unsupported protocol version {version}"),
            Self::MissingInvocationId => write!(f, "invocation_id must not be empty"),
        }
    }
}

impl std::error::Error for ProtocolError {}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn validates_versioned_envelope() {
        let envelope = Envelope {
            protocol_version: PROTOCOL_VERSION,
            invocation_id: "inv-123".to_string(),
            sequence: 1,
            frame: Frame::RequestBodyComplete,
        };
        assert!(envelope.validate().is_ok());
    }

    #[test]
    fn rejects_unknown_protocol_version() {
        let envelope = Envelope {
            protocol_version: PROTOCOL_VERSION + 1,
            invocation_id: "inv-123".to_string(),
            sequence: 1,
            frame: Frame::RequestBodyComplete,
        };
        assert_eq!(envelope.validate(), Err(ProtocolError::UnsupportedVersion(2)));
    }
}
