# API coverage

What this SDK implements, measured against Oen's own documentation.

## Review fixes (2026-11-10)

Checked against [the official text export](https://developer.oen.tw/llms-full.txt),
retrieved 2026-11-10.

- `PaymentInfo.Code` is also read from `cvsCode`. The Transaction object
  carries the CVS payment code under that key; only a webhook uses `code`.
- `WebhookEvent.PaymentInfo.Method` follows `paymentMethod` when the
  notification has one, as `Transaction.PaymentInfo.Method` already did. A
  card notification's `paymentInfo` is a bare string that names no method.
- `ListTransactions` refuses a lone `Start` or `End` locally. Oen requires
  both or neither and answers a lone one with HTTP 500 `F0001`
  (`Invalid date`), which the SDK would report as `ErrUnknownOutcome`.
- `oentest`: `Hang` no longer runs the endpoint's default handler, so a hung
  charge, refund or cancellation applies nothing; queue
  `Response{RecordCharge: true, Block: true}` for one that applied. A response
  with a non-2xx status and no `Code` no longer carries `S0000`
  (`ChargeThenFail`, a bare `Response{StatusCode: …}`), and an unknown path
  answers 404 with a plain-text body, as Oen does. `Count` and `LastRequest`
  accept the method-qualified form (`"PUT /subscriptions/{subscriptionId}"`).
  `GET /transactions` lists newest first instead of in map order.
- `SubscriptionStatus` gains `initiated`, `processing`, `scheduled` and
  `retryScheduled`, which the current reference lists and the Postman
  collection does not. `IsActive()` is now true for `scheduled` and
  `retryScheduled` as well: Oen still charges both. `waiting`, which only the
  Postman collection lists, stays known and active. `trialing` (active) and
  `terminated` are known too: the reference says they appear only on a
  subscription created through the Subscription API. Neither was observed.
- `TransactionStatus` gains `authorized`, `cancelled` and `refunding`, from
  the current reference alone; none was observed.
  - `authorized` (approved, not captured, under Oen's review) is pending.
  - `cancelled` (an unpaid CVS code that was cancelled) is failed.
  - `refunding` (a refund waiting for its transfer) is known and answers false
    to `IsPaid` and `IsRefunded`.
- `ChargeSucceeded()` is false when the callback's status is one the SDK
  knows and does not count as paid. Oen documents `success` as true for every
  final status other than `failed` and names `charged` and `claimed` as the
  paid ones, so the flag alone would report an `authorized` or `cancelled`
  payment as paid. A callback with no status, or an unknown one, still follows
  `success`. Oen publishes no callback example for these statuses.

Observed on the testing environment on 2026-11-10, with one subscription
created through `POST /checkout-schedule` and a first charge in the future:

| Step | Oen's answer |
| --- | --- |
| `GET /subscriptions/:id` before the card was bound | `status: initiated`, with `amount` |
| The same query after the card was bound | `status: scheduled`, with `amount` |
| `PUT /subscriptions/:id` | `status: cancelled`, without `amount` |
| The same query after cancelling | `status: cancelled`, with `amount` |
| `PUT` on an `initiated` or a `cancelled` subscription | HTTP 400 `V0002` (`INVALID_STATUS`) |
| `GET /transactions` with only `start`, or only `end` | HTTP 500 `F0001` (`Invalid date`) |
| An unknown path | HTTP 404 with the plain-text body `Not Found` |

No answer carried `nextChargeAt`. `waiting` did not appear, which does not
show that Oen never sends it. `processing`, `retryScheduled`, every
transaction status other than `charged`, and the `cvsCode` key rest on the
reference alone.

Found in the same check and not changed:

- The Subscription object now marks `amount` 可能沒有, and `GetSubscription`
  still requires it. Every query above carried `amount`, so the rule is kept
  until a query without it is seen.
- The three hosted purchase pages now document `invoiceInfo`, `POST /checkout`
  also `strictPaymentMethods`, both token endpoints `userPhone`, and there is
  a change-card page endpoint
  (`POST /subscriptions/:subscriptionHid/change-card-checkout`). Of these,
  only `invoiceInfo` on `POST /checkout` is implemented (`CreateCheckout`,
  2026-12-14); the request table below lists what the SDK sends, not every
  field Oen accepts.

## Review fixes (2026-11-07)

Checked against [the official text export](https://developer.oen.tw/llms-full.txt).

- Payment API webhook, transaction, payment info and subscription fields,
  and store subscriptions, are read only from the exact camelCase key Oen
  documents. A key that differs only in case, such as `orderid`, is ignored
  instead of replacing `orderId`. The `subscription` package still decodes
  case-insensitively; that is a follow-up.
- Path identifiers `.` and `..` are refused locally by every Payment API
  method that puts an identifier in the path, and as an `orderId` when an
  order is created, so every order can be queried by its `orderId`.
  Transaction and subscription IDs with surrounding whitespace are refused
  too, because their documented format is alphanumeric. `orderId` is still
  sent as given. A hosted page `id` of `.` or `..`, which would change the
  redirect path, is an unknown outcome, and so is a `ChargeToken` `id` or a
  `SubscribeToken` `subscriptionId` of `.` or `..`, which no later call
  could query or refund.
- Only the exact `paymentMethod` key beside `paymentInfo` can mark a payment
  as non-card and lift card number masking, only with a method Oen documents
  as non-card (`linePay`, `cvs`, `atm`), and only for the exact
  `paymentInfo` key. A `method` key or any other spelling can only mark a
  card payment, and any other method value, or another spelling of
  `paymentInfo`, keeps the Luhn check on.
- A Subscription API event reads only `id` and `status` from
  `data.subscription`, so a field the event does not expose cannot reject it.

## Error code catalog update (2026-10-30)

Verified against [the Payment API error table](https://developer.oen.tw/api/error-codes/)
and the error table of [the Subscription API](https://developer.oen.tw/products/subscription-api/),
retrieved through [the official text export](https://developer.oen.tw/llms-full.txt).
The [Postman reference](https://documenter.getpostman.com/view/26859697/2s9YsQ7VJA#response-structure)
lists only ten of the Payment API codes; the developer site is newer and
is the source used here.

- `oen.LookupCode` and `(*oen.Error).Description()` describe every
  non-success Payment API code that the SDK's endpoints can return: documented HTTP status, SDK `Kind`, Oen's
  meaning in Traditional Chinese, an English description and the SDK's
  recommended action. The action follows the README where the SDK is
  stricter than Oen (`C026`: query first, even with the same key).
- `subscription.LookupErrno` and `(*subscription.Error).Description()` do
  the same for every Subscription API errno, without an action: Oen's table
  has none.
- New constants: `A0002`, `V0003` to `V0007`, `T0009`, `T0010`, `R0001`,
  `K0001` (Payment API); `M002`, `M012` (Subscription API).
- `K0001` (risk-control refusal) is now `KindDeclined`. It was
  `KindUnknownOutcome` because no rule covered the `K` letter. Oen documents
  it as not retryable.
- `M012` (payment service suspended, HTTP 422) is now `KindForbidden`
  instead of `KindInvalidRequest`: it refuses the merchant, not the request.
- Not in the catalog: the card-update page codes `C0000` to `C0013`, because
  no SDK method calls that endpoint, and the `payment_error` redirect
  parameter, whose `V0003` means "result pending" instead of "amount over
  limit".
- Tests check that each catalog entry's `Kind` is what `classify` returns at
  the documented status.

## Payment API webhook signature update (2026-10-28)

Verified against [the webhook guide](https://developer.oen.tw/developers/webhooks/#確認通知的真假),
[the webhook object](https://developer.oen.tw/api/objects/webhook/) and the
[Payment API v10.3.5 changelog entry (2026-10-21)](https://developer.oen.tw/changelog/),
retrieved through [the official text export](https://developer.oen.tw/llms-full.txt).
The Postman collection (published 2026-07-15) does not describe signatures.

- `OenPay-Signature: t=<unix seconds>,v1=<hex>`, HMAC-SHA256 under the full
  `pay_whsec_` secret over `<t>.<raw body>`. Sent only after the merchant
  generates a secret; once one exists Oen never sends unsigned notifications.
  `Config.WebhookSecret`, `Client.VerifyWebhook`, `Client.VerifyWebhookSignature`.
- Oen recommends rejecting timestamps more than 5 minutes off;
  `Config.WebhookTolerance` defaults to that and applies in both directions.
- Rotation has no overlap: the old secret stops verifying with the next
  notification. Any matching `v1` value is accepted.
- `OenPay-Event-Id` and `OenPay-Delivery-Attempt` are not signed. The event ID
  is `evt_` plus the first 32 hex digits of SHA-256 over JavaScript's
  `JSON.stringify([purpose, merchantId, id, status, success])`, with `null` for
  absent fields. `WebhookEvent.EventID` is that value, recomputed from the
  body; `VerifyWebhook` rejects a header that differs. Before this update
  `EventID` was the body's `id`.
- A Subscription API secret (`sub_whsec_`) in `Config.WebhookSecret` is
  refused at construction.
- Every purpose in [the webhook object](https://developer.oen.tw/api/objects/webhook/)
  is parsed. `charge`, `token`, `schedule_subscription` and
  `subscription_card_changed` are sent by default; `refund`,
  `subscription_cancelled`, `subscription_retry`, `invoice_issued` and
  `invoice_voided` only after Oen enables "Webhook 新版事件". Unknown purposes
  parse with the common fields; Oen asks receivers to skip them with a 2xx.
- A `charge` with `status: charging` carries no `success`. Earlier versions
  of this SDK required it and rejected those notifications.
- `firstPeriodDiscount`, `originalAmount`, `userPhone` and `transactionId`
  are not mapped to fields; they remain in `RedactedPayload`.
- Identity fields (`purpose`, `merchantId`, `id`, `status`, `success`) are
  read by exact key, and the event ID is computed over UTF-16 code units, so
  `"ID"` beside `"id"` and lone surrogate escapes give the same result as
  Oen's JavaScript receivers. Raw invalid UTF-8 in those fields may still
  differ. A number in an identity field is written as JavaScript's
  `Number.prototype.toString` does (`1.0` → `1`, `-0` → `0`, `1e21`,
  out-of-range values → `null`). Known purposes still require a string
  `status`; only an unknown purpose can put a number there. An object or
  array in an identity field is rejected, because its JavaScript key order
  cannot be reproduced.
- Unknown purposes fill only the identity fields, `Status`, `OrderID`,
  `CustomID`, `Message` and `RedactedPayload`, and are decoded without the
  typed fields of known purposes, so a field such as `productDetails` that
  this SDK reads differently for a known purpose cannot reject them.
- `paymentInfo` on `token`, `schedule_subscription` and
  `subscription_card_changed` is always treated as card data and reduced to
  its last four characters. Inside a `paymentInfo` object of a card payment,
  a card number printed in groups (`4242 4242 4242 4242` or with hyphens) is
  also reduced to its last four digits. Where the payload names no method,
  only an ungrouped Luhn-valid number is masked, so a grouped ATM `account`
  stays whole. A nested method name never lifts that masking. In the ATM and
  CVS layouts Oen documents, a scalar `account` beside a non-empty string
  `bankCode` or `bankName`, and a scalar `code` or `cvsCode` beside a
  non-empty string `cvsName`, are not masked there, because a virtual
  account or CVS payment code can pass the Luhn check. Only these exact key
  spellings qualify. An object that names a card method, or that carries a
  card field (`cardNum`, `cardType`, `cardName`, `pan` or another card
  number key, in any spelling), gets no such exemption (2026-11-07).

## Payment API idempotency update (2026-10-20)

Verified against [the official API guide](https://developer.oen.tw/api/#idempotency-key)
and [error table](https://developer.oen.tw/api/error-codes/), retrieved through
[the official text export](https://developer.oen.tw/llms-full.txt).
All eight write endpoints in the table below accept optional `IdempotencyKey`:
the four checkout POSTs, both token POSTs, refunds POST and subscriptions PUT.
Empty keys omit the header. Keys are validated locally; no automatic retries
are enabled. `I0001` is invalid request; `I0002`, `I0003` and `C026` remain
unknown outcomes, with `I0003` resource identifiers exposed for queries.

See [README recovery guidance](../README.md#idempotency-keys) for the 24-hour
window, checkout's 5-minute interrupted-response exception and the distinction
between Payment API optional keys and Subscription API required keys.
Header delivery, validation, error handling and transport replay prevention
are tested locally. Provider replay, retention and interrupted-processing
behavior have **not** been verified against a live provider. The fake does not
implement provider idempotency storage.

## Sources

| Source | Contents | Used for |
| --- | --- | --- |
| [Oen Tech Payment API (全幕前交易)](https://documenter.getpostman.com/view/26861354/2sBY4MuLoX) | 12 endpoints including the token endpoints, the webhook table, the transaction and subscription resources, and the response code table | The contract this SDK implements |
| [Oen Tech Payment API](https://documenter.getpostman.com/view/26859697/2s9YsQ7VJA) | 9 endpoints; identical apart from the three token endpoints, which it does not list | Cross-check only |
| [應援金流文件 — 查詢商店定期購訂單列表](https://developer.oen.tw/api/list-subscriptions/) | `GET /subscriptions`: query parameters, response field table and error codes; no response example | `ListStoreSubscriptions` (retrieved 2026-10-05) |

Both collections were read on 2026-09-08 through the Postman documenter API.
The only difference found is coverage: `POST /checkout-token`,
`POST /token/transactions` and `POST /token/subscriptions` appear in the first
collection and not in the second. Everything present in both matches. Earlier
notes that the token endpoints were undocumented were based on the second
collection alone.

Hosts, from the collection description:

| Environment | API | Hosted pages |
| --- | --- | --- |
| Production | `https://payment-api.oen.tw` | `https://{merchantId}.oen.tw` |
| Testing | `https://payment-api.testing.oen.tw` | `https://{merchantId}.testing.oen.tw` |

Every request carries `Authorization: Bearer {authToken}`. Requests that
carry a body also send `Content-Type: application/json`. Every response is
`{"code":"","message":"","data":{}}`.

Hosted page redirects, from each endpoint's description in the collection
("取得 Response 後 轉址至"), all on the hosted-page host above:

| Endpoint | Payer is sent to |
| --- | --- |
| `POST /checkout` | `/checkout/{data.id}` |
| `POST /checkout-subscription` | `/checkout/subscription/{data.id}` |
| `POST /checkout-schedule` | `/checkout/schedule/{data.id}` |
| `POST /checkout-token` | `/checkout/subscription/create/{data.id}` |

## Endpoints

| Operation | Endpoint | SDK | Used by hyper `howard/xsy-2003-billing-schema` |
| --- | --- | --- | --- |
| 取得單次交易頁面 | `POST /checkout` | `CreateCheckout` | yes |
| 取得定期定額交易頁面 | `POST /checkout-subscription` | `CreateSubscriptionCheckout` | no |
| 取得設定未來交易之定期定額交易頁面 | `POST /checkout-schedule` | `CreateScheduleCheckout` | no |
| 用卡號透過 3D 驗證取得 token | `POST /checkout-token` | `CreateTokenCheckout` | yes |
| 用 Token 發起單筆交易 | `POST /token/transactions` | `ChargeToken` | yes |
| 用 Token 發起定期定額交易 | `POST /token/subscriptions` | `SubscribeToken` | no |
| 查詢交易明細 | `GET /transactions/:id` | `GetTransaction` | yes |
| 用訂單編號查詢交易列表 | `GET /order/:orderId/transactions` | `ListOrderTransactions` | yes |
| 查詢交易列表 | `GET /transactions?page&start&end` | `ListTransactions` | no |
| 查詢定期定額明細 | `GET /subscriptions/:subscriptionId` | `GetSubscription` | no |
| 取消定期定額 | `PUT /subscriptions/:subscriptionId` | `CancelSubscription` | no |
| 退款 | `POST /refunds/:transactionHid` | `Refund` | no |
| 查詢商店定期購訂單列表 | `GET /subscriptions?status&page` | `ListStoreSubscriptions` | no |
| Webhook callback | (merchant endpoint) | `VerifyWebhook`, `VerifyWebhookSignature`, `ParseWebhook`, `WriteAck` | yes |

Every endpoint in the original Postman snapshot is implemented. This is not
a claim of full coverage of newer developer portal endpoints.

`GET /subscriptions` is documented only on developer.oen.tw, not in either
Postman collection. It lists recurring orders sold through the Oen store
(應援商店定期購), not Payment API subscriptions. Every row field is optional in
Oen's table; `subscriptions` and `page` are always present. The SDK treats a
missing or non-array `subscriptions` as `ErrUnknownOutcome`, refuses status
values outside `ongoing`, `retryScheduled`, `error`, `cancelled` and `done`
locally, and keeps `items` as sanitized raw JSON because its elements are not
described. With no published response example, its tests use a response
built from the field table; the official-snapshot test counts it separately.

Rechecked both collections on 2026-09-08: the newer collection has 12 endpoints,
the older has 9, and their union has 12. The versioned snapshot in
[`testdata/oen-api-contract.json`](../testdata/oen-api-contract.json) records the
source, retrieval date, collection SHA-256, and all 13 distinct response examples.
`TestEveryOfficialEndpointAcceptsItsPublishedResponses` executes every endpoint
through the public client and checks its method, path, authentication and
acceptance of those official responses.

The resource table says subscription `amount` is required, but the official
`PUT /subscriptions/:subscriptionId` success example omits it. The SDK follows
the endpoint's concrete example for cancellation and reports `HasAmount=false`;
subscription queries still require amount. The testing environment agreed on
2026-11-10: the `PUT` answer omitted `amount` and every `GET` carried it, as
recorded under "Review fixes (2026-11-10)". The SDK does not replace the
omitted value with an assumed known amount.

## Request fields

Optional fields are sent only when set, because Oen omits absent keys from its
own responses and sending an empty string is not the same as sending nothing.

| Endpoint | Sent by the SDK | Not sent |
| --- | --- | --- |
| `POST /checkout` | `merchantId`, `amount`, `currency`, `orderId`, `successUrl`, `failureUrl`, `productDetails`, `userName`, `userEmail`, `userId`, `allowedPaymentMethods`, `use3d`, `customId`, `note`, `expectedPayoutDate`, `invoiceInfo` | — |
| `POST /checkout-subscription` | as above minus `allowedPaymentMethods` and `expectedPayoutDate`, plus `numberOfPeriods` | — |
| `POST /checkout-schedule` | as `/checkout-subscription`, plus `paymentInterval`, `startDate` | — |
| `POST /checkout-token` | `merchantId`, `successUrl`, `failureUrl`, `customId`, `note` | — |
| `POST /token/transactions` | `merchantId`, `amount`, `currency`, `orderId`, `token`, `productDetails`, `invoiceInfo`, `userName`, `userEmail`, `userId`, `note`, `expectedPayoutDate` | — |
| `POST /token/subscriptions` | as above plus `numberOfPeriods`, `paymentInterval`, `startDate`; no `expectedPayoutDate` (not documented for this endpoint) | — |
| `PUT /subscriptions/:id` | `merchantId`, `reason` | — |
| `POST /refunds/:hid` | `merchantId`, `amount`, `productDetails`, `remitInfo`, `reason` | — |

## Response codes

| Code | Meaning | SDK kind | May a caller resend? |
| --- | --- | --- | --- |
| `S0000` | 執行成功 | — | — |
| `A0001` | 未授權 | `KindUnauthorized` | Not until the credentials change |
| `A0002` | token 已過期 | `KindUnauthorized` | Not until the token is regenerated |
| `V0001` | 請求錯誤 | `KindInvalidRequest` | Not until the request changes |
| `V0002` | 交易狀態錯誤 | `KindTransactionState` | Not until the target's state changes |
| `V0003` to `V0007` | 金額上限、指定付款方式 | `KindInvalidRequest` | Not until the request changes |
| `T0001` | 交易失敗 | `KindDeclined` | No |
| `T0002` | 安全碼 CVV 錯誤 | `KindDeclined` | No |
| `T0003` | 卡片過期 | `KindDeclined` | No |
| `T0004` | 額度不足 | `KindDeclined` | No |
| `T0005` | 拒絕授權 | `KindDeclined` | No |
| `T0009` | 不能免 3D 扣款 | `KindDeclined` | No; contact Oen |
| `T0010` | token 被拒絕太多次 | `KindDeclined` | No; not with this token |
| `K0001` | 風控拒絕 | `KindDeclined` | No; contact Oen |
| `R0001` | 退款失敗 | `KindUnknownOutcome` | Only after querying |
| `F0001` | 系統錯誤 | `KindUnknownOutcome` | Only after querying |
| Undocumented `T*`/`V*`/`A*` | — | By first letter | As for the letter |
| Any other undocumented code | — | `KindUnknownOutcome` | Only after querying |
| HTTP 429 on GET | Not documented by Oen | `KindRateLimited` | Read may be repeated after `RetryAfter` or bounded backoff |
| HTTP 429 on POST/PUT | No guarantee of nonexecution documented | `KindRateLimited`, also matches `ErrUnknownOutcome` | Only after reconciling; delay alone is not permission to resend |
| HTTP 5xx, timeout, transport failure, unreadable body | — | `KindUnknownOutcome` | Only after querying |

## Parsing validation

- Webhook `purpose` must be a nonempty string. A present `merchantId` must
  match the client. Per purpose, the fields Oen marks 一定有 are required:

  | Purpose | Required |
  | --- | --- |
  | `charge` | `merchantId`, `id` |
  | `token` | `merchantId`, `id`, `success` |
  | `schedule_subscription` | `merchantId`, `id`, `success`, `subscriptionId` |
  | `subscription_card_changed` | `merchantId`, `id`, `success`, `status`, `subscriptionId` |
  | `invoice_issued`, `invoice_voided` | `merchantId`, `id`, `chargeId`, `invoiceNumber`, `invoiceStatus`, `invoiceDate`, `randomNumber`, `createdAt`, and `invoiceAmount` (present, may be `null`) |
  | `refund`, `subscription_cancelled`, `subscription_retry` | `id` |
  | unknown | nothing beyond `purpose` |

  `success` must be a boolean when present; it is absent on a `charge` still
  in progress. A successful token callback must carry a nonempty string
  `token`. A present `merchantId` must be a string; `id` and `status`, when
  present, must be strings or booleans, because they are part of the event
  ID. Charge `status` is not
  required although Oen marks it 一定有; earlier versions did not require it. Parsing still does not authenticate
  it; `VerifyWebhook` does.
- Transaction and subscription query `amount` is required. Cancellation may
  omit it and sets `Subscription.HasAmount=false`; a webhook may omit it and
  sets `WebhookEvent.HasAmount=false`. Supplied monetary fields must parse as
  whole `int64` amounts; malformed values are errors, never implicit zeroes.
  Missing or null optional amounts remain zero. Optional integers (`period`,
  `numberOfPeriods`, `quantity`) use the same grammar as amounts and must
  also fit the platform `int`.
- Timestamps that are present but unreadable are errors on every resource
  and on webhooks; absent or null timestamps are the zero time. A bare epoch
  is read only when it arrives as a JSON number, never from a digit string.
- Scalar `paymentInfo` is redacted before building returned DTOs when the
  payload names a card or Apple Pay payment or a token binding, or names no payment method
  and the value looks like a card number (13–19 digits passing Luhn); LINE
  Pay, CVS and ATM references remain intact. Inside a
  `paymentInfo` object or array in those contexts, any scalar that looks like
  a card number is reduced to its last four digits regardless of its key.
- Free-text fields (`message`, `note`, `reason`) are passed through
  unmodified; the SDK does not mask card numbers embedded in prose.
- Single resources are read directly from `data`; the `{"transaction":{}}` /
  `{"subscription":{}}` wrapper is unwrapped only for the endpoint's own kind
  and only when the outer object carries no `id`.
- Transaction lists: a bare array, a known list key (`transactions`, `items`,
  `data`) that is empty or null, or an object with nothing but `page` is an
  empty list; any other object shape is `ErrUnknownOutcome`. The published
  examples show only non-empty lists, so the empty shapes are an assumption.
  A supplied non-null `page` must be a string; malformed tokens return
  `ErrUnknownOutcome` instead of silently ending pagination. String tokens
  are preserved verbatim.
- `Config.BaseURL` and `Config.CheckoutBaseURL` may include a path prefix,
  but cannot contain a query string or fragment: endpoint paths are appended
  to these values. Return URLs may still contain queries and fragments.
- Return URLs (per request and `Config.DefaultSuccessURL`/`DefaultFailureURL`)
  must be absolute `http` or `https` URLs and are refused locally otherwise.
- Response parsing errors preserve the HTTP status and decoded provider code.

## Not implemented, and why

| Capability | Status |
| --- | --- |
| Card-binding lookup | Oen has no endpoint that returns a binding by its `/checkout-token` session or `customId` (confirmed with Oen on 2026-09-05; they were building one). Confirm before assuming it exists. |
| 3D `/setup3d`, `/check3d` | Not implemented; excluded from provider idempotency protection. |
| Currencies other than TWD | Oen documents `TWD` only; the SDK refuses anything else locally. |
| Invoice queries, payout queries, CRM operations | Not in either collection. |

## Not verified against a live provider

All 13 HTTP endpoints have been exercised with `oentest`, and the 12 in the
Postman collections also with the official response snapshot. No endpoint has been run against Oen's sandbox in this work.
These provider behaviors remain unverified:

- The `page` token's semantics beyond "pass the previous response's value
  back". Oen documents 50 rows per page and states that offset paging is not
  available; the token in its example decodes to a DynamoDB key with a limit
  of 100, so the page size is not something to depend on.
- `start` and `end` on the transaction list. Oen documents them as Taipei-time
  dates (`2026-09-01`) or Unix millisecond timestamps that must be sent
  together; the SDK checks only that both or neither is set.
- Whether Oen ever answers HTTP 429. The rate-limit handling is defensive.
- Webhook signatures and event IDs. The tests use Oen's documented algorithm
  and its sample notification, with the event ID computed by `openssl` and
  Node.js, but no real signed delivery has been received. That includes
  whether `OenPay-Event-Id` on refund, subscription and invoice events follows
  the same formula; Oen's sample receivers check it for every purpose, and so
  does `VerifyWebhook`.
- The refund, `subscription_cancelled` and `subscription_retry` field tables
  are abbreviated: they omit `merchantId`, `id` and value types. The SDK
  requires `id` (Oen states it is the event key for these purposes), checks
  `merchantId` only when present, and assumes `retryAttemptNumber` is an
  integer and `origAmount` a whole amount. No example body is published.
- Timestamps without a UTC offset. Oen documents every date field as ISO in
  UTC+0, and every example carries `Z`. `Config.NaiveTimeLocation` decides how
  an offset-less value is read, and defaults to UTC.

## Go compatibility and failure-path checks

- CI checks the minimum version from `go.mod`, the explicitly supported Go 1.27,
  and `stable`. A weekly schedule checks future stable releases without a code
  change. Each lane runs build, vet and race tests.
- `integration/consumer` is the shared independent consumer module. Its runner
  uses a temporary module with the selected toolchain's `go` directive; the
  same public SDK/fake-server tests cover all 13 Payment API endpoints and all
  23 Subscription API endpoints, the Subscription API webhook signature, and
  timeout and rate limits for both clients on every version. There is no
  Go-version-specific SDK code.
- Every endpoint is tested for the SDK timeout, caller deadline and injected
  HTTP client timeout, both before headers and while reading a stalled body.
- Every endpoint is tested for cancellation before sending and for 429 with
  normal, empty, HTML, oversized and stalled bodies, without a second request.
- Transport rules shared by both clients (no redirects, response size limit,
  `Retry-After` parsing, base URL checks) live in `internal/httpx`.
- `Retry-After` tests cover integer seconds, HTTP dates, missing/invalid values
  and overflow. Timeouts and rate-limited writes also have charge-then-query
  recovery tests.

Local verification on 2026-09-08 (darwin/arm64): Go 1.23.12 and Go 1.27.0 each
passed build, vet, 425 SDK test items with the race detector, and 4 consumer
test items, with zero skipped tests. Go 1.27 statement coverage across the SDK
and fake was 95.4%. These are local results; hosted CI and Oen sandbox execution
are separate validation steps.

## Subscription API

Package `subscription` implements Oen's separate Subscription API.

### Source

[Subscription API](https://developer.oen.tw/products/subscription-api/),
retrieved 2026-10-05 (page last updated 2026-09-29). The same text is the
Subscription API section of `https://developer.oen.tw/llms-full.txt`. It is the
only source: Oen publishes no per-endpoint reference, OpenAPI file or response
examples for this product.

Host `https://subscription-api.oen.tw`, production only. Every path starts with
`/v1`. Every request carries `Authorization: Bearer sub_sk_…`. Success is HTTP
200 with `{"data": …, "paging"?: {"next": …}}`; an error is
`{"errno": "…", "message": "…"}` with a status that depends on the error.

### Endpoints

| Method | Path | Scope | SDK | Idempotency-Key |
| --- | --- | --- | --- | --- |
| `POST` | `/v1/products` | `write:product` | `CreateProduct` | — |
| `GET` | `/v1/products` | `read:*` | `ListProducts` | — |
| `GET` | `/v1/products/{productId}` | `read:*` | `GetProduct` | — |
| `PUT` | `/v1/products/{productId}` | `write:product` | `UpdateProduct` | — |
| `GET` | `/v1/products/{productId}/subscription-url` | `read:*` | `GetSubscriptionURL` | — |
| `POST` | `/v1/products/{productId}/plans` | `write:plan` | `CreatePlan` | — |
| `GET` | `/v1/products/{productId}/plans` | `read:*` | `ListPlans` | — |
| `PUT` | `/v1/products/{productId}/plans/{planId}` | `write:plan` | `UpdatePlan` | — |
| `GET` | `/v1/products/{productId}/subscriptions` | `read:*` | `ListProductSubscriptions` | — |
| `GET` | `/v1/subscriptions/{id}` | `read:*` | `GetSubscription` | — |
| `POST` | `/v1/subscriptions/{id}/plan-change` | `write:subscription` | `ChangePlan` | required |
| `POST` | `/v1/subscriptions/{id}/period-change` | `write:subscription` | `ChangePeriod` | required |
| `POST` | `/v1/subscriptions/{id}/cancel` | `write:subscription` | `CancelSubscription` | required |
| `POST` | `/v1/subscriptions/{id}/resume` | `write:subscription` | `ResumeSubscription` | required |
| `POST` | `/v1/subscriptions/{id}/terminate` | `write:subscription` | `TerminateSubscription` | required |
| `POST` | `/v1/subscriptions/{id}/refunds` | `write:subscription` | `RefundSubscription` | required |
| `POST` | `/v1/subscriptions/{id}/recovery-links` | `write:subscription` | `CreateRecoveryLink` | — |
| `GET` | `/v1/customers` | `read:*` | `ListCustomers` | — |
| `GET` | `/v1/customers/{customerId}` | `read:*` | `GetCustomer` | — |
| `PUT` | `/v1/customers/{customerId}` | `write:customer` | `UpdateCustomer` | — |
| `GET` | `/v1/webhook-deliveries` | `ops:webhook` | `ListWebhookDeliveries` | — |
| `GET` | `/v1/webhook-deliveries/{deliveryId}` | `ops:webhook` | `GetWebhookDelivery` | — |
| `POST` | `/v1/webhook-deliveries/{deliveryId}/resend` | `ops:webhook` | `ResendWebhookDelivery` | required |
| — | merchant webhook endpoint | — | `WebhookVerifier.Verify` | — |

All 23 documented endpoints are implemented.

### What is typed and what is raw

| Documented by Oen | SDK |
| --- | --- |
| Create product fields (`name` ≤ 50, `subscriptionType`, `status`, `summary` ≤ 100, `description`, `trialReuse`, `gracePeriodDays`, `basicInfoFields`, https `websiteUrl`/`successRedirectUrl`/`failureRedirectUrl`, `customerServicePhone`, `customerServiceEmail`) | `CreateProductRequest`, validated locally. `basicInfoFields` has no documented shape and is sent verbatim. |
| Create plan fields (`name` 1–30, `price` ≥ 0, `billingPeriod{unit,interval}`, `trialDays`, `description` ≤ 1000, `status`) | `CreatePlanRequest`, validated locally |
| Subscription `id`, `status` (6 values), `nextChargeAt` | `Subscription` fields |
| ID prefixes `sub_`, `prod_`, `plan_`, `cus_`, `evt_` | `ID` on every resource, read from `id` |
| `paging.next` | `Page.Next` |
| Webhook `id`, `type`, `created`, `data.subscription.{id,status}`, `data.paymentDetail.{amount,currency}`, 17 event types, signature | `Event`, `EventType`, `WebhookVerifier` |

Not documented, therefore raw: every other response field (`Raw` or
`Result.Data`, sanitized by `oen.SanitizeJSON`), and the request bodies of
product, plan and customer updates, plan change, period change, refund and
cancel/resume/terminate (`Fields map[string]any`; `nil` sends `{}`).

Character limits count Unicode characters, not bytes.

### Assumptions to confirm with Oen

- `nextChargeAt` format: accepted as an RFC 3339 string or whole Unix seconds
  (the webhook's `created` format). Anything else is an error.
- Resource responses are a JSON object with `id` at the top level. If Oen nests
  the subscription inside `data`, `Subscription.ID` is empty and the data is
  still in `Raw`.
- Lists return `data` as an array.
- `POST` endpoints without a documented body (recovery links, resend) are sent
  `{}`.
- HTTP 429 is not documented; it is handled as on the Payment API.

### Error classification

`Kind` follows the HTTP status: 400 and 422 `KindInvalidRequest`, 401
`KindUnauthorized`, 403 `KindForbidden`, 404 `KindNotFound`, 409
`KindConflict`, 5xx `KindUnknownOutcome`. These error numbers override it:

| Errno | HTTP | Kind | Why |
| --- | --- | --- | --- |
| `X016` | 400 | `KindConflict` | Reports the subscription's state, not a malformed request |
| `M012` | 422 | `KindForbidden` | The merchant's payment service is suspended; the request is not at fault |
| `SA015` | 409 | `KindInProgress` | Charge pending or undetermined; Oen says query, do not resend |
| `SA025` | 409 | `KindInProgress` | Refund still processing |
| `SA027` | 502 | `KindDeclined` | Processor refused the refund; confirm, then use a new key |

A 4xx without `errno`, a redirect, a timeout, a transport failure, an
unreadable body or a 2xx body without a `data` key is `KindUnknownOutcome`.
An explicit `"data": null` is a success.

Go's `net/http` replays a request that carries an `Idempotency-Key` header
when a reused connection fails. The SDK clears `Request.GetBody` so that
replay cannot happen and every call sends at most one request;
`TestKeyedWriteIsNotReplayedByTheTransport` reproduces the replay. `RetryableWithSameKey` is true for an
unknown outcome or a rate limit on a request that carried an Idempotency-Key,
including `SA010` and `SA028`, which Oen documents as same-key retries.

### Webhook signature

`OenPay-Signature: t=<unix seconds>,v1=<hex>[,v1=<hex>]`, HMAC-SHA256 under the
`sub_whsec_` secret over `{t}.{raw body}`. Any matching `v1` passes, which
covers the 24-hour rotation window. Oen sets no time limit and recommends 5
minutes; `WebhookVerifier.Tolerance` defaults to that and applies in both
directions. The documentation's local test example signs a
`payment_intent.succeeded` body copied from Embed; that type is not a
Subscription API event, and the SDK passes unknown types through unchanged.

### Not verified against a live provider

Oen has no Subscription API testing environment. Every endpoint has been
exercised only against `httptest` fakes, in the package tests and in the
consumer module, for method, path, query, headers,
body, Idempotency-Key, rate limits, 5xx, redirects, timeouts, transport
failures and malformed bodies. The assumptions above remain unverified.
