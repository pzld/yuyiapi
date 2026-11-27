# YuYiAPI API quickstart

## Register and fund your account

[Create an account](/register) and follow the email verification instructions. After signing in, [add funds or buy a subscription](/purchase) if available, or [redeem a code](/redeem).

## Create an API key

Create a key under [API Keys](/keys) and select a group that supports your model. See [Models and pricing](/pricing) for published models and group prices. Select **Use Key** to find the API URL and client configuration for your group.

## Send your first request

This example is for an OpenAI-compatible group. Use the API URL shown for your key and a model supported by your group. Set the `YUYIAPI_KEY` environment variable in a trusted terminal.

~~~bash
curl 'https://your-gateway-host/v1/chat/completions' \
  -H "Authorization: Bearer ${YUYIAPI_KEY}" \
  -H 'Content-Type: application/json' \
  -d '{"model":"your-group-model","messages":[{"role":"user","content":"Hello"}]}'
~~~

For other protocols, follow the configuration shown in **Use Key**.

## Check usage

After a successful request, open [Usage](/usage) to check the model, request time, token count, and actual cost. If the request fails, check whether the key is active, the model belongs to its group, and your balance or subscription is available.
