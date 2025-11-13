### BE Extension Template

- **Purpose**: Kickstart new BE extensions with a minimal, working template.
- **Includes**:
  - **CLI entrypoint** with a simple `build` command
  - **Local NATS responder** wired to an example handler
  - **HTTP proxy example** via `app-proxy` once installed

---

### Requirements

- **Go** (recent stable version)
- **NATS Server** (for local development)
- Optional: **NATS CLI** (`nats`) and **jq** for pretty-printing

Example install on macOS:

```bash
brew install nats-server nats-io/nats/nats jq
```

---

### Project structure (high-level)

```
extension/
  handlers/           # Add your feature handlers here
  commands/           # Map commands to handlers
  ...
config/               # Dev-time examples (see config section below)
utils/subjectbuilder/ # Subject parsing helpers
main.go               # Entrypoint (run/build)
extension.json        # Extension manifest
out/                  # Build artifacts
```

---

### Configuration

At runtime the extension reads `extension/config/config.yaml` (relative to the extension root). Create it by copying the example:

```bash
mkdir -p extension/config
cp config/config.example.yaml extension/config/config.yaml
```

Minimal config (only `loglevel` is required by the template):

```yaml
loglevel: "INFO"
```

Notes:
- Env vars can override config via `Viper` (dots replaced with underscores), e.g. `LOGLEVEL=DEBUG`.
- The `database` section in the example is illustrative; adapt it to your needs.

---

### Run locally

1) Start a local NATS server (in another terminal):

```bash
nats-server -p 4222
```

2) Run the extension:

```bash
go run main.go
```

On start/stop the extension publishes notifications on the `local` connection (see `constants.NatsConnectionUUID`).

---

### Try the example handler (NATS)

List models:

```bash
nats request local.myextension.get.api.example.models '' | jq .
```

Get a specific model by id:

```bash
nats request local.myextension.get.api.example.models.id.1 '' | jq .
```

Typical response:

```json
{
  "status": "success",
  "code": 200,
  "data": [
    {
      "id": "1",
      "name": "Example 1",
      "description": "This is the first example"
    }
  ]
}
```

---

### Try via HTTP (after install)

Once this extension is packaged and installed on the platform, requests are proxied under `app-proxy/<extension-id>`:

```bash
curl -H 'Authorization: Bearer <access_token>' \
  http://localhost:8080/app-proxy/myextension/api/example/models
```

```bash
curl -H 'Authorization: Bearer <access_token>' \
  http://localhost:8080/app-proxy/myextension/api/example/models/id/1
```

---

### Build a distributable

This packages the extension into the `out/` directory (artifact name depends on the builder):

```bash
go run main.go build
```

---

### Extend the template

- **Add a handler**: create a new file in `extension/handlers/` (see `examplehandler.go`).
- **Map a command**: update `extension/commands/commands.go` to include your command string → command enum.
- **Route subjects**: inside your handler, switch on `subject.AppSubject` or provide patterns like `get.api.<resource>.id.:id`.
- **Inject dependencies**: add fields to your handler struct (DB clients, third-party SDKs) and initialize them in `New...Handler()`.

Key constants are in `constants/constants.go` (e.g., `ExtensionID`, `NatsConnectionUUID`).

---

### Reference: example subjects handled

- **List**: `get.api.example.models`
- **Get by id**: `get.api.example.models.id.:id`

The connection prefix `local.myextension.` is added when you make requests via NATS locally.
