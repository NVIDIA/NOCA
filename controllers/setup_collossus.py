#!/usr/bin/env python3
"""
Example usage of the Windows/Linux SSH Setup script.
"""

from getpass import getpass

from linux_ssh_setup import LinuxSSHSetup  # Replace with WindowsSSHSetup for Windows
from windows_ssh_setup import WindowsSSHSetup

def main():
    """Example of how to use the Windows/Linux SSHSetup class."""

    # Configuration
    hostname = "hostname"  # Replace with your Windows machine IP
    username = "username"  # Replace with your username
    password = getpass("SSH password: ")
    port = 22  # SSH port (default is 22)

    # Create setup instance
    setup = LinuxSSHSetup(hostname, username, password, port)
    # setup = WindowsSSHSetup(hostname, username, password, port)

    # Run the complete setup process
    print("Starting complete setup process...")
    success = setup.run_full_setup()

    if success:
        print("✅ Setup completed successfully!")
    else:
        print("❌ Setup failed!")


if __name__ == "__main__":
    main()
