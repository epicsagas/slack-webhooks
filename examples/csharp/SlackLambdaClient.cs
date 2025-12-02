using System;
using System.Collections.Generic;
using System.Text;
using System.Text.Json;
using System.Threading.Tasks;
using Amazon.Lambda;
using Amazon.Lambda.Model;

namespace SlackLambda
{
    /// <summary>
    /// Options for sending Slack messages
    /// </summary>
    public class MessageOptions
    {
        public string Text { get; set; }
        public string Channel { get; set; } = "alerts";
        public string Username { get; set; }
        public string IconEmoji { get; set; }
        public string Env { get; set; }
        public string App { get; set; }
        public string Level { get; set; }
        public Dictionary<string, string> Extra { get; set; }
    }

    /// <summary>
    /// Lambda response structure
    /// </summary>
    public class LambdaResponse
    {
        public int StatusCode { get; set; }
        public ResponseBody Body { get; set; }
    }

    public class ResponseBody
    {
        public string Message { get; set; }
        public string Error { get; set; }
    }

    /// <summary>
    /// Client for sending messages to Slack via AWS Lambda
    /// </summary>
    public class SlackLambdaClient : IDisposable
    {
        private readonly AmazonLambdaClient _lambdaClient;
        private readonly string _functionName;

        /// <summary>
        /// Initialize a new Slack Lambda client
        /// </summary>
        /// <param name="region">AWS region (default: ap-northeast-2)</param>
        /// <param name="functionName">Lambda function name (default: slack-webhook-notifier)</param>
        public SlackLambdaClient(string region = "ap-northeast-2", string functionName = "slack-webhook-notifier")
        {
            var config = new Amazon.Lambda.AmazonLambdaConfig
            {
                RegionEndpoint = Amazon.RegionEndpoint.GetBySystemName(region)
            };
            _lambdaClient = new AmazonLambdaClient(config);
            _functionName = functionName;
        }

        /// <summary>
        /// Send a message to Slack via Lambda function
        /// </summary>
        /// <param name="options">Message options</param>
        /// <returns>True if message sent successfully</returns>
        public async Task<bool> SendMessageAsync(MessageOptions options)
        {
            try
            {
                // Build payload
                var payload = BuildPayload(options);
                var payloadJson = JsonSerializer.Serialize(payload);

                // Create invoke request
                var request = new InvokeRequest
                {
                    FunctionName = _functionName,
                    InvocationType = InvocationType.RequestResponse,
                    Payload = payloadJson
                };

                // Invoke Lambda function
                var response = await _lambdaClient.InvokeAsync(request);

                // Parse response
                var responseJson = Encoding.UTF8.GetString(response.Payload.ToArray());
                var lambdaResponse = JsonSerializer.Deserialize<LambdaResponse>(responseJson, new JsonSerializerOptions
                {
                    PropertyNameCaseInsensitive = true
                });

                if (lambdaResponse.StatusCode == 200)
                {
                    Console.WriteLine($"✅ Message sent to #{options.Channel}");
                    return true;
                }
                else
                {
                    Console.Error.WriteLine($"❌ Error (status {lambdaResponse.StatusCode}): {lambdaResponse.Body?.Error}");
                    return false;
                }
            }
            catch (Exception ex)
            {
                Console.Error.WriteLine($"❌ Failed to invoke Lambda: {ex.Message}");
                return false;
            }
        }

        /// <summary>
        /// Send a simple text message
        /// </summary>
        /// <param name="text">Message text</param>
        /// <param name="channel">Target channel (default: alerts)</param>
        /// <returns>True if message sent successfully</returns>
        public async Task<bool> SendTextAsync(string text, string channel = "alerts")
        {
            return await SendMessageAsync(new MessageOptions
            {
                Text = text,
                Channel = channel
            });
        }

        /// <summary>
        /// Build JSON payload from message options
        /// </summary>
        private Dictionary<string, object> BuildPayload(MessageOptions options)
        {
            var payload = new Dictionary<string, object>
            {
                { "text", options.Text },
                { "channel", options.Channel }
            };

            if (!string.IsNullOrEmpty(options.Username))
                payload["username"] = options.Username;

            if (!string.IsNullOrEmpty(options.IconEmoji))
                payload["icon_emoji"] = options.IconEmoji;

            if (!string.IsNullOrEmpty(options.Env))
                payload["env"] = options.Env;

            if (!string.IsNullOrEmpty(options.App))
                payload["app"] = options.App;

            if (!string.IsNullOrEmpty(options.Level))
                payload["level"] = options.Level;

            if (options.Extra != null && options.Extra.Count > 0)
                payload["extra"] = options.Extra;

            return payload;
        }

        public void Dispose()
        {
            _lambdaClient?.Dispose();
        }
    }
}
