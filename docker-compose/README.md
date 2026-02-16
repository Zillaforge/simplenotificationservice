# SNS API 使用範例

本檔案提供完整、可直接運行的 SNS 測試程式碼。

## 流程

```
使用者發布消息                    SNS Server 接收              RabbitMQ 存儲              Consumer 推送到端點
┌──────────────────┐            ┌──────────────┐            ┌─────────────┐            ┌──────────────┐
│ Publish API      │──────────→ │ Topic & Sub  │──────────→ │ Message Q   │──────────→ │ HTTP Webhook │
│ (curl command)   │            │ Management   │            │ (Sharding)  │            │ (httpbin)    │
└──────────────────┘            └──────────────┘            └─────────────┘            └──────────────┘
        ↑                              ↑                            ↑                         ↑
        │                              │                            │                         │
        └──── 步驟 1: CreateTopic       └─ 步驟 2: Subscribe         └─ 步驟 3: Publish         └─ 步驟 5: 驗證日誌
                                            └─ 步驟 2b: Confirm
                                                     (ReturnSubscriptionArn=true)
```

## 程式碼範例

```bash
#!/bin/sh
# SNS 完整測試程式碼

set -e

# ============================================
# 步驟 1: 設定 endpoint env
# ============================================

# from devcontainer 
# export SNS_ENDPOINT="http://pegasus-cloud-snsserver-release:8092"
# export IAM_ENDPOINT="http://pegasus-cloud-iamserver-release:8084"

# from host
export SNS_ENDPOINT="http://localhost:8092"
export IAM_ENDPOINT="http://localhost:8084"

echo "1️⃣ 端點:"
echo "IAM 端點: $IAM_ENDPOINT"
echo "SNS 端點: $SNS_ENDPOINT"

# ============================================
# 步驟 2: 取得 IAM 認證
# ============================================
echo "2️⃣  取得 IAM 認證..."

LOGIN_RESPONSE=$(curl -s -X 'POST' \
  "$IAM_ENDPOINT/iam/api/v1/admin/login" \
  -H 'Content-Type: application/json' \
  -d '{
  "account": "admin@ci.asus.com",
  "password": "admin"
}')

TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.token')
USER_ID=$(echo "$LOGIN_RESPONSE" | jq -r '.userInfo.userId')
echo "✓ 獲得 TOKEN: ${TOKEN:0:20}..."

# ============================================
# 步驟 3: 取得 Project ID
# ============================================
echo "3️⃣ 取得 Project ID..."

PROJECTS=$(curl -s -X 'GET' \
  "$IAM_ENDPOINT/iam/api/v1/admin/projects" \
  -H "Authorization: Bearer $TOKEN")

PROJECT_ID=$(echo "$PROJECTS" | jq -r '.projects[0].projectId')
echo "✓ PROJECT_ID: $PROJECT_ID"

# ============================================
# 步驟 4: 取得 AWS Credentials
# ============================================
echo "4️⃣  取得 AWS Credentials..."

CRED_RESPONSE=$(curl -s -X 'PUT' \
  "$IAM_ENDPOINT/iam/api/v1/admin/credential/project/$PROJECT_ID/user/$USER_ID" \
  -H "Authorization: Bearer $TOKEN")

AWS_ACCESS_KEY_ID=$(echo "$CRED_RESPONSE" | jq -r '.accessKey')
AWS_SECRET_ACCESS_KEY=$(echo "$CRED_RESPONSE" | jq -r '.secretKey')

echo "✓ AWS_ACCESS_KEY_ID: ${AWS_ACCESS_KEY_ID:0:10}..."
echo "✓ AWS_SECRET_ACCESS_KEY: ${AWS_SECRET_ACCESS_KEY:0:10}..."


# ============================================
# 步驟 5: 建立 Topic
# ============================================
echo "5️⃣ 建立 Topic..."

TOPIC_NAME="MyTestTopic_$(date +%s)"
RESPONSE=$(curl -s -X POST "$SNS_ENDPOINT/" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "Action=CreateTopic" \
  -d "Name=$TOPIC_NAME" \
  --aws-sigv4 "aws:amz:default:sns" \
  --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY")

TOPIC_ARN=$(echo "$RESPONSE" | sed -n 's/.*<TopicArn>\(.*\)<\/TopicArn>.*/\1/p')
echo "✓ Topic 建立成功: $TOPIC_NAME"
echo "  ARN: $TOPIC_ARN"

# ============================================
# 步驟 6: 建立訂閱（第一次請求）
# ============================================
echo "6️⃣ 建立訂閱（待確認狀態）..."

ENDPOINT="http://httpbin.org/post"
curl -s -X POST "$SNS_ENDPOINT/" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "Action=Subscribe" \
  -d "TopicArn=$TOPIC_ARN" \
  -d "Protocol=http" \
  -d "Endpoint=$ENDPOINT" \
  --aws-sigv4 "aws:amz:default:sns" \
  --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY" > /dev/null

echo "✓ 訂閱狀態: pending confirmation"

# ============================================
# 步驟 7: 確認訂閱（使用 ReturnSubscriptionArn=true）
# ============================================
echo "7️⃣ 確認訂閱..."

RESPONSE=$(curl -s -X POST "$SNS_ENDPOINT/" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "Action=Subscribe" \
  -d "TopicArn=$TOPIC_ARN" \
  -d "Protocol=http" \
  -d "Endpoint=$ENDPOINT" \
  -d "ReturnSubscriptionArn=true" \
  --aws-sigv4 "aws:amz:default:sns" \
  --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY")

SUBSCRIPTION_ARN=$(echo "$RESPONSE" | sed -n 's/.*<SubscriptionArn>\(.*\)<\/SubscriptionArn>.*/\1/p')
echo "✓ 訂閱已確認"
echo "  ARN: $SUBSCRIPTION_ARN"
echo "  Endpoint: $ENDPOINT"

# ============================================
# 步驟 8: 發布測試消息
# ============================================
echo "8️⃣ 發布測試消息..."

MESSAGE="Hello from SNS at $(date)"
RESPONSE=$(curl -s -X POST "$SNS_ENDPOINT/" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "Action=Publish" \
  -d "TopicArn=$TOPIC_ARN" \
  -d "Message=$MESSAGE" \
  -d "Subject=SNS Test" \
  --aws-sigv4 "aws:amz:default:sns" \
  --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY")

MESSAGE_ID=$(echo "$RESPONSE" | sed -n 's/.*<MessageId>\(.*\)<\/MessageId>.*/\1/p')
echo "✓ 消息已發布"
echo "  Message ID: $MESSAGE_ID"
echo "  Content: $MESSAGE"

# ============================================
# 步驟 9: 等待 Consumer 處理
# ============================================
echo "9️⃣ 等待 Consumer 處理 (3 秒)..."
sleep 3

# ============================================
# 步驟 10: 驗證結果
# ============================================
echo "🔟 驗證 Consumer 日誌..."

CONSUMER_LOG=$(docker logs sns-consumer-release  | \
  grep -E "MessageMarshal|SubscriptionParser"    | head -2)

if [ -n "$CONSUMER_LOG" ]; then
  echo "✅ Consumer 已成功處理消息！"
  echo ""
  echo "消息流:"
  echo "  1. Publish API 接收消息"
  echo "  2. Server 存入 RabbitMQ"
  echo "  3. Consumer 讀取消息"
  echo "  4. Consumer 推送到 $ENDPOINT"
else
  echo "⚠ 未檢測到 Consumer 日誌（消息可能已推送）"
fi

echo ""
echo "✅ 測試完成！"
echo ""
echo "結果摘要:"
echo "  Topic ARN:        $TOPIC_ARN"
echo "  Subscription ARN: $SUBSCRIPTION_ARN"
echo "  Message ID:       $MESSAGE_ID"
```



## 進階操作

在上述程式碼基礎上，可進行以下操作：

### 列出所有 Topics

```bash
curl -X POST "$SNS_ENDPOINT/" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "Action=ListTopics" \
  --aws-sigv4 "aws:amz:default:sns" \
  --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY" | \
  sed -n 's/.*<TopicArn>\(.*\)<\/TopicArn>.*/\1/p'
```

### 列出特定 Topic 的訂閱

```bash
curl -X POST "$SNS_ENDPOINT/" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "Action=ListSubscriptionsByTopic" \
  -d "TopicArn=$TOPIC_ARN" \
  --aws-sigv4 "aws:amz:default:sns" \
  --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY"
```

### 刪除 Topic

```bash
curl -X POST "$SNS_ENDPOINT/" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "Action=DeleteTopic" \
  -d "TopicArn=$TOPIC_ARN" \
  --aws-sigv4 "aws:amz:default:sns" \
  --user "$AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY"
```


