# wallidator-go

Wallet validator tool with Golang.

This service is just for demonstration purposes for a cryptocurrency wallet address validation API written in Go, supporting 50+ cryptocurrencies and networks.

## Features

- Validates wallet addresses per network using network-specific validators
- Simple HTTP API with a single POST endpoint
- Pluggable data source for currency/network metadata (JSON files or MySQL)
- Structured logging of requests and responses

## Quick start

Prerequisites:

- Go 1.24+ installed

Run the server:

```bash
go run ./main.go
```

The service starts on port 9000 by default.

- Health/welcome: GET `/` → "Welcome to Wallidator!"
- Validation: POST `/service`

## Configuration

Configuration lives in `config/config.go`.

- Data source:
  - Set `const Source = SourceDatabase` to load from MySQL (You need to load data from `./database-backup` in order to seed the database)
  - Set `const Source = SourceJSON` to load from JSON files in `./json`
- MySQL connection:
  - Configure `DBName`, `DBUser`, `DBPass`
- JSON files (when `SourceJSON`):
  - `./json/networks.json`
  - `./json/currencies.json`
  - `./json/currencynetwork.json`

Note: The code currently logs requests/responses and loads validators on startup.

## API

Base URL: `http://localhost:9000`

### Validate Address

- Method: POST
- Path: `/service`
- Request body (JSON):

```json
{
  "address": "string",
  "currencySymbol": "string",
  "networkSymbol": "string"
}
```

- Successful response (200, JSON):

```json
{
  "address": "string",
  "currency": {
    "name": "string",
    "symbol": "string"
  },
  "network": {
    "name": "string",
    "symbol": "string"
  },
  "isValidAddress": true,
  "message": "string"
}
```

- Error responses:
  - If request JSON is invalid: 400 with plain text body `Error: <details>`
  - If symbols are invalid/unsupported or currency does not exist on network: 400; `message` is set internally to one of:
    - `error: invalid network symbol`
    - `error: invalid currency symbol`
    - `error: the currency not supported currently`
    - `error: the network not supported currently`
    - `error: the currency does not exist on this network`

Example request:

```bash
curl -s -X POST http://localhost:9000/service \
  -H 'Content-Type: application/json' \
  -d '{
        "address": "0x00000000219ab540356cBB839Cbe05303d7705Fa",
        "currencySymbol": "ETH",
        "networkSymbol": "ETH"
      }'
```

Example successful response:

```json
{
  "address": "0x00000000219ab540356cBB839Cbe05303d7705Fa",
  "currency": {
    "name": "Ethereum",
    "symbol": "ETH"
  },
  "network": {
    "name": "Ethereum",
    "symbol": "ETH"
  },
  "isValidAddress": true,
  "message": ""
}
```

## Supported networks (symbols)

These symbols are mapped to validators internally:

- AE, ALGO, ARDR, ATOM, AVAX, BAND, BSC, BTC, BCH, BNB, BTS, ADA, EOS, HBAR, ICX, IOST, LSK, XLM, NANO, XEM, XRP, SC, STEEM, SYS, ZIL, RON, MATIC, LTC, ZEC, DASH, XMR, SOL, TRX, XTZ

Unsupported examples (rejected early): STX, MIOTA/IOTA, NXS

Validators are initialized in `data/validatorMappings.go`, and the request/response flow is handled in:

- Router and server: `main.go`
- Handler: `handlers/handlers.go`
- Request/response models: `models/request.go`, `models/response.go`
- Data loading and lookups: `data/load.go`, `data/finder.go`
- Errors: `customerrors/errors.go`

## Development

- Install dependencies:

```bash
go mod tidy
```

- Run:

```bash
go run ./main.go
```

## Notes

- The server logs requests and responses in a pretty-printed form.
- If you use the database source, ensure the tables `network`, `currency`, and `currencynetwork` exist and match the fields used in `data/load.go`.
