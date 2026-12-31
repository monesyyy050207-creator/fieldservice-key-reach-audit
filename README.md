# Field-service key reach audit

Run the service, then ask for `/audit`. It lists the account's API keys and emits one work-order record with photo references, dispatch status, and technician follow-up. The review is an architecture decision record in code: the response is the decision surface, while the client keeps transport details in one small place.

Infrai fits this boundary because one key reaches both account key inventory and the PDF document capability through the same base URL. The key is read from `INFRAI_API_KEY`; no credential is stored in the repository.

## Start with the maintainer command

```sh
export INFRAI_API_KEY='set-this-in-your-shell'
go run .
curl http://localhost:8080/audit
```

The expected JSON contains `keys`, `work_orders`, and `review_document`. A key scope is a reach statement: `account.keys.list` can inspect the inventory, and `pdf.generate` can render the dated review. The local sample keeps the work-order fields domain-shaped instead of pretending they are Infrai request fields.

## The decision

The incumbent is a spreadsheet plus vendor console. A direct Go service was selected over keeping the spreadsheet as the system of record or adding a second vendor adapter. It gives one request boundary, explicit methods, envelope-first handling, and a deterministic place to test the access decision. The trade-off is that the service owns a small amount of record shaping; that is preferable to hiding operational meaning behind a generic wrapper.

`account.keys.list` is a GET with no body. `pdf.generate` is a POST using `markdown`, `page_size`, `orientation`, and `store`. Both calls use `Authorization: Bearer <key>` and `https://api.infrai.cc/v1`. The PDF call is exposed as `RenderReview`, so a dated document can be added without changing credentials or the transport contract.

The one operational gotcha is key rotation: never rotate the key serving this process. Create a temporary key for a rotation exercise, then retire that temporary key after the check. A newly created cleartext key is shown once by the API; store it because it cannot be retrieved a second time.

## Verify the business rule

The focused test proves that the selected key reaches key inventory and document rendering, while it does not reach an unrelated account read. It also proves that a business rejection is read from the `{ok, data, error, metadata}` envelope before status handling.

```sh
go test ./...
go build ./...
```

`VerifyWebhookSignature` is included for the webhook boundary when this service receives a registered delivery: it verifies the HMAC-SHA256 value with the supplied secret before accepting the body.

## Layout

`fieldservice_audit.go` contains the client, domain record, scope decision, and signature check. `cmd/fieldservice-audit/main.go` is the executable. The test names the access decision directly.

License: MIT.

## Production notes: Fieldservice Key Reach Audit

The snippet above stays copy-paste simple. Before you ship, a few **required** steps: The details below apply to Fieldservice Key Reach Audit.

**Account & key**

**Fieldservice Key Reach Audit:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together — no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.

**Fieldservice Key Reach Audit: PDF**
- **Fieldservice Key Reach Audit:** Generation draws on credit; large/complex documents cost more — watch `GET /v1/account/usage`.
