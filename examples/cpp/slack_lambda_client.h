#ifndef SLACK_LAMBDA_CLIENT_H
#define SLACK_LAMBDA_CLIENT_H

#include <string>
#include <map>
#include <memory>
#include <aws/core/Aws.h>
#include <aws/lambda/LambdaClient.h>

namespace SlackLambda {

/**
 * @brief Options for sending Slack messages
 */
struct MessageOptions {
    std::string text;
    std::string channel = "alerts";
    std::string username;
    std::string icon_emoji;
    std::string env;
    std::string app;
    std::string level;
    std::map<std::string, std::string> extra;
};

/**
 * @brief Client for sending messages to Slack via AWS Lambda
 */
class SlackLambdaClient {
public:
    /**
     * @brief Construct a new Slack Lambda Client
     * @param region AWS region (default: ap-northeast-2)
     * @param functionName Lambda function name (default: slack-webhook-notifier)
     */
    explicit SlackLambdaClient(
        const std::string& region = "ap-northeast-2",
        const std::string& functionName = "slack-webhook-notifier"
    );

    /**
     * @brief Destroy the Slack Lambda Client
     */
    ~SlackLambdaClient();

    /**
     * @brief Send a message to Slack
     * @param options Message options
     * @return true if message sent successfully
     * @return false if message failed to send
     */
    bool sendMessage(const MessageOptions& options);

    /**
     * @brief Send a simple text message
     * @param text Message text
     * @param channel Target channel (default: alerts)
     * @return true if message sent successfully
     * @return false if message failed to send
     */
    bool sendText(const std::string& text, const std::string& channel = "alerts");

private:
    std::unique_ptr<Aws::Lambda::LambdaClient> lambdaClient_;
    std::string functionName_;

    /**
     * @brief Build JSON payload from message options
     * @param options Message options
     * @return JSON string
     */
    std::string buildPayload(const MessageOptions& options) const;
};

} // namespace SlackLambda

#endif // SLACK_LAMBDA_CLIENT_H
