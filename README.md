# soiltemp-openclaw

A Go CLI and [OpenClaw](https://github.com/openclaw) skill that fetches real-time soil temperature readings for any US ZIP code.

It resolves ZIP codes to coordinates via the [Open-Meteo Geocoding API](https://open-meteo.com/en/docs/geocoding-api), then fetches the latest hourly soil temperatures at four depths (0, 6, 18, and 54 cm) from the [Open-Meteo Forecast API](https://open-meteo.com/en/docs). No API key required.

## Prerequisites

- [Go](https://go.dev/dl/) 1.26+

## Install

```sh
go install github.com/kevinmcmahon/soiltemp-openclaw/cmd/soiltemp@latest
```

Or build from source:

```sh
git clone https://github.com/kevinmcmahon/soiltemp-openclaw.git
cd soiltemp-openclaw
make build    # produces dist/soiltemp
```

## Usage

```sh
soiltemp -zip 60201
```

```json
{"zip":"60201","latitude":42.045883,"longitude":-87.698616,"timezone":"America/Chicago","time":"2026-03-11T09:00","unit":"fahrenheit","soil_temperature_0cm":37.4,"soil_temperature_6cm":38.2,"soil_temperature_18cm":39.8,"soil_temperature_54cm":37.5}
```

### Options

```
-zip string     5-digit US ZIP code, e.g. 60201 (required)
-unit string    temperature unit: c|celsius|f|fahrenheit (default "f")
-timeout dur    request timeout (default 10s)
-pretty         pretty-print JSON
```

### Examples

```sh
# Celsius output
soiltemp -zip 10001 -unit c

# Pretty-printed
soiltemp -zip 90210 -pretty

# Custom timeout
soiltemp -zip 60201 -timeout 30s
```

## OpenClaw Skill

This project includes an [OpenClaw](https://github.com/openclaw) skill definition at `skills/soiltemp/SKILL.md`. Install it with:

```sh
make install-skill
```

The skill teaches Claude to run the `soiltemp` CLI when a user asks about soil temperature for a US ZIP code.

## Development

Run `make help` to see all available targets:

```
make build          Build the static binary to dist/
make run            Fetch soil temp for ZIP 60201
make fmt            Run all formatters (gofumpt, goimports)
make lint           Run all linters (vet, gofumpt, goimports, ineffassign, errcheck, staticcheck)
make sec            Run security scanners (gosec, govulncheck)
make test           Run unit tests
make ci             Run the full pipeline (build + lint + sec + test)
make clean          Remove build and coverage artifacts
```

## Project Layout

```
cmd/soiltemp/       CLI entrypoint
soiltemp/           Core library (client, types, helpers)
skills/soiltemp/    OpenClaw skill definition
```

## License

[MIT](LICENSE)
