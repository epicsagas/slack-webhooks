import com.amazonaws.services.lambda.AWSLambda;
import com.amazonaws.services.lambda.AWSLambdaClientBuilder;
import com.amazonaws.services.lambda.model.InvokeRequest;
import com.amazonaws.services.lambda.model.InvokeResult;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;

import java.nio.charset.StandardCharsets;
import java.util.HashMap;
import java.util.Map;

public class SlackLambdaClient {
    private final AWSLambda lambdaClient;
    private final ObjectMapper objectMapper;
    private static final String FUNCTION_NAME = "slack-webhook-notifier";

    public SlackLambdaClient() {
        this.lambdaClient = AWSLambdaClientBuilder.standard()
                .withRegion("ap-northeast-2")
                .build();
        this.objectMapper = new ObjectMapper();
    }

    /**
     * Send a message to Slack via Lambda function
     *
     * @param text    Message text
     * @param channel Target channel
     * @param options Additional parameters
     * @throws Exception if invocation fails
     */
    public void sendMessage(String text, String channel, Map<String, Object> options)
            throws Exception {
        // Build payload
        ObjectNode payload = objectMapper.createObjectNode();
        payload.put("text", text);
        payload.put("channel", channel != null ? channel : "alerts");

        if (options != null) {
            options.forEach((key, value) -> {
                if (value instanceof String) {
                    payload.put(key, (String) value);
                } else if (value instanceof Map) {
                    payload.set(key, objectMapper.valueToTree(value));
                }
            });
        }

        // Invoke Lambda
        InvokeRequest invokeRequest = new InvokeRequest()
                .withFunctionName(FUNCTION_NAME)
                .withPayload(objectMapper.writeValueAsString(payload));

        InvokeResult result = lambdaClient.invoke(invokeRequest);

        // Parse response
        String responseStr = new String(result.getPayload().array(), StandardCharsets.UTF_8);
        Map<String, Object> response = objectMapper.readValue(responseStr, Map.class);

        Integer statusCode = (Integer) response.get("statusCode");
        if (statusCode == null || statusCode != 200) {
            Map<String, Object> body = (Map<String, Object>) response.get("body");
            String error = body != null ? (String) body.get("error") : "Unknown error";
            throw new Exception("Lambda returned error (status " + statusCode + "): " + error);
        }

        System.out.println("✅ Message sent to #" + channel);
    }

    public static void main(String[] args) {
        SlackLambdaClient client = new SlackLambdaClient();

        try {
            // Simple message
            client.sendMessage(
                "Deployment completed successfully",
                "deployments",
                null
            );

            // Message with metadata
            Map<String, Object> options = new HashMap<>();
            options.put("env", "production");
            options.put("app", "user-service");
            options.put("level", "error");

            Map<String, String> extra = new HashMap<>();
            extra.put("region", "ap-northeast-2");
            extra.put("instance_id", "i-0123456789");
            options.put("extra", extra);

            client.sendMessage(
                "Database connection pool exhausted",
                "alerts",
                options
            );

        } catch (Exception e) {
            System.err.println("❌ Error: " + e.getMessage());
        }
    }
}
