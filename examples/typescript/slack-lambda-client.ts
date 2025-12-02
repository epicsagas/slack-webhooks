import { LambdaClient, InvokeCommand, InvokeCommandInput } from '@aws-sdk/client-lambda';

interface SlackMessageOptions {
  text: string;
  channel?: string;
  username?: string;
  icon_emoji?: string;
  env?: string;
  app?: string;
  service?: string;
  level?: string;
  color?: string;
  extra?: Record<string, unknown>;
  blocks?: unknown[];
  attachments?: unknown[];
}

interface LambdaResponse {
  statusCode: number;
  body: {
    message?: string;
    error?: string;
    details?: unknown;
  };
  headers: {
    'Content-Type': string;
  };
}

export class SlackLambdaClient {
  private lambdaClient: LambdaClient;
  private functionName: string;

  constructor(region: string = 'ap-northeast-2') {
    this.lambdaClient = new LambdaClient({ region });
    this.functionName = 'slack-webhook-notifier';
  }

  /**
   * Send a message to Slack via Lambda function
   * @param options - Message options
   * @returns Lambda response
   * @throws Error if invocation fails
   */
  async sendMessage(options: SlackMessageOptions): Promise<LambdaResponse> {
    const { channel = 'alerts', ...rest } = options;
    const payload = { channel, ...rest };

    const command: InvokeCommandInput = {
      FunctionName: this.functionName,
      InvocationType: 'RequestResponse',
      Payload: new TextEncoder().encode(JSON.stringify(payload))
    };

    try {
      const response = await this.lambdaClient.send(new InvokeCommand(command));

      if (!response.Payload) {
        throw new Error('No payload returned from Lambda');
      }

      const result: LambdaResponse = JSON.parse(
        new TextDecoder().decode(response.Payload)
      );

      if (result.statusCode === 200) {
        console.log(`✅ Message sent to #${channel}`);
        return result;
      } else {
        const error = result.body?.error || 'Unknown error';
        throw new Error(`Lambda returned error (status ${result.statusCode}): ${error}`);
      }
    } catch (error) {
      console.error(`❌ Failed to invoke Lambda: ${error instanceof Error ? error.message : 'Unknown error'}`);
      throw error;
    }
  }

  /**
   * Send a simple text message
   * @param text - Message text
   * @param channel - Target channel
   * @returns Lambda response
   */
  async sendText(text: string, channel: string = 'alerts'): Promise<LambdaResponse> {
    return this.sendMessage({ text, channel });
  }

  /**
   * Send an alert message
   * @param text - Alert message
   * @param level - Alert level (error, warning, info)
   * @param options - Additional options
   * @returns Lambda response
   */
  async sendAlert(
    text: string,
    level: 'error' | 'warning' | 'info',
    options: Partial<SlackMessageOptions> = {}
  ): Promise<LambdaResponse> {
    const colors: Record<string, string> = {
      error: '#FF0000',
      warning: '#FFA500',
      info: '#0000FF'
    };

    return this.sendMessage({
      text,
      level,
      color: colors[level],
      channel: 'alerts',
      ...options
    });
  }
}

// Example usage
async function main() {
  const client = new SlackLambdaClient();

  try {
    // Simple message
    await client.sendText('Deployment completed successfully', 'deployments');

    // Message with metadata
    await client.sendMessage({
      text: 'Database connection pool exhausted',
      channel: 'alerts',
      env: 'production',
      app: 'user-service',
      level: 'error',
      extra: {
        region: 'ap-northeast-2',
        instance_id: 'i-0123456789'
      }
    });

    // Alert message
    await client.sendAlert(
      'High CPU usage detected',
      'warning',
      {
        env: 'production',
        app: 'api-gateway',
        extra: { cpu_usage: '85%' }
      }
    );

    // Custom bot appearance
    await client.sendMessage({
      text: 'Build #123 passed',
      channel: 'deployments',
      username: 'CI/CD Bot',
      icon_emoji: ':rocket:'
    });

  } catch (error) {
    console.error('Error:', error);
  }
}

// Export for use as module
export default SlackLambdaClient;

// Run if executed directly
if (require.main === module) {
  main().catch(console.error);
}
