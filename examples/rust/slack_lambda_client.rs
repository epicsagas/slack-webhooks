use aws_config::BehaviorVersion;
use aws_sdk_lambda::{Client as LambdaClient, types::Blob};
use serde::{Deserialize, Serialize};
use serde_json::json;
use std::collections::HashMap;

#[derive(Debug, Serialize, Deserialize)]
pub struct SlackMessage {
    pub text: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub channel: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub username: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub icon_emoji: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub env: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub app: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub level: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub extra: Option<HashMap<String, String>>,
}

#[derive(Debug, Deserialize)]
struct LambdaResponse {
    #[serde(rename = "statusCode")]
    status_code: u16,
    body: ResponseBody,
}

#[derive(Debug, Deserialize)]
#[serde(untagged)]
enum ResponseBody {
    Success { message: String, details: serde_json::Value },
    Error { error: String },
}

pub struct SlackLambdaClient {
    lambda_client: LambdaClient,
    function_name: String,
}

impl SlackLambdaClient {
    /// Create a new Slack Lambda client
    pub async fn new() -> Result<Self, Box<dyn std::error::Error>> {
        let config = aws_config::load_defaults(BehaviorVersion::latest()).await;
        let lambda_client = LambdaClient::new(&config);

        Ok(Self {
            lambda_client,
            function_name: "slack-webhook-notifier".to_string(),
        })
    }

    /// Send a message to Slack via Lambda function
    pub async fn send_message(&self, message: SlackMessage) -> Result<(), Box<dyn std::error::Error>> {
        // Serialize payload
        let payload = serde_json::to_string(&message)?;

        // Invoke Lambda function
        let response = self
            .lambda_client
            .invoke()
            .function_name(&self.function_name)
            .payload(Blob::new(payload.as_bytes()))
            .send()
            .await?;

        // Parse response
        let payload_bytes = response.payload().unwrap().as_ref();
        let lambda_response: LambdaResponse = serde_json::from_slice(payload_bytes)?;

        // Check status code
        if lambda_response.status_code == 200 {
            let channel = message.channel.as_deref().unwrap_or("alerts");
            println!("✅ Message sent to #{}", channel);
            Ok(())
        } else {
            match lambda_response.body {
                ResponseBody::Error { error } => {
                    eprintln!("❌ Error: {}", error);
                    Err(format!("Lambda returned error (status {}): {}", lambda_response.status_code, error).into())
                }
                _ => Err(format!("Unexpected error (status {})", lambda_response.status_code).into()),
            }
        }
    }
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Create client
    let client = SlackLambdaClient::new().await?;

    // Simple message
    client.send_message(SlackMessage {
        text: "Deployment completed successfully".to_string(),
        channel: Some("deployments".to_string()),
        username: None,
        icon_emoji: None,
        env: None,
        app: None,
        level: None,
        extra: None,
    }).await?;

    // Message with metadata
    let mut extra = HashMap::new();
    extra.insert("region".to_string(), "ap-northeast-2".to_string());
    extra.insert("instance_id".to_string(), "i-0123456789".to_string());

    client.send_message(SlackMessage {
        text: "Database connection pool exhausted".to_string(),
        channel: Some("alerts".to_string()),
        username: None,
        icon_emoji: None,
        env: Some("production".to_string()),
        app: Some("user-service".to_string()),
        level: Some("error".to_string()),
        extra: Some(extra),
    }).await?;

    // Custom bot appearance
    client.send_message(SlackMessage {
        text: "Build #123 passed".to_string(),
        channel: Some("deployments".to_string()),
        username: Some("CI/CD Bot".to_string()),
        icon_emoji: Some(":rocket:".to_string()),
        env: None,
        app: None,
        level: None,
        extra: None,
    }).await?;

    Ok(())
}
