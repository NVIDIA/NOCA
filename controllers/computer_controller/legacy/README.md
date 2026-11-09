# Computer Control API - Refactored

This is the refactored version of the Computer Control API, organized into a clean, modular structure.

## Project Structure

```
computer_use/
├── __init__.py                 # Package initialization
├── main.py                     # FastAPI app initialization and routes
├── run_server.py              # Launcher script
├── README.md                  # This file
├── core/                      # Core configuration and lifecycle
│   ├── __init__.py
│   ├── config.py             # Configuration and constants
│   └── lifespan.py           # FastAPI lifespan management
├── models/                    # Data models
│   ├── __init__.py
│   └── schemas.py            # Pydantic models
├── services/                  # Business logic services
│   ├── __init__.py
│   ├── clipboard_service.py  # Stateless system clipboard access
│   ├── input_controller.py   # Low-level input operations
│   └── screenshot_service.py # Capture, bounded temporary retention, and zoom
├── api/                       # API route handlers
│   ├── __init__.py
│   ├── clipboard_routes.py  # Stateless clipboard endpoints
│   ├── health_routes.py     # Liveness and readiness endpoints
│   ├── mouse_routes.py       # Mouse-related endpoints
│   ├── keyboard_routes.py    # Keyboard-related endpoints
│   ├── screenshot_routes.py  # Screenshot-related endpoints
│   └── debug_routes.py       # Debug/testing endpoints
└── utils/                     # Utility functions
    ├── __init__.py
    ├── decorators.py         # Error handling decorators
    └── validators.py         # Validation utilities
```

## Key Improvements

### 1. **Modular Architecture**
- **Single Responsibility**: Each module has a clear, focused purpose
- **Separation of Concerns**: Business logic, API routes, and utilities are separated
- **Easy Navigation**: Clear file structure makes it easy to find specific functionality

### 2. **Enhanced Maintainability**
- **Isolated Changes**: Modifications to one area don't affect others
- **Clear Dependencies**: Import structure makes dependencies explicit
- **Testable Components**: Each service can be unit tested independently

### 3. **Better Organization**
- **Logical Grouping**: Related functionality is grouped together
- **Consistent Naming**: Clear, descriptive file and function names
- **Documentation**: Each module has clear docstrings and comments

## Running the Application

### Option 1: Using the launcher script
```bash
cd computer_use
python run_server.py
```

On Windows, the service supports a hidden background mode that keeps it in the logged-in desktop session while hiding its console window:

```batch
set COMPUTER_USE_HIDE_CONSOLE=1
set COMPUTER_USE_RELOAD=0
python run_server.py
```

This mode is intended for an unlocked user desktop. It is not designed for Session 0, Windows services, or locked-screen automation.

### Option 2: Using uvicorn directly
```bash
cd computer_use
uvicorn main:app --host 0.0.0.0 --port 8000 --reload
```

## Configuration

### Screenshots

The screenshot endpoint captures the current screen and returns the raw PNG as
base64. Computer Use does not parse screenshots or call an external parser
service.

`GET /screenshot/` returns:

```json
{
  "status": "success",
  "screenshot": "<base64_png>",
  "screenshot_id": "shot_<opaque_id>"
}
```

`GET /screenshot/screen` returns only the current dimensions:

```json
{"width": 1920, "height": 1080}
```

The service keeps the newest 128 captured PNGs in a process-local temporary
directory. Capturing screenshot 129 evicts and deletes the oldest PNG. The
entire store is deleted during clean shutdown and is also lost on process or
machine restart; it is a short-lived zoom aid, not persistent history.

`POST /screenshot/zoom` accepts only the capture's `screenshot_id` plus `x`,
`y`, `width`, `height`, and `output_width`:

```json
{
  "screenshot_id": "shot_<opaque_id>",
  "x": 400,
  "y": 220,
  "width": 360,
  "height": 240,
  "output_width": 1080
}
```

It returns the cropped/resized base64 PNG, its dimensions, and the source
`screenshot_id`. An unknown, evicted, or restart-expired ID returns HTTP 404.
Zoom outputs are not added to the retained capture store. Because IDs are
process-local, run one Uvicorn worker.

### Background Mode and Logs

- `COMPUTER_USE_HIDE_CONSOLE=1`: hides the Windows console window after startup while keeping the process in the current user session
- `COMPUTER_USE_RELOAD=0`: recommended for hidden/background mode to avoid the Uvicorn reloader creating extra processes
- `COMPUTER_USE_LOG_LEVEL=INFO`: optional log level override

When background mode is used, the service also writes logs to `logs/computer_use.log` relative to its launch directory.

## API Endpoints

The API is now organized into logical groups:

### Mouse Operations (`/mouse`)
- `POST /mouse/moveTo` - Move mouse cursor
- `POST /mouse/leftClick` - Left click at current position
- `POST /mouse/rightClick` - Right click at current position
- `POST /mouse/doubleClick` - Double click at current position
- `POST /mouse/drag` - Drag between explicit start/end coordinates; defaults to 1 second
- `POST /mouse/scroll` - Scroll at explicit coordinates using horizontal/vertical deltas

### Keyboard Operations (`/keyboard`)
- `POST /keyboard/type` - Type text
- `POST /keyboard/keyPress` - Press single key
- `POST /keyboard/hotkey` - Press key combination
- `POST /keyboard/keyDown` - Hold key down
- `POST /keyboard/keyUp` - Release key
- `POST /keyboard/keyDownUp` - Press or release key

### Screenshot Operations (`/screenshot`)
- `GET /screenshot/` - Capture screenshot
- `GET /screenshot/screen` - Get screen size
- `POST /screenshot/zoom` - Crop and resize a retained capture by screenshot ID

### Clipboard Operations (`/clipboard`)
- `POST /clipboard/read` - Read current text without retaining it
- `POST /clipboard/write` - Replace current text without history or restoration

### Health Operations (`/health`)
- `GET /health` - Check screen and input backend readiness without sending input

### Debug Operations (`/debug`)
- `GET /debug/runtime` - Runtime/session diagnostics for background-mode troubleshooting
- `GET /debug/validKeys` - List valid keys
- `GET /debug/inputConfig` - Get input configuration

## Migration from Original

Mouse and keyboard endpoints keep their original API shapes. Bounding-box,
parsed-element, and production test-input routes were removed. The service runs
one Uvicorn process and serializes physical input with one process-wide lock.

## Benefits of Refactoring

1. **Easier Development**: New features can be added without touching unrelated code
2. **Better Testing**: Each component can be tested in isolation
3. **Improved Debugging**: Issues can be traced to specific modules
4. **Enhanced Collaboration**: Multiple developers can work on different modules
5. **Future-Proof**: Easy to extend and modify as requirements change

## Dependencies

The refactored version uses the shared root `requirements.txt`. Key runtime dependencies include:

```text
fastapi~=0.115.11
pyautogui~=0.9.54
pydantic~=2.11.7
uvicorn~=0.38.0
python-xlib>=0.33; platform_system=="Linux"
pywin32==310; platform_system=="Windows"
``` 
