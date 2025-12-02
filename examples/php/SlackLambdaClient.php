<?php

require 'vendor/autoload.php';

use Aws\Lambda\LambdaClient;
use Aws\Exception\AwsException;

class SlackLambdaClient
{
    private $lambdaClient;
    private $functionName;

    /**
     * Create a new Slack Lambda client
     *
     * @param string $region AWS region
     */
    public function __construct($region = 'ap-northeast-2')
    {
        $this->lambdaClient = new LambdaClient([
            'region' => $region,
            'version' => 'latest'
        ]);
        $this->functionName = 'slack-webhook-notifier';
    }

    /**
     * Send a message to Slack via Lambda function
     *
     * @param string $text Message text
     * @param string $channel Target channel
     * @param array $options Additional parameters
     * @return array Lambda response
     * @throws Exception if invocation fails
     */
    public function sendMessage($text, $channel = 'alerts', $options = [])
    {
        // Build payload
        $payload = array_merge([
            'text' => $text,
            'channel' => $channel
        ], $options);

        try {
            // Invoke Lambda function
            $result = $this->lambdaClient->invoke([
                'FunctionName' => $this->functionName,
                'InvocationType' => 'RequestResponse',
                'Payload' => json_encode($payload)
            ]);

            // Parse response
            $response = json_decode($result->get('Payload'), true);

            // Check status code
            if (isset($response['statusCode']) && $response['statusCode'] === 200) {
                echo "✅ Message sent to #{$channel}\n";
                return $response;
            } else {
                $error = $response['body']['error'] ?? 'Unknown error';
                $statusCode = $response['statusCode'] ?? 'unknown';
                throw new Exception("Lambda returned error (status {$statusCode}): {$error}");
            }

        } catch (AwsException $e) {
            echo "❌ Failed to invoke Lambda: " . $e->getMessage() . "\n";
            throw $e;
        }
    }

    /**
     * Send a message with Block Kit blocks
     *
     * @param array $blocks Slack Block Kit blocks
     * @param string $channel Target channel
     * @param array $options Additional parameters
     * @return array Lambda response
     */
    public function sendBlockMessage($blocks, $channel = 'alerts', $options = [])
    {
        $payload = array_merge([
            'blocks' => $blocks,
            'channel' => $channel
        ], $options);

        return $this->sendMessage('', $channel, $payload);
    }
}

// Example usage
try {
    $client = new SlackLambdaClient();

    // Simple message
    $client->sendMessage(
        'Deployment completed successfully',
        'deployments'
    );

    // Message with metadata
    $client->sendMessage(
        'Database connection pool exhausted',
        'alerts',
        [
            'env' => 'production',
            'app' => 'user-service',
            'level' => 'error',
            'extra' => [
                'region' => 'ap-northeast-2',
                'instance_id' => 'i-0123456789'
            ]
        ]
    );

    // Custom bot appearance
    $client->sendMessage(
        'Build #123 passed',
        'deployments',
        [
            'username' => 'CI/CD Bot',
            'icon_emoji' => ':rocket:'
        ]
    );

} catch (Exception $e) {
    echo "Error: " . $e->getMessage() . "\n";
}
?>
