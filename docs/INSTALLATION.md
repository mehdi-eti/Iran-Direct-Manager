# Installation

The x64 installer requires administrator access and Windows 10 or 11. It installs the application, service, and Wintun DLL. WebView2 is checked during setup and installed using Microsoft's bootstrapper when missing. The standard installation directory is under Program Files. If setup is elevated using another account, that account owns the pipe access grant.

Uninstall from Windows Installed Apps or the Start menu. The uninstaller stops the service and removes its files and shortcuts. State under the service identity is kept for reinstalls. Portable mode stores data in the current user's configuration directory under IranDirectManager Portable. Keep the executable, portable.flag, and wintun.dll together and use Run as administrator for network operations.

Go, Node.js, and manual route commands are unnecessary for application use.
