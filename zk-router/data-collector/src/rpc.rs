use reqwest::Client;
use serde::{Deserialize, Serialize};
use anyhow::{bail, Result};
use serde::de::DeserializeOwned;
use serde_json::from_str;

#[derive(Serialize, Deserialize, Debug)]
struct Request<T> where T: Serialize {
    jsonrpc: String,
    id: String,
    method: String,
    params: T,
}

#[derive(Serialize, Deserialize, Debug)]
struct Response<T> {
    jsonrpc: String,
    id: String,
    error: Option<String>,
    result: T,
}

pub(crate) async fn request<T, R>(uri: String, method: String, params: T, id: Option<String>) 
    -> Result<Option<R>>
    where T: Serialize, R: DeserializeOwned {
    let client = Client::new();

    let request_body = Request {
        jsonrpc: "2.0".to_string(),
        id: id.unwrap_or("-1".to_string()),
        method,
        params,
    };

    let response = client
        .post(uri)
        .json(&request_body)
        .send()
        .await?;
    let c = response.status().as_u16();
    
    let response_text = response.text().await?;
    let v: Response<R> = from_str(response_text.as_str())?;
    
    if c == 500 {
        bail!(v.error.unwrap_or("Unexpected Error".to_string()))
    }
    
    Ok(Some(v.result))
}
