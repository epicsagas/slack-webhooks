import boto3
import json

# Initialize Lambda client
lambda_client = boto3.client('lambda', region_name='ap-northeast-2')

def send_slack_message(text, channel='alerts', **kwargs):
    """
    Send a message to Slack via Lambda function

    Args:
        text (str): Message text
        channel (str): Target channel (default: 'alerts')
        **kwargs: Additional parameters (env, app, level, etc.)

    Returns:
        dict: Lambda response
    """
    payload = {
        'text': text,
        'channel': channel,
        **kwargs
    }

    try:
        response = lambda_client.invoke(
            FunctionName='slack-webhook-notifier',
            InvocationType='RequestResponse',
            Payload=json.dumps(payload)
        )

        result = json.loads(response['Payload'].read())

        if result.get('statusCode') == 200:
            print(f"✅ Message sent to #{channel}")
            return result
        else:
            print(f"❌ Error: {result.get('body', {}).get('error')}")
            return result

    except Exception as e:
        print(f"❌ Failed to invoke Lambda: {e}")
        raise

# Example usage
if __name__ == '__main__':
    # Simple message
    send_slack_message(
        text="Deployment completed successfully",
        channel="deployments"
    )

    # Message with metadata
    send_slack_message(
        text="Database connection pool exhausted",
        channel="alerts",
        env="production",
        app="user-service",
        level="error",
        extra={
            "region": "ap-northeast-2",
            "instance_id": "i-0123456789"
        }
    )

    # Custom bot appearance
    send_slack_message(
        text="Build #123 passed",
        channel="deployments",
        username="CI/CD Bot",
        icon_emoji=":rocket:"
    )
