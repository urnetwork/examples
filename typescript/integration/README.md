# TypeScript service integration

[Installation](../README.md) · [Integration](README.md) · [Sockets](../socket/README.md) · [Messages](../messages/README.md) · [Provider](../provider/README.md) · [Embed](../embed/README.md)

Only the authenticated service backend holds `URNETWORK_ROOT_JWT`. The app receives a scoped JWT with an assigned `client_id`. Hosted sockets and native-companion messaging use that same credential boundary; the companion is an app-side process and never holds the root JWT. Follow the [shared integration contract](../../INTEGRATION_CONTRACT.md) for provisioning and ownership checks.

## Hosted socket client setup

**SDK package:** the project pins [`@urnetwork/sdk`](https://www.npmjs.com/package/@urnetwork/sdk) 2026.12.22-1131888770 from npm and imports it as `urnetwork`, its new name, which isn't published yet. To use your own build, see [local builds](../README.md#github-and-local-builds).

The reusable bootstrap is [client.mjs](client.mjs), and [main.ts](main.ts) is its runnable integration entry point. `clientConfig(process.env, hosted)` requires `URNETWORK_CLIENT_JWT` and `URNETWORK_INSTANCE_ID` and overrides any `byJwt`/`instanceId` values in the JSON file. `openDevice(URNetwork, config)` initializes WASM, waits for hosted RPC connectivity, selects a location and returns a session whose `close()` closes the Device and runtime.

Use Node 24+. Run from `typescript/integration`:

```sh
npm install
npm run check
npm run self-test
```

The self-test initializes and closes real SDK WASM without credentials.

Create an absolute-path JSON file with the hosted Device settings issued by your hosting service:

```json
{
  "apiUrl": "https://api.bringyour.com",
  "platformUrl": "wss://connect.bringyour.com",
  "proxyUrl": "your-hosted-device-websocket-url",
  "signedProxyId": "your-hosted-device-HMAC-auth-token"
}
```

```sh
export URNETWORK_DEVICE_CONFIG='/absolute/path/to/device.json'
export URNETWORK_CLIENT_JWT='scoped-client-jwt-from-your-service'
export URNETWORK_INSTANCE_ID='the-actual-hosted-device-instance-uuid'
npm start
```

All three environment variables are required for this entry point. `URNETWORK_INSTANCE_ID` must identify the actual hosted process; use the stable ID supplied by your hosting service. The scoped JWT and signed proxy credential are distinct secrets. Keep the configuration private. The allocator below issues client credentials; it does not create the hosted proxy or supply its WebSocket URL, signed proxy ID or instance ID.

The Node [socket program](../socket/README.md) uses this same environment merge. The [JavaScript browser form](../../javascript/socket/README.md#run-the-browser) instead requires all six JSON fields, including `byJwt` and `instanceId`, because it does not read shell environment variables.

## Messaging client setup

[Messages](../messages/README.md) uses Node 24 and a provider-capable native companion through the SDK's extension RPC transport. Follow the [companion setup guide](../../javascript/integration/companion/README.md) for the native build, configuration file, token, loopback address and optional browser Origin.

The reusable [companion.mjs](companion.mjs) helper exports `openMessageDevice(URNetwork, config, token)`. Merge `URNETWORK_CLIENT_JWT` and `URNETWORK_INSTANCE_ID` with `clientConfig` as above, and supply `URNETWORK_COMPANION_TOKEN` separately. The messaging JSON contains `apiUrl`, `platformUrl` and `companionUrl`. It does not need a hosted proxy credential. The companion and Node controller must use the same client JWT and persisted instance ID.

`openMessageDevice` returns a connecting Device so the message controller can install peer/state listeners **before initial RPC sync**. The controller then waits for connectivity and opens subprotocol `4096`. A reconnect invalidates the subscription; watch its `closed` Promise, close it and create a fresh subscription before retrying. The example exits on transport failure so it cannot mistake a stale subscription for a live receiver.

The full native `DeviceLocal` owns the provider transport. The JS/TS application owns URMS encoding, decoding, target selection and ACK correlation. Hosted socket proxies retain their existing restrictions and explicitly reject subprotocol messaging. The backend allocator below only issues the app's scoped identity; it does not run or authorize the local companion.

## Backend allocator

The server-only executable is [allocator.ts](server/allocator.ts), [package.json](server/package.json) and [tsconfig.json](server/tsconfig.json). Node 22+ is required. TypeScript compiles the server to `dist/allocator.js`; HTTP uses built-in `fetch`. Run these commands from `typescript/integration/server`:

```sh
npm ci
npm run build
node dist/allocator.js --self-test
```

`--self-test` needs no credentials or network; dependency installation and compilation may download build inputs. It checks first allocation versus reissue, invalid service-user/client-ID arguments, private mapping persistence and response parsing.

Configure the backend process and invoke the allocator with a service-user key supplied internally after your service authenticates that user:

```sh
umask 077
mkdir -p /absolute/path/to/private-service-state
chmod 700 /absolute/path/to/private-service-state
export URNETWORK_CLIENT_MAP='/absolute/path/to/private-service-state/clients.json'
export URNETWORK_API_URL='https://api.bringyour.com'
export URNETWORK_ROOT_JWT='backend-root-jwt-from-your-secret-store'
node dist/allocator.js user:alice
```

Replace the example state directory with an absolute, service-owned path. `URNETWORK_ROOT_JWT` and `URNETWORK_CLIENT_MAP` are required. `URNETWORK_API_URL` is optional and defaults to the HTTPS origin shown; explicit localhost HTTP is accepted only for a test/mock endpoint. The allocator appends `/network/auth-client` itself.

`user:alice` means the authenticated service user `alice`. The backend constructs this `user:<service-user-id>` key; it is never a URnetwork client ID or an untrusted request field. The allocator accepts exactly one such key, owns the mapping and accepts no caller-selected client ID. A new key omits `client_id` and `source_client_id` from the request; another invocation for the same key reissues only its stored `client_id`.

An exclusive per-map lock covers provisioning and an atomic private map update. The mapping stores client IDs, not JWTs. On success the allocator writes JSON containing `client_id` and `by_client_jwt` to stdout. Capture that result inside the authenticated backend and hand only the scoped credential to the authorized app as `URNETWORK_CLIENT_JWT`; keep tokens out of ordinary logs. See the [shared contract](../../INTEGRATION_CONTRACT.md#runnable-backend-allocators) for locking, key validation and configuration details.
