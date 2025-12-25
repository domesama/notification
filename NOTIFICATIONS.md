# Notification API Guide

Complete guide to understanding the notification system architecture, channel invokers, and how to extend the system.

## Table of Contents

- [Core Concepts](#core-concepts)
- [Channels & Invokers](#channels--invokers)
- [Notification Package Abstraction](#notification-package-abstraction)
- [Configuration System](#configuration-system)
- [Metrics](#metrics)
- [Default Channel Options](#default-channel-options)
- [Error Handling](#error-handling)
- [Extensibility Guide](#extensibility-guide)

---

## Core Concepts

### The Big Picture

The notification system has three main layers:

1. **Channels** - Delivery mechanisms (email, push, SMS, etc.)
2. **Invokers** - Functions that implement channel-specific logic
3. **Notification Package** - Orchestration layer that maps configuration to implementations

---

## Channels & Invokers

### What is a Channel?

A **channel** is a delivery mechanism for notifications:

```go
type ChannelType string

const (
    EmailChannel            ChannelType = "email"
    PushNotificationChannel ChannelType = "push"
    SMSChannel              ChannelType = "sms"
    // ... extensible
)
```

Channels are just identifiers. They don't contain any logic.

### What is an Invoker?

An **invoker** is the actual implementation that sends notifications through a channel. Each notification source is **generically bound** to a specific payload type, allowing invokers to receive strongly-typed data:

```go
// Invoker signature: takes typed payload, returns error
type ChannelInvoker[T any] func(ctx context.Context, payload T) error

// Purchase notification source with PurchaseUpdate payload
Notification[model.PurchaseUpdate]
  → ChannelInvoker[model.PurchaseUpdate]

// Chat notification source with ChatMessage payload
Notification[model.ChatMessage]
  → ChannelInvoker[model.ChatMessage]
```

**This generic binding enables high configurability:**

```go
// Purchase invokers get full PurchaseUpdate struct
func (c PurchaseEmailChannel) SendEmail(ctx context.Context, purchase model.PurchaseUpdate) error {
    // Access: purchase.OrderID, purchase.Amount, purchase.ProductName, etc.
    html := generateInvoice(purchase)  // Rich, domain-specific template
    // ...
}

// Chat invokers get full ChatMessage struct
func (c ChatPushChannel) SendPush(ctx context.Context, chat model.ChatMessage) error {
    // Access: chat.Content, chat.SenderName, chat.ThreadID, etc.
    msg := buildChatBubble(chat)  // Chat-specific formatting
    // ...
}
```

Each notification source can have completely different invokers with **full access to domain-specific fields**, enabling maximum customization per use case.

### Channel-Invoker Relationship

The relationship is **many-to-many**:
- One channel type (e.g., `email`) can have multiple invokers (default, purchase-specific, chat-specific)
- One notification source can use multiple channels (email + push + SMS)
- Each notification source binds invokers to its specific payload type

**Mapping Example:**

```go
// Purchase notifications: bound to model.PurchaseUpdate
ChannelInvokerSet[model.PurchaseUpdate]{
    EmailChannel: purchaseEmailChannel.SendEmail,  // Gets PurchaseUpdate
    PushChannel:  purchasePushChannel.SendPush,    // Gets PurchaseUpdate
}

// Chat notifications: bound to model.ChatMessage  
ChannelInvokerSet[model.ChatMessage]{
    PushChannel: chatPushChannel.SendPush,  // Gets ChatMessage
    // Email not registered - could use default if configured
}
```

---

## Notification Package Abstraction

The `notification` package is the orchestration layer that:

1. ✅ Reads channel configuration from environment variables
2. ✅ Maps configured channels to registered invokers
3. ✅ Falls back to default invokers if custom ones aren't registered
4. ✅ Executes all channels concurrently
5. ✅ Tracks metrics automatically
6. ✅ Aggregates errors gracefully

### How It Works

```
┌─────────────────────────────────────────────────────────────┐
│  Environment Configuration                                   │
│  PURCHASE_NOTIFICATION_CHANNELS=email,push,sms              │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│  Notification.InvokeNotifications(ctx, purchaseData)        │
│                                                              │
│  For each configured channel:                               │
│    1. Check if custom invoker registered → Use it           │
│    2. Else check if default invoker exists → Use it         │
│    3. Else log warning + increment no_default metric        │
│                                                              │
│  Execute all invokers concurrently                          │
│  Track success/failure metrics per channel                  │
│  Return aggregated errors                                   │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│  Results                                                     │
│  • Email: ✅ Success (custom invoker)                       │
│  • Push:  ✅ Success (custom invoker)                       │
│  • SMS:   ✅ Success (default invoker)                      │
└─────────────────────────────────────────────────────────────┘
```

### Creating a Notification

```go
// Step 1: Create notification with name
notification := notification.NewNotificationSource[model.PurchaseUpdate](
    "PURCHASE",  // Reads PURCHASE_NOTIFICATION_CHANNELS env
    // Optional: notification.WithDefaultChannel(...) for fallback
)

// Step 2: Register custom invokers
notification.RegisterChannels(
    notichannel.ChannelInvokerSet[model.PurchaseUpdate]{
        notichannel.EmailChannel: customEmailInvoker,
        notichannel.PushChannel:  customPushInvoker,
        // SMS not registered - will use default if configured
    },
)

// Step 3: Invoke
notification.InvokeNotifications(ctx, purchaseData)
```

**Key Point:** You only register the channels where you need **custom behavior**. The notification package handles the mapping and fallback logic.

---

## Configuration System

### Pattern

```bash
{NAME}_NOTIFICATION_CHANNELS=channel1,channel2,channel3
```

The notification name maps to both **environment config** and **metrics prefix**:

| Name | Environment Variable | Metrics |
|------|---------------------|---------|
| `PURCHASE` | `PURCHASE_NOTIFICATION_CHANNELS` | `purchase_noti_*` |
| `CHAT` | `CHAT_NOTIFICATION_CHANNELS` | `chat_noti_*` |

### Examples

```bash
PURCHASE_NOTIFICATION_CHANNELS=email,push      # Both channels
CHAT_NOTIFICATION_CHANNELS=push                # Push only
PAYMENT_REMINDER_NOTIFICATION_CHANNELS=email   # Email only
```

**Important:** Only configured channels execute. If a channel isn't in the environment variable, it's skipped even if an invoker is registered.

---

## Metrics

### Automatic Tracking

Every notification automatically exposes 4 OpenTelemetry counters:

| Metric | When Incremented |
|--------|-----------------|
| `{name}_noti_success_total{channel}` | Channel succeeds |
| `{name}_noti_failed_total{channel}` | Channel fails |
| `{name}_fallback_to_default_total{channel}` | Uses default invoker |
| `{name}_noti_no_default_found_total` | No invoker found |

### Example

```promql
purchase_noti_success_total{channel="email"} 1523
purchase_noti_failed_total{channel="push"} 12
purchase_fallback_to_default_total{channel="email"} 45
chat_noti_success_total{channel="push"} 8755
```

---

## Default Channel Options

### Purpose & Optional Nature

Default channels are **completely optional** and provide generic fallback implementations when you want to get notifications working quickly:

```go
// Without defaults: Each notification requires custom invokers
Notification[model.PurchaseUpdate]
  → Must implement PurchaseEmailChannel, PurchasePushChannel, etc.

// With defaults: Can skip custom invokers for some channels
Notification[model.ChatMessage] + WithDefaultChannel(...)
  → Can implement only ChatPushChannel
  → Email automatically uses default
```

**Key Points:**
- ✅ Defaults are **not mandatory** - you can use only custom invokers
- ✅ Requires explicit opt-in via `WithDefaultChannel(defaultInvokers, transformFn)`
- ✅ Requires a transform function to convert your typed payload → `CommonNotificationPayload`
- ⚠️ Trade-off: Quick setup but **loses configurability** due to generic `CommonNotificationPayload` struct

### Quick Setup vs Configurability Trade-off

**With Custom Invokers (High Configurability):**
```go
// Full access to domain-specific fields
func SendPurchaseEmail(purchase model.PurchaseUpdate) {
    // Can use: OrderID, ProductName, Amount, Currency, Status, PurchasedAt
    // Generate rich invoice with tables, order tracking, payment details
    html := generateInvoice(purchase)  // Custom template with all fields
}
```

**With Defaults (Quick Setup, Limited Configurability):**
```go
// Only generic fields available
type CommonNotificationPayload struct {
    SenderID   string  // Limited to 4 fields
    ReceiverID string
    Title      string
    Body       string
}

func SendDefaultEmail(common model.CommonNotificationPayload) {
    // Can only use: Title, Body - that's it!
    // Generic template, no domain-specific formatting
}
```

**The Trade-off:**
- 🚀 **Quick to get going**: If notification sources share common patterns (just title + body), defaults let you ship fast
- ⚠️ **Lose domain richness**: Built on `CommonNotificationPayload` - no access to `OrderID`, `Amount`, `ProductName`, deep links, etc.
- 💡 **Best for**: Internal notifications, simple alerts, MVPs
- ❌ **Not suitable for**: Customer-facing notifications, rich content, branded templates

### When to Use

| Use Default | Use Custom |
|------------|-----------|
| Simple title + body notifications | Access to full domain model |
| Internal/admin tools | Rich HTML templates |
| MVP/prototyping | Branding & formatting |
| Common patterns across notifications | Deep links & metadata |
| Quick setup, minimal code | Maximum configurability |

### Setup (Optional)

Default fallbacks require **explicit setup**:

**Step 1: Transform Function (Required)**

Convert your typed payload to the generic `CommonNotificationPayload`:

```go
func chatToCommon(chat model.ChatMessage) model.CommonNotificationPayload {
    return model.CommonNotificationPayload{
        SenderID:   chat.SenderID,
        ReceiverID: chat.ReceiverID,
        Title:      "New message",
        Body:       chat.Content,  // Loses: ThreadID, Attachments, MessageType, etc.
    }
}
```

**Step 2: Enable with WithDefaultChannel (Required)**

```go
notification := notification.NewNotificationSource[model.ChatMessage](
    "CHAT",
    notification.WithDefaultChannel(defaultInvokers, chatToCommon),  // Opt-in required
)
```

**Step 3: Register Only Custom Invokers**

```go
notification.RegisterChannels(
    ChannelInvokerSet[model.ChatMessage]{
        PushChannel: customPushInvoker,  // Custom - full ChatMessage access
        // Email not registered → uses default (limited to Title + Body)
    },
)
```

### Fallback Flow

```
Channel configured in env?
  ↓
Custom invoker registered?
  → Yes: Use custom invoker (full typed payload access)
  → No: WithDefaultChannel configured?
      → Yes: Transform payload → use default (limited to CommonNotificationPayload)
      → No: Skip channel + log warning (metric: no_default_found)
```

### What You Lose with Defaults

| Your Type | CommonNotificationPayload | Lost Fields |
|-----------|---------------------------|-------------|
| `PurchaseUpdate` | `Title`, `Body` | `OrderID`, `Amount`, `Currency`, `ProductName`, `Status`, `PurchasedAt` |
| `ChatMessage` | `Title`, `Body` | `ThreadID`, `MessageType`, `Attachments`, `ReadStatus`, `SenderName` |
| `ShippingUpdate` | `Title`, `Body` | `TrackingNumber`, `Carrier`, `EstimatedDelivery`, `ShipmentStatus` |

**Result:** Default templates are plain and generic - no order tracking links, no rich formatting, no domain-specific content.

---

## Error Handling

The notification system provides three-tier error handling:

### Response Types

| Status | Condition | Response |
|--------|-----------|----------|
| **200 OK** | All channels succeeded | `{}` |
| **206 Partial Content** | Some channels failed | `{"failed_channels": [{"channel": "email"}, ...]}` |
| **500 Internal Server Error** | All channels failed | `{"error": "all notification channels failed"}` |

### Examples

**Scenario 1: Full Success**
```bash
Config: PURCHASE_NOTIFICATION_CHANNELS=email,push
Result: Email ✅, Push ✅
Response: 200 OK
```

**Scenario 2: Partial Failure**
```bash
Config: PURCHASE_NOTIFICATION_CHANNELS=email,push,sms
Result: Email ✅, Push ❌, SMS ❌
Response: 206 Partial Content
{
  "failed_channels": [
    {"channel": "push"},
    {"channel": "sms"}
  ]
}
```

**Scenario 3: Complete Failure**
```bash
Config: PAYMENT_REMINDER_NOTIFICATION_CHANNELS=push
Result: Push ❌
Response: 500 Internal Server Error
{
  "error": "all notification channels failed"
}
```

### Error Flow

```
InvokeNotifications(ctx, payload)
  │
  ├─ Execute all channels concurrently
  │  ├─ Channel 1: Success → metric++
  │  ├─ Channel 2: Error → metric++, wrap in ChannelError
  │  └─ Channel 3: Success → metric++
  │
  ├─ Aggregate errors via multierror
  │
  └─ Determine outcome:
     ├─ No errors? → 200 OK
     ├─ All failed? → 500 Internal Server Error
     └─ Partial? → 206 Partial Content
```

---

## Extensibility Guide

### Adding New Channel Types

7-step process to add SMS, WebSocket, in-app, or any new channel:

#### Step 1: Define Channel Type

```go
// notichannel/channel.go
const (
    EmailChannel     ChannelType = "email"
    PushChannel      ChannelType = "push"
    SMSChannel       ChannelType = "sms"       // New
    WebSocketChannel ChannelType = "websocket" // New
)
```

#### Step 2: Create Provider

```go
// notichannel/sms/provider.go
type SMSProvider struct {
    Config SMSConfig
    Client *sms.Client
}

func NewSMSProvider(conf SMSConfig) (SMSProvider, error) {
    // Initialize SMS client
}
```

#### Step 3: Create Invokers

**Option A: Custom Type-Specific**

```go
func (c PurchaseSMSChannel) SendPurchaseSMS(ctx context.Context, purchase model.PurchaseUpdate) error {
    phone := c.repo.FindPhone(ctx, purchase.ShopOwnerID)
    body := fmt.Sprintf("Order #%s: %s", purchase.OrderID, purchase.Status)
    return c.provider.Send(ctx, phone, body)
}
```

**Option B: Generic Default**

```go
func (d DefaultSMSChannel) SendSMS(ctx context.Context, payload model.CommonNotificationPayload) error {
    phone := d.repo.FindPhone(ctx, payload.ReceiverID)
    body := fmt.Sprintf("%s: %s", payload.Title, payload.Body)
    return d.provider.Send(ctx, phone, body)
}
```

#### Step 4: Wire Dependencies

```go
// wire/providers.go
var SMSProviderSet = wire.NewSet(
    ProvideSMSProviders,
    wire.FieldsOf(new(SMSProviders), "LocalSMSProvider"),
)
```

#### Step 5: Register in Service

```go
func ProvidePurchaseNotificationService(
    emailChannel notichannel.PurchaseEmailChannel,
    pushChannel notichannel.PurchasePushChannel,
    smsChannel notichannel.PurchaseSMSChannel,  // Add
) PurchaseNotificationService {
    notification.RegisterChannels(
        ChannelInvokerSet[model.PurchaseUpdate]{
            EmailChannel: emailChannel.SendEmail,
            PushChannel:  pushChannel.SendPush,
            SMSChannel:   smsChannel.SendSMS,  // Register
        },
    )
}
```

#### Step 6: Update Configuration

```bash
# .env.local
PURCHASE_NOTIFICATION_CHANNELS=email,push,sms
PAYMENT_REMINDER_NOTIFICATION_CHANNELS=push,sms
```

#### Step 7: Regenerate Wire

```bash
cd wire && wire
```

### What the Framework Handles Automatically

✅ **Concurrent Execution** - Runs in parallel with other channels  
✅ **Metrics Tracking** - `{name}_noti_success_total{channel="sms"}`, etc.  
✅ **Error Handling** - Wraps in `ChannelError`, aggregates with `multierror`  
✅ **Partial Failure** - Continues if SMS fails but email succeeds  
✅ **Configuration** - Reads from `{NAME}_NOTIFICATION_CHANNELS`  
✅ **Default Fallback** - If you provide default invoker + transform function  

### Multiple Provider Variants

You can support multiple implementations of the same channel type:

```go
const (
    FirebasePushChannel  ChannelType = "firebase_push"
    APNSPushChannel      ChannelType = "apns_push"
    OneSignalPushChannel ChannelType = "onesignal_push"
)
```

**Configure per notification source/event:**

```bash
# Different channels for different notification types
PURCHASE_NOTIFICATION_CHANNELS=email,firebase_push
SHIPPING_UPDATE_NOTIFICATION_CHANNELS=apns_push,email
CHAT_NOTIFICATION_CHANNELS=onesignal_push
PAYMENT_REMINDER_NOTIFICATION_CHANNELS=firebase_push,apns_push
```

Each notification source can independently choose which provider variant to use based on its requirements.

