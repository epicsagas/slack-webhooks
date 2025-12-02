# Integration Examples

Complete integration examples for using the Slack Webhook Lambda function from various programming languages.

## 📁 Directory Structure

```
examples/
├── python/
│   ├── slack_lambda_client.py    # Sync client with boto3
│   ├── async_example.py          # Async client with aioboto3
│   └── requirements.txt
├── nodejs/
│   ├── slack-lambda-client.js    # AWS SDK v3 client
│   └── package.json
├── typescript/
│   ├── slack-lambda-client.ts    # Type-safe client
│   ├── package.json
│   └── tsconfig.json
├── go/
│   └── slack_lambda_client.go    # AWS SDK for Go v2
├── java/
│   └── SlackLambdaClient.java    # AWS SDK for Java
├── rust/
│   ├── slack_lambda_client.rs    # AWS SDK for Rust
│   └── Cargo.toml
├── cpp/
│   ├── slack_lambda_client.h     # Header file
│   ├── slack_lambda_client.cpp   # AWS SDK for C++
│   └── CMakeLists.txt
├── csharp/
│   ├── SlackLambdaClient.cs      # AWS SDK for .NET
│   ├── Program.cs
│   └── SlackLambdaClient.csproj
├── php/
│   ├── SlackLambdaClient.php     # AWS SDK for PHP
│   └── composer.json
├── ruby/
│   ├── slack_lambda_client.rb    # AWS SDK for Ruby
│   └── Gemfile
└── shell/
    └── send_slack_message.sh     # Bash script with AWS CLI
```

## 🚀 Quick Start

### Python

```bash
cd python
pip install -r requirements.txt
python slack_lambda_client.py

# For async version
python async_example.py
```

### Node.js

```bash
cd nodejs
npm install
node slack-lambda-client.js
```

### TypeScript

```bash
cd typescript
npm install
npm run build
npm start
```

### Go

```bash
cd go
go mod init slack-lambda-example
go mod tidy
go run slack_lambda_client.go
```

### Java

```bash
cd java
# Add dependencies to your pom.xml or build.gradle
javac SlackLambdaClient.java
java SlackLambdaClient
```

### Rust

```bash
cd rust
cargo build
cargo run
```

### PHP

```bash
cd php
composer install
php SlackLambdaClient.php
```

### C++

```bash
cd cpp
mkdir build && cd build
cmake ..
make
./slack-lambda-client
```

### C#

```bash
cd csharp
dotnet restore
dotnet run
```

### Ruby

```bash
cd ruby
bundle install
ruby slack_lambda_client.rb
```

### Shell

```bash
cd shell
chmod +x send_slack_message.sh
./send_slack_message.sh
```

## 📋 Prerequisites

All examples require:
1. **AWS Credentials** configured (via `~/.aws/credentials` or environment variables)
2. **Lambda Function** deployed with name: `slack-webhook-notifier`
3. **IAM Permissions** to invoke the Lambda function

## 🔧 Configuration

Each example uses the following defaults:
- **Function Name**: `slack-webhook-notifier`
- **AWS Region**: `ap-northeast-2`
- **Default Channel**: `alerts`

To customize these values, modify the constants in each example file.

## 📖 Usage Examples

### Simple Message

```python
# Python
send_slack_message("Hello from Lambda!", "general")
```

```javascript
// Node.js / TypeScript
await sendSlackMessage("Hello from Lambda!", "general");
```

### Message with Metadata

```python
# Python
send_slack_message(
    text="Production error occurred",
    channel="alerts",
    env="production",
    app="api-gateway",
    level="error",
    extra={"instance_id": "i-0123456789"}
)
```

### Custom Bot Appearance

```javascript
// Node.js / TypeScript
await sendSlackMessage(
  "Deployment successful",
  "deployments",
  {
    username: "Deploy Bot",
    icon_emoji: ":rocket:"
  }
);
```

```cpp
// C++
SlackLambda::MessageOptions msg;
msg.text = "Build #123 passed";
msg.channel = "deployments";
msg.username = "CI/CD Bot";
msg.icon_emoji = ":rocket:";
client.sendMessage(msg);
```

```csharp
// C#
await client.SendMessageAsync(new MessageOptions
{
    Text = "Build #123 passed",
    Channel = "deployments",
    Username = "CI/CD Bot",
    IconEmoji = ":rocket:"
});
```

## 🔍 Testing

Test your integration with the provided event examples:

```bash
# From project root
aws lambda invoke \
  --function-name slack-webhook-notifier \
  --cli-binary-format raw-in-base64-out \
  --payload file://events/deployment-success.json \
  response.json
```

## 📚 Additional Resources

- [Main README](../README.md) - Project overview and deployment guide
- [Integration Guide](../INTEGRATION.md) - Complete API documentation
- [Event Examples](../events/) - Sample Lambda payloads

## 🤝 Contributing

Found an issue or want to add an example for another language? Contributions welcome!

## 📄 License

MIT License - see [LICENSE](../LICENSE) for details.
