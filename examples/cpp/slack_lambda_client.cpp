#include "slack_lambda_client.h"
#include <aws/core/utils/json/JsonSerializer.h>
#include <aws/lambda/model/InvokeRequest.h>
#include <aws/core/utils/Outcome.h>
#include <aws/core/utils/memory/stl/AWSString.h>
#include <iostream>

using namespace Aws::Lambda;
using namespace Aws::Lambda::Model;
using namespace Aws::Utils::Json;

namespace SlackLambda {

SlackLambdaClient::SlackLambdaClient(
    const std::string& region,
    const std::string& functionName
) : functionName_(functionName) {
    Aws::Client::ClientConfiguration config;
    config.region = region;
    lambdaClient_ = std::make_unique<LambdaClient>(config);
}

SlackLambdaClient::~SlackLambdaClient() = default;

std::string SlackLambdaClient::buildPayload(const MessageOptions& options) const {
    JsonValue payload;
    payload.WithString("text", options.text);
    payload.WithString("channel", options.channel);

    if (!options.username.empty()) {
        payload.WithString("username", options.username);
    }
    if (!options.icon_emoji.empty()) {
        payload.WithString("icon_emoji", options.icon_emoji);
    }
    if (!options.env.empty()) {
        payload.WithString("env", options.env);
    }
    if (!options.app.empty()) {
        payload.WithString("app", options.app);
    }
    if (!options.level.empty()) {
        payload.WithString("level", options.level);
    }

    if (!options.extra.empty()) {
        JsonValue extraObj;
        for (const auto& [key, value] : options.extra) {
            extraObj.WithString(key, value);
        }
        payload.WithObject("extra", extraObj);
    }

    return payload.View().WriteCompact();
}

bool SlackLambdaClient::sendMessage(const MessageOptions& options) {
    try {
        // Build payload
        std::string payloadStr = buildPayload(options);

        // Create invoke request
        InvokeRequest request;
        request.SetFunctionName(functionName_);
        request.SetInvocationType(InvocationType::RequestResponse);

        // Set payload
        std::shared_ptr<Aws::IOStream> payload = std::make_shared<Aws::StringStream>();
        *payload << payloadStr;
        request.SetBody(payload);

        // Invoke Lambda function
        auto outcome = lambdaClient_->Invoke(request);

        if (!outcome.IsSuccess()) {
            std::cerr << "❌ Failed to invoke Lambda: "
                      << outcome.GetError().GetMessage() << std::endl;
            return false;
        }

        // Parse response
        const auto& result = outcome.GetResult();
        auto& responseStream = result.GetPayload();
        Aws::String responseStr;
        responseStream >> responseStr;

        JsonValue response(responseStr);
        auto view = response.View();

        int statusCode = view.GetInteger("statusCode");
        if (statusCode == 200) {
            std::cout << "✅ Message sent to #" << options.channel << std::endl;
            return true;
        } else {
            auto bodyView = view.GetObject("body");
            std::string error = bodyView.GetString("error");
            std::cerr << "❌ Error (status " << statusCode << "): "
                      << error << std::endl;
            return false;
        }

    } catch (const std::exception& e) {
        std::cerr << "❌ Exception: " << e.what() << std::endl;
        return false;
    }
}

bool SlackLambdaClient::sendText(const std::string& text, const std::string& channel) {
    MessageOptions options;
    options.text = text;
    options.channel = channel;
    return sendMessage(options);
}

} // namespace SlackLambda

// Example usage
int main() {
    // Initialize AWS SDK
    Aws::SDKOptions options;
    Aws::InitAPI(options);

    {
        SlackLambda::SlackLambdaClient client;

        // Simple message
        client.sendText("Deployment completed successfully", "deployments");

        // Message with metadata
        SlackLambda::MessageOptions msg;
        msg.text = "Database connection pool exhausted";
        msg.channel = "alerts";
        msg.env = "production";
        msg.app = "user-service";
        msg.level = "error";
        msg.extra = {
            {"region", "ap-northeast-2"},
            {"instance_id", "i-0123456789"}
        };
        client.sendMessage(msg);

        // Custom bot appearance
        SlackLambda::MessageOptions deployMsg;
        deployMsg.text = "Build #123 passed";
        deployMsg.channel = "deployments";
        deployMsg.username = "CI/CD Bot";
        deployMsg.icon_emoji = ":rocket:";
        client.sendMessage(deployMsg);
    }

    // Shutdown AWS SDK
    Aws::ShutdownAPI(options);

    return 0;
}
