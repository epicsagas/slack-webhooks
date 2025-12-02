using System;
using System.Collections.Generic;
using System.Threading.Tasks;

namespace SlackLambda
{
    class Program
    {
        static async Task Main(string[] args)
        {
            using var client = new SlackLambdaClient();

            // Simple message
            await client.SendTextAsync("Deployment completed successfully", "deployments");

            // Message with metadata
            await client.SendMessageAsync(new MessageOptions
            {
                Text = "Database connection pool exhausted",
                Channel = "alerts",
                Env = "production",
                App = "user-service",
                Level = "error",
                Extra = new Dictionary<string, string>
                {
                    { "region", "ap-northeast-2" },
                    { "instance_id", "i-0123456789" }
                }
            });

            // Custom bot appearance
            await client.SendMessageAsync(new MessageOptions
            {
                Text = "Build #123 passed",
                Channel = "deployments",
                Username = "CI/CD Bot",
                IconEmoji = ":rocket:"
            });

            Console.WriteLine("All messages sent!");
        }
    }
}
