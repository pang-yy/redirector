# Redirector

## Getting Started

### Run Locally

1. Run the application:
    ```bash
    go run .
    ```
2. The server will start on `http://localhost:10000`.

### Run with Docker

1. Build the image:
    ```bash
    ./setup.sh
    ```
2. Start the container:
    ```bash
    docker compose up -d
    ```
    - *Note: If not using a reverse proxy, map a port to `10000` in `compose.yaml`.*

## Browser Settings

Set up a custom search engine to enable redirects:
- Name: `Redirect`
- Shortcut: `h` (or any preferred key)
- URL: `http://localhost:10000?q=%s` (or `https://<your_url>?q=%s`)

**Usage**

Input the shortcut, a space, and the token into the address bar (e.g., `h gg`).

## Add Redirects

New entry will pick up automatically by [watcher.go](watcher.go).

- Add a new line to [list.txt](data/list.txt) using the following format:
    ```
    <token> <url>
    ```
- Example: `gg https://google.com`
