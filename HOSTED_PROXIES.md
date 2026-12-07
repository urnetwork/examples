# Hosted proxies with unique exit IPs

A hosted proxy is a URnetwork device that runs on URnetwork's proxy hosts. Your programs reach it through ordinary proxy URLs: HTTPS on every plan, and SOCKS5 and WireGuard on Pro. You create one with `proxy_config` on `POST /network/auth-client`.

By default a hosted proxy spreads its traffic over several providers at once, and separately created proxies draw from the same provider pool. So two proxies can exit from the same IP address, and one proxy's exit can change between requests.

With `"unique_exit": true`, each proxy exits through **one** provider whose egress IP no other active unique-exit proxy of your network uses. It keeps that exit until the provider fails or you rotate it. N unique-exit proxies give you N distinct exit IPs at the same time.

For browser sessions and sign-ins that need one consumer-ISP IP from start to finish, add `"exit_class": "residential"` and `"unique_exit_replace": "strict"`: see [Residential exits for browser sessions](#residential-exits-for-browser-sessions).

Runnable programs that do everything below:
- [Python](python/hosted-proxy/README.md)
- [TypeScript](typescript/hosted-proxy/README.md)

## Plan and limits

- **Pro only.** On a free network the create is refused with `error.upgrade_required`, and the proxy is not created.
- **Caps:** a Pro network holds up to **20** active hosted proxies, or **1,000** on Pro (Founder), and creates up to **20 a minute**. Networks that subscribed to Pro before its cap went from 1,000 to 20 keep 1,000 as Pro (Founder). Unique-exit proxies count toward the same cap and rate as any hosted proxy. A refused create uses neither.
- **Uniqueness:** an exit is unique within your network by its exact IPv4 address, or its IPv6 /64. It isn't exclusive: the unique-exit proxies of up to two other customers, and other URnetwork traffic, can use the same exit.
- **Location:** a unique exit picks its own provider. Give a country, region, city, group or best available location, not one provider's `client_id`.
- **Rotation:** a proxy may rotate once a minute and 60 times a day. A rotate never moves to an exit the proxy left in the last 24 hours. Rotates spend neither the proxy cap nor the create rate.
- **Supply:** if no healthy provider with an unused egress IP exists in the location you ask for, the create is refused with `error.no_unique_supply`. Try a wider location, or best available.

## Walkthrough with curl

Hosted proxies are created with the network credential, which only your backend holds. The examples use `jq` to read the JSON.

```sh
export URNETWORK_ROOT_JWT='your-network-credential'
API=https://api.bringyour.com
AUTH=(-H "Authorization: Bearer $URNETWORK_ROOT_JWT" -H 'Content-Type: application/json')
```

**1. Create a unique-exit proxy.** `best_available` draws the exit from any location; use `"country_code": "de"` in `initial_device_state` instead to pick a country.

```sh
curl -sS "$API/network/auth-client" "${AUTH[@]}" -d '{
  "description": "unique exit 1",
  "device_spec": "curl",
  "proxy_config": {
    "unique_exit": true,
    "initial_device_state": {"location": {"connect_location_id": {"best_available": true}}}
  }
}' > proxy1.json
jq '{client_id, exit: .proxy_config_result.exit}' proxy1.json
```

The result's `proxy_config_result` carries the proxy URLs and its `exit`:

```json
{
  "client_id": "019a…",
  "exit": {
    "exit_id": "019a…",
    "country_code": "de",
    "region": "Berlin",
    "city": "Berlin",
    "exit_since": "2026-11-05T19:00:00Z",
    "state": "assigned",
    "replace_mode": "auto"
  }
}
```

- **`exit_id`** is an opaque id. It stays the same while the proxy keeps one exit, changes when the proxy moves to a new one, and is absent while it has none.
- **`state`** is one of:
  - `assigned`: the proxy runs on its exit;
  - `replacing`: the exit failed, and the proxy waits for a new one;
  - `no_supply`: the exit failed, and no other unique exit is available in the location yet;
  - `pending`, for a [strict](#residential-exits-for-browser-sessions) proxy only: its new exit, after a create or a rotate, isn't confirmed yet, and the proxy carries nothing until it is.
- **`state_reason`** comes with `replacing` or `no_supply` and says why: `offline`, `unreachable`, `verdict`, `collision`, `cap`, `manual` or `no_supply`, and for a [residential or strict](#residential-exits-for-browser-sessions) proxy also `exit_class` or `ip_changed`.
- **`replace_mode`** is the proxy's `unique_exit_replace`: `auto`, `manual` or `strict`.
- **`exit_class`** is `residential` for a proxy created with `exit_class`, and absent otherwise.
- **The exit IP** is never returned by the API. You see it through a request over the proxy, as in the next step.

**2. Send a request through the proxy.** The HTTPS proxy URL already carries the proxy's token in its host name:

```sh
curl -sS -x "$(jq -r .proxy_config_result.https_proxy_url proxy1.json)" https://api.ipify.org; echo
```

On SOCKS5 the token is the username, and any password works. Use a placeholder such as `x`, because some clients send no credentials at all without one:

```sh
TOKEN=$(jq -r .proxy_config_result.auth_token proxy1.json)
HOST=$(jq -r .proxy_config_result.proxy_host proxy1.json)
PORT=$(jq -r .proxy_config_result.socks_proxy_port proxy1.json)
curl -sS -x "socks5h://$TOKEN:x@$HOST:$PORT" https://api.ipify.org; echo
```

**3. Create more and compare.** Each unique-exit proxy reports a different IP:

```sh
for i in 2 3; do
  curl -sS "$API/network/auth-client" "${AUTH[@]}" -d "{\"description\": \"unique exit $i\", \"device_spec\": \"curl\",
    \"proxy_config\": {\"unique_exit\": true, \"initial_device_state\": {\"location\": {\"connect_location_id\": {\"best_available\": true}}}}}" \
    > "proxy$i.json"
done
for i in 1 2 3; do curl -sS -x "$(jq -r .proxy_config_result.https_proxy_url "proxy$i.json")" https://api.ipify.org; echo; done
```

To create many, stay under 20 a minute: on Pro (Founder), 1,000 proxies take about 50 minutes.

**4. List your proxies and their exits.** Each listed client carries its `exit` beside `proxy_client`:

```sh
curl -sS "$API/network/proxies" -H "Authorization: Bearer $URNETWORK_ROOT_JWT" \
  | jq '.clients[] | {client_id, exit}'
```

**5. Rotate a proxy to a new unique exit.** It keeps its URLs and credentials; its `exit_id` and `exit_since` change.

```sh
curl -sS "$API/network/proxy/rotate-exit" "${AUTH[@]}" \
  -d "{\"client_id\": \"$(jq -r .client_id proxy1.json)\"}" | jq '.exit // .error'
```

Rotating needs the network credential or an API key; a client's token gets HTTP 403.

**6. Remove proxies you no longer need**, so they stop counting toward the cap:

```sh
for i in 1 2 3; do
  curl -sS "$API/network/remove-client" "${AUTH[@]}" -d "{\"client_id\": \"$(jq -r .client_id "proxy$i.json")\"}"
done
```

## When an exit fails

- **`auto` (the default):** when a proxy's provider goes offline or fails its checks, the server assigns a new unique exit after a short grace, and `exit_id` and `exit_since` change. Until then the proxy still reports its old exit as `assigned`. Replacements are limited per hour: past the limit, `state` is `replacing` with `state_reason` `cap`, and the proxy is retried later. If no other unique exit is available yet, `state` is `no_supply`, and the proxy is retried automatically.
- **`manual`:** for session-sticky work, add `"unique_exit_replace": "manual"` to `proxy_config`. A failed exit then waits in `replacing` until you rotate the proxy. `manual` doesn't block traffic: if the provider comes back, even on a different address, traffic flows through it again.
- **`strict`:** `manual` that also stops traffic. The proxy checks, through its own tunnel, that its exit still answers from the address it was pinned to, and stops carrying traffic once a check finds the exit failing or on another address. See [Residential exits for browser sessions](#residential-exits-for-browser-sessions).

## Residential exits for browser sessions

Sites often limit sign-ins when an account's IP changes mid-session, or when it comes from a hosting or datacenter network. A standard hosted proxy can do both: it spreads its connections over several providers, and some providers are on hosting networks. Three `proxy_config` options, all Pro, give a browser session one consumer-ISP IP from start to finish:

| Option | What it does |
| --- | --- |
| `"exit_class": "residential"` | Every exit the proxy uses is on a consumer ISP (home broadband or mobile). With or without `unique_exit`. |
| `"exit_location_ids": [...]` | With `unique_exit` only: the exit is drawn from any of up to 64 country, region or city location ids, in place of `initial_device_state`'s location, which is still required. |
| `"unique_exit_replace": "strict"` | With `unique_exit`: the proxy stops carrying traffic when a check finds the exit failing or on another address. |

**What counts as residential.** URnetwork classifies both addresses of a provider with its own IP database: the one the provider connects from, and the one its traffic leaves from, as URnetwork's exit check saw it in the last 24 hours. Both must be on a consumer ISP, and neither may be flagged as a VPN, proxy or Tor address. Without `unique_exit`, a residential proxy still spreads its connections over several residential exits, so its IP can change during a session.

**No fallback.** A residential proxy never gets another kind of exit. With no residential exit free in the location, the create is refused and nothing is created (`no_residential_supply`, or `no_unique_supply` with `unique_exit`), and neither the cap nor the rate is spent. A running proxy that finds no residential exit has none, and its requests fail.

**auto, manual and strict.** With `exit_class`:
- `auto` replaces a failed exit after a short grace, with a new IP, and replaces an exit that stops counting as residential, or that answers from a new address, at the first check that finds it.
- `manual` holds a failed exit (`replacing`, `state_reason` `manual`) until you rotate it, and doesn't block traffic: if the provider comes back, even on another address, traffic flows through it again. An exit that no longer counts as residential also keeps carrying traffic until you rotate it.
- `strict` holds it too, and also stops traffic: once a check finds the exit offline, unreachable, answering from another address or no longer residential, the proxy refuses new connections and ends open ones. It starts again on its own only once the reason has cleared and a check finds the pinned address (`state` back to `assigned`). Only a rotate moves it to a new exit.

**Strict in practice.** A strict proxy checks its exit every 15 to 20 seconds while it carries traffic. After 10 minutes without traffic it checks once a minute, and when traffic starts again, the next check comes within about 20 seconds. While it is stopped, it checks every 15 to 20 seconds. An address change is caught at the next check: until then, traffic can leave from the new address, for up to about 20 seconds, or longer if the exit is slow to answer. Other failures, such as a failed quality check or an exit that no longer counts as residential, are found by URnetwork's regular checks of every exit, which can take much longer.

A strict exit is held as soon as its failure is seen, without the short grace that `auto` waits. It shows `state` `replacing`, which can take a minute or two to appear, with the failure as its `state_reason`, never `manual`: for example `offline`, `unreachable`, `verdict` (a failed quality check), `ip_changed` (the exit answered from another address) or `exit_class` (it no longer counts as residential).

After a create, a strict proxy carries nothing until its first confirm, and its exit is `pending` until then, so a first request may wait or fail: retry it after a few seconds. The same goes for the first request after a long pause. After a rotate, the old exit can still carry traffic for up to about 20 seconds; then the proxy moves, and carries nothing until it has confirmed the new exit, which is `pending` until then.

### Walkthrough

This continues the curl walkthrough above, with the same `API` and `AUTH`.

**1. Look up the states' location ids.** For the US East, for example, the Northeast and South Atlantic states. `/network/find-provider-locations` answers a state as a `region`; a state with no providers right now is left out:

```sh
EAST=("Maine" "New Hampshire" "Vermont" "Massachusetts" "Rhode Island" "Connecticut"
  "New York" "New Jersey" "Pennsylvania" "Delaware" "Maryland" "District of Columbia"
  "Virginia" "West Virginia" "North Carolina" "South Carolina" "Georgia" "Florida")
for state in "${EAST[@]}"; do
  curl -sS "$API/network/find-provider-locations" "${AUTH[@]}" -d "{\"query\": \"$state\"}" \
    | jq -r --arg s "$state" '.locations[]
        | select(.location_type == "region" and .country_code == "us" and .name == $s)
        | .location_id'
done | jq -R . | jq -s . > east.json
jq length east.json
```

**2. Create one proxy for one browser profile:** residential, strict, with a unique exit in any of those states.

```sh
jq -n --slurpfile ids east.json '{
  description: "browser profile 1",
  device_spec: "curl",
  proxy_config: {
    unique_exit: true,
    unique_exit_replace: "strict",
    exit_class: "residential",
    exit_location_ids: $ids[0],
    initial_device_state: {country_code: "us"}
  }
}' > profile1-request.json
curl -sS "$API/network/auth-client" "${AUTH[@]}" -d @profile1-request.json > profile1.json
jq '.error // {client_id, exit: .proxy_config_result.exit}' profile1.json
```

The exit reports `"replace_mode": "strict"` and `"exit_class": "residential"`.

**3. Check the exit IP before you sign in.** A strict proxy carries nothing until its first confirm, so the check retries:

```sh
PROXY=$(jq -r .proxy_config_result.https_proxy_url profile1.json)
for i in 1 2 3 4 5 6; do curl -sS -x "$PROXY" https://api.ipify.org && break; sleep 10; done; echo
```

**4. Rotate an exit you don't want before you sign in**, with step 5 of the walkthrough above. The proxy moves to the new exit within about 20 seconds, and the new exit is residential too: check the IP again, as in step 3, and sign in once it shows the new exit.

**5. Watch the exit during the session.** If the proxy stops carrying traffic, its `exit` says why:

```sh
curl -sS "$API/network/proxies" -H "Authorization: Bearer $URNETWORK_ROOT_JWT" \
  | jq --arg id "$(jq -r .client_id profile1.json)" '.clients[] | select(.client_id == $id) | .exit'
```

Wait for its `state_reason` to clear, for example for the pinned address to answer again after `offline`, `unreachable` or `ip_changed`, or rotate and sign in again from the new exit.

### Best practice

- One unique-exit proxy per browser profile, created with `exit_class`, `exit_location_ids` and `strict`. Your profiles then never share an exit with each other, though the exit isn't reserved for you.
- Check the exit IP through the proxy at the start of every session.
- Rotate an exit you don't want, for example one a site has challenged before, before you sign in.
- Keep one proxy for the whole session; don't use standard (non-unique) proxies for sign-ins.

[residential_lock.py](python/hosted-proxy/residential_lock.py) does steps 1 to 3 in Python: `python residential_lock.py --keep` (see its [README](python/hosted-proxy/README.md#residential-exits-one-ip-per-browser-session)).

For your own clients that pick providers, `POST /network/find-providers2` takes the same `"exit_class": "residential"` (Pro). Send the network credential or an API key with that request, as `"${AUTH[@]}"` does: it is answered for the network the credential names, and without one, or for a network not on Pro, it answers HTTP 200 with `error.upgrade_required` and no providers.

## Errors

A refusal is an `error` object with a `message` and flags, with HTTP status 200. Only a request that asks for x402 terms (`X-UR-X402: 1`) gets HTTP 402 with the terms for a Pro month instead of an `upgrade_required` refusal: x402 v2 in the `PAYMENT-REQUIRED` header, v1 in the body. x402 clients refuse a payment over $1 by default, so raise your client's per-payment cap to the price before it pays ([ur.io/agents.md](https://ur.io/agents.md) has the setting for each client). A client with a $1 per-payment cap it cannot raise can still buy data: `data_256gib`, 256 GiB for $0.75 at `POST /x402/purchase`, is the pack for clients with a $1 per-payment cap. It adds data only: it does not lift a limit that a Pro month lifts.

When you create a proxy (`/network/auth-client`):
- **`client_limit_exceeded: true`:** the cap of active proxies (20, or 1,000 on Pro (Founder)), or the rate of 20 a minute. For the rate, wait a minute and try again.
- **`no_unique_supply: true`:** no unused egress IP in that location right now; with `exit_class`, no unused residential one. Add locations, or try later.
- **`no_residential_supply: true`:** `exit_class` without `unique_exit`, and no residential exit in that location right now. Try another location, or later.
- **`upgrade_required: true`:** `unique_exit` or `exit_class` on a network that is not on Pro.
- **Refused with a message:** the location names one provider; `unique_exit_replace` isn't `auto`, `manual` or `strict`; `exit_class` isn't `residential`; or `exit_location_ids` comes without `unique_exit`, names more than 64 locations, or names an unknown one.

When you rotate (`/network/proxy/rotate-exit`):
- **`rate_limited: true`:** the proxy rotated in the last minute, or 60 times today.
- **`no_unique_supply: true`:** no other unique exit is available in the location (with `exit_class`, no other residential one), so the proxy keeps its current exit.
- **"Not a unique-exit proxy of this network.":** the `client_id` is not one of your unique-exit proxies.
