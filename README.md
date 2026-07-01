# Subfinder-plus

Subfinder-plus is a Subfinder-compatible binary for passive subdomain discovery.

It keeps the upstream Subfinder command-line syntax and adds local source behavior intended to work better with no-key or free-tier discovery sources.

## Quick Start

Show help:

```sh
subfinder-plus -h
```

Check the version:

```sh
subfinder-plus -version
```

Find subdomains for one domain:

```sh
subfinder-plus -d example.com
```

Emit JSONL output for scripts and wrappers:

```sh
subfinder-plus -d example.com -json -silent
```

Use a specific source list:

```sh
subfinder-plus -d example.com -json -silent -sources rapiddns,hackertarget,anubis,waybackarchive,hudsonrock
```

Use all available sources:

```sh
subfinder-plus -d example.com -json -silent -all
```

## Common Flags

```text
-d, -domain              Domain to enumerate
-dL, -list               File containing domains to enumerate
-sources, -s             Comma-separated source list
-all                     Use all sources
-json, -oJ               Write JSONL output
-silent                  Print only results
-o, -output              Write output to a file
-ls, -list-sources       List available sources
-timeout                 Per-source timeout in seconds
-max-time                Maximum enumeration time in minutes
-version                 Show version
```

The CLI is intended to remain compatible with upstream ProjectDiscovery Subfinder.

## Output

Plain output:

```text
www.example.com
api.example.com
mail.example.com
```

JSONL output with `-json`:

```json
{"host":"www.example.com","input":"example.com","source":"rapiddns"}
{"host":"api.example.com","input":"example.com","source":"hackertarget"}
```

Each JSON line includes the discovered `host`, the original `input`, and the source that returned it.

## Sources

List available sources:

```sh
subfinder-plus -ls
```

Sources marked with `*` require an API key. Sources marked with `~` can work without a key but may return better results with one.

Useful no-key/free-tier sources include:

```text
anubis
hackertarget
hudsonrock
rapiddns
waybackarchive
```

Source availability depends on third-party services. A source can return no results, rate-limit requests, or change behavior without a Subfinder-plus release.

## API Keys

Subfinder-plus uses the same provider config mechanisms as upstream Subfinder:

```sh
subfinder-plus -pc provider-config.yaml -d example.com -json -silent
```

Example `provider-config.yaml`:

```yaml
securitytrails:
  - YOUR_SECURITYTRAILS_API_KEY
urlscan:
  - YOUR_URLSCAN_API_KEY
certspotter:
  - YOUR_CERTSPOTTER_API_KEY
```

You can also set provider config with:

```sh
SUBFINDER_PROVIDER_CONFIG=/path/to/provider-config.yaml
```

## Troubleshooting

If no results are returned, run with verbose output:

```sh
subfinder-plus -d example.com -sources rapiddns -v
```

If a source is rate-limited, try a smaller source list or wait before retrying:

```sh
subfinder-plus -d example.com -json -silent -sources rapiddns,hackertarget
```

If config file errors appear, create the Subfinder config directory for your platform or pass an explicit provider config path with `-pc`.

If JSON parsing fails in a wrapper, make sure `-json` is enabled and stderr is handled separately from stdout.

## Attribution

Subfinder-plus is based on [ProjectDiscovery Subfinder](https://github.com/projectdiscovery/subfinder). Keep the original license and disclaimer files with redistributed copies.

See [LICENSE.md](LICENSE.md), [DISCLAIMER.md](DISCLAIMER.md), and [THANKS.md](THANKS.md).
