# Browser controller

A FastAPI-based server for browser automation and web scraping operations.

## Features

- **Session Management**: Create and manage multiple browser sessions
- **Navigation**: Navigate to URLs, go back, refresh pages
- **Interaction**: Click elements, input text, scroll pages
- **State Management**: Get page content, screenshots, and current state
- **Download Management**: Handle file downloads and track progress
- **Dropdown Support**: Get and select dropdown options

## Installation

1. Install dependencies:
```bash
pip install -r requirements.txt
```

2. Run the server from the service directory:
```bash
cd browser_controller
python launcher.py
```

The server will start on `https://localhost:8001`

## Windows Background Mode

For the executable, hidden background mode now works the same way as `computer_use`:

```batch
set BROWSER_USE_HIDE_CONSOLE=1
start "" /MIN dist\browser_controller.exe
```

Notes:
- the process still runs in the logged-in desktop session
- logs are written to `logs/browser_use.log` relative to the launch directory
- `run_executables.bat` now sets `BROWSER_USE_HIDE_CONSOLE=1` automatically before launch
- Linux executable runs use `run_executables.sh`, which starts or reuses a persistent Chromium CDP instance before launching the API service

## API Endpoints

### Session Management
- `POST /session/initiate` - Create a new browser session
- `POST /session/cleanup` - Clean up a specific session
- `GET /session/list` - List all active sessions
- `GET /session/count` - Get session count

### Navigation
- `POST /navigation/go_to_url` - Navigate to a URL
- `POST /navigation/go_back` - Go back in browser history
- `POST /navigation/refresh` - Refresh the current page
- `POST /navigation/scroll_to_text` - Scroll to specific text

### Interaction
- `POST /interaction/click_element` - Click on an element by index
- `POST /interaction/input_text` - Input text into an element
- `POST /interaction/scroll` - Scroll the page
- `POST /interaction/get_dropdown_options` - Get dropdown options
- `POST /interaction/select_dropdown_option` - Select dropdown option

### State
- `POST /state/get_page_content` - Get page content
- `POST /state/get_current_state` - Get current browser state

### Downloads
- `POST /download/get_status` - Get download status
- `POST /download/get_all` - Get all downloads
- `POST /download/get_progress` - Get download progress

## Configuration

Environment variables can be used to configure the browser:

- `BROWSER_HEADLESS` - Run browser in headless mode
- `BROWSER_DISABLE_SECURITY` - Disable security features
- `BROWSER_KEEP_ALIVE` - Keep browser alive
- `BROWSER_USER_DATA_DIR` - Custom user data directory
- `BROWSER_DOWNLOADS_PATH` - Custom downloads path
- `MAX_SESSIONS` - Maximum number of concurrent sessions

## Example Usage

1. Create a session:
```bash
curl -X POST "https://localhost:8001/session/initiate"
```

2. Navigate to a URL:
```bash
curl -X POST "https://localhost:8001/navigation/go_to_url" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com", "session_id": "your_session_id"}'
```

3. Get current state:
```bash
curl -X POST "https://localhost:8001/state/get_current_state" \
  -H "Content-Type: application/json" \
  -d '{"session_id": "your_session_id"}'
```

The response contains `result` (the structured page state) and `screenshot`
(the focused tab's viewport image as a base64 string, or `null` when unavailable).
`/state/get_page_content` returns only `result`, containing page text.

## API Documentation

Visit `https://localhost:8001/docs` for interactive API documentation.
