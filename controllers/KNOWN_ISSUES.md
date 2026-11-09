# Known Issues

## Linux-Specific Issues

### PyAutoGUI Compatibility
- Fails with certain Linux distributions
- See: https://github.com/asweigart/pyautogui/issues/683
- Current build works for Debian and Red Hat distributions (generalizable)

### X11 Authentication Issues
- `.Xauthority` file sometimes becomes corrupted (turns into a directory)
- Fixed automatically by `linux_ssh_setup.py` during setup
- Manual fix if needed:
  ```bash
  # Reset X11 authentication
  cd /opt/nemocua-services && \
  ./stop.sh && \
  sudo rm -rf ~/.Xauthority && \
  touch ~/.Xauthority && \
  chmod 600 ~/.Xauthority && \
  env -u XAUTHORITY xauth add :1 . $(mcookie) && \
  env XAUTHORITY=$HOME/.Xauthority DISPLAY=:1 ./start.sh
  ```