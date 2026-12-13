use anyhow::{Context, Result};
use serde::{Deserialize, Serialize};
use std::env;
use std::path::PathBuf;
use tokio::io::{AsyncBufReadExt, AsyncWriteExt, BufReader};
use tokio::net::UnixStream;

const HERDR_SOCKET_ENV: &str = "HERDR_SOCKET_PATH";

fn default_socket_path() -> PathBuf {
    if let Ok(path) = env::var(HERDR_SOCKET_ENV) {
        if !path.trim().is_empty() {
            return PathBuf::from(path);
        }
    }
    if let Some(home) = dirs::home_dir() {
        return home.join(".local/share/herdr/herdr.sock");
    }
    PathBuf::from("herdr.sock")
}

fn validate_token(value: &str, field: &str) -> Result<()> {
    if !value.is_empty()
        && value
            .chars()
            .all(|c| c.is_ascii_alphanumeric() || matches!(c, '.' | '_' | '-'))
    {
        return Ok(());
    }
    anyhow::bail!("invalid herdr {} token", field)
}

fn validate_no_newline(value: &str, field: &str) -> Result<()> {
    if value.contains('\n') || value.contains('\r') {
        anyhow::bail!("herdr {} must not contain a newline", field);
    }
    Ok(())
}

#[derive(Debug, Serialize, Deserialize)]
pub struct PaneInfo {
    pub id: String,
    pub name: String,
    pub status: String,
    pub agent: Option<String>,
}

#[derive(Debug, Serialize, Deserialize)]
pub struct HerdrResponse {
    pub success: bool,
    pub data: Option<serde_json::Value>,
    pub error: Option<String>,
}

pub struct HerdrClient {
    socket_path: PathBuf,
}

impl HerdrClient {
    pub fn new() -> Self {
        HerdrClient {
            socket_path: default_socket_path(),
        }
    }

    pub fn with_socket_path(socket_path: PathBuf) -> Self {
        HerdrClient { socket_path }
    }

    pub async fn list_panes(&self) -> Result<Vec<PaneInfo>> {
        let response = self.send_command("pane list").await?;
        let panes: Vec<PaneInfo> =
            serde_json::from_value(response.data.unwrap_or(serde_json::Value::Null))
                .context("Failed to parse pane list")?;
        Ok(panes)
    }

    pub async fn create_pane(&self, name: &str, agent: &str) -> Result<PaneInfo> {
        validate_token(name, "pane name")?;
        validate_token(agent, "agent")?;
        let cmd = format!("pane create --name {} --agent {}", name, agent);
        let response = self.send_command(&cmd).await?;
        let pane: PaneInfo =
            serde_json::from_value(response.data.unwrap_or(serde_json::Value::Null))
                .context("Failed to parse created pane")?;
        Ok(pane)
    }

    pub async fn destroy_pane(&self, id: &str) -> Result<()> {
        validate_token(id, "pane id")?;
        let cmd = format!("pane destroy {}", id);
        self.send_command(&cmd).await?;
        Ok(())
    }

    pub async fn send_input(&self, pane_id: &str, input: &str) -> Result<()> {
        validate_token(pane_id, "pane id")?;
        validate_no_newline(input, "input")?;
        let cmd = format!("pane input {} {}", pane_id, input);
        self.send_command(&cmd).await?;
        Ok(())
    }

    pub async fn read_output(&self, pane_id: &str) -> Result<String> {
        validate_token(pane_id, "pane id")?;
        let cmd = format!("pane output {}", pane_id);
        let response = self.send_command(&cmd).await?;
        Ok(response
            .data
            .and_then(|v| v.as_str().map(String::from))
            .unwrap_or_default())
    }

    async fn send_command(&self, command: &str) -> Result<HerdrResponse> {
        let mut stream = UnixStream::connect(&self.socket_path)
            .await
            .context("Failed to connect to herdr socket")?;

        // Send command
        stream
            .write_all(format!("{}\n", command).as_bytes())
            .await?;

        // Read response
        let reader = BufReader::new(stream);
        let mut lines = reader.lines();

        if let Some(line) = lines.next_line().await? {
            let response: HerdrResponse =
                serde_json::from_str(&line).context("Failed to parse herdr response")?;
            Ok(response)
        } else {
            anyhow::bail!("No response from herdr")
        }
    }
}

impl Default for HerdrClient {
    fn default() -> Self {
        Self::new()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn token_validation_accepts_only_protocol_safe_tokens() {
        for value in ["pane-1", "agent.name", "ops_main"] {
            assert!(validate_token(value, "test").is_ok());
        }
        for value in ["", "two words", "semi;colon", "line\nfeed", "../traversal"] {
            assert!(validate_token(value, "test").is_err(), "{value}");
        }
    }

    #[test]
    fn newline_validation_rejects_command_injection() {
        assert!(validate_no_newline("plain input", "input").is_ok());
        assert!(validate_no_newline("line\npane list", "input").is_err());
        assert!(validate_no_newline("line\rpane list", "input").is_err());
    }

    #[tokio::test]
    async fn unsafe_values_fail_before_socket_connect() {
        let client = HerdrClient::with_socket_path(PathBuf::from("/definitely/missing/herdr.sock"));
        assert!(client.create_pane("bad name", "agent").await.is_err());
        assert!(client.destroy_pane("bad\nid").await.is_err());
        assert!(client.send_input("pane-1", "x\npane list").await.is_err());
        assert!(client.read_output("bad id").await.is_err());
    }
}
