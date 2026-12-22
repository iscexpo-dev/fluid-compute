use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Request {
    pub method: String,
    pub path: String,
    #[serde(default)]
    pub query: BTreeMap<String, String>,
    #[serde(default)]
    pub headers: BTreeMap<String, String>,
    #[serde(default)]
    pub body: Vec<u8>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Response {
    pub status: u16,
    #[serde(default)]
    pub headers: BTreeMap<String, String>,
    #[serde(default)]
    pub body: Vec<u8>,
}

impl Response {
    pub fn text(body: impl Into<String>) -> Self {
        let mut headers = BTreeMap::new();
        headers.insert("content-type".to_string(), "text/plain; charset=utf-8".to_string());
        Self { status: 200, headers, body: body.into().into_bytes() }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Context {
    pub invocation_id: String,
    pub request_id: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RuntimeError {
    pub code: String,
    pub message: String,
}

pub trait Handler: Send + Sync {
    fn handle(&self, request: Request, context: Context) -> Result<Response, RuntimeError>;
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn text_response_sets_content_type() {
        let response = Response::text("hello");
        assert_eq!(response.status, 200);
        assert_eq!(response.headers.get("content-type").unwrap(), "text/plain; charset=utf-8");
        assert_eq!(response.body, b"hello");
    }
}
