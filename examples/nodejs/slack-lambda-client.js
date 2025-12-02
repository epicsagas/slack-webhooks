const { LambdaClient, InvokeCommand } = require('@aws-sdk/client-lambda');

// Initialize Lambda client
const lambdaClient = new LambdaClient({ region: 'ap-northeast-2' });

/**
 * Send a message to Slack via Lambda function
 * @param {string} text - Message text
 * @param {string} channel - Target channel (default: 'alerts')
 * @param {Object} options - Additional parameters
 * @returns {Promise<Object>} Lambda response
 */
async function sendSlackMessage(text, channel = 'alerts', options = {}) {
  const payload = {
    text,
    channel,
    ...options
  };

  const command = new InvokeCommand({
    FunctionName: 'slack-webhook-notifier',
    InvocationType: 'RequestResponse',
    Payload: JSON.stringify(payload)
  });

  try {
    const response = await lambdaClient.send(command);
    const result = JSON.parse(new TextDecoder().decode(response.Payload));

    if (result.statusCode === 200) {
      console.log(`✅ Message sent to #${channel}`);
      return result;
    } else {
      console.error(`❌ Error: ${result.body?.error}`);
      throw new Error(result.body?.error || 'Unknown error');
    }
  } catch (error) {
    console.error(`❌ Failed to invoke Lambda: ${error.message}`);
    throw error;
  }
}

// Example usage
async function main() {
  // Simple message
  await sendSlackMessage(
    'Deployment completed successfully',
    'deployments'
  );

  // Message with metadata
  await sendSlackMessage(
    'Database connection pool exhausted',
    'alerts',
    {
      env: 'production',
      app: 'user-service',
      level: 'error',
      extra: {
        region: 'ap-northeast-2',
        instance_id: 'i-0123456789'
      }
    }
  );

  // Custom bot appearance
  await sendSlackMessage(
    'Build #123 passed',
    'deployments',
    {
      username: 'CI/CD Bot',
      icon_emoji: ':rocket:'
    }
  );
}

// Export for use as module
module.exports = { sendSlackMessage };

// Run if executed directly
if (require.main === module) {
  main().catch(console.error);
}
