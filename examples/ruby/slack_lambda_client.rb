require 'aws-sdk-lambda'
require 'json'

class SlackLambdaClient
  # Initialize Slack Lambda client
  #
  # @param region [String] AWS region
  def initialize(region: 'ap-northeast-2')
    @lambda_client = Aws::Lambda::Client.new(region: region)
    @function_name = 'slack-webhook-notifier'
  end

  # Send a message to Slack via Lambda function
  #
  # @param text [String] Message text
  # @param channel [String] Target channel
  # @param options [Hash] Additional parameters
  # @return [Hash] Lambda response
  # @raise [StandardError] if invocation fails
  def send_message(text, channel: 'alerts', **options)
    # Build payload
    payload = {
      text: text,
      channel: channel
    }.merge(options)

    begin
      # Invoke Lambda function
      response = @lambda_client.invoke(
        function_name: @function_name,
        invocation_type: 'RequestResponse',
        payload: JSON.generate(payload)
      )

      # Parse response
      result = JSON.parse(response.payload.string)

      # Check status code
      if result['statusCode'] == 200
        puts "✅ Message sent to ##{channel}"
        result
      else
        error = result.dig('body', 'error') || 'Unknown error'
        status_code = result['statusCode'] || 'unknown'
        raise "Lambda returned error (status #{status_code}): #{error}"
      end

    rescue Aws::Lambda::Errors::ServiceError => e
      puts "❌ Failed to invoke Lambda: #{e.message}"
      raise e
    end
  end

  # Send a message with Block Kit blocks
  #
  # @param blocks [Array] Slack Block Kit blocks
  # @param channel [String] Target channel
  # @param options [Hash] Additional parameters
  # @return [Hash] Lambda response
  def send_block_message(blocks, channel: 'alerts', **options)
    payload = {
      blocks: blocks,
      channel: channel
    }.merge(options)

    send_message('', channel: channel, **payload)
  end

  # Send an alert message
  #
  # @param text [String] Alert message
  # @param level [Symbol] Alert level (:error, :warning, :info)
  # @param options [Hash] Additional options
  # @return [Hash] Lambda response
  def send_alert(text, level: :error, **options)
    colors = {
      error: '#FF0000',
      warning: '#FFA500',
      info: '#0000FF'
    }

    send_message(
      text,
      channel: 'alerts',
      level: level.to_s,
      color: colors[level],
      **options
    )
  end
end

# Example usage
if __FILE__ == $0
  begin
    client = SlackLambdaClient.new

    # Simple message
    client.send_message(
      'Deployment completed successfully',
      channel: 'deployments'
    )

    # Message with metadata
    client.send_message(
      'Database connection pool exhausted',
      channel: 'alerts',
      env: 'production',
      app: 'user-service',
      level: 'error',
      extra: {
        region: 'ap-northeast-2',
        instance_id: 'i-0123456789'
      }
    )

    # Alert message
    client.send_alert(
      'High CPU usage detected',
      level: :warning,
      env: 'production',
      app: 'api-gateway',
      extra: { cpu_usage: '85%' }
    )

    # Custom bot appearance
    client.send_message(
      'Build #123 passed',
      channel: 'deployments',
      username: 'CI/CD Bot',
      icon_emoji: ':rocket:'
    )

  rescue StandardError => e
    puts "Error: #{e.message}"
  end
end
