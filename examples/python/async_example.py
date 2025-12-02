import asyncio
import aioboto3
import json

async def send_slack_message_async(text, channel='alerts', **kwargs):
    """Async version of send_slack_message"""
    async with aioboto3.Session().client('lambda', region_name='ap-northeast-2') as lambda_client:
        payload = {'text': text, 'channel': channel, **kwargs}

        response = await lambda_client.invoke(
            FunctionName='slack-webhook-notifier',
            InvocationType='RequestResponse',
            Payload=json.dumps(payload)
        )

        result = json.loads(await response['Payload'].read())
        return result

# Usage
async def main():
    await send_slack_message_async(
        text="Async message",
        channel="alerts"
    )

if __name__ == '__main__':
    asyncio.run(main())
