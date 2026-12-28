# consul-acl-sync

Compares the ACL policies and tokens given as JSON on standard input with Consul,
and writes the ones that differ.

## Usage

```bash
$ export CONSUL_HTTP_ADDR=http://consul.example.com:8500 CONSUL_HTTP_TOKEN=...
$ consul-acl-sync < acl.json          # print the differences
$ consul-acl-sync -apply < acl.json   # make the changes
```

```
http://consul.example.com:8500: 2 change(s), 1 unmanaged
create policy config-write: rules "key_prefix \"config/\" { policy = \"write\" }"
update token 3b2a1c00-0000-4000-8000-000000000001 ("web app token"): policies [] -> [web-read]
unmanaged policy old-app
```

Exit status:

- `0`: Consul matches the input
- `1`: there are differences; with `-apply`, there still are after the writes
- `2`: an error occurred

## Input

```json
{
  "policies": [
    {
      "name": "web-read",
      "description": "Read access for the web app",
      "rules": "key_prefix \"web/\" { policy = \"read\" }"
    }
  ],
  "tokens": [
    {
      "accessor_id": "3b2a1c00-0000-4000-8000-000000000001",
      "secret_id": "9f1c7d00-0000-4000-8000-000000000001",
      "description": "web app token",
      "policies": ["web-read"]
    }
  ]
}
```

A policy may also have `datacenters`, a list of names. A field that the tool does
not know is an error.

- A policy is identified by `name`, a token by `accessor_id`.
- `accessor_id` and `secret_id` are both required, so that a token deleted by
  accident is created again as the same token.

## Behaviour

- Nothing is ever deleted. A policy or token that exists only in Consul is
  printed as `unmanaged` and counts as a difference. The policies that
  Consul creates itself are not reported, and neither is the anonymous token
  while nothing is granted to it.
- The initial management token is reported until it is declared like any other
  token, with `global-management` as its policy.
- A token gets exactly the declared policies. Roles, service identities, node
  identities and templated policies cannot be declared, so a token that has any
  is a difference, and `-apply` removes them.
- A token whose secret differs, or that is local or expires, is a difference.
  Consul does not let an update change these, so `-apply` does not end with `0`.
  Delete the token, and `-apply` creates it as declared.
- A secret is never printed; everything else that changes is.
- Rules are compared as they are written, whitespace included. The order of
  `policies` and `datacenters` makes no difference.
- A policy or token that someone else writes during a run may be overwritten,
  because the ACL API has no check-and-set.
- `-apply` prints the differences, makes the changes, then reads Consul again and
  prints what still differs.
- A run that fails midway keeps the changes made so far. Running it again makes
  the rest.
- Runs do not lock each other out. Start them one at a time, or an older input
  may be applied last.

## Requires

`CONSUL_HTTP_TOKEN` needs `acl:write`, even without `-apply`: Consul hides the
secrets from a token that has only `acl:read`.

## License

This project is licensed under the [MIT License](./LICENSE).
