use fluid_runtime::{Context, Handler, Request, Response, RuntimeError};

pub struct HelloHandler;

impl Handler for HelloHandler {
    fn handle(&self, request: Request, context: Context) -> Result<Response, RuntimeError> {
        let name = request.query.get("name").map(String::as_str).unwrap_or("World");
        let mut response = Response::text(format!("Hello, {name}!"));
        response.headers.insert("x-fluid-invocation-id".to_string(), context.invocation_id);
        Ok(response)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::collections::BTreeMap;

    #[test]
    fn responds_to_query_name() {
        let mut query = BTreeMap::new();
        query.insert("name".to_string(), "Fluid".to_string());
        let response = HelloHandler.handle(
            Request { method: "GET".into(), path: "/".into(), query, headers: BTreeMap::new(), body: vec![] },
            Context { invocation_id: "inv-1".into(), request_id: "req-1".into() },
        ).unwrap();
        assert_eq!(response.body, b"Hello, Fluid!");
    }
}
