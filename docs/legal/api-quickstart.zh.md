# YuYiAPI 接入指南

## 注册并准备额度

[注册账户](/register)并按页面提示验证邮箱。登录后，根据站点提供的计费方式去[充值或购买订阅](/purchase)，或使用[兑换码](/redeem)。

## 创建 API 密钥

在 [API 密钥](/keys)中创建密钥并选择支持所需模型的分组。通过[模型与价格](/pricing)查看已公开的模型及分组价格。创建后点击「使用密钥」，查看该分组适用的 API 地址和客户端配置。

## 发送第一条请求

下面的示例适用于 OpenAI 兼容分组。将地址换成密钥页面显示的地址，将模型换成该分组支持的模型。在你信任的终端中配置 `YUYIAPI_KEY` 环境变量。

~~~bash
curl 'https://你的网关地址/v1/chat/completions' \
  -H "Authorization: Bearer ${YUYIAPI_KEY}" \
  -H 'Content-Type: application/json' \
  -d '{"model":"替换为分组支持的模型","messages":[{"role":"user","content":"你好"}]}'
~~~

其他协议请使用「使用密钥」中为该分组展示的配置。

## 核对用量

请求成功后，在[用量记录](/usage)核对模型、请求时间、Token 数量和实际费用。如果调用失败，检查密钥是否启用、模型是否属于该分组，以及余额或订阅是否可用。
